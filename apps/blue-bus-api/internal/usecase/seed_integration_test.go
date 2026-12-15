//go:build integration

package usecase

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seed"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

type seedEnv struct {
	db       *repo.DB
	stations repository.StationRepository
	routes   repository.RouteRepository
	buses    repository.BusRepository
	trips    repository.TripRepository
	uc       SeedUsecase
	gen      TripScheduleUsecase
	store    *testsupport.FakeStore
	images   repository.BusImageRepository
}

// seedSlotCount is len(seed.Slots()): two per service.
const seedSlotCount = 46

// seedTrips is the trips of a 14 day window starting at midnight: every slot
// runs daily.
const seedTrips = 15 * seedSlotCount

func newSeedEnv(t *testing.T) *seedEnv {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)
	e := &seedEnv{
		db:       db,
		stations: repository.NewStationRepository(db),
		routes:   repository.NewRouteRepository(db),
		buses:    repository.NewBusRepository(db),
		trips:    repository.NewTripRepository(db),
	}
	schedules := repository.NewTripScheduleRepository(db)
	generator := NewTripScheduleUsecase(TripScheduleDeps{
		Tx: db, Schedules: schedules, Trips: e.trips, Seats: repository.NewTripSeatRepository(db),
		Buses: e.buses, Routes: e.routes, Clock: func() time.Time { return bangkok(2, 0, 0) },
	})
	e.gen = generator
	// Storage is down unless a test brings it up, so catalogue tests see no images.
	e.store = testsupport.NewFakeStore("http://store.test/bucket")
	e.store.FailAll = true
	e.images = repository.NewBusImageRepository(db)
	e.uc = NewSeedUsecase(db, e.stations, e.routes, e.buses, e.trips, schedules, generator,
		e.store, e.images, repository.NewObjectDeletionRepository(db), zap.NewNop())
	return e
}

