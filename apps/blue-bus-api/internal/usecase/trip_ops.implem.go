package usecase

import (
	"context"
	"errors"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type tripOpsUsecase struct {
	d TripOpsDeps
}

// tripSource names where a trip came from.
func tripSource(scheduleID *string, override bool) string {
	switch {
	case override:
		return TripSourceOverride
	case scheduleID != nil:
		return TripSourceSchedule
	}
	return TripSourceManual
}

func (u *tripOpsUsecase) Detail(ctx context.Context, tripID string) (*TripOpsView, error) {
	var out *TripOpsView
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.d.Clock()
		row, err := u.d.Trips.FindAdminRow(ctx, tripID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrTripNotFound
		case err != nil:
			return err
		}
		t := row.Trip
		row.Overdue = Overdue(t.Status, t.DepartureAt, now)

		seats, err := u.d.Trips.SeatCounts(ctx, t.ID, now)
		if err != nil {
			return err
		}
		row.SeatsSold, row.Capacity = seats.Sold, seats.Capacity
		paid, pending, err := u.d.Bookings.CountLiveByTrip(ctx, t.ID, now)
		if err != nil {
			return err
		}
		anyBooking, err := u.d.Bookings.HasAnyByTrip(ctx, t.ID)
		if err != nil {
			return err
		}
		holds, err := u.d.Holds.LiveByTrip(ctx, t.ID, now)
		if err != nil {
			return err
		}
		coverage, err := u.d.Access.TripCoverage(ctx, t.ID)
		if err != nil {
			return err
		}
		rr, err := u.d.Routes.FindByID(ctx, t.RouteID)
		if err != nil {
			return err
		}
		picks, err := pickerViews(ctx, u.d.Access, 0, []repository.TripDetailRow{row.TripDetailRow}, now)
		if err != nil {
			return err
		}

		hasLive := paid+pending > 0 || len(holds) > 0
		v := &TripOpsView{
			AdminTripListItem: listItem(*row, picks[0], rr.Route.PublicID),
			Status:            t.Status, BookingOpen: t.BookingOpen, ScheduleOverride: t.ScheduleOverride,
			Source:       tripSource(row.SchedulePublicID, t.ScheduleOverride),
			Seats:        seats,
			Overdue:      row.Overdue,
			AllowedSteps: AllowedSteps(t.Status, t.DepartureAt, now),
			Locks:        EditLocksFor(hasLive, anyBooking),
			Cancellable:  Cancellable(t.Status),
			Coverage:     coverage,
		}
		if reason, blocked := DeleteBlock(t.ScheduleID != nil, anyBooking, len(holds) > 0); blocked {
			v.DeleteBlock = &reason
		}
		if t.Status == enums.TripStatusCancelled {
			v.UnfinishedCancel = paid + pending
		}
		out = v
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}
