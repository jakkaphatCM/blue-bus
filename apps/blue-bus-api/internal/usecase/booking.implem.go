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
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ticketqr"
)

// bookingReferenceAttempts is how many references CreateBooking draws before
// giving up on collisions.
const bookingReferenceAttempts = 5

// CreateBooking runs one READ COMMITTED transaction in the seat lock order:
// the users row, the hold row, then the hold's trip_seats rows. Parallel
// submits of one hold serialize on the users row; the later ones find the
// hold converted and return its booking. Any error rolls back, so the hold
// stays active (TECH-05).
func (u *bookingUsecase) CreateBooking(ctx context.Context, in CreateBookingInput) (*BookingView, bool, error) {
	in, fields := ValidateBookingRequest(in)
	if len(fields) > 0 {
		return nil, false, apperror.Validation(fields...)
	}

	var view *BookingView
	created := false
	err := u.tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := u.users.FindByIDForUpdate(ctx, in.UserID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperror.ErrUnauthorized
			}
			return apperror.Internal(err)
		}
		// Read the clock only once the users lock is held: a submit that
		// waited behind another must judge the hold at the time it runs.
		now := u.now()
		h, err := u.holds.FindOwnedByPublicIDForUpdate(ctx, in.HoldPublicID, in.UserID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrHoldNotFound
		case err != nil:
			return apperror.Internal(err)
		}

		if h.Status == enums.HoldStatusConverted {
			b, err := u.bookings.FindByHoldID(ctx, h.ID)
			switch {
			case errors.Is(err, repository.ErrNotFound):
				return apperror.ErrHoldExpired
			case err != nil:
				return apperror.Internal(err)
			}
			view, err = u.view(ctx, b, now)
			return err
		}
		// expires_at == now counts as expired, like held_until == now.
		if h.Status != enums.HoldStatusActive || !h.ExpiresAt.After(now) {
			return apperror.ErrHoldExpired
		}

		// Lock the seats before judging the trips: a later trip cancel or
		// close-booking feature locks these rows too, so it cannot slip in
		// between the check and the insert.
		rows, err := u.seats.LockByHold(ctx, h.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		if len(rows) == 0 {
			return apperror.ErrHoldExpired
		}
		legs, err := u.bookingLegs(ctx, rows, now)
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

		total := decimal.Zero
		for _, l := range legs {
			total = total.Add(l.trip.Price.Mul(decimal.NewFromInt(int64(len(l.rows)))))
		}
		b := &models.Booking{
			PublicID:     id.New(),
			UserID:       in.UserID,
			HoldID:       h.ID,
			Status:       enums.BookingStatusPendingPayment,
			ContactPhone: in.Phone,
			ContactEmail: in.Email,
			ExpiresAt:    h.ExpiresAt,
			Total:        total,
		}
		if err := u.bookings.CreateWithReference(ctx, b, newBookingReference, bookingReferenceAttempts); err != nil {
			return apperror.Internal(err)
		}

		ps := make([]*models.BookingPassenger, len(in.Passengers))
		for i, p := range in.Passengers {
			ps[i] = &models.BookingPassenger{
				BookingID: b.ID, Position: i + 1, FullName: p.FullName, IDType: p.IDType, IDNumber: p.IDNumber,
			}
		}
		if err := u.bookings.AddPassengers(ctx, ps); err != nil {
			return apperror.Internal(err)
		}
		items := make([]models.BookingItem, 0, len(rows))
		for i, seats := range seatsOf {
			for legIdx, r := range seats {
				items = append(items, models.BookingItem{
					BookingID: b.ID, PassengerID: ps[i].ID, TripID: r.TripID, TripSeatID: r.ID,
					SeatNo: r.SeatNo, LegIndex: legIdx, Price: legs[legIdx].trip.Price,
				})
			}
		}
		if err := u.bookings.AddItems(ctx, items); err != nil {
			return apperror.Internal(err)
		}
		if err := u.holds.SetStatus(ctx, h.ID, enums.HoldStatusConverted); err != nil {
			return apperror.Internal(err)
		}

		view, err = u.view(ctx, b, now)
		if err != nil {
			return err
		}
		created = true
		return nil
	})
	if err != nil {
		var ae *apperror.AppError
		if errors.As(err, &ae) {
			return nil, false, err
		}
		return nil, false, apperror.Internal(err)
	}
	return view, created, nil
}

