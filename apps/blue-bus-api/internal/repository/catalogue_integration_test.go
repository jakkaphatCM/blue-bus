//go:build integration

package repository_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func newStation(t *testing.T, db *repo.DB, nameTH string, nameEN *string) *models.Station {
	t.Helper()
	s := &models.Station{
		PublicID: id.New(),
		NameTH:   nameTH,
		NameEN:   nameEN,
		Province: "Chonburi",
		Address:  "1 Main Road",
		Status:   enums.CatalogueStatusActive,
	}
	if err := repository.NewStationRepository(db).Create(t.Context(), s); err != nil {
		t.Fatalf("create station %q: %v", nameTH, err)
	}
	return s
}

func newRoute(t *testing.T, db *repo.DB, origin, destination uint) (*models.Route, error) {
	t.Helper()
	r := &models.Route{
		PublicID:             id.New(),
		OriginStationID:      origin,
		DestinationStationID: destination,
		Status:               enums.CatalogueStatusActive,
	}
	return r, repository.NewRouteRepository(db).Create(t.Context(), r)
}

func TestStationRepo_FindByName_IgnoresCaseAndSpaces(t *testing.T) {
	db, ctx := setup(t)
	want := newStation(t, db, "พัทยา", ptr("Pattaya"))
	stations := repository.NewStationRepository(db)

	got, err := stations.FindByName(ctx, " chonburi ", " พัทยา ")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	if got.ID != want.ID {
		t.Errorf("found station %d, want %d", got.ID, want.ID)
	}
	if _, err := stations.FindByName(ctx, "Chonburi", "ระยอง"); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("missing name: err = %v, want ErrNotFound", err)
	}
	if _, err := stations.FindByName(ctx, "Rayong", "พัทยา"); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("other province: err = %v, want ErrNotFound", err)
	}
}

func TestStationRepo_Rename_KeepsRowAndRejectsClash(t *testing.T) {
	db, ctx := setup(t)
	stations := repository.NewStationRepository(db)
	s := newStation(t, db, "พัทยา (เก่า)", ptr("Pattaya (old)"))
	newStation(t, db, "บางแสน", ptr("Bang Saen"))

	if err := stations.Rename(ctx, s, "พัทยา", ptr("Pattaya")); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	got, err := stations.FindByName(ctx, "Chonburi", "พัทยา")
	if err != nil || got.ID != s.ID || got.PublicID != s.PublicID || got.NameEN == nil || *got.NameEN != "Pattaya" {
		t.Fatalf("after rename: %+v, %v", got, err)
	}
	if err := stations.Rename(ctx, s, "บางแสน", nil); !errors.Is(err, repository.ErrStationNameTaken) {
		t.Errorf("rename onto a taken name: err = %v, want ErrStationNameTaken", err)
	}
}

func TestStationRepo_DuplicateNames_ReturnErrStationNameTaken(t *testing.T) {
	db, ctx := setup(t)
	stations := repository.NewStationRepository(db)
	newStation(t, db, "พัทยา", ptr("Pattaya"))

	dupTH := &models.Station{PublicID: id.New(), NameTH: "พัทยา ", Province: " chonburi", Address: "a", Status: enums.CatalogueStatusActive}
	if err := stations.Create(ctx, dupTH); !errors.Is(err, repository.ErrStationNameTaken) {
		t.Errorf("duplicate name_th: err = %v, want ErrStationNameTaken", err)
	}
	dupEN := &models.Station{PublicID: id.New(), NameTH: "บางแสน", NameEN: ptr("PATTAYA"), Province: "Chonburi", Address: "a", Status: enums.CatalogueStatusActive}
	if err := stations.Create(ctx, dupEN); !errors.Is(err, repository.ErrStationNameTaken) {
		t.Errorf("duplicate name_en: err = %v, want ErrStationNameTaken", err)
	}
	otherProvince := &models.Station{PublicID: id.New(), NameTH: "พัทยา", NameEN: ptr("Pattaya"), Province: "Rayong", Address: "a", Status: enums.CatalogueStatusActive}
	if err := stations.Create(ctx, otherProvince); err != nil {
		t.Errorf("same name in another province: err = %v, want nil", err)
	}
	newStation(t, db, "ระยอง", nil)
	newStation(t, db, "จันทบุรี", nil)
}

