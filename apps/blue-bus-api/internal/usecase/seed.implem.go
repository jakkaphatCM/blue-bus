package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seed"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/timetable"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func statusOf(active bool) enums.CatalogueStatus {
	if active {
		return enums.CatalogueStatusActive
	}
	return enums.CatalogueStatusInactive
}

func (u *seedUsecase) SeedCatalogue(ctx context.Context, in SeedInput) (SeedResult, error) {
	if in.Days < 0 || in.Days > seed.MaxDays {
		return SeedResult{}, seed.ErrDaysOutOfRange
	}
	var res SeedResult
	var scheduleIDs []uint // by seed.Slots() index
	err := u.tx.InTx(ctx, func(ctx context.Context) error {
		res = SeedResult{}
		stationIDs, err := u.seedStations(ctx, &res)
		if err != nil {
			return err
		}
		routeIDs, err := u.seedRoutes(ctx, stationIDs, &res)
		if err != nil {
			return err
		}
		busIDs, err := u.seedBuses(ctx, &res)
		if err != nil {
			return err
		}
		scheduleIDs, err = u.seedSlots(ctx, routeIDs, busIDs, &res)
		if err != nil {
			return err
		}
		return u.adoptTrips(ctx, scheduleIDs, routeIDs, busIDs, in, &res)
	})
	if err != nil {
		return SeedResult{}, err
	}
	// Generation joins an outer transaction without a savepoint, so one
	// expected overlap would abort it all: run it after the commit.
	if err := u.generate(ctx, scheduleIDs, in, &res); err != nil {
		return SeedResult{}, err
	}
	// Storage must never fail the catalogue (TECH-12): the image step only warns.
	u.seedBusImages(ctx, in.Now, &res)
	return res, nil
}

// seedStations returns station IDs by fixture Key. A station is found by
// (province, name_th); failing that, a row under one of its former names is
// renamed in place, so older databases keep their rows and public IDs.
func (u *seedUsecase) seedStations(ctx context.Context, res *SeedResult) (map[string]uint, error) {
	ids := make(map[string]uint, len(seed.Stations))
	for _, f := range seed.Stations {
		var nameEN *string
		if f.NameEN != "" {
			en := f.NameEN
			nameEN = &en
		}
		s, current, err := u.findStation(ctx, f.Province, append([]string{f.NameTH}, f.FormerTH...))
		switch {
		case err == nil && current:
			// A matched row keeps its other fields, but a changed name_en is
			// refreshed (only when the row already has one).
			if s.NameEN != nil && nameEN != nil && *s.NameEN != *nameEN {
				if err := u.stations.Rename(ctx, s, f.NameTH, nameEN); err != nil {
					return nil, fmt.Errorf("seed station %q: update name_en: %w", f.Key, err)
				}
				res.StationsRenamed++
			}
		case err == nil:
			if err := u.stations.Rename(ctx, s, f.NameTH, nameEN); err != nil {
				return nil, fmt.Errorf("seed station %q: rename %q: %w", f.Key, s.NameTH, err)
			}
			res.StationsRenamed++
		case errors.Is(err, repository.ErrNotFound):
			s = &models.Station{
				PublicID: id.New(), NameTH: f.NameTH, NameEN: nameEN, Province: f.Province,
				Address: f.Address, Status: statusOf(f.Active),
			}
			if err := u.stations.Create(ctx, s); err != nil {
				return nil, fmt.Errorf("seed station %q: %w", f.Key, err)
			}
			res.StationsCreated++
		default:
			return nil, fmt.Errorf("seed station %q: %w", f.Key, err)
		}
		ids[f.Key] = s.ID
	}
	return ids, nil
}

// findStation returns the first station of the province matching one of
// names, in order, or ErrNotFound. current reports a match on names[0].
func (u *seedUsecase) findStation(ctx context.Context, province string, names []string) (s *models.Station, current bool, err error) {
	for i, n := range names {
		s, err := u.stations.FindByName(ctx, province, n)
		if err == nil {
			return s, i == 0, nil
		}
		if !errors.Is(err, repository.ErrNotFound) {
			return nil, false, err
		}
	}
	return nil, false, repository.ErrNotFound
}