// bookingLeg is one trip of a hold with its locked seat rows.
type bookingLeg struct {
	trip *repository.TripSummaryRow
	rows []*models.TripSeat
}

// bookingLegs groups the locked rows (ordered by trip_id) into legs ordered
// by departure, so a leg's index is its leg_index, and checks that every
// trip is still scheduled (B5: no 15-minute cutoff here).
func (u *bookingUsecase) bookingLegs(ctx context.Context, rows []models.TripSeat, now time.Time) ([]bookingLeg, error) {
	var legs []bookingLeg
	for i := range rows {
		r := &rows[i]
		if n := len(legs); n == 0 || legs[n-1].trip.TripID != r.TripID {
			open, err := u.trips.IsStillScheduled(ctx, r.TripID)
			if err != nil {
				return nil, apperror.Internal(err)
			}
			if !open {
				return nil, apperror.ErrTripNotBookable
			}
			t, err := u.trips.FindSummaryByID(ctx, r.TripID, now)
			if err != nil {
				return nil, apperror.Internal(err)
			}
			legs = append(legs, bookingLeg{trip: t})
		}
		legs[len(legs)-1].rows = append(legs[len(legs)-1].rows, r)
	}
	slices.SortStableFunc(legs, func(a, b bookingLeg) int {
		return a.trip.DepartureAt.Compare(b.trip.DepartureAt)
	})
	return legs, nil
}

// matchPassengerSeats maps every passenger to one locked row per leg
// (indexed by leg). It fails unless each passenger names exactly one seat on
// every leg and the passengers together name every seat of the hold once.
func matchPassengerSeats(ps []BookingPassengerInput, legs []bookingLeg) ([][]*models.TripSeat, bool) {
	type key struct{ trip, seat string }
	legOf := map[key]int{}
	rowOf := map[key]*models.TripSeat{}
	nSeats := 0
	for i, l := range legs {
		for _, r := range l.rows {
			k := key{l.trip.PublicID, r.SeatNo}
			legOf[k], rowOf[k] = i, r
			nSeats++
		}
	}

	used := map[key]bool{}
	out := make([][]*models.TripSeat, len(ps))
	for i, p := range ps {
		if len(p.Seats) != len(legs) {
			return nil, false
		}
		out[i] = make([]*models.TripSeat, len(legs))
		for _, s := range p.Seats {
			k := key{s.TripPublicID, s.SeatNo}
			r, ok := rowOf[k]
			if !ok || used[k] || out[i][legOf[k]] != nil {
				return nil, false
			}
			used[k] = true
			out[i][legOf[k]] = r
		}
	}
	return out, len(used) == nSeats
}

// GetBooking reads without locks, in one snapshot: the booking row, its
// details, payments and tickets are separate statements, and a confirm that
// commits between them would otherwise show a pending booking with a
// succeeded payment and tickets.
func (u *bookingUsecase) GetBooking(ctx context.Context, userID uint, publicID string) (*BookingView, error) {
	return u.read(ctx, func(ctx context.Context) (*models.Booking, error) {
		return u.bookings.FindOwnedByPublicID(ctx, publicID, userID)
	})
}

// GetBookingAny is GetBooking for any booking; the caller checks the role.
func (u *bookingUsecase) GetBookingAny(ctx context.Context, publicID string) (*BookingView, error) {
	return u.read(ctx, func(ctx context.Context) (*models.Booking, error) {
		return u.bookings.FindByPublicID(ctx, publicID)
	})
}