// assertCheckViolation fails unless err is a Postgres CHECK violation (23514)
// of the named constraint.
func assertCheckViolation(t *testing.T, err error, constraint string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("err = %v, want *pgconn.PgError", err)
	}
	if pgErr.Code != "23514" || pgErr.ConstraintName != constraint {
		t.Fatalf("pg error = code %s constraint %q, want 23514 %q", pgErr.Code, pgErr.ConstraintName, constraint)
	}
}

func TestRouteRepo_SameStation_Rejected(t *testing.T) {
	db, _ := setup(t)
	a := newStation(t, db, "A", nil)
	_, err := newRoute(t, db, a.ID, a.ID)
	assertCheckViolation(t, err, "routes_distinct_stations_check")
}

func TestRouteRepo_DuplicatePair_ReturnsErrRouteExists(t *testing.T) {
	db, _ := setup(t)
	a := newStation(t, db, "A", nil)
	b := newStation(t, db, "B", nil)
	if _, err := newRoute(t, db, a.ID, b.ID); err != nil {
		t.Fatalf("A->B: %v", err)
	}
	if _, err := newRoute(t, db, a.ID, b.ID); !errors.Is(err, repository.ErrRouteExists) {
		t.Errorf("A->B twice: err = %v, want ErrRouteExists", err)
	}
	if _, err := newRoute(t, db, b.ID, a.ID); err != nil {
		t.Errorf("B->A: %v", err)
	}
}

func TestRouteRepo_FindByStations(t *testing.T) {
	db, ctx := setup(t)
	a := newStation(t, db, "A", nil)
	b := newStation(t, db, "B", nil)
	want, err := newRoute(t, db, a.ID, b.ID)
	if err != nil {
		t.Fatalf("create route: %v", err)
	}
	routes := repository.NewRouteRepository(db)
	got, err := routes.FindByStations(ctx, a.ID, b.ID)
	if err != nil {
		t.Fatalf("FindByStations: %v", err)
	}
	if got.ID != want.ID {
		t.Errorf("found route %d, want %d", got.ID, want.ID)
	}
	if _, err := routes.FindByStations(ctx, b.ID, a.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("B->A: err = %v, want ErrNotFound", err)
	}
}

func TestStation_DeleteWithRoute_Restricted(t *testing.T) {
	db, ctx := setup(t)
	a := newStation(t, db, "A", nil)
	b := newStation(t, db, "B", nil)
	if _, err := newRoute(t, db, a.ID, b.ID); err != nil {
		t.Fatalf("create route: %v", err)
	}
	err := db.Conn(ctx).Delete(a).Error
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
		t.Fatalf("delete station with route: err = %v, want SQLSTATE 23503", err)
	}
}

func newBus(plate string) *models.Bus {
	return &models.Bus{
		PublicID:       id.New(),
		PlateNumber:    plate,
		BusType:        enums.BusTypeStandard,
		LayoutTemplate: enums.Layout22,
		RowCount:       10,
		Status:         enums.CatalogueStatusActive,
	}
}

