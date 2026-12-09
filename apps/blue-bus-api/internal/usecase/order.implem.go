package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// CreateOrder runs one READ COMMITTED transaction in the seat lock order: the
// users row, the hold row, then the hold's trip_seats rows. Parallel submits
// of one hold serialize on the users row; the later ones find the hold
// converted and return its order. The order, its bookings (one per trip),
// their passengers and items are written together, so any error rolls all of
// them back and the hold stays active (TECH-05).
func (u *orderUsecase) CreateOrder(ctx context.Context, in CreateBookingInput) (*OrderView, bool, error) {
	in, fields := ValidateBookingRequest(in)
	if len(fields) > 0 {
		return nil, false, apperror.Validation(fields...)
	}
	b := u.b

	var view *OrderView
	created := false
	err := b.writeTx(ctx, func(ctx context.Context) error {
		if _, err := b.users.FindByIDForUpdate(ctx, in.UserID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperror.ErrUnauthorized
			}
			return apperror.Internal(err)
		}
		// Read the clock only once the users lock is held: a submit that
		// waited behind another must judge the hold at the time it runs.
		now := b.now()
		h, err := b.holds.FindOwnedByPublicIDForUpdate(ctx, in.HoldPublicID, in.UserID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrHoldNotFound
		case err != nil:
			return apperror.Internal(err)
		}

		if h.Status == enums.HoldStatusConverted {
			o, err := b.orders.FindByHoldID(ctx, h.ID)
			switch {
			case errors.Is(err, repository.ErrNotFound):
				return apperror.ErrHoldExpired
			case err != nil:
				return apperror.Internal(err)
			}
			view, err = u.view(ctx, o, now)
			return err
		}
		// expires_at == now counts as expired, like held_until == now.
		if h.Status != enums.HoldStatusActive || !h.ExpiresAt.After(now) {
			return apperror.ErrHoldExpired
		}

		// Lock the seats before judging the trips: a trip cancel or
		// close-booking locks these rows too, so it cannot slip in between
		// the check and the insert.
		rows, err := b.seats.LockByHold(ctx, h.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		if len(rows) == 0 {
			return apperror.ErrHoldExpired
		}
		legs, err := b.bookingLegs(ctx, rows, now)
		if err != nil {
			return err
		}
		for i := range rows {
			if rows[i].StateAt(now) != enums.SeatStateHeld || rows[i].HoldID == nil || *rows[i].HoldID != h.ID {
				return apperror.ErrHoldExpired
			}
		}
		seatsOf, ok := matchPassengerSeats(in.Passengers, legs)
		if !ok {
			return apperror.Validation(apperror.SeatsMismatch("passengers"))
		}

		legTotals := make([]decimal.Decimal, len(legs))
		total := decimal.Zero
		for i, l := range legs {
			legTotals[i] = l.trip.Price.Mul(decimal.NewFromInt(int64(len(l.rows))))
			total = total.Add(legTotals[i])
		}
		o := &models.Order{
			PublicID:     id.New(),
			UserID:       in.UserID,
			HoldID:       h.ID,
			Status:       enums.OrderStatusPendingPayment,
			ContactPhone: in.Phone,
			ContactEmail: in.Email,
			ExpiresAt:    h.ExpiresAt,
			Total:        total,
		}
		if err := b.orders.Create(ctx, o); err != nil {
			return apperror.Internal(err)
		}

		// One booking per trip, in departure order, each with its own copy of
		// the passengers (positions 1..n) and its own seats.
		for li, l := range legs {
			bk := &models.Booking{
				PublicID:     id.New(),
				UserID:       in.UserID,
				OrderID:      o.ID,
				Status:       enums.BookingStatusPendingPayment,
				ContactPhone: o.ContactPhone,
				ContactEmail: o.ContactEmail,
				ExpiresAt:    o.ExpiresAt,
				Total:        legTotals[li],
			}
			if err := b.bookings.CreateWithReference(ctx, bk, newBookingReference, bookingReferenceAttempts); err != nil {
				return apperror.Internal(err)
			}
			ps := make([]*models.BookingPassenger, len(in.Passengers))
			for i, p := range in.Passengers {
				ps[i] = &models.BookingPassenger{
					BookingID: bk.ID, Position: i + 1, FullName: p.FullName, IDType: p.IDType, IDNumber: p.IDNumber,
				}
			}
			if err := b.bookings.AddPassengers(ctx, ps); err != nil {
				return apperror.Internal(err)
			}
			items := make([]models.BookingItem, len(ps))
			for i := range ps {
				r := seatsOf[i][li]
				items[i] = models.BookingItem{
					BookingID: bk.ID, PassengerID: ps[i].ID, TripID: r.TripID, TripSeatID: r.ID,
					SeatNo: r.SeatNo, LegIndex: 0, Price: l.trip.Price,
				}
			}
			if err := b.bookings.AddItems(ctx, items); err != nil {
				return apperror.Internal(err)
			}
		}
		if err := b.holds.SetStatus(ctx, h.ID, enums.HoldStatusConverted); err != nil {
			return apperror.Internal(err)
		}

		view, err = u.view(ctx, o, now)
		if err != nil {
			return err
		}
		created = true
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return view, created, nil
}

// GetOrder reads without locks, in one snapshot: the order, its bookings,
// their details, refunds and the attempts are separate statements, and a
// confirm that commits between them would otherwise mix two moments.
func (u *orderUsecase) GetOrder(ctx context.Context, userID uint, publicID string) (*OrderView, error) {
	var view *OrderView
	err := u.readTx(ctx, func(ctx context.Context) error {
		now := u.b.now()
		o, err := u.b.orders.FindOwnedByPublicID(ctx, publicID, userID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrOrderNotFound
		case err != nil:
			return apperror.Internal(err)
		}
		view, err = u.view(ctx, o, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return view, nil
}

// CurrentOrder reads without locks, in one snapshot like GetOrder: the
// deadline is judged against now (the Order.StatusAt rule).
func (u *orderUsecase) CurrentOrder(ctx context.Context, userID uint) (*OrderView, error) {
	var view *OrderView
	err := u.readTx(ctx, func(ctx context.Context) error {
		now := u.b.now()
		o, err := u.b.orders.FindLivePendingByUser(ctx, userID, now)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil
		case err != nil:
			return apperror.Internal(err)
		}
		view, err = u.view(ctx, o, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return view, nil
}

// readTx runs fn in one read-only snapshot and keeps AppErrors as they are.
func (u *orderUsecase) readTx(ctx context.Context, fn func(ctx context.Context) error) error {
	err := u.b.tx.InReadSnapshot(ctx, fn)
	if err != nil {
		var ae *apperror.AppError
		if errors.As(err, &ae) {
			return err
		}
		return apperror.Internal(err)
	}
	return nil
}

// orderCancellationNotAllowed is CANCELLATION_NOT_ALLOWED naming the block on
// the order.
func orderCancellationNotAllowed(reason enums.CancellationBlock) *apperror.AppError {
	e := *apperror.ErrCancellationNotAllowed
	e.Fields = []apperror.FieldError{apperror.CancellationBlockedOn("order", string(reason))}
	return &e
}

// CancelOrder cancels the caller's unpaid order in the seat lock order: the
// users row, the hold row, the order row, its bookings, then the hold's
// trip_seats rows. The hold stays converted, as on expiry. An order the
// customer already cancelled answers its view again.
func (u *orderUsecase) CancelOrder(ctx context.Context, userID uint, publicID string) (*OrderView, error) {
	b := u.b
	var view *OrderView
	err := b.writeTx(ctx, func(ctx context.Context) error {
		// Unlocked: only the immutable user_id and hold_id are used before
		// the locks.
		ref, err := b.orders.FindOwnedByPublicID(ctx, publicID, userID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrOrderNotFound
		case err != nil:
			return apperror.Internal(err)
		}
		if _, err := b.users.FindByIDForUpdate(ctx, ref.UserID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperror.ErrUnauthorized
			}
			return apperror.Internal(err)
		}
		if _, err := b.holds.FindByIDForUpdate(ctx, ref.HoldID); err != nil {
			return apperror.Internal(err)
		}
		o, err := b.orders.FindByIDForUpdate(ctx, ref.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		if _, err := b.bookings.LockByOrder(ctx, o.ID); err != nil {
			return apperror.Internal(err)
		}
		now := b.now()

		if o.Status == enums.OrderStatusCancelled && o.CancellationReason != nil &&
			*o.CancellationReason == enums.CancellationReasonCustomer {
			view, err = u.view(ctx, o, now)
			return err
		}
		if o.StatusAt(now) == enums.OrderStatusPaid {
			return apperror.ErrCancellationRequiresRequest
		}
		ps, err := b.payments.ListByOrder(ctx, o.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		if c := orderCancellation(o, ps, now); !c.Allowed {
			return orderCancellationNotAllowed(c.Reason)
		}

		if _, err := b.seats.LockByHold(ctx, o.HoldID); err != nil {
			return apperror.Internal(err)
		}
		if _, err := b.seats.ReleaseByHold(ctx, o.HoldID); err != nil {
			return apperror.Internal(err)
		}
		if err := b.orders.MarkCancelled(ctx, o.ID, enums.CancellationReasonCustomer, now); err != nil {
			return apperror.Internal(err)
		}
		if err := b.bookings.MarkCancelledByOrder(ctx, o.ID, enums.CancellationReasonCustomer, now); err != nil {
			return apperror.Internal(err)
		}
		if o, err = b.orders.FindByID(ctx, o.ID); err != nil {
			return apperror.Internal(err)
		}
		view, err = u.view(ctx, o, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return view, nil
}

// ExpireDueOrders judges every order against one now. ListDue takes no lock,
// so each order is re-checked under the seat lock order: the users row, the
// hold row, the order row, its bookings, then the hold's trip_seats rows. An
// order a new hold cancelled or expired in the meantime is no longer pending
// and is skipped, so the new hold's seats are never touched.
//
// A failing order does not stop the sweep: it is skipped for the rest of it,
// its error is collected, and the count of orders that did expire comes back
// with the joined errors. The hold stays converted.
func (u *orderUsecase) ExpireDueOrders(ctx context.Context) (int, error) {
	now := u.b.now()
	total := 0
	failed := map[uint]struct{}{}
	var errs []error
	for {
		due, err := u.b.orders.ListDue(ctx, now, sweepBatchSize)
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
			ok, err := u.expireOrder(ctx, &due[i], now)
			if err != nil {
				failed[due[i].ID] = struct{}{}
				errs = append(errs, fmt.Errorf("expire order %d: %w", due[i].ID, err))
				continue
			}
			if ok {
				expired++
			}
		}
		total += expired
		// A full batch that expired nothing would be listed again forever.
		if len(due) < sweepBatchSize || expired == 0 {
			if len(errs) > 0 {
				return total, apperror.Internal(errors.Join(errs...))
			}
			return total, nil
		}
	}
}

// expireOrder expires one due order in its own transaction and reports
// whether it did. An order whose user, hold or row is gone, or that is no
// longer pending and due, is skipped.
func (u *orderUsecase) expireOrder(ctx context.Context, due *models.Order, now time.Time) (bool, error) {
	b := u.b
	expired := false
	err := b.tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := b.users.FindByIDForUpdate(ctx, due.UserID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil
			}
			return err
		}
		h, err := b.holds.FindByIDForUpdate(ctx, due.HoldID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil
		case err != nil:
			return err
		}
		o, err := b.orders.FindByIDForUpdate(ctx, due.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil
		case err != nil:
			return err
		}
		if o.Status != enums.OrderStatusPendingPayment || o.ExpiresAt.After(now) {
			return nil
		}
		if _, err := b.bookings.LockByOrder(ctx, o.ID); err != nil {
			return err
		}
		if err := expireLockedOrder(ctx, b.seats, b.orders, b.bookings, h.ID, o.ID); err != nil {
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

// hasPendingAttempt reports whether any of the order's attempts is still
// pending as stored (its result is on its way).
func hasPendingAttempt(ps []models.Payment) bool {
	for _, p := range ps {
		if p.Status == enums.PaymentStatusPending {
			return true
		}
	}
	return false
}

// orderCancellation is what the owner may do about cancelling the order at
// now: only a pending order can be cancelled, by the unpaidCancellation rule.
func orderCancellation(o *models.Order, ps []models.Payment, now time.Time) OrderCancellationView {
	if o.StatusAt(now) != enums.OrderStatusPendingPayment {
		return OrderCancellationView{Reason: enums.CancellationBlockNotCancellable}
	}
	e := unpaidCancellation(hasPendingAttempt(ps))
	return OrderCancellationView{Allowed: e.Allowed, Reason: e.Reason}
}

// paymentViewOn is the attempt with its shown status on its order at now
// (models.Payment.ShownStatusOn).
func paymentViewOn(p *models.Payment, o *models.Order, now time.Time) *PaymentView {
	return &PaymentView{
		PublicID:      p.PublicID,
		Status:        p.ShownStatusOn(*o, now),
		Amount:        p.Amount,
		FailureReason: p.FailureReason,
		CreatedAt:     p.CreatedAt,
		ResolvedAt:    p.ResolvedAt,
	}
}

// view loads the order's bookings (with their details, trips and refunds)
// and attempts and builds its view at now.
func (u *orderUsecase) view(ctx context.Context, o *models.Order, now time.Time) (*OrderView, error) {
	b := u.b
	bs, err := b.bookings.ListByOrder(ctx, o.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	ids := make([]uint, len(bs))
	for i := range bs {
		ids[i] = bs[i].ID
	}
	refunds, err := b.payments.RefundsByBookings(ctx, ids)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	ps, err := b.payments.ListByOrder(ctx, o.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	v := &OrderView{
		PublicID:           o.PublicID,
		Status:             o.StatusAt(now),
		ExpiresAt:          o.ExpiresAt,
		ServerTime:         now,
		Phone:              o.ContactPhone,
		Email:              o.ContactEmail,
		Total:              o.Total,
		Bookings:           make([]OrderBookingView, 0, len(bs)),
		Payments:           make([]PaymentView, len(ps)),
		PaymentStatus:      models.ShownPaymentStatus(*o, ps, false, now),
		PaidAt:             o.PaidAt,
		CancelledAt:        o.CancelledAt,
		CancellationReason: o.CancellationReason,
		Cancellation:       orderCancellation(o, ps, now),
	}
	for i := range ps {
		v.Payments[i] = *paymentViewOn(&ps[i], o, now)
	}
	for i := range bs {
		bv, err := u.bookingView(ctx, &bs[i], refunds, now)
		if err != nil {
			return nil, err
		}
		v.Bookings = append(v.Bookings, bv)
	}
	slices.SortStableFunc(v.Bookings, func(a, b OrderBookingView) int {
		return a.Trip.DepartureAt.Compare(b.Trip.DepartureAt)
	})
	return v, nil
}

// bookingView builds one booking of an order: its trip (with the price
// stored on its items, BKG-08), seats in bus order (Details' order) and own
// passengers.
func (u *orderUsecase) bookingView(ctx context.Context, bk *models.Booking, refunds map[uint]models.BookingRefund,
	now time.Time) (OrderBookingView, error) {
	b := u.b
	ps, items, err := b.bookings.Details(ctx, bk.ID)
	if err != nil {
		return OrderBookingView{}, apperror.Internal(err)
	}
	if len(items) == 0 {
		return OrderBookingView{}, apperror.Internal(fmt.Errorf("booking %d has no items", bk.ID))
	}
	t, err := b.trips.FindSummaryByID(ctx, items[0].TripID, now)
	if err != nil {
		return OrderBookingView{}, apperror.Internal(err)
	}
	facts, err := b.bookings.CancellationFacts(ctx, bk.ID)
	if err != nil {
		return OrderBookingView{}, apperror.Internal(err)
	}
	trip := tripSummary(t)
	trip.Price = items[0].Price

	v := OrderBookingView{
		PublicID:        bk.PublicID,
		Reference:       bk.Reference,
		Status:          bk.StatusAt(now),
		Trip:            trip,
		Seats:           make([]BookingSeatView, len(items)),
		Passengers:      make([]BookingPassengerView, len(ps)),
		Total:           bk.Total,
		RequestDeadline: facts.FirstDeparture.Add(-repository.CancellationRequestCutoff),
	}
	position := make(map[uint]int, len(ps))
	for i, p := range ps {
		position[p.ID] = p.Position
		v.Passengers[i] = BookingPassengerView{
			Position: p.Position, FullName: p.FullName, IDType: p.IDType, IDLast4: IDLast4(p.IDNumber),
		}
	}
	for i, it := range items {
		v.Seats[i] = BookingSeatView{SeatNo: it.SeatNo, PassengerPosition: position[it.PassengerID], Price: it.Price}
	}
	if r, ok := refunds[bk.ID]; ok {
		v.Refund = &BookingRefundView{Amount: r.Amount, RefundedAt: r.CreatedAt}
	}
	return v, nil
}
