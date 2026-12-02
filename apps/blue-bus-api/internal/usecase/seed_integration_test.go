//go:build integration

package usecase

import (
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"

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
}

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
	e.uc = NewSeedUsecase(db, e.stations, e.routes, e.buses, e.trips)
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
	want := SeedResult{StationsCreated: 8, RoutesCreated: 14, BusesCreated: 27, TripsCreated: 510, TripsSkipped: 0}
	if got != want {
		t.Fatalf("result = %+v, want %+v", got, want)
	}
	for table, n := range map[string]int{"stations": 8, "routes": 14, "buses": 27, "trips": 510, "bus_seats": 888} {
		if c := e.count(t, table); c != n {
			t.Errorf("%s = %d, want %d", table, c, n)
		}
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
	if std != 15 || vip != 12 || capSum != 15*40+12*24 {
		t.Errorf("std=%d vip=%d capacity=%d, want 15, 12, %d", std, vip, capSum, 15*40+12*24)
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
	if want := (SeedResult{TripsSkipped: 510}); got != want {
		t.Fatalf("result = %+v, want %+v", got, want)
	}
	for table, n := range map[string]int{"stations": 8, "routes": 14, "buses": 27, "trips": 510, "bus_seats": 888} {
		if c := e.count(t, table); c != n {
			t.Errorf("%s = %d, want %d", table, c, n)
		}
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
	if got.TripsCreated != 34 || got.TripsSkipped != 476 {
		t.Fatalf("created=%d skipped=%d, want 34 and 476", got.TripsCreated, got.TripsSkipped)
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
	if got.StationsCreated != 7 {
		t.Errorf("StationsCreated = %d, want 7", got.StationsCreated)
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

func TestSeed_FailureRollsBackEverything(t *testing.T) {
	e := newSeedEnv(t)
	ctx := t.Context()
	pair := seed.RoutePairs[0]
	var ids [2]uint
	for i, name := range []string{pair.A, pair.B} {
		for _, f := range seed.Stations {
			if f.NameTH != name {
				continue
			}
			s := &models.Station{PublicID: id.New(), NameTH: f.NameTH, Province: f.Province, Address: f.Address, Status: enums.CatalogueStatusActive}
			if err := e.stations.Create(ctx, s); err != nil {
				t.Fatalf("pre-create station: %v", err)
			}
			ids[i] = s.ID
		}
	}
	route := &models.Route{PublicID: id.New(), OriginStationID: ids[0], DestinationStationID: ids[1], Status: enums.CatalogueStatusActive}
	if err := e.routes.Create(ctx, route); err != nil {
		t.Fatalf("pre-create route: %v", err)
	}
	f := seed.Buses[0]
	seats, err := seatlayout.Generate(f.Layout, f.Rows)
	if err != nil {
		t.Fatal(err)
	}
	bus := &models.Bus{
		PublicID: id.New(), PlateNumber: NormalizePlate(f.Plate), BusType: f.Type,
		LayoutTemplate: f.Layout, RowCount: f.Rows, Status: enums.CatalogueStatusActive,
	}
	if err := e.buses.CreateWithSeats(ctx, bus, seats); err != nil {
		t.Fatalf("pre-create bus: %v", err)
	}
	if err := e.trips.Create(ctx, &models.Trip{
		PublicID: id.New(), RouteID: route.ID, BusID: bus.ID,
		DepartureAt: bangkok(2, 7, 30), ArrivalAt: bangkok(2, 9, 0),
		Price: decimal.RequireFromString("100.00"), Status: enums.TripStatusScheduled, BookingOpen: true,
	}); err != nil {
		t.Fatalf("pre-create trip: %v", err)
	}

	_, err = e.uc.SeedCatalogue(ctx, SeedInput{Now: bangkok(2, 0, 0), Days: 14})
	if !errors.Is(err, repository.ErrTripBusOverlap) {
		t.Fatalf("err = %v, want ErrTripBusOverlap", err)
	}
	for table, n := range map[string]int{"stations": 2, "routes": 1, "buses": 1, "trips": 1} {
		if c := e.count(t, table); c != n {
			t.Errorf("%s = %d, want %d", table, c, n)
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
