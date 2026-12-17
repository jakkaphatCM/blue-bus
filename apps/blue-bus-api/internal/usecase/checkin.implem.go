package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ticketqr"
)

type checkInUsecase struct{ d CheckInDeps }

// NewCheckInUsecase returns the check-in usecase.
func NewCheckInUsecase(d CheckInDeps) CheckInUsecase { return &checkInUsecase{d: d} }

// tripFor loads the trip row and applies the access rule: unknown or, for
// Staff, uncovered trips are TRIP_NOT_FOUND. Admin skips the access check.
func (u *checkInUsecase) tripFor(ctx context.Context, actor models.User, tripID string) (*repository.AdminTripRow, error) {
	row, err := u.d.Trips.FindAdminRow(ctx, tripID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, apperror.ErrTripNotFound
	case err != nil:
		return nil, err
	}
	if actor.Role == enums.RoleStaff {
		ok, err := u.d.Access.CanAccessTrip(ctx, actor, row.Trip.ID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, apperror.ErrTripNotFound
		}
	}
	return row, nil
}

func recordView(at repository.CheckInRecordRow) *CheckInRecordView {
	return &CheckInRecordView{At: at.CheckedInAt, StaffID: at.StaffPublicID, StaffName: at.StaffName, Method: at.Method}
}

