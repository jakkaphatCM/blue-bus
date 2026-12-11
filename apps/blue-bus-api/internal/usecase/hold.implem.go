package usecase

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// CreateHold runs one READ COMMITTED transaction whose lock order is the
// same for every writer: the users row, then the old reservation's holds row
// (the user's active hold, or else the converted hold of their pending
// order), its orders row and the order's bookings rows, then every
// trip_seats row involved (requested seats plus the old hold's seats) in one
// SELECT ... FOR UPDATE ordered by (trip_id, bus_seat_id). Any error rolls
// the whole thing back, so the old hold, or the pending order, survives a
// failed replacement.
func (u *holdUsecase) CreateHold(ctx context.Context, in CreateHoldInput) (*HoldView, error) {
	if fields := ValidateHoldRequest(in); len(fields) > 0 {
		return nil, apperror.Validation(fields...)
	}
	now := u.now()
	// SEC-08: refused before any lock, so the current hold stays as it is.
	if wait, ok := u.createLimit.Allow(strconv.FormatUint(uint64(in.UserID), 10), now); !ok {
		return nil, apperror.RateLimited(wait)
	}

	var view *HoldView
	err := u.tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := u.users.FindByIDForUpdate(ctx, in.UserID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperror.ErrUnauthorized
			}
			return apperror.Internal(err)
		}

		old, err := u.holds.FindActiveByUserForUpdate(ctx, in.UserID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			old = nil
		case err != nil:
			return apperror.Internal(err)
		}
		// A user has an active hold or a pending order, never both: an order
		// converts the active hold, and this replaces the pending order.
		var pending *models.Order
		if old == nil {
			if pending, old, err = u.pendingToReplace(ctx, in, now); err != nil {
				return err
			}
		}

		trips, err := u.resolveTrips(ctx, in.Legs, now)
		if err != nil {
			return err
		}
		if len(trips) == 2 && !isReturnOf(trips[1], trips[0]) {
			return apperror.Validation(apperror.InvalidReturnTrip(fmt.Sprintf(legTripIDField, 1)))
		}

		keys := make([]repository.SeatKey, 0, maxHoldLegs*maxSeatsPerLeg)
		for i, l := range in.Legs {
			for _, s := range l.SeatNos {
				keys = append(keys, repository.SeatKey{TripID: trips[i].TripID, SeatNo: s})
			}
		}
		var oldID *uint
		if old != nil {
			oldID = &old.ID
		}
		locked, err := u.seats.LockForHold(ctx, keys, oldID)
		if err != nil {
			return apperror.Internal(err)
		}
		// A trip cancelled or closed while we waited on the seat lock must not
		// gain a hold: re-check bookability now that the seats are ours.
		for i := range trips {
			ok, err := u.trips.IsBookable(ctx, trips[i].TripID, now)
			if err != nil {
				return apperror.Internal(err)
			}
			if !ok {
				return withField(apperror.ErrTripNotBookable, fmt.Sprintf(legTripIDField, i))
			}
		}
		byKey := make(map[repository.SeatKey]*models.TripSeat, len(locked))
		for i := range locked {
			r := &locked[i]
			byKey[repository.SeatKey{TripID: r.TripID, SeatNo: r.SeatNo}] = r
		}

		// Requested rows per leg, in request order.
		legRows := make([][]*models.TripSeat, len(in.Legs))
		var missing []apperror.FieldError
		for i, l := range in.Legs {
			var absent []string
			for _, s := range l.SeatNos {
				r, ok := byKey[repository.SeatKey{TripID: trips[i].TripID, SeatNo: s}]
				if !ok {
					absent = append(absent, s)
					continue
				}
				legRows[i] = append(legRows[i], r)
			}
			if len(absent) > 0 {
				missing = append(missing, apperror.SeatNotFound(fmt.Sprintf(legSeatNosField, i), absent))
			}
		}
		if len(missing) > 0 {
			return apperror.Validation(missing...)
		}

		var unavailable []apperror.FieldError
		for i, rows := range legRows {
			var taken []string
			for _, r := range rows {
				if !seatFreeFor(r, old, now) {
					taken = append(taken, r.SeatNo)
				}
			}
			if len(taken) > 0 {
				unavailable = append(unavailable,
					apperror.SeatUnavailable(fmt.Sprintf(legSeatNosField, i), trips[i].PublicID, taken))
			}
		}
		if len(unavailable) > 0 {
			e := *apperror.ErrSeatsUnavailable
			e.Fields = unavailable
			return &e
		}

		// The old hold leaves "active" before the insert: holds_one_active_per_user.
		// A pending order's hold is already converted and stays so.
		if old != nil && old.Status == enums.HoldStatusActive {
			status := enums.HoldStatusExpired
			if old.ExpiresAt.After(now) {
				status = enums.HoldStatusReleased
			}
			if err := u.holds.SetStatus(ctx, old.ID, status); err != nil {
				return apperror.Internal(err)
			}
		}

		h := &models.Hold{
			PublicID:  id.New(),
			UserID:    in.UserID,
			ExpiresAt: now.Add(u.ttl),
			Status:    enums.HoldStatusActive,
		}
		if err := u.holds.Create(ctx, h); err != nil {
			return apperror.Internal(err)
		}

		ids := make([]uint, 0, len(keys))
		for _, rows := range legRows {
			for _, r := range rows {
				ids = append(ids, r.ID)
			}
		}
		if err := u.seats.Claim(ctx, ids, h.ID, h.ExpiresAt); err != nil {
			return apperror.Internal(err)
		}
		// Claim first, then release what is left of the old hold, so a seat
		// chosen again moves straight from the old hold to the new one: one
		// update, one NOTIFY.
		if pending != nil {
			if err := u.retirePending(ctx, pending, now); err != nil {
				return apperror.Internal(err)
			}
		}
		if old != nil {
			if _, err := u.seats.ReleaseByHold(ctx, old.ID); err != nil {
				return apperror.Internal(err)
			}
		}

		view = holdView(h, trips, legRows, now)
		return nil
	})
	if err != nil {
		var ae *apperror.AppError
		if errors.As(err, &ae) {
			return nil, err
		}
		return nil, apperror.Internal(err)
	}
	return view, nil
}