// seedRoutes returns route IDs by [origin Key, destination Key].
func (u *seedUsecase) seedRoutes(ctx context.Context, stationIDs map[string]uint, res *SeedResult) (map[[2]string]uint, error) {
	ids := make(map[[2]string]uint, 2*len(seed.RoutePairs))
	for _, p := range seed.RoutePairs {
		for _, dir := range [][2]string{{p.A, p.B}, {p.B, p.A}} {
			from, to := stationIDs[dir[0]], stationIDs[dir[1]]
			r, err := u.routes.FindByStations(ctx, from, to)
			switch {
			case err == nil:
			case errors.Is(err, repository.ErrNotFound):
				r = &models.Route{
					PublicID: id.New(), OriginStationID: from, DestinationStationID: to,
					Status: enums.CatalogueStatusActive,
				}
				if err := u.routes.Create(ctx, r); err != nil {
					return nil, fmt.Errorf("seed route %q -> %q: %w", dir[0], dir[1], err)
				}
				res.RoutesCreated++
			default:
				return nil, fmt.Errorf("seed route %q -> %q: %w", dir[0], dir[1], err)
			}
			ids[dir] = r.ID
		}
	}
	return ids, nil
}

// seedBuses returns bus IDs by normalized plate. A bus is found by its
// current plate; failing that, a row under a former plate is renamed in
// place, keeping its ID, public ID and trips.
func (u *seedUsecase) seedBuses(ctx context.Context, res *SeedResult) (map[string]uint, error) {
	ids := make(map[string]uint, len(seed.Buses))
	for _, f := range seed.Buses {
		plate := NormalizePlate(f.Plate)
		b, err := u.buses.FindByPlate(ctx, plate)
		for _, former := range f.FormerPlates {
			if !errors.Is(err, repository.ErrNotFound) {
				break
			}
			b, err = u.buses.FindByPlate(ctx, NormalizePlate(former))
			if err == nil {
				if err := u.buses.Rename(ctx, b, plate); err != nil {
					return nil, fmt.Errorf("seed bus %q: rename %q: %w", plate, former, err)
				}
				res.BusesRenamed++
			}
		}
		switch {
		case err == nil:
		case errors.Is(err, repository.ErrNotFound):
			seats, err := seatlayout.Generate(f.Layout, f.Rows)
			if err != nil {
				return nil, fmt.Errorf("seed bus %q: %w", plate, err)
			}
			b = &models.Bus{
				PublicID: id.New(), PlateNumber: plate, BusType: f.Type,
				LayoutTemplate: f.Layout, RowCount: f.Rows, Status: statusOf(f.Active),
			}
			if err := u.buses.CreateWithSeats(ctx, b, seats); err != nil {
				return nil, fmt.Errorf("seed bus %q: %w", plate, err)
			}
			res.BusesCreated++
		default:
			return nil, fmt.Errorf("seed bus %q: %w", plate, err)
		}
		ids[plate] = b.ID
	}
	return ids, nil
}

type slotKey struct {
	route, bus uint
	departure  string // "HH:MM:SS"
}

func departureClock(d time.Duration) string {
	return timetable.FormatClock(int(d/time.Minute)) + ":00"
}

// seedSlots returns the schedule ID of every seed.Slots() entry, creating
// the missing ones. A slot with the same route, bus and departure_time is
// left as it is, whatever its other columns.
func (u *seedUsecase) seedSlots(ctx context.Context, routeIDs map[[2]string]uint, busIDs map[string]uint,
	res *SeedResult) ([]uint, error) {
	rows, err := u.schedules.ListAll(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("seed slots: %w", err)
	}
	existing := make(map[slotKey]uint, len(rows))
	for _, r := range rows {
		existing[slotKey{r.Schedule.RouteID, r.Schedule.BusID, r.Schedule.DepartureTime}] = r.Schedule.ID
	}
	week, err := timetable.FromISO([]int{1, 2, 3, 4, 5, 6, 7})
	if err != nil {
		return nil, err
	}
	slots := seed.Slots()
	ids := make([]uint, len(slots))
	for i, f := range slots {
		key := slotKey{routeIDs[[2]string{f.Origin, f.Destination}], busIDs[NormalizePlate(f.Plate)], departureClock(f.Departure)}
		if sid, ok := existing[key]; ok {
			ids[i] = sid
			continue
		}
		s := &models.TripSchedule{
			PublicID: id.New(), RouteID: key.route, BusID: key.bus, DepartureTime: key.departure,
			DurationMinutes: int(f.Duration / time.Minute), Weekdays: int16(week), Price: f.Price, Active: true,
		}
		if err := u.schedules.Create(ctx, s); err != nil {
			return nil, fmt.Errorf("seed slot %s %s->%s: %w", key.departure, f.Origin, f.Destination, err)
		}
		existing[key] = s.ID
		ids[i] = s.ID
		res.SchedulesCreated++
	}
	return ids, nil
}