func (u *checkInUsecase) Manifest(ctx context.Context, actor models.User, tripID string) (*ManifestView, error) {
	var out *ManifestView
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.d.Clock()
		row, err := u.tripFor(ctx, actor, tripID)
		if err != nil {
			return err
		}
		rows, err := u.d.CheckIns.Manifest(ctx, row.Trip.ID)
		if err != nil {
			return err
		}
		layout, err := u.layout(ctx, row.Trip.ID, now)
		if err != nil {
			return err
		}
		v := &ManifestView{
			Layout: layout,
			Trip:   adminTripView(row.TripDetailRow), OpensAt: CheckInOpensAt(row.Trip.DepartureAt),
			Total: len(rows), Rows: make([]ManifestRowView, 0, len(rows)), ServerTime: now,
			AllowedSteps: AllowedSteps(row.Trip.Status, row.Trip.DepartureAt, now),
			Overdue:      Overdue(row.Trip.Status, row.Trip.DepartureAt, now),
		}
		for _, r := range rows {
			rv := ManifestRowView{
				TicketID: r.TicketPublicID, PassengerName: r.PassengerName, SeatNo: r.SeatNo,
				BookingID: r.BookingPublicID, BookingReference: r.BookingReference,
				BookingCancelled: r.BookingStatus == enums.BookingStatusCancelled,
			}
			if r.CheckedInAt != nil {
				rec := &CheckInRecordView{At: *r.CheckedInAt}
				if r.Method != nil {
					rec.Method = *r.Method
				}
				if r.StaffPublicID != nil {
					rec.StaffID = *r.StaffPublicID
				}
				if r.StaffName != nil {
					rec.StaffName = *r.StaffName
				}
				rv.CheckIn = rec
				v.CheckedIn++
			}
			v.Rows = append(v.Rows, rv)
		}
		out = v
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// layout reads the trip's seat positions and the aisle of its bus template
// (the summary row carries the bus layout and row count).
func (u *checkInUsecase) layout(ctx context.Context, tripID uint, now time.Time) (ManifestLayoutView, error) {
	sum, err := u.d.Trips.FindSummaryByID(ctx, tripID, now)
	if err != nil {
		return ManifestLayoutView{}, err
	}
	tmpl, ok := seatlayout.Lookup(sum.Layout)
	if !ok {
		return ManifestLayoutView{}, fmt.Errorf("trip %s: unknown layout %q", sum.PublicID, sum.Layout)
	}
	seats, err := u.d.Trips.SeatPositions(ctx, tripID)
	if err != nil {
		return ManifestLayoutView{}, err
	}
	out := ManifestLayoutView{Rows: sum.RowCount, AisleAfterCol: tmpl.Left - 1, Seats: make([]ManifestSeatView, len(seats))}
	for i, s := range seats {
		out.Seats[i] = ManifestSeatView{SeatNo: s.SeatNo, Row: s.RowNo, Col: s.ColNo}
	}
	return out, nil
}

func (u *checkInUsecase) History(ctx context.Context, actor models.User, tripID string) ([]CheckInHistoryView, error) {
	var out []CheckInHistoryView
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		row, err := u.tripFor(ctx, actor, tripID)
		if err != nil {
			return err
		}
		rows, err := u.d.CheckIns.History(ctx, row.Trip.ID)
		if err != nil {
			return err
		}
		out = make([]CheckInHistoryView, 0, len(rows))
		for _, r := range rows {
			out = append(out, CheckInHistoryView{
				TicketID: r.TicketPublicID, PassengerName: r.PassengerName, SeatNo: r.SeatNo,
				BookingReference: r.BookingReference, StaffID: r.StaffPublicID, StaffName: r.StaffName,
				Method: r.Method, At: r.CheckedInAt, BookingCancelled: r.BookingCancelled,
			})
		}
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

func (u *checkInUsecase) Verify(ctx context.Context, actor models.User, tripID, token string) (*CheckInTicketView, error) {
	var out *CheckInTicketView
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.d.Clock()
		sel, err := u.tripFor(ctx, actor, tripID)
		if err != nil {
			return err
		}
		publicID, err := ticketqr.Verify(u.d.QRSecret, token)
		if err != nil {
			out = &CheckInTicketView{Outcome: enums.CheckInInvalidCode}
			return nil
		}
		ts, err := u.d.Tickets.ListByPublicIDs(ctx, []string{publicID})
		if err != nil {
			return err
		}
		if len(ts) == 0 {
			out = &CheckInTicketView{Outcome: enums.CheckInInvalidCode}
			return nil
		}
		tc, err := u.d.Tickets.FindContext(ctx, ts[0].ID)
		if err != nil {
			return err
		}
		// A ticket of a trip this Staff member does not cover is only the
		// wrong trip: no passenger, booking or trip, as Lookup refuses a
		// reference on another trip (SEC-03, SEC-05).
		if actor.Role == enums.RoleStaff && tc.Item.TripID != sel.Trip.ID {
			ok, err := u.d.Access.CanAccessTrip(ctx, actor, tc.Item.TripID)
			if err != nil {
				return err
			}
			if !ok {
				out = &CheckInTicketView{Outcome: enums.CheckInWrongTrip}
				return nil
			}
		}
		views, err := u.judgeTickets(ctx, &sel.Trip, &tc.Booking, []ticketRow{{
			Ticket: tc.Ticket, Item: tc.Item, PassengerName: tc.Passenger.FullName, TripPublicID: tc.TripPublicID,
		}}, now)
		if err != nil {
			return err
		}
		out = &views[0]
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// ticketRow is one ticket with what its view needs.
type ticketRow struct {
	Ticket        models.Ticket
	Item          models.BookingItem
	PassengerName string
	TripPublicID  string // the trip of the ticket's leg
}

// paymentStatus is booking b's shown payment status at now: its order's
// attempts and its own refund (bookingPayment, models.ShownPaymentStatus),
// so the refunded booking of a round-trip order reads refunded while the
// other reads succeeded.
func (u *checkInUsecase) paymentStatus(ctx context.Context, b *models.Booking, now time.Time) (enums.PaymentStatus, error) {
	o, ps, refund, err := bookingPayment(ctx, u.d.Orders, u.d.Payments, b)
	if err != nil {
		return "", err
	}
	return models.ShownPaymentStatus(*o, ps, refund != nil, now), nil
}

// judgeTickets judges tickets of booking b against the selected trip sel at
// now and builds their views, in the order given. It is the one place that
// turns a ticket into a CheckInTicketView (Verify, Lookup, CheckIn).
func (u *checkInUsecase) judgeTickets(ctx context.Context, sel *models.Trip, b *models.Booking, rows []ticketRow, now time.Time) ([]CheckInTicketView, error) {
	ids := make([]uint, len(rows))
	for i, r := range rows {
		ids[i] = r.Ticket.ID
	}
	recs, err := u.d.CheckIns.RecordsByTickets(ctx, ids)
	if err != nil {
		return nil, err
	}
	paid, err := u.paymentStatus(ctx, b, now)
	if err != nil {
		return nil, err
	}
	shown := b.StatusAt(now)
	realTrips := map[string]*AdminTripView{}
	out := make([]CheckInTicketView, 0, len(rows))
	for _, r := range rows {
		rec, checkedIn := recs[r.Ticket.ID]
		outcome := JudgeTicket(TicketFacts{
			TicketTripID: r.Item.TripID, SelectedTripID: sel.ID, TicketStatus: r.Ticket.Status,
			BookingStatus: shown, TripStatus: sel.Status, DepartureAt: sel.DepartureAt, CheckedIn: checkedIn,
		}, now)
		v := CheckInTicketView{
			Outcome: outcome, TicketID: r.Ticket.PublicID, PassengerName: r.PassengerName, SeatNo: r.Item.SeatNo,
			BookingID: b.PublicID, BookingReference: b.Reference, BookingStatus: shown, PaymentStatus: paid,
		}
		if checkedIn {
			v.CheckIn = recordView(rec)
		}
		switch outcome {
		case enums.CheckInWrongTrip:
			rv, ok := realTrips[r.TripPublicID]
			if !ok {
				real, err := u.d.Trips.FindAdminRow(ctx, r.TripPublicID)
				if err != nil {
					return nil, err
				}
				view := adminTripView(real.TripDetailRow)
				rv = &view
				realTrips[r.TripPublicID] = rv
			}
			v.RealTrip = rv
		case enums.CheckInTooEarly:
			at := CheckInOpensAt(sel.DepartureAt)
			v.OpensAt = &at
		}
		out = append(out, v)
	}
	return out, nil
}

// bookingTickets lists the booking's tickets in seat order (leg, then bus
// row and column), keeping those keep accepts. Items without a ticket (an
// unpaid booking) are skipped.
func (u *checkInUsecase) bookingTickets(ctx context.Context, b *models.Booking, keep func(models.Ticket, models.BookingItem) bool) ([]ticketRow, error) {
	passengers, items, err := u.d.Bookings.Details(ctx, b.ID)
	if err != nil {
		return nil, err
	}
	tickets, err := u.d.Tickets.ListByBooking(ctx, b.ID)
	if err != nil {
		return nil, err
	}
	legs, err := u.d.Bookings.ListLegs(ctx, []uint{b.ID})
	if err != nil {
		return nil, err
	}
	names := make(map[uint]string, len(passengers))
	for _, p := range passengers {
		names[p.ID] = p.FullName
	}
	byItem := make(map[uint]models.Ticket, len(tickets))
	for _, t := range tickets {
		byItem[t.BookingItemID] = t
	}
	legTrip := make(map[int]string, len(legs))
	for _, l := range legs {
		legTrip[l.LegIndex] = l.TripPublicID
	}
	var out []ticketRow
	for _, it := range items {
		t, ok := byItem[it.ID]
		if !ok || !keep(t, it) {
			continue
		}
		out = append(out, ticketRow{Ticket: t, Item: it, PassengerName: names[it.PassengerID], TripPublicID: legTrip[it.LegIndex]})
	}
	return out, nil
}

func (u *checkInUsecase) Lookup(ctx context.Context, actor models.User, tripID, reference string) (*LookupView, error) {
	ref := strings.ToUpper(strings.TrimSpace(reference))
	if ref == "" {
		return nil, apperror.Validation(apperror.Required("reference"))
	}
	var out *LookupView
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.d.Clock()
		sel, err := u.tripFor(ctx, actor, tripID)
		if err != nil {
			return err
		}
		b, err := u.d.Bookings.FindByReferenceOnTrip(ctx, ref, sel.Trip.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrBookingNotFound
		case err != nil:
			return err
		}
		rows, err := u.bookingTickets(ctx, b, func(_ models.Ticket, it models.BookingItem) bool {
			return it.TripID == sel.Trip.ID
		})
		if err != nil {
			return err
		}
		v := &LookupView{BookingID: b.PublicID, BookingReference: b.Reference, BookingStatus: b.StatusAt(now)}
		if len(rows) == 0 {
			// No tickets: never paid (pending, expired), or cancelled before payment.
			if v.PaymentStatus, err = u.paymentStatus(ctx, b, now); err != nil {
				return err
			}
			// Same rule order as JudgeTicket: trip cancelled, then cancelled, then not paid.
			outcome := enums.CheckInNotPaid
			switch {
			case sel.Trip.Status == enums.TripStatusCancelled:
				outcome = enums.CheckInTripCancelled
			case v.BookingStatus == enums.BookingStatusCancelled:
				outcome = enums.CheckInTicketCancelled
			}
			v.Outcome = &outcome
			v.Tickets = []CheckInTicketView{}
			out = v
			return nil
		}
		v.Tickets, err = u.judgeTickets(ctx, &sel.Trip, b, rows, now)
		if err != nil {
			return err
		}
		v.PaymentStatus = v.Tickets[0].PaymentStatus
		out = v
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// validateCheckIn checks the input shape: 1 to MaxCheckInTickets unique
// ticket IDs and a known method.
func validateCheckIn(in CheckInInput) error {
	var fields []apperror.FieldError
	seen := make(map[string]bool, len(in.TicketIDs))
	bad := len(in.TicketIDs) == 0 || len(in.TicketIDs) > MaxCheckInTickets
	for _, id := range in.TicketIDs {
		if seen[id] {
			bad = true
		}
		seen[id] = true
	}
	if bad {
		fields = append(fields, apperror.InvalidValue("ticketIds"))
	}
	if !in.Method.Valid() {
		fields = append(fields, apperror.InvalidValue("method"))
	}
	if len(fields) > 0 {
		return apperror.Validation(fields...)
	}
	return nil
}

func (u *checkInUsecase) CheckIn(ctx context.Context, actor models.User, tripID string, in CheckInInput) ([]CheckInTicketView, error) {
	if err := validateCheckIn(in); err != nil {
		return nil, err
	}
	// Access before any ticket read, so an uncovered Staff member learns
	// nothing about tickets; re-checked under the locks below.
	sel, err := u.tripFor(ctx, actor, tripID)
	if err != nil {
		return nil, keepAppError(err)
	}
	// Which booking to lock. A ticket's booking_id never changes, so reading
	// it before the lock is safe; everything else is re-read under it.
	ts, err := u.d.Tickets.ListByPublicIDs(ctx, in.TicketIDs)
	if err != nil {
		return nil, keepAppError(err)
	}
	if len(ts) != len(in.TicketIDs) || slices.ContainsFunc(ts, func(x models.Ticket) bool { return x.BookingID != ts[0].BookingID }) {
		return nil, apperror.Validation(apperror.InvalidValue("ticketIds"))
	}
	wanted := make(map[string]bool, len(in.TicketIDs))
	for _, id := range in.TicketIDs {
		wanted[id] = true
	}

	var out []CheckInTicketView
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		// Lock order: bookings row, then the trip row FOR SHARE (a status
		// change takes FOR UPDATE, so it waits for us or we read its result).
		b, err := u.d.Bookings.FindByIDForUpdate(ctx, ts[0].BookingID)
		if err != nil {
			return err
		}
		trip, err := u.d.Trips.LockForShare(ctx, sel.Trip.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrTripNotFound
		case err != nil:
			return err
		}
		if actor.Role == enums.RoleStaff { // scope may have been revoked since tripFor
			ok, err := u.d.Access.CanAccessTrip(ctx, actor, trip.ID)
			if err != nil {
				return err
			}
			if !ok {
				return apperror.ErrTripNotFound
			}
		}
		onTrip := false
		rows, err := u.bookingTickets(ctx, b, func(tk models.Ticket, it models.BookingItem) bool {
			onTrip = onTrip || it.TripID == trip.ID
			return wanted[tk.PublicID]
		})
		if err != nil {
			return err
		}
		// A booking with no leg on this trip answers like an unknown ticket
		// ID: ticket public IDs are guessable, and Lookup hides such a
		// booking too. The other leg of a round trip still reads wrong_trip.
		if !onTrip {
			return apperror.Validation(apperror.InvalidValue("ticketIds"))
		}
		now := u.d.Clock()
		views, err := u.judgeTickets(ctx, trip, b, rows, now)
		if err != nil {
			return err
		}
		var checkIns []models.TicketCheckIn
		var used []uint
		for i := range views {
			if views[i].Outcome != enums.CheckInValid {
				continue
			}
			checkIns = append(checkIns, models.TicketCheckIn{
				TicketID: rows[i].Ticket.ID, TripID: trip.ID, StaffUserID: actor.ID, Method: in.Method, CheckedInAt: now,
			})
			used = append(used, rows[i].Ticket.ID)
			views[i].Outcome = enums.CheckInCheckedIn
			views[i].CheckIn = &CheckInRecordView{At: now, StaffID: actor.PublicID, StaffName: actor.Name, Method: in.Method}
		}
		if err := u.d.CheckIns.Create(ctx, checkIns); err != nil {
			return err
		}
		if err := u.d.Tickets.MarkUsed(ctx, used); err != nil {
			return err
		}
		out = views
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}