// pendingToReplace finds the user's pending order and locks its hold, the
// order, then the order's bookings (seat lock order). The caller holds the
// users row lock, so the unlocked lookup cannot race another writer. With no
// pending order it returns nil, nil, nil and ReplaceOrderID is ignored. A
// live order not named by ReplaceOrderID is ErrPendingBookingExists (B6);
// one past its deadline is replaced without consent, even with a pending
// payment attempt. A live order named by ReplaceOrderID that has a pending
// payment attempt is ErrPaymentInProgress (P4): the result is still on its
// way. Both errors name the order and its bookings' references in departure
// order. The returned hold is converted; its seats count as the caller's own.
func (u *holdUsecase) pendingToReplace(ctx context.Context, in CreateHoldInput, now time.Time) (*models.Order, *models.Hold, error) {
	o, err := u.orders.FindPendingByUser(ctx, in.UserID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, nil, nil
	case err != nil:
		return nil, nil, apperror.Internal(err)
	}
	h, err := u.holds.FindByIDForUpdate(ctx, o.HoldID)
	if err != nil {
		return nil, nil, apperror.Internal(err)
	}
	o, err = u.orders.FindByIDForUpdate(ctx, o.ID)
	if err != nil {
		return nil, nil, apperror.Internal(err)
	}
	if o.Status != enums.OrderStatusPendingPayment {
		return nil, nil, nil
	}
	bs, err := u.bookings.LockByOrder(ctx, o.ID)
	if err != nil {
		return nil, nil, apperror.Internal(err)
	}
	if !o.ExpiresAt.After(now) {
		return o, h, nil
	}

	var blocked *apperror.AppError
	if in.ReplaceOrderID != o.PublicID {
		blocked = apperror.ErrPendingBookingExists
	} else {
		_, err := u.payments.FindPendingByOrder(ctx, o.ID)
		switch {
		case err == nil:
			blocked = apperror.ErrPaymentInProgress
		case !errors.Is(err, repository.ErrNotFound):
			return nil, nil, apperror.Internal(err)
		}
	}
	if blocked == nil {
		return o, h, nil
	}
	refs, err := u.referencesByDeparture(ctx, bs)
	if err != nil {
		return nil, nil, err
	}
	e := *blocked
	if blocked == apperror.ErrPaymentInProgress {
		e.Fields = []apperror.FieldError{apperror.PaymentInProgress(o.PublicID, refs)}
	} else {
		e.Fields = []apperror.FieldError{apperror.PendingOrderExists(o.PublicID, refs)}
	}
	return nil, nil, &e
}

// referencesByDeparture lists the bookings' references ordered by their
// trip's departure (then id), as the order lists its bookings.
func (u *holdUsecase) referencesByDeparture(ctx context.Context, bs []models.Booking) ([]string, error) {
	type ref struct {
		dep time.Time
		ref string
	}
	rs := make([]ref, len(bs))
	for i := range bs {
		f, err := u.bookings.CancellationFacts(ctx, bs[i].ID)
		if err != nil {
			return nil, apperror.Internal(err)
		}
		rs[i] = ref{f.FirstDeparture, bs[i].Reference}
	}
	slices.SortStableFunc(rs, func(a, b ref) int { return a.dep.Compare(b.dep) })
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.ref
	}
	return out, nil
}

