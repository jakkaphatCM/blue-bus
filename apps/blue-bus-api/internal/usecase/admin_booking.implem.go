package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

// adminBookingStatus is the only Go definition of a booking's status in the
// Admin list, the rule the list's status filter (repository
// adminStatusPredicates) applies in SQL: models.Booking.StatusAt, with a
// confirmed booking whose last arrival is at or before now as travelled.
// TestAdminBookingStatusSQL_AgreesWithGo pins the two together.
func adminBookingStatus(b *models.Booking, lastArrival, now time.Time) enums.AdminBookingStatus {
	s := b.StatusAt(now)
	if s == enums.BookingStatusConfirmed && !lastArrival.After(now) {
		return enums.AdminBookingStatusTravelled
	}
	return enums.AdminBookingStatus(s)
}

// inSnapshot runs fn in one read snapshot and keeps apperror values as they
// are; any other error is Internal.
func (u *adminBookingUsecase) inSnapshot(ctx context.Context, fn func(ctx context.Context) error) error {
	err := u.b.tx.InReadSnapshot(ctx, fn)
	if err == nil {
		return nil
	}
	var ae *apperror.AppError
	if errors.As(err, &ae) {
		return err
	}
	return apperror.Internal(err)
}

func (u *adminBookingUsecase) List(ctx context.Context, in AdminBookingListInput) (*AdminBookingListResult, error) {
	if in.Page < 1 {
		in.Page = 1
	}
	switch {
	case in.PerPage < 1:
		in.PerPage = adminBookingDefaultPerPage
	case in.PerPage > adminBookingMaxPerPage:
		in.PerPage = adminBookingMaxPerPage
	}
	res := &AdminBookingListResult{Items: []AdminBookingListItem{}, Page: in.Page, PerPage: in.PerPage}
	err := u.inSnapshot(ctx, func(ctx context.Context) error {
		now := u.b.now()
		total, err := u.b.bookings.AdminCount(ctx, in.Filter, now)
		if err != nil {
			return apperror.Internal(err)
		}
		res.Total = total
		rows, err := u.b.bookings.AdminList(ctx, in.Filter, now, in.PerPage, (in.Page-1)*in.PerPage)
		if err != nil {
			return apperror.Internal(err)
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]uint, len(rows))
		for i := range rows {
			ids[i] = rows[i].ID
		}
		legRows, err := u.b.bookings.ListLegs(ctx, ids)
		if err != nil {
			return apperror.Internal(err)
		}
		trip := make(map[uint]BookingListLegView, len(rows))
		for _, l := range legRows {
			if _, ok := trip[l.BookingID]; !ok { // a booking has one trip
				trip[l.BookingID] = bookingListLegView(l)
			}
		}
		for i := range rows {
			r := &rows[i]
			res.Items = append(res.Items, AdminBookingListItem{
				PublicID: r.PublicID, Reference: r.Reference,
				Status:        adminBookingStatus(&r.Booking, r.LastArrivalAt, now),
				PaymentStatus: r.ShownPaymentStatus, Total: r.Total, CreatedAt: r.CreatedAt,
				CustomerName: r.CustomerName, CustomerEmail: r.CustomerEmail,
				Trip:             trip[r.ID],
				MatchedPassenger: r.MatchedPassenger, HasPendingRequest: r.HasPendingRequest,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (u *adminBookingUsecase) Summary(ctx context.Context, f repository.AdminBookingFilter) (*AdminBookingSummaryView, error) {
	v := &AdminBookingSummaryView{}
	err := u.inSnapshot(ctx, func(ctx context.Context) error {
		v.ServerTime = u.b.now()
		sum, err := u.b.bookings.AdminSummary(ctx, f, v.ServerTime)
		if err != nil {
			return apperror.Internal(err)
		}
		v.Summary = sum
		return nil
	})
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (u *adminBookingUsecase) Get(ctx context.Context, bookingPublicID string) (*AdminBookingView, error) {
	var v *AdminBookingView
	err := u.inSnapshot(ctx, func(ctx context.Context) error {
		now := u.b.now()
		b, err := u.b.bookings.FindByPublicID(ctx, bookingPublicID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrBookingNotFound
		case err != nil:
			return apperror.Internal(err)
		}
		v, err = u.detail(ctx, b, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return v, nil
}

// Cancel cancels a confirmed booking for the Admin adminID in one
// transaction in the seat lock order: the customer's users row, the order's
// hold, the order row, the order's bookings (LockByOrder, ids ascending),
// this booking's pending request, then (cancelConfirmedLocked) the order's
// succeeded payment and the booking's trip_seats rows, and last the trip
// row FOR SHARE. now is read after the request lock and every write uses
// it; the re-check after the trip lock, whose wait may be long, judges at a
// now read after that lock. The note is validated before any lock.
//
// The booking is judged (AdminCancelEligibility) before anything is
// written, from an unlocked read of its trip, and again on the trip read
// FOR SHARE after the seat lock: trip cancel locks the trip's seats and then
// the trip, so taking the trip earlier would deadlock with it, while the
// trip-status move locks only the trip row. A refusal there rolls the
// cancel back. Check-in locks the booking row first, so holding it makes
// the check-in rows read here final.
//
// The booking is refunded its own total (the order's other booking is
// untouched), a request still pending at now is approved by the Admin, the
// note is stored and one email is queued in the same transaction. The
// detail is read back after the commit.
func (u *adminBookingUsecase) Cancel(ctx context.Context, adminID uint, bookingPublicID, note string) (*AdminBookingView, error) {
	note = strings.TrimSpace(note)
	switch {
	case note == "":
		return nil, apperror.Validation(apperror.Required("note"))
	case utf8.RuneCountInString(note) > cancellationNoteMaxRunes:
		return nil, apperror.Validation(apperror.TooLong("note", cancellationNoteMaxRunes))
	}

	err := u.b.writeTx(ctx, func(ctx context.Context) error {
		// user_id, order_id and the order's hold_id never change: unlocked
		// reads name the rows to lock.
		ref, err := u.b.bookings.FindByPublicID(ctx, bookingPublicID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrBookingNotFound
		case err != nil:
			return apperror.Internal(err)
		}
		oref, err := u.b.orders.FindByID(ctx, ref.OrderID)
		if err != nil {
			return apperror.Internal(err)
		}
		if _, err := u.b.users.FindByIDForUpdate(ctx, ref.UserID); err != nil {
			return apperror.Internal(err)
		}
		if _, err := u.b.holds.FindByIDForUpdate(ctx, oref.HoldID); err != nil {
			return apperror.Internal(err)
		}
		if _, err := u.b.orders.FindByIDForUpdate(ctx, oref.ID); err != nil {
			return apperror.Internal(err)
		}
		bs, err := u.b.bookings.LockByOrder(ctx, oref.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		i := slices.IndexFunc(bs, func(x models.Booking) bool { return x.ID == ref.ID })
		if i < 0 {
			return apperror.Internal(fmt.Errorf("booking %d missing from order %d", ref.ID, oref.ID))
		}
		b := &bs[i]
		req, err := u.b.cancellationRequests.FindPendingByBookingForUpdate(ctx, b.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			req = nil
		case err != nil:
			return apperror.Internal(err)
		}
		now := u.b.now()

		_, items, err := u.b.bookings.Details(ctx, b.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		if len(items) == 0 {
			return apperror.Internal(fmt.Errorf("booking %d has no trip", b.ID))
		}
		trip, err := u.b.trips.FindSummaryByID(ctx, items[0].TripID, now)
		if err != nil {
			return apperror.Internal(err)
		}
		checkedIn, err := u.anyCheckedIn(ctx, b.ID)
		if err != nil {
			return err
		}
		facts := AdminCancelFacts{Status: b.StatusAt(now), TripStatus: trip.TripStatus, DepartureAt: trip.DepartureAt, AnyCheckedIn: checkedIn}
		if ok, reason := AdminCancelEligibility(facts, now); !ok {
			return cancellationNotAllowed("booking", *reason)
		}

		if err := u.b.cancelConfirmedLocked(ctx, b, now, enums.CancellationReasonAdmin, adminID); err != nil {
			return err
		}
		// Only now, after the trip_seats lock: a trip cancel or status move
		// that committed meanwhile is seen here and refuses the cancel.
		locked, err := u.b.trips.LockForShare(ctx, items[0].TripID)
		if err != nil {
			return apperror.Internal(err)
		}
		// The trip lock may have waited: judge at the now read after it.
		// Every write keeps the first now, so the cancel, its refund and the
		// request decision share one timestamp.
		facts.TripStatus, facts.DepartureAt = locked.Status, locked.DepartureAt
		if ok, reason := AdminCancelEligibility(facts, u.b.now()); !ok {
			return cancellationNotAllowed("booking", *reason)
		}

		if req != nil && req.ShownStatus(locked.DepartureAt, now) == enums.CancellationRequestStatusPending {
			if err := u.b.cancellationRequests.Decide(ctx, req.ID, enums.CancellationRequestStatusApproved, &adminID, nil, now); err != nil {
				return apperror.Internal(err)
			}
		}
		if err := u.b.bookings.SetCancellationNote(ctx, b.ID, note); err != nil {
			return apperror.Internal(err)
		}
		route, routeEN := emailRoute(
			models.Station{Province: trip.OriginProvince, NameTH: trip.OriginNameTH, NameEN: trip.OriginNameEN},
			models.Station{Province: trip.DestinationProvince, NameTH: trip.DestinationNameTH, NameEN: trip.DestinationNameEN},
		)
		if err := u.emails.BookingCancelledByAdmin(ctx, b.ID, b.PublicID, b.ContactEmail, mailer.BookingCancelledByAdminData{
			Reference: b.Reference, Route: route, RouteEN: routeEN,
			DepartureTH: mailer.DateTimeTH(locked.DepartureAt), DepartureEN: mailer.DateTimeEN(locked.DepartureAt),
			Refund: mailer.FormatBaht(b.Total),
		}); err != nil {
			return apperror.Internal(err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return u.Get(ctx, bookingPublicID)
}

// anyCheckedIn reports whether any of the booking's tickets has a check-in
// row (AdminCancelFacts.AnyCheckedIn).
func (u *adminBookingUsecase) anyCheckedIn(ctx context.Context, bookingID uint) (bool, error) {
	times, err := u.b.checkIns.TimesByBooking(ctx, bookingID)
	if err != nil {
		return false, apperror.Internal(err)
	}
	return len(times) > 0, nil
}

// detail builds the Admin view of b at now. Run it inside one read snapshot
// (Get) or under the write's locks: every part is read with the caller's ctx.
func (u *adminBookingUsecase) detail(ctx context.Context, b *models.Booking, now time.Time) (*AdminBookingView, error) {
	bv, err := u.b.view(ctx, b, now)
	if err != nil {
		return nil, err
	}
	if len(bv.Legs) == 0 {
		return nil, apperror.Internal(fmt.Errorf("booking %d has no trip", b.ID))
	}
	customer, err := u.b.users.FindByID(ctx, b.UserID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	o, payments, refund, err := bookingPayment(ctx, u.b.orders, u.b.payments, b)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	orderBookings, err := u.b.bookings.ListByOrder(ctx, o.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	trip, err := u.b.trips.FindAdminRow(ctx, bv.Legs[0].Trip.PublicID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	checkedIn, err := u.anyCheckedIn(ctx, b.ID)
	if err != nil {
		return nil, err
	}
	requests, err := u.b.cancellationRequests.ListByBooking(ctx, b.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	deciders, err := u.deciders(ctx, b, customer, requests)
	if err != nil {
		return nil, err
	}
	checkIns, nTickets, err := u.timelineCheckIns(ctx, b.ID, bv)
	if err != nil {
		return nil, err
	}

	v := &AdminBookingView{
		Booking:    *bv,
		Customer:   AdminBookingCustomer{PublicID: customer.PublicID, Name: customer.Name, Email: customer.Email},
		Attempts:   make([]AdminAttemptView, len(payments)),
		Order:      AdminOrderView{PublicID: o.PublicID, Total: o.Total, Others: []AdminOrderOther{}},
		TripStatus: trip.Trip.Status,
		BusPlate:   trip.BusPlate,
		ServerTime: now,
	}
	for i, p := range payments {
		v.Attempts[i] = AdminAttemptView{
			PublicID: p.PublicID, Status: p.ShownStatusOn(*o, now), Amount: p.Amount, FailureReason: p.FailureReason,
			CreatedAt: p.CreatedAt, ResolvedAt: p.ResolvedAt, Late: p.LateCallback,
			Gateway: p.Gateway, GatewayChargeID: p.GatewayChargeID, GatewayFailureCode: p.GatewayFailureCode,
		}
	}
	jobs, err := u.gatewayRefunds(ctx, payments, refund)
	if err != nil {
		return nil, err
	}
	v.GatewayRefunds = jobs
	var others []string
	for _, ob := range orderBookings {
		if ob.ID == b.ID {
			continue
		}
		v.Order.Others = append(v.Order.Others, AdminOrderOther{PublicID: ob.PublicID, Reference: ob.Reference, Total: ob.Total})
		others = append(others, ob.Reference)
	}
	v.AdminCancel.Allowed, v.AdminCancel.Reason = AdminCancelEligibility(AdminCancelFacts{
		Status: b.StatusAt(now), TripStatus: trip.Trip.Status, DepartureAt: trip.Trip.DepartureAt, AnyCheckedIn: checkedIn,
	}, now)
	v.Timeline = bookingTimeline(TimelineInput{
		Booking: *b, Order: *o, Customer: *customer, Attempts: payments, Requests: requests, Deciders: deciders,
		CheckIns: checkIns, TicketCount: nTickets, Refund: refund, Departure: trip.Trip.DepartureAt, Others: others, Now: now,
	})
	for _, ev := range v.Timeline {
		if ev.Kind == enums.TimelineEventCancelled {
			actor := ev.Actor
			v.CancelledBy = &actor
		}
	}
	if b.CancellationReason != nil && *b.CancellationReason == enums.CancellationReasonAdmin {
		v.CancellationNote = b.CancellationNote
	}
	return v, nil
}

// gatewayRefunds lists the refund jobs on the order's attempts that concern
// this booking: the ones linked to its booking_refunds row and the
// whole-attempt ones (no booking_refunds link), by created_at then id.
func (u *adminBookingUsecase) gatewayRefunds(ctx context.Context, payments []models.Payment, refund *models.BookingRefund) ([]AdminGatewayRefund, error) {
	out := []AdminGatewayRefund{}
	ids := make([]uint, len(payments))
	for i, p := range payments {
		ids[i] = p.ID
	}
	jobs, err := u.b.paymentRefunds.ListByPayments(ctx, ids)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	mine := jobs[:0:0]
	for _, j := range jobs {
		if j.BookingRefundID == nil || (refund != nil && *j.BookingRefundID == refund.ID) {
			mine = append(mine, j)
		}
	}
	slices.SortStableFunc(mine, func(a, b models.PaymentRefund) int {
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		return int(a.ID) - int(b.ID)
	})
	for _, j := range mine {
		out = append(out, AdminGatewayRefund{
			PublicID: j.PublicID, Amount: j.Amount, Status: j.Status,
			GatewayRefundID: j.GatewayRefundID, LastError: j.LastError, CreatedAt: j.CreatedAt,
		})
	}
	return out, nil
}

// deciders loads every user the timeline may name besides the customer:
// request deciders and the booking's cancelled_by. A user that no longer
// exists is left out, so the timeline shows it as unknown.
func (u *adminBookingUsecase) deciders(ctx context.Context, b *models.Booking, customer *models.User,
	requests []models.CancellationRequest) (map[uint]models.User, error) {
	out := map[uint]models.User{customer.ID: *customer}
	ids := make([]*uint, 0, len(requests)+1)
	ids = append(ids, b.CancelledBy)
	for _, r := range requests {
		ids = append(ids, r.DecidedBy)
	}
	for _, id := range ids {
		if id == nil {
			continue
		}
		if _, ok := out[*id]; ok {
			continue
		}
		user, err := u.b.users.FindByID(ctx, *id)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			continue
		case err != nil:
			return nil, apperror.Internal(err)
		}
		out[*id] = *user
	}
	return out, nil
}

// timelineCheckIns lists the booking's check-ins, in ticket order, with the
// seat and passenger from the booking view, and returns the ticket count.
func (u *adminBookingUsecase) timelineCheckIns(ctx context.Context, bookingID uint, bv *BookingView) ([]TimelineCheckIn, int, error) {
	tickets, err := u.b.tickets.ListByBooking(ctx, bookingID)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	ids := make([]uint, len(tickets))
	for i, t := range tickets {
		ids[i] = t.ID
	}
	recs, err := u.b.checkIns.RecordsByTickets(ctx, ids)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	seatOf := make(map[string]TicketView, len(bv.Tickets))
	for _, tv := range bv.Tickets {
		seatOf[tv.PublicID] = tv
	}
	nameOf := make(map[int]string, len(bv.Passengers))
	for _, p := range bv.Passengers {
		nameOf[p.Position] = p.FullName
	}
	var out []TimelineCheckIn
	for _, t := range tickets {
		rec, ok := recs[t.ID]
		if !ok {
			continue
		}
		tv := seatOf[t.PublicID]
		out = append(out, TimelineCheckIn{
			At: rec.CheckedInAt, Method: rec.Method, StaffName: rec.StaffName,
			PassengerName: nameOf[tv.PassengerPosition], SeatNo: tv.SeatNo,
		})
	}
	return out, len(tickets), nil
}