func (e *seedEnv) count(t *testing.T, table string) int {
	t.Helper()
	var n int
	if err := e.db.Raw("SELECT count(*) FROM " + table).Scan(&n).Error; err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func bangkok(day, hour, min int) time.Time {
	return time.Date(2026, 12, day, hour, min, 0, 0, clock.Bangkok)
}

func TestSeed_FirstRun_CreatesCatalogue(t *testing.T) {
	e := newSeedEnv(t)
	got, err := e.uc.SeedCatalogue(t.Context(), SeedInput{Now: bangkok(2, 0, 0), Days: 14})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if len(seed.Slots()) != seedSlotCount {
		t.Fatalf("slots = %d, want %d", len(seed.Slots()), seedSlotCount)
	}
	want := SeedResult{StationsCreated: 11, RoutesCreated: 20, BusesCreated: 35, SchedulesCreated: seedSlotCount, TripsCreated: seedTrips}
	if got != want {
		t.Fatalf("result = %+v, want %+v", got, want)
	}
	for table, n := range map[string]int{"stations": 11, "routes": 20, "buses": 35, "trip_schedules": seedSlotCount,
		"trips": seedTrips, "bus_seats": 1160} {
		if c := e.count(t, table); c != n {
			t.Errorf("%s = %d, want %d", table, c, n)
		}
	}
	if c := e.count(t, "trips WHERE schedule_id IS NULL"); c != 0 {
		t.Errorf("%d trips without a slot", c)
	}
	var seatRows, tripCapacity int
	e.db.Raw("SELECT count(*) FROM trip_seats").Scan(&seatRows)
	e.db.Raw("SELECT sum(b.capacity) FROM trips t JOIN buses b ON b.id = t.bus_id").Scan(&tripCapacity)
	if seatRows != tripCapacity || seatRows == 0 {
		t.Errorf("trip_seats = %d, want sum of trip bus capacity %d", seatRows, tripCapacity)
	}
	var std, vip, capSum int
	e.db.Raw("SELECT count(*) FROM buses WHERE bus_type = 'standard'").Scan(&std)
	e.db.Raw("SELECT count(*) FROM buses WHERE bus_type = 'vip'").Scan(&vip)
	e.db.Raw("SELECT sum(capacity) FROM buses").Scan(&capSum)
	if std != 20 || vip != 15 || capSum != 20*40+15*24 {
		t.Errorf("std=%d vip=%d capacity=%d, want 20, 15, %d", std, vip, capSum, 20*40+15*24)
	}

	// The closed service's A→B trips are closed on DayNumber%7 == 0 only.
	closed := seed.Slots()[seed.ClosedSlotIndex()]
	var rows []struct {
		ServiceDate time.Time
		BookingOpen bool
	}
	if err := e.db.Raw(`SELECT t.service_date, t.booking_open FROM trips t
JOIN trip_schedules s ON s.id = t.schedule_id JOIN buses b ON b.id = s.bus_id
WHERE b.plate_number = ? AND s.departure_time = ?::time`, NormalizePlate(closed.Plate), departureClock(closed.Departure)).Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 15 {
		t.Fatalf("closed slot trips = %d, want 15", len(rows))
	}
	shut := 0
	for _, r := range rows {
		wantShut := clock.DayNumber(r.ServiceDate)%7 == 0
		if r.BookingOpen == wantShut {
			t.Errorf("%s: booking_open = %v, want %v", r.ServiceDate.Format("2006-01-02"), r.BookingOpen, !wantShut)
		}
		if wantShut {
			shut++
		}
	}
	if shut == 0 {
		t.Error("window holds no DayNumber%7 == 0 day; pick another date")
	}
	if c := e.count(t, "trips WHERE NOT booking_open"); c != shut {
		t.Errorf("closed trips = %d, want %d", c, shut)
	}
	if c := e.count(t, "trips WHERE NOT booking_open AND schedule_override"); c != shut {
		t.Errorf("closed trips with schedule_override = %d, want %d", c, shut)
	}
}

func TestSeed_SecondRun_IsNoop(t *testing.T) {
	e := newSeedEnv(t)
	in := SeedInput{Now: bangkok(2, 0, 0), Days: 14}
	if _, err := e.uc.SeedCatalogue(t.Context(), in); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	got, err := e.uc.SeedCatalogue(t.Context(), in)
	if err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if got != (SeedResult{}) {
		t.Fatalf("result = %+v, want zero", got)
	}
	for table, n := range map[string]int{"stations": 11, "routes": 20, "buses": 35, "trip_schedules": seedSlotCount,
		"trips": seedTrips, "bus_seats": 1160} {
		if c := e.count(t, table); c != n {
			t.Errorf("%s = %d, want %d", table, c, n)
		}
	}
}

func (e *seedEnv) insertBus(t *testing.T, plate string) *models.Bus {
	t.Helper()
	seats, err := seatlayout.Generate(enums.Layout21, 8)
	if err != nil {
		t.Fatal(err)
	}
	b := &models.Bus{
		PublicID: id.New(), PlateNumber: plate, BusType: enums.BusTypeVIP,
		LayoutTemplate: enums.Layout21, RowCount: 8, Status: enums.CatalogueStatusActive,
	}
	if err := e.buses.CreateWithSeats(t.Context(), b, seats); err != nil {
		t.Fatalf("pre-create bus: %v", err)
	}
	return b
}

// A bus still under its old non-fixed-route plate is renamed in place.
func TestSeed_RenamesVIPPlates(t *testing.T) {
	e := newSeedEnv(t)
	old := e.insertBus(t, "30-3001 กรุงเทพมหานคร")
	got, err := e.uc.SeedCatalogue(t.Context(), SeedInput{Now: bangkok(2, 0, 0), Days: 2})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if got.BusesRenamed != 1 || got.BusesCreated != 34 {
		t.Fatalf("renamed=%d created=%d, want 1 and 34", got.BusesRenamed, got.BusesCreated)
	}
	var plate string
	if err := e.db.Raw("SELECT plate_number FROM buses WHERE id = ?", old.ID).Scan(&plate).Error; err != nil {
		t.Fatal(err)
	}
	if plate != "11-1101 กรุงเทพมหานคร" {
		t.Fatalf("plate = %q, want 11-1101 กรุงเทพมหานคร", plate)
	}
	if c := e.count(t, "buses"); c != 35 {
		t.Errorf("buses = %d, want 35", c)
	}
	got, err = e.uc.SeedCatalogue(t.Context(), SeedInput{Now: bangkok(2, 0, 0), Days: 2})
	if err != nil || got != (SeedResult{}) {
		t.Fatalf("second seed = %+v, %v; want zero", got, err)
	}
}

// unlinkTrips turns every generated trip into an old one with no slot, and
// returns how many there were.
func (e *seedEnv) unlinkTrips(t *testing.T) int {
	t.Helper()
	res := e.db.Exec("UPDATE trips SET schedule_id = NULL, service_date = NULL")
	if res.Error != nil {
		t.Fatal(res.Error)
	}
	return int(res.RowsAffected)
}

// Old trips that equal a slot occurrence are linked, not duplicated; one that
// does not stays unlinked and leaves its slot day empty.
func TestSeed_AdoptsMatchingTrips(t *testing.T) {
	e := newSeedEnv(t)
	in := SeedInput{Now: bangkok(2, 0, 0), Days: 2}
	first, err := e.uc.SeedCatalogue(t.Context(), in)
	if err != nil {
		t.Fatalf("first seed: %v", err)
	}
	total := first.TripsCreated // 3 days of every slot
	var moved string
	if err := e.db.Raw(`UPDATE trips SET departure_at = departure_at + interval '30 minutes',
arrival_at = arrival_at + interval '30 minutes'
WHERE id = (SELECT min(id) FROM trips) RETURNING public_id`).Scan(&moved).Error; err != nil {
		t.Fatal(err)
	}
	if n := e.unlinkTrips(t); n != total {
		t.Fatalf("unlinked %d, want %d", n, total)
	}

	got, err := e.uc.SeedCatalogue(t.Context(), in)
	if err != nil {
		t.Fatalf("second seed: %v", err)
	}
	want := SeedResult{TripsAdopted: total - 1, TripsSkipped: 1}
	if got != want {
		t.Fatalf("result = %+v, want %+v", got, want)
	}
	if c := e.count(t, "trips"); c != total {
		t.Errorf("trips = %d, want %d (no duplicates)", c, total)
	}
	var linked bool
	e.db.Raw("SELECT schedule_id IS NOT NULL AND service_date IS NOT NULL FROM trips WHERE public_id = ?", moved).Scan(&linked)
	if linked {
		t.Error("trip that matches no occurrence was adopted")
	}
	if c := e.count(t, "trips WHERE schedule_id IS NULL"); c != 1 {
		t.Errorf("unlinked trips = %d, want 1", c)
	}
	// The adopted trips keep the closed flag the first run gave them.
	if got, err := e.uc.SeedCatalogue(t.Context(), in); err != nil || got.TripsAdopted != 0 || got.TripsCreated != 0 {
		t.Fatalf("third seed = %+v, %v; want nothing created or adopted", got, err)
	}
}

// Adoption spans the worker's whole generation window, not just --days: an
// old unlinked trip on today+10 is adopted by a --days 2 run, so the worker
// does not later report that day as bus_busy or duplicate it.
func TestSeed_AdoptsBeyondDaysWindow(t *testing.T) {
	e := newSeedEnv(t)
	now := bangkok(2, 0, 0)
	if _, err := e.uc.SeedCatalogue(t.Context(), SeedInput{Now: now, Days: repository.ScheduleHorizonDays}); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	total := e.count(t, "trips")
	if n := e.unlinkTrips(t); n != total {
		t.Fatalf("unlinked %d, want %d", n, total)
	}

	got, err := e.uc.SeedCatalogue(t.Context(), SeedInput{Now: now, Days: 2})
	if err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if got.TripsAdopted != total || got.TripsCreated != 0 {
		t.Fatalf("result = %+v, want %d adopted and none created", got, total)
	}
	day10 := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	var linked int
	e.db.Raw("SELECT count(*) FROM trips WHERE service_date = ? AND schedule_id IS NOT NULL", day10).Scan(&linked)
	if linked != seedSlotCount {
		t.Errorf("linked trips on today+10 = %d, want %d", linked, seedSlotCount)
	}
	if c := e.count(t, "trips WHERE schedule_id IS NULL"); c != 0 {
		t.Errorf("unlinked trips = %d, want 0", c)
	}

	var ids []uint
	e.db.Raw("SELECT id FROM trip_schedules").Scan(&ids)
	for _, id := range ids {
		res, err := e.gen.GenerateSchedule(t.Context(), id, now, repository.ScheduleHorizonDays)
		if err != nil || res.Created != 0 {
			t.Fatalf("generate %d = %+v, %v; want nothing created", id, res, err)
		}
	}
	if c := e.count(t, "trips"); c != total {
		t.Errorf("trips = %d, want %d (no duplicates)", c, total)
	}
}

// An old trip that overlaps a slot occurrence is skipped (a gap), and the
// seed still succeeds and fills the other days.
func TestSeed_OverlapDoesNotAbort(t *testing.T) {
	e := newSeedEnv(t)
	ctx := t.Context()
	if _, err := e.uc.SeedCatalogue(ctx, SeedInput{Now: bangkok(2, 0, 0), Days: 0}); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	// Replace one generated trip by an old one an hour later on the same bus.
	var old models.Trip
	if err := e.db.Raw("SELECT * FROM trips ORDER BY id LIMIT 1").Scan(&old).Error; err != nil {
		t.Fatal(err)
	}
	if err := e.db.Exec("DELETE FROM trips WHERE id = ?", old.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := e.trips.Create(ctx, &models.Trip{
		PublicID: id.New(), RouteID: old.RouteID, BusID: old.BusID,
		DepartureAt: old.DepartureAt.Add(time.Hour), ArrivalAt: old.ArrivalAt.Add(time.Hour),
		Price: old.Price, Status: enums.TripStatusScheduled, BookingOpen: true,
	}); err != nil {
		t.Fatalf("pre-create old trip: %v", err)
	}

	got, err := e.uc.SeedCatalogue(ctx, SeedInput{Now: bangkok(2, 0, 0), Days: 1})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if want := (SeedResult{TripsCreated: seedSlotCount, TripsSkipped: 1}); got != want {
		t.Fatalf("result = %+v, want %+v", got, want)
	}
}

// earlierFixtures restores, for the test, the fixture set seeded before
// several stations per province and before names dropped the city: 8 stations
// under their old names, 7 pairs, 17 services and 27 buses.
func earlierFixtures(t *testing.T) (restore func()) {
	t.Helper()
	stations, pairs, services, buses := seed.Stations, seed.RoutePairs, seed.Services, seed.Buses
	restore = func() { seed.Stations, seed.RoutePairs, seed.Services, seed.Buses = stations, pairs, services, buses }
	t.Cleanup(restore)

	oldEN := map[string]string{
		"bkk-mochit2": "Bangkok (Mo Chit 2)", "cnx-arcade": "Chiang Mai (Arcade)", "kkc-t3": "Khon Kaen (Terminal 3)",
		"hkt-t2": "Phuket (Terminal 2)", "pattaya": "Pattaya", "cei-t2": "Chiang Rai (Terminal 2)",
		"phayao": "Phayao", "kor-t2": "Nakhon Ratchasima (Terminal 2)",
	}
	var oldStations []seed.StationFixture
	for _, f := range stations {
		en, ok := oldEN[f.Key]
		if !ok {
			continue
		}
		if len(f.FormerTH) > 0 {
			f.NameTH = f.FormerTH[0]
		}
		f.NameEN, f.FormerTH = en, nil
		oldStations = append(oldStations, f)
	}
	oldServices := services[:17]
	used := map[string]bool{}
	for _, s := range oldServices {
		for _, p := range s.Buses {
			used[p] = true
		}
	}
	var oldBuses []seed.BusFixture
	for _, b := range buses {
		if used[b.Plate] || !b.Active {
			oldBuses = append(oldBuses, b)
		}
	}
	if len(oldStations) != 8 || len(oldBuses) != 27 {
		t.Fatalf("earlier fixtures: %d stations, %d buses", len(oldStations), len(oldBuses))
	}
	seed.Stations, seed.RoutePairs, seed.Services, seed.Buses = oldStations, pairs[:7], oldServices, oldBuses
	return restore
}

func (e *seedEnv) stationsByPublicID(t *testing.T) map[string][3]string {
	t.Helper()
	var rows []models.Station
	if err := e.db.Raw("SELECT * FROM stations").Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	out := map[string][3]string{}
	for _, r := range rows {
		en := ""
		if r.NameEN != nil {
			en = *r.NameEN
		}
		out[r.PublicID] = [3]string{r.Province, r.NameTH, en}
	}
	return out
}

// A DB seeded with the earlier fixtures keeps its station rows and public IDs:
// old names are renamed in place, and only the new rows are added.
func TestSeed_UpgradeFromEarlierFixtures_RenamesInPlaceAndAddsNewRows(t *testing.T) {
	e := newSeedEnv(t)
	restore := earlierFixtures(t)
	in := SeedInput{Now: bangkok(2, 0, 0), Days: 14}
	got, err := e.uc.SeedCatalogue(t.Context(), in)
	if err != nil {
		t.Fatalf("old seed: %v", err)
	}
	if want := (SeedResult{StationsCreated: 8, RoutesCreated: 14, BusesCreated: 27, SchedulesCreated: 34, TripsCreated: 510}); got != want {
		t.Fatalf("old result = %+v, want %+v", got, want)
	}
	before := e.stationsByPublicID(t)

	restore()
	got, err = e.uc.SeedCatalogue(t.Context(), in)
	if err != nil {
		t.Fatalf("new seed: %v", err)
	}
	want := SeedResult{StationsCreated: 3, StationsRenamed: 7, RoutesCreated: 6, BusesCreated: 8, SchedulesCreated: 12, TripsCreated: 180}
	if got != want {
		t.Fatalf("upgrade result = %+v, want %+v", got, want)
	}
	after := e.stationsByPublicID(t)
	if len(after) != 11 {
		t.Fatalf("stations = %d, want 11", len(after))
	}
	fixtures := map[[2]string]seed.StationFixture{}
	for _, f := range seed.Stations {
		fixtures[[2]string{f.Province, f.NameTH}] = f
	}
	for pid, old := range before {
		now, ok := after[pid]
		if !ok {
			t.Fatalf("station %s (%s) lost its public ID", pid, old[1])
		}
		f, ok := fixtures[[2]string{now[0], now[1]}]
		if !ok || now[2] != f.NameEN {
			t.Errorf("station %s: %v -> %v, want the current fixture names", pid, old, now)
		}
	}

	got, err = e.uc.SeedCatalogue(t.Context(), in)
	if err != nil {
		t.Fatalf("third seed: %v", err)
	}
	if got != (SeedResult{}) {
		t.Fatalf("third result = %+v, want zero", got)
	}
	for table, n := range map[string]int{"stations": 11, "routes": 20, "buses": 35, "trips": seedTrips, "bus_seats": 1160} {
		if c := e.count(t, table); c != n {
			t.Errorf("%s = %d, want %d", table, c, n)
		}
	}
}

// A row already under its current name_th gets a changed name_en refreshed.
func TestSeed_SecondRun_RefreshesChangedNameEN(t *testing.T) {
	e := newSeedEnv(t)
	in := SeedInput{Now: bangkok(2, 0, 0), Days: 14}
	if _, err := e.uc.SeedCatalogue(t.Context(), in); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	if err := e.db.Exec("UPDATE stations SET name_en = 'Southern Bus Terminal (Sai Tai Mai)' WHERE name_th = 'สายใต้ใหม่'").Error; err != nil {
		t.Fatal(err)
	}
	got, err := e.uc.SeedCatalogue(t.Context(), in)
	if err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if want := (SeedResult{StationsRenamed: 1}); got != want {
		t.Fatalf("result = %+v, want %+v", got, want)
	}
	var en string
	e.db.Raw("SELECT name_en FROM stations WHERE name_th = 'สายใต้ใหม่'").Scan(&en)
	if en != "Sai Tai Mai" {
		t.Fatalf("name_en = %q, want Sai Tai Mai", en)
	}
}

func TestSeed_NextDay_TopsUp(t *testing.T) {
	e := newSeedEnv(t)
	if _, err := e.uc.SeedCatalogue(t.Context(), SeedInput{Now: bangkok(2, 0, 0), Days: 14}); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	got, err := e.uc.SeedCatalogue(t.Context(), SeedInput{Now: bangkok(3, 0, 0), Days: 14})
	if err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if got.TripsCreated != seedSlotCount || got.TripsSkipped != 0 {
		t.Fatalf("created=%d skipped=%d, want %d and 0", got.TripsCreated, got.TripsSkipped, seedSlotCount)
	}
}

func TestSeed_KeepsExistingRows(t *testing.T) {
	e := newSeedEnv(t)
	ctx := t.Context()
	if err := e.stations.Create(ctx, &models.Station{
		PublicID: id.New(), NameTH: "พัทยา ", Province: "ชลบุรี", Address: "OLD", Status: enums.CatalogueStatusActive,
	}); err != nil {
		t.Fatalf("pre-create station: %v", err)
	}
	plate := NormalizePlate(seed.Buses[0].Plate)
	seats, err := seatlayout.Generate(enums.Layout22, 5)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.buses.CreateWithSeats(ctx, &models.Bus{
		PublicID: id.New(), PlateNumber: plate, BusType: enums.BusTypeStandard,
		LayoutTemplate: enums.Layout22, RowCount: 5, Status: enums.CatalogueStatusActive,
	}, seats); err != nil {
		t.Fatalf("pre-create bus: %v", err)
	}

	got, err := e.uc.SeedCatalogue(ctx, SeedInput{Now: bangkok(2, 0, 0), Days: 14})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if got.StationsCreated != 10 || got.SchedulesCreated != seedSlotCount {
		t.Errorf("StationsCreated = %d, want 10", got.StationsCreated)
	}
	var address string
	e.db.Raw("SELECT address FROM stations WHERE lower(btrim(name_th)) = 'พัทยา'").Scan(&address)
	if address != "OLD" {
		t.Errorf("address = %q, want OLD", address)
	}
	var capacity, tripCount int
	e.db.Raw("SELECT capacity FROM buses WHERE plate_number = ?", plate).Scan(&capacity)
	e.db.Raw("SELECT count(*) FROM trips t JOIN buses b ON b.id = t.bus_id WHERE b.plate_number = ?", plate).Scan(&tripCount)
	if capacity != 20 {
		t.Errorf("capacity = %d, want 20", capacity)
	}
	if tripCount == 0 {
		t.Error("existing bus got no planned trips")
	}
}

// The catalogue transaction is all-or-nothing: a slot that cannot be written
// (its bus is unknown, so bus_id is 0) rolls back the stations, routes and
// buses written before it, and no trip is generated.
func TestSeed_FailureRollsBackCatalogue(t *testing.T) {
	e := newSeedEnv(t)
	services := seed.Services
	t.Cleanup(func() { seed.Services = services })
	broken := append([]seed.Service(nil), services...)
	last := broken[len(broken)-1]
	last.Buses = []string{"99-9999 ไม่มีรถคันนี้"}
	broken[len(broken)-1] = last
	seed.Services = broken

	if _, err := e.uc.SeedCatalogue(t.Context(), SeedInput{Now: bangkok(2, 0, 0), Days: 2}); err == nil {
		t.Fatal("seed succeeded with an unknown bus")
	}
	for _, table := range []string{"stations", "routes", "buses", "trip_schedules", "trips"} {
		if c := e.count(t, table); c != 0 {
			t.Errorf("%s = %d, want 0", table, c)
		}
	}
}

func TestSeed_DaysOutOfRange(t *testing.T) {
	e := newSeedEnv(t)
	_, err := e.uc.SeedCatalogue(t.Context(), SeedInput{Now: bangkok(2, 0, 0), Days: 61})
	if !errors.Is(err, seed.ErrDaysOutOfRange) {
		t.Fatalf("err = %v, want ErrDaysOutOfRange", err)
	}
	for _, table := range []string{"stations", "routes", "buses", "trips"} {
		if c := e.count(t, table); c != 0 {
			t.Errorf("%s = %d, want 0", table, c)
		}
	}
}

func (e *seedEnv) busImageCounts(t *testing.T) map[string]int {
	t.Helper()
	var rows []struct {
		Plate string
		N     int
	}
	if err := e.db.Raw(`SELECT b.plate_number AS plate, count(*) AS n FROM bus_images i
JOIN buses b ON b.id = i.bus_id GROUP BY b.plate_number`).Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	out := map[string]int{}
	for _, r := range rows {
		out[r.Plate] = r.N
	}
	return out
}

func TestSeed_AddsBusImagesOnce(t *testing.T) {
	e := newSeedEnv(t)
	e.store.FailAll = false
	in := SeedInput{Now: bangkok(2, 0, 0), Days: 1}
	got, err := e.uc.SeedCatalogue(t.Context(), in)
	if err != nil || got.BusImagesAdded != 9 {
		t.Fatalf("first run = %+v, %v; want 9 images", got, err)
	}
	got, err = e.uc.SeedCatalogue(t.Context(), in)
	if err != nil || got.BusImagesAdded != 0 {
		t.Fatalf("second run = %+v, %v; want 0 images", got, err)
	}
	counts := e.busImageCounts(t)
	want := map[string]int{NormalizePlate("11-1101 กรุงเทพมหานคร"): 3, NormalizePlate("11-1102 กรุงเทพมหานคร"): 3, NormalizePlate("11-1103 กรุงเทพมหานคร"): 3}
	if len(counts) != 3 {
		t.Fatalf("counts = %v, want %v", counts, want)
	}
	for p, n := range want {
		if counts[p] != n {
			t.Errorf("%s images = %d, want %d", p, counts[p], n)
		}
	}
	if len(e.store.Objects) != 9 {
		t.Errorf("objects = %d, want 9", len(e.store.Objects))
	}
	for k, o := range e.store.Objects {
		if o.Meta.ContentType != "image/png" || o.Meta.CacheControl == "" {
			t.Errorf("%s meta = %+v", k, o.Meta)
		}
	}
}

func TestSeed_KeepsAdminImages(t *testing.T) {
	e := newSeedEnv(t)
	in := SeedInput{Now: bangkok(2, 0, 0), Days: 1}
	if _, err := e.uc.SeedCatalogue(t.Context(), in); err != nil { // storage down: catalogue only
		t.Fatal(err)
	}
	bus, err := e.buses.FindByPlate(t.Context(), NormalizePlate("11-1101 กรุงเทพมหานคร"))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.images.Insert(t.Context(), &models.BusImage{BusID: bus.ID, Position: 1,
		ObjectKey: "bus-images/" + bus.PublicID + "/admin.jpg", ContentType: "image/jpeg", SizeBytes: 10}); err != nil {
		t.Fatal(err)
	}
	e.store.FailAll = false
	got, err := e.uc.SeedCatalogue(t.Context(), in)
	if err != nil || got.BusImagesAdded != 6 {
		t.Fatalf("run = %+v, %v; want 6 images", got, err)
	}
	counts := e.busImageCounts(t)
	if counts[bus.PlateNumber] != 1 {
		t.Errorf("admin bus images = %d, want 1 (untouched)", counts[bus.PlateNumber])
	}
	if len(e.store.Objects) != 6 {
		t.Errorf("objects = %d, want 6", len(e.store.Objects))
	}
}

func TestSeed_StoreDownStillSucceeds(t *testing.T) {
	e := newSeedEnv(t) // store is down
	got, err := e.uc.SeedCatalogue(t.Context(), SeedInput{Now: bangkok(2, 0, 0), Days: 1})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if got.BusesCreated != 35 || got.BusImagesAdded != 0 {
		t.Errorf("result = %+v", got)
	}
	if n := e.count(t, "bus_images"); n != 0 {
		t.Errorf("bus_images = %d, want 0", n)
	}
}

func TestSeed_EnablesShowImagesOnSeededBuses(t *testing.T) {
	e := newSeedEnv(t)
	in := SeedInput{Now: bangkok(2, 0, 0), Days: 1}
	if _, err := e.uc.SeedCatalogue(t.Context(), in); err != nil { // storage down: catalogue only
		t.Fatal(err)
	}
	// 11-1101 already has an admin image: it is skipped, its switch stays off.
	skipped, err := e.buses.FindByPlate(t.Context(), NormalizePlate("11-1101 กรุงเทพมหานคร"))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.images.Insert(t.Context(), &models.BusImage{BusID: skipped.ID, Position: 1,
		ObjectKey: "bus-images/" + skipped.PublicID + "/admin.jpg", ContentType: "image/jpeg", SizeBytes: 10}); err != nil {
		t.Fatal(err)
	}
	e.store.FailAll = false
	if _, err := e.uc.SeedCatalogue(t.Context(), in); err != nil {
		t.Fatal(err)
	}
	var on []string
	if err := e.db.Raw("SELECT plate_number FROM buses WHERE show_images ORDER BY plate_number").Scan(&on).Error; err != nil {
		t.Fatal(err)
	}
	want := []string{NormalizePlate("11-1102 กรุงเทพมหานคร"), NormalizePlate("11-1103 กรุงเทพมหานคร")}
	if !reflect.DeepEqual(on, want) {
		t.Fatalf("switch on for %v, want %v (skipped bus untouched)", on, want)
	}
}
