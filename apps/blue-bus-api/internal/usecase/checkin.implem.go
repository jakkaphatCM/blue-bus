package usecase

import (
	"context"
	"errors"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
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
		v := &ManifestView{
			Trip: adminTripView(row.TripDetailRow), OpensAt: CheckInOpensAt(row.Trip.DepartureAt),
			Total: len(rows), Rows: make([]ManifestRowView, 0, len(rows)), ServerTime: now,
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
		recs, err := u.d.CheckIns.RecordsByTickets(ctx, []uint{tc.Ticket.ID})
		if err != nil {
			return err
		}
		payments, err := u.d.Payments.ListByBooking(ctx, tc.Booking.ID)
		if err != nil {
			return err
		}
		rec, checkedIn := recs[tc.Ticket.ID]
		shown := tc.Booking.StatusAt(now)
		outcome := JudgeTicket(TicketFacts{
			TicketTripID: tc.Item.TripID, SelectedTripID: sel.Trip.ID, TicketStatus: tc.Ticket.Status,
			BookingStatus: shown, TripStatus: sel.Trip.Status, DepartureAt: sel.Trip.DepartureAt, CheckedIn: checkedIn,
		}, now)
		v := &CheckInTicketView{
			Outcome: outcome, TicketID: tc.Ticket.PublicID, PassengerName: tc.Passenger.FullName, SeatNo: tc.Item.SeatNo,
			BookingID: tc.Booking.PublicID, BookingReference: tc.Booking.Reference, BookingStatus: shown,
			PaymentStatus: models.PaymentSummary(tc.Booking, payments, now),
		}
		if checkedIn {
			v.CheckIn = recordView(rec)
		}
		switch outcome {
		case enums.CheckInWrongTrip:
			real, err := u.d.Trips.FindAdminRow(ctx, tc.TripPublicID)
			if err != nil {
				return err
			}
			rv := adminTripView(real.TripDetailRow)
			v.RealTrip = &rv
		case enums.CheckInTooEarly:
			at := CheckInOpensAt(sel.Trip.DepartureAt)
			v.OpensAt = &at
		}
		out = v
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}