func countRows(t *testing.T, db *repo.DB, query string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := db.Raw(query, args...).Scan(&n).Error; err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func TestBusRepo_CreateWithSeats_SetsCapacityAndSeats(t *testing.T) {
	db, ctx := setup(t)
	seats, err := seatlayout.Generate(enums.Layout22, 10)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	b := newBus("10-1001 กรุงเทพมหานคร")
	if err := repository.NewBusRepository(db).CreateWithSeats(ctx, b, seats); err != nil {
		t.Fatalf("CreateWithSeats: %v", err)
	}
	if b.Capacity != 40 {
		t.Errorf("Capacity = %d, want 40", b.Capacity)
	}
	if n := countRows(t, db, "SELECT count(*) FROM bus_seats WHERE bus_id = ?", b.ID); n != 40 {
		t.Errorf("bus_seats count = %d, want 40", n)
	}
	var seat models.BusSeat
	if err := db.Where("bus_id = ? AND seat_no = ?", b.ID, "10D").First(&seat).Error; err != nil {
		t.Fatalf("seat 10D: %v", err)
	}
	if seat.RowNo != 10 || seat.ColNo != 3 {
		t.Errorf("10D = row %d col %d, want row 10 col 3", seat.RowNo, seat.ColNo)
	}
	var capacity int
	if err := db.Raw("SELECT capacity FROM buses WHERE id = ?", b.ID).Scan(&capacity).Error; err != nil || capacity != 40 {
		t.Errorf("stored capacity = %d (err %v), want 40", capacity, err)
	}
}

func TestBusRepo_DuplicatePlate_ReturnsErrPlateTaken(t *testing.T) {
	db, ctx := setup(t)
	buses := repository.NewBusRepository(db)
	seats, _ := seatlayout.Generate(enums.Layout22, 2)
	if err := buses.CreateWithSeats(ctx, newBus("10-1001"), seats); err != nil {
		t.Fatalf("first: %v", err)
	}
	if err := buses.CreateWithSeats(ctx, newBus("10-1001"), seats); !errors.Is(err, repository.ErrPlateTaken) {
		t.Errorf("duplicate plate: err = %v, want ErrPlateTaken", err)
	}
}

func TestBusRepo_UnnormalizedPlate_Rejected(t *testing.T) {
	db, ctx := setup(t)
	seats, _ := seatlayout.Generate(enums.Layout22, 2)
	err := repository.NewBusRepository(db).CreateWithSeats(ctx, newBus("10-1001  กรุงเทพมหานคร"), seats)
	assertCheckViolation(t, err, "buses_plate_number_normalized_check")
	if n := countRows(t, db, "SELECT count(*) FROM buses"); n != 0 {
		t.Errorf("buses = %d, want 0", n)
	}
	if n := countRows(t, db, "SELECT count(*) FROM bus_seats"); n != 0 {
		t.Errorf("bus_seats = %d, want 0", n)
	}
}

func TestBusRepo_EmptySeats_ReturnsErrNoSeats(t *testing.T) {
	db, ctx := setup(t)
	err := repository.NewBusRepository(db).CreateWithSeats(ctx, newBus("10-1001"), nil)
	if !errors.Is(err, repository.ErrNoSeats) {
		t.Fatalf("err = %v, want ErrNoSeats", err)
	}
	if n := countRows(t, db, "SELECT count(*) FROM buses"); n != 0 {
		t.Errorf("buses = %d, want 0", n)
	}
}

func TestBusRepo_InsertFailsMidway_RollsBackBus(t *testing.T) {
	db, ctx := setup(t)
	buses := repository.NewBusRepository(db)
	seats := []seatlayout.Seat{{SeatNo: "1A", Row: 1, Col: 0}, {SeatNo: "1A", Row: 1, Col: 1}}
	if err := buses.CreateWithSeats(ctx, newBus("10-1001"), seats); err == nil {
		t.Fatal("duplicate seat_no was accepted")
	}
	if _, err := buses.FindByPlate(ctx, "10-1001"); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("FindByPlate after rollback: err = %v, want ErrNotFound", err)
	}
}

func TestBusRepo_DeleteBus_CascadesSeats(t *testing.T) {
	db, ctx := setup(t)
	seats, _ := seatlayout.Generate(enums.Layout21, 3)
	b := newBus("10-1001")
	if err := repository.NewBusRepository(db).CreateWithSeats(ctx, b, seats); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := db.Conn(ctx).Delete(b).Error; err != nil {
		t.Fatalf("delete bus: %v", err)
	}
	if n := countRows(t, db, "SELECT count(*) FROM bus_seats WHERE bus_id = ?", b.ID); n != 0 {
		t.Errorf("bus_seats after delete = %d, want 0", n)
	}
}

// tripFixture creates two stations, a route and n buses (plates 10-2001...).
type tripFixture struct {
	route *models.Route
	buses []*models.Bus
}

func newTripFixture(t *testing.T, db *repo.DB, nBuses int) tripFixture {
	t.Helper()
	a := newStation(t, db, "A", nil)
	b := newStation(t, db, "B", nil)
	route, err := newRoute(t, db, a.ID, b.ID)
	if err != nil {
		t.Fatalf("create route: %v", err)
	}
	f := tripFixture{route: route}
	for i := range nBuses {
		seats, _ := seatlayout.Generate(enums.Layout21, 3)
		bus := newBus("10-200" + string(rune('1'+i)))
		if err := repository.NewBusRepository(db).CreateWithSeats(t.Context(), bus, seats); err != nil {
			t.Fatalf("create bus: %v", err)
		}
		f.buses = append(f.buses, bus)
	}
	return f
}

