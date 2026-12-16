package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/thaiprovince"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

func (u *tripOpsUsecase) EditTrip(ctx context.Context, tripID string, in EditTripInput) (*TripOpsView, error) {
	f, err := parseTripFields(in.RouteID, in.BusID, in.DepartureAt, in.ArrivalAt, in.Price, u.d.Clock())
	if err != nil {
		return nil, err
	}
	t, err := u.d.Trips.FindByPublicID(ctx, tripID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, apperror.ErrTripNotFound
	case err != nil:
		return nil, err
	}
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		// Seat lock order: trip_seats first, then the trip row. Live business
		// is read after the seat lock, so a hold either committed before it
		// (and is seen below) or waits and then fails IsBookable.
		if err := u.d.Seats.LockByTrips(ctx, []uint{t.ID}); err != nil {
			return err
		}
		if err := u.d.Trips.LockByIDs(ctx, []uint{t.ID}); err != nil {
			return err
		}
		cur, err := u.d.Trips.FindByIDForUpdate(ctx, t.ID) // already locked above; reads the current row
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrTripNotFound
		case err != nil:
			return err
		}
		if cur.Status != enums.TripStatusScheduled {
			return apperror.ErrTripNotEditable
		}

		now := u.d.Clock()
		act, err := u.d.Trips.Activity(ctx, []uint{cur.ID}, now)
		if err != nil {
			return err
		}
		anyBooking, err := u.d.Bookings.HasAnyByTrip(ctx, cur.ID)
		if err != nil {
			return err
		}
		live, err := u.d.Bookings.LiveByTrip(ctx, cur.ID, now)
		if err != nil {
			return err
		}
		holds, err := u.d.Holds.LiveByTrip(ctx, cur.ID, now)
		if err != nil {
			return err
		}

		// After the seat and trip locks, the requested route FOR SHARE, so a
		// changed route stays usable until the edit commits; then, only when
		// the bus changes, the new bus FOR KEY SHARE, so a bus deactivation
		// (FOR UPDATE) waits and the active check below judges the locked row.
		// An unchanged bus is neither locked nor judged.
		rr, err := u.d.Routes.FindByPublicIDForShare(ctx, in.RouteID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrRouteNotFound
		case err != nil:
			return err
		}
		bus, err := u.d.Buses.FindByPublicID(ctx, in.BusID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrBusNotFound
		case err != nil:
			return err
		}
		if bus.ID != cur.BusID {
			bus, err = u.d.Buses.LockKeyShare(ctx, bus.ID)
			switch {
			case errors.Is(err, repository.ErrNotFound):
				return apperror.ErrBusNotFound
			case err != nil:
				return err
			}
		}

		next := *cur
		next.RouteID, next.BusID, next.Price = rr.Route.ID, bus.ID, f.Price
		next.DepartureAt, next.ArrivalAt = f.DepartureAt, f.ArrivalAt
		next.ScheduleOverride = true
		locks := EditLocksFor(act[cur.ID].Live, anyBooking)
		if fields := editRefusals(*cur, next, locks, live, holds); len(fields) > 0 {
			return apperror.Validation(fields...)
		}

		// The route must be usable whenever the edited trip departs after now,
		// changed or not: route deactivation ignores an overdue scheduled trip,
		// so a time-only edit must not move one into the future on an
		// inactive route. A bus deactivated after the trip was made does not
		// stop an edit: only a changed bus must be active.
		if next.DepartureAt.After(now) && !rr.Usable() {
			return apperror.ErrRouteInactive
		}
		if next.BusID != cur.BusID && bus.Status != enums.CatalogueStatusActive {
			return apperror.ErrBusInactive
		}
		busy, err := u.d.Trips.OverlappingTrips(ctx, []uint{bus.ID}, next.DepartureAt, next.ArrivalAt)
		if err != nil {
			return err
		}
		for _, b := range busy {
			if b.Trip.ID != cur.ID {
				return apperror.ErrTripBusOverlap
			}
		}

		if next.BusID != cur.BusID {
			if err := u.d.Seats.Rebuild(ctx, cur.ID, next.BusID); err != nil {
				return err
			}
		}
		if err := u.d.Trips.Update(ctx, &next); err != nil {
			if errors.Is(err, repository.ErrTripBusOverlap) {
				return apperror.ErrTripBusOverlap
			}
			return err
		}

		if next.DepartureAt.Equal(cur.DepartureAt) && next.ArrivalAt.Equal(cur.ArrivalAt) {
			return nil
		}
		route, routeEN := emailRoute(rr.Origin, rr.Destination)
		for _, lb := range live {
			b := lb.Booking
			if err := u.d.Emails.TripTimeChanged(ctx, b.ID, b.PublicID, b.ContactEmail, mailer.TripTimeChangedData{
				Reference: b.Reference, Route: route, RouteEN: routeEN,
				OldDepartureTH: mailer.DateTimeTH(cur.DepartureAt), NewDepartureTH: mailer.DateTimeTH(next.DepartureAt),
				OldDepartureEN: mailer.DateTimeEN(cur.DepartureAt), NewDepartureEN: mailer.DateTimeEN(next.DepartureAt),
				OldArrival: mailer.DateTime(cur.ArrivalAt), NewArrival: mailer.DateTime(next.ArrivalAt),
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return u.Detail(ctx, tripID)
}

// editRefusals lists the field errors that refuse moving cur to next: a
// changed field the locks forbid, then at most one error on departureAt
// (another service day, too close to a live deadline, or a pending round-trip
// order out of order, in that order). live and holds are the trip's live
// bookings and holds; without live business both are empty and only the bus
// lock (any booking history) can refuse.
func editRefusals(cur, next models.Trip, locks EditLocks, live []repository.LiveTripBooking, holds []models.Hold) []apperror.FieldError {
	var fields []apperror.FieldError
	if locks.Route && next.RouteID != cur.RouteID {
		fields = append(fields, apperror.FieldLocked("routeId"))
	}
	if locks.Bus && next.BusID != cur.BusID {
		fields = append(fields, apperror.FieldLocked("busId"))
	}
	if locks.Price && !next.Price.Equal(cur.Price) {
		fields = append(fields, apperror.FieldLocked("price"))
	}
	depMoved := !next.DepartureAt.Equal(cur.DepartureAt)
	if !depMoved && next.ArrivalAt.Equal(cur.ArrivalAt) {
		return fields
	}

	if locks.DateMove && !SameServiceDay(next.DepartureAt, cur.DepartureAt) {
		return append(fields, apperror.DateMoveLocked("departureAt"))
	}
	if depMoved {
		var deadline time.Time
		for _, h := range holds {
			if h.ExpiresAt.After(deadline) {
				deadline = h.ExpiresAt
			}
		}
		for _, lb := range live {
			if lb.Booking.Status == enums.BookingStatusPendingPayment && lb.Booking.ExpiresAt.After(deadline) {
				deadline = lb.Booking.ExpiresAt
			}
		}
		if !ClearsHoldDeadline(next.DepartureAt, deadline) {
			return append(fields, apperror.BeforeHoldDeadline("departureAt", deadline))
		}
	}
	// Only a still-pending order keeps its bookings in trip order; once paid
	// they are independent (PendingOrderTrips is empty).
	for _, lb := range live {
		for _, other := range lb.PendingOrderTrips {
			// The trips were in order before this edit, so the one departing
			// later is the return.
			inOrder := LegsInOrder(other.DepartureAt, other.ArrivalAt, next.DepartureAt)
			if other.DepartureAt.After(cur.DepartureAt) {
				inOrder = LegsInOrder(next.DepartureAt, next.ArrivalAt, other.DepartureAt)
			}
			if !inOrder {
				return append(fields, apperror.ReturnOrder("departureAt"))
			}
		}
	}
	return fields
}

// emailRoute is a route as customer emails show it, each station with its
// province, in Thai for the Thai half ("กรุงเทพมหานคร (หมอชิต 2) → ภูเก็ต
// (บขส. 2)") and in English for the English half ("Bangkok (Mo Chit 2) →
// Phuket (บขส. 2)"). English falls back to the Thai station name when the
// station has none, and to the stored province outside the 77, like the
// frontends' stationLabel.
func emailRoute(origin, destination models.Station) (th, en string) {
	th = fmt.Sprintf("%s (%s) → %s (%s)", origin.Province, origin.NameTH, destination.Province, destination.NameTH)
	en = fmt.Sprintf("%s → %s", emailStationEN(origin), emailStationEN(destination))
	return th, en
}

func emailStationEN(s models.Station) string {
	province, ok := thaiprovince.English(s.Province)
	if !ok {
		province = s.Province
	}
	name := s.NameTH
	if s.NameEN != nil && strings.TrimSpace(*s.NameEN) != "" {
		name = *s.NameEN
	}
	return fmt.Sprintf("%s (%s)", province, name)
}
