package usecase

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

type tripOpsUsecase struct {
	d TripOpsDeps
	b *bookingUsecase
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

		// Live business as EditTrip judges it (TripRepository.Activity), so
		// the locks shown are the locks an edit applies.
		act, err := u.d.Trips.Activity(ctx, []uint{t.ID}, now)
		if err != nil {
			return err
		}
		v := &TripOpsView{
			AdminTripListItem: listItem(*row, picks[0], rr.Route.PublicID),
			Status:            t.Status, BookingOpen: t.BookingOpen, ScheduleOverride: t.ScheduleOverride,
			Source:       tripSource(row.SchedulePublicID, t.ScheduleOverride),
			Seats:        seats,
			Overdue:      row.Overdue,
			AllowedSteps: AllowedSteps(t.Status, t.DepartureAt, now),
			Locks:        EditLocksFor(act[t.ID].Live, anyBooking),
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

func (u *tripOpsUsecase) SetStatus(ctx context.Context, actor models.User, tripID string, to enums.TripStatus) (*TripOpsView, error) {
	t, err := u.d.Trips.FindByPublicID(ctx, tripID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, apperror.ErrTripNotFound
	case err != nil:
		return nil, err
	}
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		locked, err := u.d.Trips.FindByIDForUpdate(ctx, t.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrTripNotFound
		case err != nil:
			return err
		}
		if actor.Role == enums.RoleStaff {
			ok, err := u.d.Access.CanAccessTrip(ctx, actor, locked.ID)
			if err != nil {
				return err
			}
			if !ok {
				return apperror.ErrTripNotFound
			}
		}
		now := u.d.Clock()
		allowed := AllowedSteps(locked.Status, locked.DepartureAt, now)
		if !slices.Contains(allowed, to) {
			names := make([]string, len(allowed))
			for i, s := range allowed {
				names[i] = string(s)
			}
			e := *apperror.ErrTripStatusInvalid
			e.Fields = []apperror.FieldError{apperror.TripStatusStep(names)}
			return &e
		}
		return u.d.Trips.SetStatus(ctx, locked.ID, to)
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return u.Detail(ctx, tripID)
}

func (u *tripOpsUsecase) SetBookingOpen(ctx context.Context, tripID string, open bool) (*TripOpsView, error) {
	t, err := u.d.Trips.FindByPublicID(ctx, tripID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, apperror.ErrTripNotFound
	case err != nil:
		return nil, err
	}
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		// Seat lock order: trip_seats first, then the trip row.
		if err := u.d.Seats.LockByTrips(ctx, []uint{t.ID}); err != nil {
			return err
		}
		if err := u.d.Trips.LockByIDs(ctx, []uint{t.ID}); err != nil {
			return err
		}
		locked, err := u.d.Trips.FindByIDForUpdate(ctx, t.ID) // already locked above; reads the current status
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrTripNotFound
		case err != nil:
			return err
		}
		if locked.Status != enums.TripStatusScheduled {
			return apperror.ErrTripNotEditable
		}
		return u.d.Trips.SetBookingOpen(ctx, locked.ID, open)
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return u.Detail(ctx, tripID)
}

func (u *tripOpsUsecase) DeleteTrip(ctx context.Context, tripID string) error {
	t, err := u.d.Trips.FindByPublicID(ctx, tripID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return apperror.ErrTripNotFound
	case err != nil:
		return err
	}
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		// Seat lock order: trip_seats first, then the trip row.
		if err := u.d.Seats.LockByTrips(ctx, []uint{t.ID}); err != nil {
			return err
		}
		if err := u.d.Trips.LockByIDs(ctx, []uint{t.ID}); err != nil {
			return err
		}
		locked, err := u.d.Trips.FindByIDForUpdate(ctx, t.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrTripNotFound
		case err != nil:
			return err
		}
		anyBooking, err := u.d.Bookings.HasAnyByTrip(ctx, locked.ID)
		if err != nil {
			return err
		}
		holds, err := u.d.Holds.LiveByTrip(ctx, locked.ID, u.d.Clock())
		if err != nil {
			return err
		}
		if reason, blocked := DeleteBlock(locked.ScheduleID != nil, anyBooking, len(holds) > 0); blocked {
			e := *apperror.ErrTripNotDeletable
			e.Fields = []apperror.FieldError{apperror.TripNotDeletable(reason)}
			return &e
		}
		if err := u.d.Access.DeleteTripAssignments(ctx, locked.ID); err != nil {
			return err
		}
		if err := u.d.Trips.Delete(ctx, locked.ID); err != nil {
			if errors.Is(err, repository.ErrReferenced) {
				// History appeared that DeleteBlock does not see; refuse as booked.
				e := *apperror.ErrTripNotDeletable
				e.Fields = []apperror.FieldError{apperror.TripNotDeletable("has_bookings")}
				return &e
			}
			return err
		}
		return nil
	})
	return keepAppErrorNil(err)
}