var tripDay = time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)

func at(h int) time.Time { return tripDay.Add(time.Duration(h) * time.Hour) }

func (f tripFixture) trip(bus *models.Bus, dep, arr time.Time) *models.Trip {
	return &models.Trip{
		PublicID:    id.New(),
		RouteID:     f.route.ID,
		BusID:       bus.ID,
		DepartureAt: dep,
		ArrivalAt:   arr,
		Price:       decimal.RequireFromString("650.00"),
		Status:      enums.TripStatusScheduled,
		BookingOpen: true,
	}
}

func TestTripRepo_Overlap_ReturnsErrTripBusOverlap(t *testing.T) {
	db, ctx := setup(t)
	f := newTripFixture(t, db, 1)
	trips := repository.NewTripRepository(db)
	if err := trips.Create(ctx, f.trip(f.buses[0], at(8), at(18))); err != nil {
		t.Fatalf("first trip: %v", err)
	}
	if err := trips.Create(ctx, f.trip(f.buses[0], at(17), at(20))); !errors.Is(err, repository.ErrTripBusOverlap) {
		t.Fatalf("overlapping trip: err = %v, want ErrTripBusOverlap", err)
	}
}

func TestTripRepo_BackToBack_Allowed(t *testing.T) {
	db, ctx := setup(t)
	f := newTripFixture(t, db, 1)
	trips := repository.NewTripRepository(db)
	if err := trips.Create(ctx, f.trip(f.buses[0], at(8), at(18))); err != nil {
		t.Fatalf("first trip: %v", err)
	}
	if err := trips.Create(ctx, f.trip(f.buses[0], at(18), at(20))); err != nil {
		t.Fatalf("back-to-back trip: %v", err)
	}
}

func TestTripRepo_CancelledDoesNotBlock(t *testing.T) {
	db, ctx := setup(t)
	f := newTripFixture(t, db, 1)
	trips := repository.NewTripRepository(db)
	cancelled := f.trip(f.buses[0], at(8), at(18))
	cancelled.Status = enums.TripStatusCancelled
	if err := trips.Create(ctx, cancelled); err != nil {
		t.Fatalf("cancelled trip: %v", err)
	}
	if err := trips.Create(ctx, f.trip(f.buses[0], at(9), at(10))); err != nil {
		t.Fatalf("trip over cancelled one: %v", err)
	}
}

func TestTripRepo_OtherBusSameTime_Allowed(t *testing.T) {
	db, ctx := setup(t)
	f := newTripFixture(t, db, 2)
	trips := repository.NewTripRepository(db)
	if err := trips.Create(ctx, f.trip(f.buses[0], at(8), at(18))); err != nil {
		t.Fatalf("first trip: %v", err)
	}
	if err := trips.Create(ctx, f.trip(f.buses[1], at(8), at(18))); err != nil {
		t.Fatalf("other bus: %v", err)
	}
}

func TestTripRepo_PriceAndTimeChecks(t *testing.T) {
	db, ctx := setup(t)
	f := newTripFixture(t, db, 1)
	trips := repository.NewTripRepository(db)

	free := f.trip(f.buses[0], at(8), at(18))
	free.Price = decimal.Zero
	assertCheckViolation(t, trips.Create(ctx, free), "trips_price_check")
	instant := f.trip(f.buses[0], at(8), at(8))
	assertCheckViolation(t, trips.Create(ctx, instant), "trips_arrival_after_departure_check")
}

func TestTripRepo_PriceRoundTrip(t *testing.T) {
	db, ctx := setup(t)
	f := newTripFixture(t, db, 1)
	tr := f.trip(f.buses[0], at(8), at(18))
	tr.Price = decimal.RequireFromString("1050.00")
	if err := repository.NewTripRepository(db).Create(ctx, tr); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := repo.New[models.Trip](db).FindByID(ctx, tr.ID)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if !got.Price.Equal(tr.Price) || got.Price.StringFixed(2) != "1050.00" || got.Price.Exponent() != -2 {
		t.Errorf("price = %s (exponent %d), want 1050.00 (exponent -2)", got.Price.StringFixed(2), got.Price.Exponent())
	}
}