func (u *bookingUsecase) read(ctx context.Context, find func(ctx context.Context) (*models.Booking, error)) (*BookingView, error) {
	var view *BookingView
	err := u.tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.now()
		b, err := find(ctx)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrBookingNotFound
		case err != nil:
			return apperror.Internal(err)
		}
		view, err = u.view(ctx, b, now)
		return err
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

// CurrentBooking reads without locks, in one snapshot like GetBooking: the
// deadline is judged against now.
func (u *bookingUsecase) CurrentBooking(ctx context.Context, userID uint) (*BookingView, error) {
	var view *BookingView
	err := u.tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.now()
		b, err := u.bookings.FindLivePendingByUser(ctx, userID, now)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil
		case err != nil:
			return apperror.Internal(err)
		}
		view, err = u.view(ctx, b, now)
		return err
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

// ExpireDueBookings judges every booking against one now. ListDue takes no
// lock, so each booking is re-checked under the seat lock order: the users
// row, the hold row, the booking row, then the hold's trip_seats rows. A
// booking a new hold cancelled or expired in the meantime is no longer
// pending and is skipped, so the new hold's seats are never touched.
//
// A failing booking does not stop the sweep: it is skipped for the rest of
// it, its error is collected, and the count of bookings that did expire
// comes back with the joined errors. The hold stays converted.
func (u *bookingUsecase) ExpireDueBookings(ctx context.Context) (int, error) {
	now := u.now()
	total := 0
	failed := map[uint]struct{}{}
	var errs []error
	for {
		due, err := u.bookings.ListDue(ctx, now, sweepBatchSize)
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
			ok, err := u.expireBooking(ctx, &due[i], now)
			if err != nil {
				failed[due[i].ID] = struct{}{}
				errs = append(errs, fmt.Errorf("expire booking %d: %w", due[i].ID, err))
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

// expireBooking expires one due booking in its own transaction and reports
// whether it did. A booking whose user, hold or row is gone, or that is no
// longer pending and due, is skipped.
func (u *bookingUsecase) expireBooking(ctx context.Context, due *models.Booking, now time.Time) (bool, error) {
	expired := false
	err := u.tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := u.users.FindByIDForUpdate(ctx, due.UserID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil
			}
			return err
		}
		h, err := u.holds.FindByIDForUpdate(ctx, due.HoldID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil
		case err != nil:
			return err
		}
		b, err := u.bookings.FindByIDForUpdate(ctx, due.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil
		case err != nil:
			return err
		}
		if b.Status != enums.BookingStatusPendingPayment || b.ExpiresAt.After(now) {
			return nil
		}
		if err := expireLockedBooking(ctx, u.seats, u.bookings, h.ID, b.ID); err != nil {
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

// view loads the booking's passengers, items and trips and builds its view
// at now.
func (u *bookingUsecase) view(ctx context.Context, b *models.Booking, now time.Time) (*BookingView, error) {
	ps, items, err := u.bookings.Details(ctx, b.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	trips := map[uint]*repository.TripSummaryRow{}
	for _, it := range items {
		if _, ok := trips[it.TripID]; ok {
			continue
		}
		t, err := u.trips.FindSummaryByID(ctx, it.TripID, now)
		if err != nil {
			return nil, apperror.Internal(err)
		}
		trips[it.TripID] = t
	}
	o, payments, refund, err := bookingPayment(ctx, u.orders, u.payments, b)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	var siblings []models.Booking
	if o.StatusAt(now) == enums.OrderStatusPendingPayment {
		if siblings, err = u.bookings.ListByOrder(ctx, o.ID); err != nil {
			return nil, apperror.Internal(err)
		}
	}
	tickets, err := u.tickets.ListByBooking(ctx, b.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	var checkedIn map[uint]time.Time
	if u.checkIns != nil {
		if checkedIn, err = u.checkIns.TimesByBooking(ctx, b.ID); err != nil {
			return nil, apperror.Internal(err)
		}
	}
	v := bookingView(b, ps, items, trips, now)
	addPaymentAndTickets(v, b, o, payments, refund, ps, items, tickets, checkedIn, u.qrSecret, now)
	v.PendingOrder = pendingOrderView(o, siblings, b.ID, now)
	facts, latest, err := u.cancellationFacts(ctx, b, payments, now)
	if err != nil {
		return nil, err
	}
	v.CancelledAt, v.CancellationReason = b.CancelledAt, b.CancellationReason
	v.Cancellation = cancellationView(cancellationEligibility(facts, now), latest, facts.FirstDeparture, now)
	return v, nil
}

// cancellationFacts reads what cancellationEligibility needs, plus the
// booking's newest request (nil when none). payments are the attempts of the
// booking's order. It takes no locks; write paths call it under their own,
// after the row locks.
func (u *bookingUsecase) cancellationFacts(ctx context.Context, b *models.Booking, payments []models.Payment,
	now time.Time) (CancellationFacts, *models.CancellationRequest, error) {
	f, err := u.bookings.CancellationFacts(ctx, b.ID)
	if err != nil {
		return CancellationFacts{}, nil, apperror.Internal(err)
	}
	rejected, err := u.cancellationRequests.HasRejected(ctx, b.ID)
	if err != nil {
		return CancellationFacts{}, nil, apperror.Internal(err)
	}
	latest, err := u.cancellationRequests.LatestByBooking(ctx, b.ID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		latest = nil
	case err != nil:
		return CancellationFacts{}, nil, apperror.Internal(err)
	}
	facts := CancellationFacts{
		Status: b.StatusAt(now), FirstDeparture: f.FirstDeparture,
		AnyTripDeparted: f.AnyTripDeparted, AnyTicketUsed: f.AnyTicketUsed,
		HasRejectedRequest: rejected,
		PendingRequest: latest != nil && latest.Status == enums.CancellationRequestStatusPending &&
			latest.ShownStatus(f.FirstDeparture, now) == enums.CancellationRequestStatusPending,
	}
	for _, p := range payments {
		if p.Status == enums.PaymentStatusPending {
			facts.HasPendingPayment = true
			break
		}
	}
	return facts, latest, nil
}

func cancellationView(e CancellationEligibility, latest *models.CancellationRequest, firstDeparture, now time.Time) CancellationView {
	v := CancellationView{
		Kind: e.Kind, Allowed: e.Allowed, Reason: e.Reason, Deadline: e.Deadline, RequestDeadline: e.RequestDeadline,
	}
	if latest != nil {
		rv := cancellationRequestView(latest, firstDeparture, now)
		v.Request = &rv
	}
	return v
}

// cancellationRequestView is r with its shown status at now.
func cancellationRequestView(r *models.CancellationRequest, firstDeparture, now time.Time) CancellationRequestView {
	return CancellationRequestView{
		PublicID: r.PublicID, Status: r.ShownStatus(firstDeparture, now), Reason: r.Reason,
		Note: r.Note, CreatedAt: r.CreatedAt, DecidedAt: r.DecidedAt, DecisionNote: r.DecisionNote,
	}
}

// addPaymentAndTickets fills the payment and ticket parts of the view from
// bookingPayment's read: o is the booking's order, payments its attempts
// (newest first) and refund the booking's own (may be nil). Tickets follow
// items' order, not booking_item_id. checkedIn is checked_in_at by ticket ID
// (may be nil).
func addPaymentAndTickets(v *BookingView, b *models.Booking, o *models.Order, payments []models.Payment, refund *models.BookingRefund,
	ps []models.BookingPassenger, items []models.BookingItem, tickets []models.Ticket, checkedIn map[uint]time.Time, qrSecret []byte, now time.Time) {
	v.ConfirmedAt = b.ConfirmedAt
	v.OrderID = o.PublicID
	v.PaymentStatus = models.ShownPaymentStatus(*o, payments, refund != nil, now)
	v.LatestPaymentStatus = latestPaymentStatus(o, payments, now)
	v.Refund = bookingRefundView(refund)
	byItem := make(map[uint]models.Ticket, len(tickets))
	for _, t := range tickets {
		byItem[t.BookingItemID] = t
	}
	position := make(map[uint]int, len(ps))
	for _, p := range ps {
		position[p.ID] = p.Position
	}
	v.Tickets = make([]TicketView, 0, len(tickets))
	for _, it := range items {
		t, ok := byItem[it.ID]
		if !ok {
			continue
		}
		tv := TicketView{
			PublicID: t.PublicID, Status: t.Status, PassengerPosition: position[it.PassengerID],
			LegIndex: it.LegIndex, SeatNo: it.SeatNo,
		}
		if at, ok := checkedIn[t.ID]; ok {
			tv.CheckedInAt = &at
		}
		if t.Status == enums.TicketStatusValid || t.Status == enums.TicketStatusUsed {
			tok := ticketqr.Sign(qrSecret, t.PublicID)
			tv.QRToken = &tok
		}
		v.Tickets = append(v.Tickets, tv)
	}
}

// bookingView builds the view from Details (items ordered by leg, then bus
// order). Each leg's trip shows the price stored on its items, not the
// trip's current price (BKG-08).
func bookingView(b *models.Booking, ps []models.BookingPassenger, items []models.BookingItem,
	trips map[uint]*repository.TripSummaryRow, now time.Time) *BookingView {
	v := &BookingView{
		PublicID:   b.PublicID,
		Reference:  b.Reference,
		Status:     b.StatusAt(now),
		ExpiresAt:  b.ExpiresAt,
		ServerTime: now,
		Phone:      b.ContactPhone,
		Email:      b.ContactEmail,
		Passengers: make([]BookingPassengerView, len(ps)),
		Total:      b.Total,
	}
	position := make(map[uint]int, len(ps))
	for i, p := range ps {
		position[p.ID] = p.Position
		v.Passengers[i] = BookingPassengerView{
			Position: p.Position, FullName: p.FullName, IDType: p.IDType, IDLast4: IDLast4(p.IDNumber),
		}
	}
	for i, it := range items {
		if i == 0 || it.LegIndex != items[i-1].LegIndex {
			trip := tripSummary(trips[it.TripID])
			trip.Price = it.Price
			v.Legs = append(v.Legs, BookingLegView{Trip: trip, Subtotal: decimal.Zero})
		}
		l := &v.Legs[len(v.Legs)-1]
		l.Seats = append(l.Seats, BookingSeatView{SeatNo: it.SeatNo, PassengerPosition: position[it.PassengerID], Price: it.Price})
		l.Subtotal = l.Subtotal.Add(it.Price)
	}
	return v
}

// ListBookings counts, pages and decorates the user's bookings in one
// read-only snapshot, judging every status against a single now.
func (u *bookingUsecase) ListBookings(ctx context.Context, in BookingListInput) (*BookingListResult, error) {
	res := &BookingListResult{Items: []BookingListItemView{}, Page: in.Page, PerPage: in.PerPage}
	err := u.tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.now()
		res.ServerTime = now
		total, err := u.bookings.CountByUser(ctx, in.UserID, in.Tab, now)
		if err != nil {
			return apperror.Internal(err)
		}
		res.Total = total
		rows, err := u.bookings.ListByUser(ctx, in.UserID, in.Tab, now, in.PerPage, (in.Page-1)*in.PerPage)
		if err != nil {
			return apperror.Internal(err)
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]uint, len(rows))
		var orderIDs []uint
		for i, r := range rows {
			ids[i] = r.ID
			if !slices.Contains(orderIDs, r.OrderID) {
				orderIDs = append(orderIDs, r.OrderID)
			}
		}
		legRows, err := u.bookings.ListLegs(ctx, ids)
		if err != nil {
			return apperror.Internal(err)
		}
		legs := make(map[uint][]BookingListLegView, len(rows))
		for _, l := range legRows {
			legs[l.BookingID] = append(legs[l.BookingID], bookingListLegView(l))
		}
		pendingReq, err := u.cancellationRequests.PendingBookingIDs(ctx, ids, now)
		if err != nil {
			return apperror.Internal(err)
		}
		pay, err := u.listPayments(ctx, ids, orderIDs, now)
		if err != nil {
			return err
		}
		for i := range rows {
			b := &rows[i].Booking
			o, ok := pay.orders[b.OrderID]
			if !ok {
				return apperror.Internal(fmt.Errorf("booking %d: order %d not found", b.ID, b.OrderID))
			}
			ps := pay.payments[o.ID]
			var refund *models.BookingRefund
			if r, ok := pay.refunds[b.ID]; ok {
				refund = &r
			}
			item := BookingListItemView{
				PublicID: b.PublicID, Reference: b.Reference, OrderID: o.PublicID, Status: b.StatusAt(now),
				ExpiresAt: b.ExpiresAt, CreatedAt: b.CreatedAt,
				FirstDepartureAt: rows[i].FirstDepartureAt, LastArrivalAt: rows[i].LastArrivalAt,
				PassengerCount: rows[i].PassengerCount, Total: b.Total,
				PaymentStatus:       models.ShownPaymentStatus(*o, ps, refund != nil, now),
				LatestPaymentStatus: latestPaymentStatus(o, ps, now),
				PendingOrder:        pendingOrderView(o, pay.siblings[o.ID], b.ID, now),
				Legs:                legs[b.ID],

				CancellationRequestPending: pendingReq[b.ID],
				CancellationReason:         b.CancellationReason,
			}
			if item.Legs == nil {
				item.Legs = []BookingListLegView{}
			}
			res.Items = append(res.Items, item)
		}
		return nil
	})
	if err != nil {
		var ae *apperror.AppError
		if errors.As(err, &ae) {
			return nil, err
		}
		return nil, apperror.Internal(err)
	}
	return res, nil
}

// listPage is the payment side of one list page, keyed by id: the page's
// orders, their attempts (newest first), the page's booking refunds, and the
// bookings of every order still awaiting payment at now.
type listPage struct {
	orders   map[uint]*models.Order
	payments map[uint][]models.Payment
	refunds  map[uint]models.BookingRefund
	siblings map[uint][]models.Booking
}

// listPayments reads the payment side of a page with one query per kind,
// never one per booking.
func (u *bookingUsecase) listPayments(ctx context.Context, bookingIDs, orderIDs []uint, now time.Time) (*listPage, error) {
	os, err := u.orders.ListByIDs(ctx, orderIDs)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	payRows, err := u.payments.ListByOrders(ctx, orderIDs)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	refunds, err := u.payments.RefundsByBookings(ctx, bookingIDs)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	p := &listPage{
		orders: make(map[uint]*models.Order, len(os)), payments: make(map[uint][]models.Payment, len(os)),
		refunds: refunds, siblings: map[uint][]models.Booking{},
	}
	var pending []uint
	for i := range os {
		p.orders[os[i].ID] = &os[i]
		if os[i].StatusAt(now) == enums.OrderStatusPendingPayment {
			pending = append(pending, os[i].ID)
		}
	}
	for _, pr := range payRows {
		p.payments[pr.OrderID] = append(p.payments[pr.OrderID], pr)
	}
	if len(pending) > 0 {
		bs, err := u.bookings.ListByOrders(ctx, pending)
		if err != nil {
			return nil, apperror.Internal(err)
		}
		for _, b := range bs {
			p.siblings[b.OrderID] = append(p.siblings[b.OrderID], b)
		}
	}
	return p, nil
}

func bookingListLegView(l repository.BookingListLegRow) BookingListLegView {
	return BookingListLegView{
		LegIndex: l.LegIndex, TripPublicID: l.TripPublicID, DepartureAt: l.DepartureAt, ArrivalAt: l.ArrivalAt,
		Origin:      StationRef{PublicID: l.OriginPublicID, NameTH: l.OriginNameTH, NameEN: l.OriginNameEN, Province: l.OriginProvince},
		Destination: StationRef{PublicID: l.DestinationPublicID, NameTH: l.DestinationNameTH, NameEN: l.DestinationNameEN, Province: l.DestinationProvince},
	}
}
