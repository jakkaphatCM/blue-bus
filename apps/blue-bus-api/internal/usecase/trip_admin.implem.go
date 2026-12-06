package usecase

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/timetable"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

type tripAdminUsecase struct {
	d TripAdminDeps
}

func routeRefOf(r repository.RouteRow) RouteRef {
	return RouteRef{
		PublicID: r.Route.PublicID, Origin: stationRef(r.Origin), Destination: stationRef(r.Destination), Active: r.Usable(),
	}
}

func busView(b models.Bus) AdminBusView {
	return AdminBusView{
		PublicID: b.PublicID, Plate: b.PlateNumber, Type: b.BusType, Layout: b.LayoutTemplate,
		Capacity: b.Capacity, Status: b.Status,
	}
}

// routeMap loads every route keyed by internal ID.
func (u *tripAdminUsecase) routeMap(ctx context.Context) (map[uint]repository.RouteRow, error) {
	routes, err := u.d.Routes.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	m := make(map[uint]repository.RouteRow, len(routes))
	for _, r := range routes {
		m[r.Route.ID] = r
	}
	return m, nil
}

func (u *tripAdminUsecase) Routes(ctx context.Context) ([]AdminRouteView, error) {
	rows, err := u.d.Routes.ListAll(ctx)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := make([]AdminRouteView, len(rows))
	for i, r := range rows {
		out[i] = AdminRouteView{
			PublicID: r.Route.PublicID, Origin: stationRef(r.Origin), Destination: stationRef(r.Destination),
			Status: r.Route.Status, Usable: r.Usable(),
		}
	}
	return out, nil
}

// slotProbe is a validated SlotProbe.
type slotProbe struct {
	slot      timetable.Slot
	excludeID string
}

func validateProbes(q BusQuery) (*slotProbe, error) {
	if q.Slot != nil && q.Trip != nil {
		return nil, apperror.Validation(apperror.InvalidValue("departureTime"), apperror.InvalidValue("departureAt"))
	}
	switch {
	case q.Slot != nil:
		p := q.Slot
		var fields []apperror.FieldError
		var sp slotProbe
		switch {
		case p.DepartureTime == "":
			fields = append(fields, apperror.Required("departureTime"))
		case !clockPattern.MatchString(p.DepartureTime):
			fields = append(fields, apperror.InvalidValue("departureTime"))
		default:
			m, err := timetable.ParseClock(p.DepartureTime)
			if err != nil {
				fields = append(fields, apperror.InvalidValue("departureTime"))
			}
			sp.slot.DepartureMinute = m
		}
		if p.DurationMinutes < 1 || p.DurationMinutes > 1439 {
			fields = append(fields, apperror.InvalidValue("durationMinutes"))
		}
		sp.slot.DurationMinutes = p.DurationMinutes
		if len(p.Weekdays) == 0 {
			fields = append(fields, apperror.Required("weekdays"))
		} else if w, err := timetable.FromISO(p.Weekdays); err != nil {
			fields = append(fields, apperror.InvalidValue("weekdays"))
		} else {
			sp.slot.Weekdays = w
		}
		if len(fields) > 0 {
			return nil, apperror.Validation(fields...)
		}
		sp.excludeID = p.ExcludeScheduleID
		return &sp, nil
	case q.Trip != nil && (q.Trip.DepartureAt.IsZero() || q.Trip.ArrivalAt.IsZero() || !q.Trip.ArrivalAt.After(q.Trip.DepartureAt)):
		return nil, apperror.Validation(apperror.InvalidValue("arrivalAt"))
	}
	return nil, nil
}