func TestTripRepo_BookingOpenFalsePersists(t *testing.T) {
	db, ctx := setup(t)
	f := newTripFixture(t, db, 1)
	tr := f.trip(f.buses[0], at(8), at(18))
	tr.BookingOpen = false
	if err := repository.NewTripRepository(db).Create(ctx, tr); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := repo.New[models.Trip](db).FindByID(ctx, tr.ID)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got.BookingOpen {
		t.Error("booking_open = true, want false")
	}
}

func TestTripRepo_ExistsForBusAt(t *testing.T) {
	db, ctx := setup(t)
	f := newTripFixture(t, db, 2)
	trips := repository.NewTripRepository(db)
	if err := trips.Create(ctx, f.trip(f.buses[0], at(8), at(18))); err != nil {
		t.Fatalf("create: %v", err)
	}
	cases := []struct {
		name string
		bus  uint
		dep  time.Time
		want bool
	}{
		{"exact", f.buses[0].ID, at(8), true},
		{"other bus", f.buses[1].ID, at(8), false},
		{"other minute", f.buses[0].ID, at(8).Add(time.Minute), false},
	}
	for _, c := range cases {
		got, err := trips.ExistsForBusAt(ctx, c.bus, c.dep)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestBookableTrips(t *testing.T) {
	db, ctx := setup(t)
	f := newTripFixture(t, db, 8)
	trips := repository.NewTripRepository(db)
	now := at(12)

	mk := func(i int, dep time.Time, mut func(*models.Trip)) *models.Trip {
		tr := f.trip(f.buses[i], dep, dep.Add(2*time.Hour))
		if mut != nil {
			mut(tr)
		}
		if err := trips.Create(ctx, tr); err != nil {
			t.Fatalf("create trip %d: %v", i, err)
		}
		return tr
	}
	want := mk(0, at(14), nil)
	mk(1, now.Add(repository.BookingCutoff), nil) // exactly at the cutoff: closed
	included := mk(6, now.Add(16*time.Minute), nil)
	mk(2, at(14), func(tr *models.Trip) { tr.BookingOpen = false })
	mk(3, at(14), func(tr *models.Trip) { tr.Status = enums.TripStatusDeparted })
	mk(4, at(14), func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })
	mk(5, at(9), nil)

	got, err := repo.New[models.Trip](db).Find(ctx, repository.BookableTrips(now))
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	ids := map[uint]bool{}
	for _, g := range got {
		ids[g.ID] = true
	}
	if len(got) != 2 || !ids[want.ID] || !ids[included.ID] {
		t.Fatalf("bookable = %+v, want trips %d and %d", got, want.ID, included.ID)
	}
}

func TestBookableTrips_QualifiedColumnsWorkWithJoins(t *testing.T) {
	db, ctx := setup(t)
	f := newTripFixture(t, db, 1)
	now := at(12)
	want := f.trip(f.buses[0], at(14), at(16))
	if err := repository.NewTripRepository(db).Create(ctx, want); err != nil {
		t.Fatalf("create trip: %v", err)
	}

	var got []models.Trip
	err := db.Conn(ctx).Model(&models.Trip{}).
		Joins("JOIN routes ON routes.id = trips.route_id").
		Scopes(repository.BookableTrips(now)).
		Find(&got).Error
	if err != nil {
		t.Fatalf("bookable scope joined with routes: %v", err)
	}
	if len(got) != 1 || got[0].ID != want.ID {
		t.Fatalf("bookable = %+v, want only trip %d", got, want.ID)
	}
}

func TestBus_DeleteWithTrip_Restricted(t *testing.T) {
	db, ctx := setup(t)
	f := newTripFixture(t, db, 1)
	if err := repository.NewTripRepository(db).Create(ctx, f.trip(f.buses[0], at(8), at(18))); err != nil {
		t.Fatalf("create trip: %v", err)
	}
	err := db.Conn(ctx).Delete(f.buses[0]).Error
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
		t.Fatalf("delete bus with trip: err = %v, want SQLSTATE 23503", err)
	}
}