// retirePending ends the replaced order with every booking of it: a live one
// is cancelled as replaced at now, one past its deadline is expired. The
// caller holds pendingToReplace's locks; the seats are released afterwards
// with the rest of the old hold.
func (u *holdUsecase) retirePending(ctx context.Context, o *models.Order, now time.Time) error {
	if o.ExpiresAt.After(now) {
		if err := u.orders.MarkCancelled(ctx, o.ID, enums.CancellationReasonReplaced, now); err != nil {
			return err
		}
		return u.bookings.MarkCancelledByOrder(ctx, o.ID, enums.CancellationReasonReplaced, &o.UserID, now)
	}
	if err := u.orders.SetStatus(ctx, o.ID, enums.OrderStatusExpired); err != nil {
		return err
	}
	return u.bookings.SetStatusByOrder(ctx, o.ID, enums.BookingStatusExpired)
}

// resolveTrips finds each leg's trip in request order and checks it is
// bookable at now. Errors name the leg's tripId field.
func (u *holdUsecase) resolveTrips(ctx context.Context, legs []HoldLegInput, now time.Time) ([]*repository.TripSummaryRow, error) {
	out := make([]*repository.TripSummaryRow, len(legs))
	for i, l := range legs {
		field := fmt.Sprintf(legTripIDField, i)
		row, err := u.trips.FindSummaryByPublicID(ctx, l.TripPublicID, now)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil, withField(apperror.ErrTripNotFound, field)
		case err != nil:
			return nil, apperror.Internal(err)
		}
		ok, err := u.trips.IsBookable(ctx, row.TripID, now)
		if err != nil {
			return nil, apperror.Internal(err)
		}
		if !ok {
			return nil, withField(apperror.ErrTripNotBookable, field)
		}
		out[i] = row
	}
	return out, nil
}

// isReturnOf reports whether ret runs the reverse route of out and departs
// at or after out arrives.
func isReturnOf(ret, out *repository.TripSummaryRow) bool {
	return ret.RouteOriginID == out.RouteDestinationID &&
		ret.RouteDestinationID == out.RouteOriginID &&
		LegsInOrder(out.DepartureAt, out.ArrivalAt, ret.DepartureAt)
}

// seatFreeFor reports whether the requester may take the locked seat at now:
// it is available, or it is held only by the requester's own old hold.
// Booked and blocked always win.
func seatFreeFor(r *models.TripSeat, old *models.Hold, now time.Time) bool {
	switch r.StateAt(now) {
	case enums.SeatStateAvailable:
		return true
	case enums.SeatStateHeld:
		return old != nil && r.HoldID != nil && *r.HoldID == old.ID
	}
	return false
}

// withField copies a sentinel and names the field it applies to.
func withField(sentinel *apperror.AppError, field string) *apperror.AppError {
	e := *sentinel
	e.Fields = []apperror.FieldError{{Field: field, Code: sentinel.Code}}
	return &e
}

func holdView(h *models.Hold, trips []*repository.TripSummaryRow, legRows [][]*models.TripSeat, now time.Time) *HoldView {
	v := &HoldView{
		PublicID:   h.PublicID,
		ExpiresAt:  h.ExpiresAt,
		ServerTime: now,
		Legs:       make([]HoldLegView, len(trips)),
		Total:      decimal.Zero,
	}
	for i, t := range trips {
		rows := slices.Clone(legRows[i])
		slices.SortFunc(rows, func(a, b *models.TripSeat) int {
			return cmp.Or(cmp.Compare(a.RowNo, b.RowNo), cmp.Compare(a.ColNo, b.ColNo))
		})
		seatNos := make([]string, len(rows))
		for j, r := range rows {
			seatNos[j] = r.SeatNo
		}
		subtotal := t.Price.Mul(decimal.NewFromInt(int64(len(rows))))
		v.Legs[i] = HoldLegView{Trip: tripSummary(t), SeatNos: seatNos, Price: t.Price, Subtotal: subtotal}
		v.Total = v.Total.Add(subtotal)
	}
	slices.SortStableFunc(v.Legs, func(a, b HoldLegView) int {
		return a.Trip.DepartureAt.Compare(b.Trip.DepartureAt)
	})
	return v
}