// adoptTrips links old unlinked trips that match a slot occurrence exactly
// (route, bus, departure) to the slot, so older databases keep those trips.
// Adoption spans max(in.Days, repository.ScheduleHorizonDays), the window the
// hourly worker generates over, so a short --days run (E2E uses 2) still
// links old trips the worker would otherwise report as bus_busy; generation
// keeps using in.Days.
func (u *seedUsecase) adoptTrips(ctx context.Context, scheduleIDs []uint, routeIDs map[[2]string]uint,
	busIDs map[string]uint, in SeedInput, res *SeedResult) error {
	week, err := timetable.FromISO([]int{1, 2, 3, 4, 5, 6, 7})
	if err != nil {
		return err
	}
	days := max(in.Days, repository.ScheduleHorizonDays)
	for i, f := range seed.Slots() {
		slot := timetable.Slot{
			DepartureMinute: int(f.Departure / time.Minute), DurationMinutes: int(f.Duration / time.Minute), Weekdays: week,
		}
		routeID, busID := routeIDs[[2]string{f.Origin, f.Destination}], busIDs[NormalizePlate(f.Plate)]
		for _, occ := range timetable.Occurrences(slot, in.Now, days) {
			y, m, d := occ.ServiceDate.Date()
			adopted, err := u.trips.AdoptForSchedule(ctx, scheduleIDs[i], time.Date(y, m, d, 0, 0, 0, 0, time.UTC),
				routeID, busID, occ.DepartureAt)
			if err != nil {
				return fmt.Errorf("seed adopt %q %s: %w", f.Plate, occ.DepartureAt.Format("2006-01-02 15:04"), err)
			}
			if adopted {
				res.TripsAdopted++
			}
		}
	}
	return nil
}

// generate creates the trips of every seeded slot for the window, then
// closes the closed service's trips to booking.
func (u *seedUsecase) generate(ctx context.Context, scheduleIDs []uint, in SeedInput, res *SeedResult) error {
	for _, sid := range scheduleIDs {
		gen, err := u.generator.GenerateSchedule(ctx, sid, in.Now, in.Days)
		if err != nil {
			return fmt.Errorf("seed generate slot %d: %w", sid, err)
		}
		if gen.Failed > 0 {
			return fmt.Errorf("seed generate slot %d: %d trips failed", sid, gen.Failed)
		}
		res.TripsCreated += gen.Created
		for _, n := range gen.Skipped {
			res.TripsSkipped += n
		}
	}
	return u.closeServiceTrips(ctx, scheduleIDs[seed.ClosedSlotIndex()], in)
}

// closeServiceTrips closes to booking the trips of the closed service's A→B
// slot whose service date has DayNumber%7 == 0, within the window.
func (u *seedUsecase) closeServiceTrips(ctx context.Context, scheduleID uint, in SeedInput) error {
	from := clock.StartOfDay(in.Now)
	days, err := u.trips.ScheduleDays(ctx, []uint{scheduleID}, from, from.AddDate(0, 0, in.Days))
	if err != nil {
		return fmt.Errorf("seed close trips: %w", err)
	}
	for _, t := range days[scheduleID] {
		if !t.BookingOpen || t.Status != enums.TripStatusScheduled || clock.DayNumber(*t.ServiceDate)%7 != 0 {
			continue
		}
		if err := u.trips.SetBookingOpen(ctx, t.ID, false); err != nil {
			return fmt.Errorf("seed close trip %s: %w", t.PublicID, err)
		}
	}
	return nil
}