func (u *tripAdminUsecase) Buses(ctx context.Context, q BusQuery) ([]AdminBusView, error) {
	sp, err := validateProbes(q)
	if err != nil {
		return nil, err
	}
	var out []AdminBusView
	err = u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		buses, err := u.d.Buses.ListAll(ctx, q.Status)
		if err != nil {
			return err
		}
		out = make([]AdminBusView, len(buses))
		for i, b := range buses {
			out[i] = busView(b)
		}
		if len(buses) == 0 || (sp == nil && q.Trip == nil) {
			return nil
		}
		routes, err := u.routeMap(ctx)
		if err != nil {
			return err
		}
		if sp != nil {
			for i, b := range buses {
				if out[i].SlotConflicts, err = u.slotConflicts(ctx, b.ID, *sp, routes); err != nil {
					return err
				}
			}
			return nil
		}
		ids := make([]uint, len(buses))
		for i, b := range buses {
			ids[i] = b.ID
		}
		busy, err := u.d.Trips.OverlappingTrips(ctx, ids, q.Trip.DepartureAt, q.Trip.ArrivalAt)
		if err != nil {
			return err
		}
		byBus := map[uint][]TripConflict{}
		for _, r := range busy {
			byBus[r.Trip.BusID] = append(byBus[r.Trip.BusID], TripConflict{
				TripID: r.Trip.PublicID, Route: routeRefOf(routes[r.Trip.RouteID]),
				DepartureAt: r.Trip.DepartureAt, ArrivalAt: r.Trip.ArrivalAt,
			})
		}
		for i, b := range buses {
			out[i].TripConflicts = byBus[b.ID]
			if out[i].TripConflicts == nil {
				out[i].TripConflicts = []TripConflict{}
			}
		}
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// slotConflicts lists the bus's active slots that overlap the probe, by the
// rule a slot save applies (timetable.Conflicts over ListActiveByBus).
func (u *tripAdminUsecase) slotConflicts(ctx context.Context, busID uint, sp slotProbe, routes map[uint]repository.RouteRow) ([]SlotConflict, error) {
	others, err := u.d.Schedules.ListActiveByBus(ctx, busID)
	if err != nil {
		return nil, err
	}
	out := []SlotConflict{}
	for _, o := range others {
		if o.PublicID == sp.excludeID {
			continue
		}
		other, err := slotOf(o)
		if err != nil {
			return nil, err
		}
		if !timetable.Conflicts(sp.slot, other) {
			continue
		}
		end, _ := endClock(other)
		out = append(out, SlotConflict{
			ScheduleID: o.PublicID, Route: routeRefOf(routes[o.RouteID]),
			DepartureTime: timetable.FormatClock(other.DepartureMinute), ArrivalTime: timetable.FormatClock(end),
			Weekdays: other.Weekdays.ISO(),
		})
	}
	return out, nil
}

func (u *tripAdminUsecase) BusUsage(ctx context.Context) ([]BusUsageView, error) {
	var out []BusUsageView
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		buses, err := u.d.Buses.ListAll(ctx, nil)
		if err != nil {
			return err
		}
		routes, err := u.routeMap(ctx)
		if err != nil {
			return err
		}
		rows, err := u.d.Schedules.ListAll(ctx, nil)
		if err != nil {
			return err
		}
		slots := map[uint][]BusSlot{}
		perWeek := map[uint]int{}
		for _, r := range rows {
			spec, err := slotOf(r.Schedule)
			if err != nil {
				return err
			}
			s := r.Schedule
			slots[s.BusID] = append(slots[s.BusID], BusSlot{
				ScheduleID: s.PublicID, Route: routeRefOf(routes[s.RouteID]),
				DepartureTime: timetable.FormatClock(spec.DepartureMinute), DurationMinutes: s.DurationMinutes,
				Weekdays: spec.Weekdays.ISO(), Active: s.Active,
			})
			if s.Active {
				perWeek[s.BusID] += spec.Weekdays.Count()
			}
		}
		out = make([]BusUsageView, len(buses))
		for i, b := range buses {
			bs := slots[b.ID]
			if bs == nil {
				bs = []BusSlot{}
			}
			slices.SortStableFunc(bs, func(a, b BusSlot) int {
				switch {
				case a.DepartureTime < b.DepartureTime:
					return -1
				case a.DepartureTime > b.DepartureTime:
					return 1
				}
				return 0
			})
			out[i] = BusUsageView{Bus: busView(b), Slots: bs, TripsPerWeek: perWeek[b.ID]}
		}
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

func (u *tripAdminUsecase) TripsForDay(ctx context.Context, q TripDayQuery) ([]AdminTripListItem, error) {
	var fields []apperror.FieldError
	var day time.Time
	switch d, err := time.ParseInLocation(searchDateLayout, q.Date, clock.Bangkok); {
	case q.Date == "":
		fields = append(fields, apperror.Required("date"))
	case err != nil:
		fields = append(fields, apperror.InvalidValue("date"))
	default:
		day = d
	}
	filter := repository.AdminTripQuery{}
	if q.OriginProvince != "" {
		filter.OriginProvince = &q.OriginProvince
	}
	if q.Status != "" {
		st := enums.TripStatus(q.Status)
		if !st.Valid() {
			fields = append(fields, apperror.InvalidValue("status"))
		}
		filter.Status = &st
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields...)
	}
	filter.From, filter.To = day, day.AddDate(0, 0, 1)

	var out []AdminTripListItem
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.d.Clock()
		if q.RouteID != "" {
			rr, err := u.d.Routes.FindByPublicID(ctx, q.RouteID)
			switch {
			case errors.Is(err, repository.ErrNotFound):
				return apperror.ErrRouteNotFound
			case err != nil:
				return err
			}
			filter.RouteID = &rr.Route.ID
		}
		var staffUserID uint
		if q.StaffID != "" {
			row, err := u.d.Access.FindStaffByPublicID(ctx, q.StaffID, clock.StartOfDay(now))
			switch {
			case errors.Is(err, repository.ErrNotFound):
				return apperror.ErrStaffNotFound
			case err != nil:
				return err
			}
			staffUserID = row.User.ID
		}
		rows, err := u.d.Trips.ListDay(ctx, filter)
		if err != nil {
			return err
		}
		details := make([]repository.TripDetailRow, len(rows))
		for i, r := range rows {
			details[i] = r.TripDetailRow
		}
		picks, err := pickerViews(ctx, u.d.Access, staffUserID, details, now)
		if err != nil {
			return err
		}
		routes, err := u.routeMap(ctx)
		if err != nil {
			return err
		}
		out = make([]AdminTripListItem, len(rows))
		for i, r := range rows {
			out[i] = listItem(r, picks[i], routes[r.RouteID].Route.PublicID)
		}
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

func listItem(r repository.AdminTripRow, p PickerTripView, routePublicID string) AdminTripListItem {
	return AdminTripListItem{
		PickerTripView: p, RouteID: routePublicID, Price: r.Trip.Price, BookingOpen: r.Trip.BookingOpen,
		SeatsSold: r.SeatsSold, Capacity: r.Capacity, ScheduleID: r.SchedulePublicID,
	}
}

func (u *tripAdminUsecase) CreateTrip(ctx context.Context, in CreateTripInput) (*AdminTripListItem, error) {
	now := u.d.Clock()
	var fields []apperror.FieldError
	if in.RouteID == "" {
		fields = append(fields, apperror.Required("routeId"))
	}
	if in.BusID == "" {
		fields = append(fields, apperror.Required("busId"))
	}
	var dep, arr time.Time
	var okDep, okArr bool
	for _, f := range []struct {
		name string
		raw  string
		to   *time.Time
		ok   *bool
	}{{"departureAt", in.DepartureAt, &dep, &okDep}, {"arrivalAt", in.ArrivalAt, &arr, &okArr}} {
		switch t, err := time.Parse(time.RFC3339, f.raw); {
		case f.raw == "":
			fields = append(fields, apperror.Required(f.name))
		case err != nil:
			fields = append(fields, apperror.InvalidValue(f.name))
		default:
			*f.to, *f.ok = t, true
		}
	}
	if okDep && dep.Before(now) {
		fields = append(fields, apperror.DateInPast("departureAt"))
	}
	if okDep && okArr && !arr.After(dep) {
		fields = append(fields, apperror.InvalidValue("arrivalAt"))
	}
	p, okPrice := parsePrice(in.Price)
	switch {
	case in.Price == "":
		fields = append(fields, apperror.Required("price"))
	case !okPrice:
		fields = append(fields, apperror.InvalidValue("price"))
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields...)
	}

	var out *AdminTripListItem
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		rr, err := u.d.Routes.FindByPublicID(ctx, in.RouteID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrRouteNotFound
		case err != nil:
			return err
		case !rr.Usable():
			return apperror.ErrRouteInactive
		}
		bus, err := u.d.Buses.FindByPublicID(ctx, in.BusID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrBusNotFound
		case err != nil:
			return err
		case bus.Status != enums.CatalogueStatusActive:
			return apperror.ErrBusInactive
		}
		trip := &models.Trip{
			PublicID: id.New(), RouteID: rr.Route.ID, BusID: bus.ID, DepartureAt: dep, ArrivalAt: arr, Price: p,
			Status: enums.TripStatusScheduled, BookingOpen: true,
		}
		if err := u.d.Trips.Create(ctx, trip); err != nil {
			if errors.Is(err, repository.ErrTripBusOverlap) {
				return apperror.ErrTripBusOverlap
			}
			return err
		}
		detail := repository.TripDetailRow{Trip: *trip, Origin: rr.Origin, Destination: rr.Destination, BusPlate: bus.PlateNumber}
		ok, reason := tripAssignability(*trip, now)
		pick := PickerTripView{Trip: adminTripView(detail), Assignable: ok}
		if !ok {
			pick.NotAssignableReason = &reason
		}
		item := listItem(repository.AdminTripRow{TripDetailRow: detail, RouteID: rr.Route.ID, Capacity: bus.Capacity}, pick, rr.Route.PublicID)
		out = &item
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}