// ReleaseHold takes the same lock order as CreateHold: the users row, the
// hold row, then the hold's trip_seats rows. A stale id (a hold already
// replaced) is not active, so it returns nil and touches no seats. An active
// hold past its deadline is released too; its status is only bookkeeping.
func (u *holdUsecase) ReleaseHold(ctx context.Context, userID uint, holdPublicID string) error {
	err := u.tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := u.users.FindByIDForUpdate(ctx, userID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperror.ErrUnauthorized
			}
			return apperror.Internal(err)
		}
		h, err := u.holds.FindOwnedByPublicIDForUpdate(ctx, holdPublicID, userID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrHoldNotFound
		case err != nil:
			return apperror.Internal(err)
		}
		if h.Status != enums.HoldStatusActive {
			return nil
		}
		if _, err := u.seats.LockByHold(ctx, h.ID); err != nil {
			return apperror.Internal(err)
		}
		if _, err := u.seats.ReleaseByHold(ctx, h.ID); err != nil {
			return apperror.Internal(err)
		}
		if err := u.holds.SetStatus(ctx, h.ID, enums.HoldStatusReleased); err != nil {
			return apperror.Internal(err)
		}
		return nil
	})
	if err != nil {
		var ae *apperror.AppError
		if errors.As(err, &ae) {
			return err
		}
		return apperror.Internal(err)
	}
	return nil
}

// CurrentHold reads without locks: a live hold's deadline is judged against
// now, so a concurrent change at worst returns the hold a moment late.
func (u *holdUsecase) CurrentHold(ctx context.Context, userID uint) (*HoldView, error) {
	now := u.now()
	h, err := u.holds.FindLiveByUser(ctx, userID, now)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, nil
	case err != nil:
		return nil, apperror.Internal(err)
	}
	seats, err := u.seats.SeatsOfHold(ctx, h.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	// The hold was replaced or released between the two reads.
	if len(seats) == 0 {
		return nil, nil
	}
	// SeatsOfHold is ordered by trip_id, so each trip's rows are adjacent.
	var trips []*repository.TripSummaryRow
	var legRows [][]*models.TripSeat
	for i := range seats {
		s := &seats[i]
		if n := len(trips); n == 0 || trips[n-1].TripID != s.TripID {
			t, err := u.trips.FindSummaryByID(ctx, s.TripID, now)
			if err != nil {
				return nil, apperror.Internal(err)
			}
			trips = append(trips, t)
			legRows = append(legRows, nil)
		}
		legRows[len(legRows)-1] = append(legRows[len(legRows)-1], s)
	}
	return holdView(h, trips, legRows, now), nil
}

// sweepBatchSize is how many due holds ExpireDueHolds lists at a time.
const sweepBatchSize = 100

// ExpireDueHolds judges every hold against one now. ListDue takes no lock,
// so each hold is re-checked under the lock order of CreateHold: the users
// row, the hold row, then the hold's trip_seats rows. A hold the user
// replaced or released in the meantime is no longer active and is skipped,
// so the new hold's seats are never touched.
//
// A hold that fails to expire does not stop the sweep: it is skipped for
// the rest of this sweep, its error is collected, and the count of holds
// that did expire comes back with the joined errors.
func (u *holdUsecase) ExpireDueHolds(ctx context.Context) (int, error) {
	now := u.now()
	total := 0
	failed := map[uint]struct{}{}
	var errs []error
	for {
		due, err := u.holds.ListDue(ctx, now, sweepBatchSize)
		if err != nil {
			errs = append(errs, err)
			return total, apperror.Internal(errors.Join(errs...))
		}
		expired := 0
		for i := range due {
			if _, ok := failed[due[i].ID]; ok {
				continue
			}
			if ctx.Err() != nil {
				errs = append(errs, ctx.Err())
				return total, apperror.Internal(errors.Join(errs...))
			}
			ok, err := u.expireHold(ctx, &due[i], now)
			if err != nil {
				failed[due[i].ID] = struct{}{}
				errs = append(errs, fmt.Errorf("expire hold %d: %w", due[i].ID, err))
				continue
			}
			if ok {
				expired++
			}
		}
		total += expired
		// A full batch that expired nothing (every hold skipped, already
		// failed or failing now) would be listed again forever.
		if len(due) < sweepBatchSize || expired == 0 {
			if len(errs) > 0 {
				return total, apperror.Internal(errors.Join(errs...))
			}
			return total, nil
		}
	}
}

// expireHold expires one due hold in its own transaction and reports whether
// it did. A hold whose user or row is gone, or that is no longer active and
// due, is skipped.
func (u *holdUsecase) expireHold(ctx context.Context, due *models.Hold, now time.Time) (bool, error) {
	expired := false
	err := u.tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := u.users.FindByIDForUpdate(ctx, due.UserID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil
			}
			return err
		}
		h, err := u.holds.FindByIDForUpdate(ctx, due.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil
		case err != nil:
			return err
		}
		if h.Status != enums.HoldStatusActive || h.ExpiresAt.After(now) {
			return nil
		}
		if _, err := u.seats.LockByHold(ctx, h.ID); err != nil {
			return err
		}
		if _, err := u.seats.ReleaseByHold(ctx, h.ID); err != nil {
			return err
		}
		if err := u.holds.SetStatus(ctx, h.ID, enums.HoldStatusExpired); err != nil {
			return err
		}
		expired = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return expired, nil
}