func (u *tripOpsUsecase) StaffTrips(ctx context.Context, actor models.User, date string) ([]StaffTripView, error) {
	var from time.Time
	if date == "" {
		from = clock.StartOfDay(u.d.Clock())
	} else {
		d, err := time.ParseInLocation(searchDateLayout, date, clock.Bangkok)
		if err != nil {
			return nil, apperror.Validation(apperror.InvalidValue("date"))
		}
		from = d
	}
	return u.staffViews(ctx, from, from.AddDate(0, 0, 1), func(ctx context.Context, from, to time.Time) ([]repository.AdminTripRow, error) {
		return u.d.Trips.ListForStaff(ctx, actor, from, to)
	})
}

func (u *tripOpsUsecase) StaffUpcomingTrips(ctx context.Context, actor models.User) ([]StaffTripView, error) {
	from := clock.StartOfDay(u.d.Clock()).AddDate(0, 0, 1)
	return u.staffViews(ctx, from, from.AddDate(0, 0, StaffUpcomingDays), func(ctx context.Context, from, to time.Time) ([]repository.AdminTripRow, error) {
		return u.d.Trips.ListUpcomingForStaff(ctx, actor, from, to)
	})
}

// staffViews builds the Staff list rows for [from, to) in one read snapshot:
// list reads the trip rows, then each gets its picker view, steps and
// check-in counts. A trip still departed from before from is CarriedOver.
func (u *tripOpsUsecase) staffViews(ctx context.Context, from, to time.Time,
	list func(ctx context.Context, from, to time.Time) ([]repository.AdminTripRow, error)) ([]StaffTripView, error) {
	out := []StaffTripView{}
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.d.Clock()
		rows, err := list(ctx, from, to)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		details := make([]repository.TripDetailRow, len(rows))
		tripIDs := make([]uint, len(rows))
		for i, r := range rows {
			details[i] = r.TripDetailRow
			tripIDs[i] = r.Trip.ID
		}
		picks, err := pickerViews(ctx, u.d.Access, 0, details, now)
		if err != nil {
			return err
		}
		all, err := u.d.Routes.ListAll(ctx)
		if err != nil {
			return err
		}
		routes := make(map[uint]repository.RouteRow, len(all))
		for _, rt := range all {
			routes[rt.Route.ID] = rt
		}
		counts, err := u.d.CheckIns.CountsByTrips(ctx, tripIDs)
		if err != nil {
			return err
		}
		for i, r := range rows {
			t := r.Trip
			r.Overdue = Overdue(t.Status, t.DepartureAt, now)
			c := counts[t.ID]
			out = append(out, StaffTripView{
				AdminTripListItem: listItem(r, picks[i], routes[r.RouteID].Route.PublicID),
				Status:            t.Status,
				AllowedSteps:      AllowedSteps(t.Status, t.DepartureAt, now),
				CarriedOver:       t.Status == enums.TripStatusDeparted && t.DepartureAt.Before(from),
				CheckedIn:         c.CheckedIn,
				Passengers:        c.Total,
				CheckInOpensAt:    CheckInOpensAt(t.DepartureAt),
			})
		}
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}
