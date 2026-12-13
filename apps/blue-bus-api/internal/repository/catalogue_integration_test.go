//go:build integration

package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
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
	if err := stations.Rename(ctx, s, "บางแสน", nil); !errors.Is(err, repository.ErrStationNameTHTaken) {
		t.Errorf("rename onto a taken name: err = %v, want ErrStationNameTHTaken", err)
	}
}

func TestStationName_TakenFieldByIndex(t *testing.T) {
	db, ctx := setup(t)
	stations := repository.NewStationRepository(db)
	newStation(t, db, "พัทยา", ptr("Pattaya"))

	dupTH := &models.Station{PublicID: id.New(), NameTH: "พัทยา ", Province: " chonburi", Address: "a", Status: enums.CatalogueStatusActive}
	if err := stations.Create(ctx, dupTH); !errors.Is(err, repository.ErrStationNameTHTaken) {
		t.Errorf("duplicate name_th: err = %v, want ErrStationNameTHTaken", err)
	}
	dupEN := &models.Station{PublicID: id.New(), NameTH: "บางแสน", NameEN: ptr(" PATTAYA"), Province: "Chonburi", Address: "a", Status: enums.CatalogueStatusActive}
	if err := stations.Create(ctx, dupEN); !errors.Is(err, repository.ErrStationNameENTaken) {
		t.Errorf("duplicate name_en: err = %v, want ErrStationNameENTaken", err)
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

func stationIDs(rows []repository.StationListRow) []uint {
	out := make([]uint, len(rows))
	for i, r := range rows {
		out[i] = r.Station.ID
	}
	return out
}

func sameIDs(got, want []uint) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func statusPtr(s enums.CatalogueStatus) *enums.CatalogueStatus { return &s }

func TestStationListAdmin(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	stations := repository.NewStationRepository(db)
	c := &models.Station{PublicID: id.New(), NameTH: "ซี", NameEN: ptr("Central Plaza"), Province: "Rayong",
		Address: "2 Beach Road", Status: enums.CatalogueStatusInactive}
	if err := stations.Create(ctx, c); err != nil {
		t.Fatal(err)
	}

	list := func(q repository.CatalogueQuery) ([]repository.StationListRow, repository.StatusCounts) {
		t.Helper()
		rows, counts, err := stations.ListAdmin(ctx, q)
		if err != nil {
			t.Fatalf("ListAdmin(%+v): %v", q, err)
		}
		return rows, counts
	}

	rows, counts := list(repository.CatalogueQuery{})
	if want := []uint{cat.StationA.ID, cat.StationB.ID, c.ID}; !sameIDs(stationIDs(rows), want) {
		t.Errorf("all = %v, want %v (province, name_th, id)", stationIDs(rows), want)
	}
	if counts != (repository.StatusCounts{Active: 2, Inactive: 1}) {
		t.Errorf("counts = %+v, want {2 1}", counts)
	}
	rows, counts = list(repository.CatalogueQuery{Status: statusPtr(enums.CatalogueStatusInactive)})
	if !sameIDs(stationIDs(rows), []uint{c.ID}) || counts != (repository.StatusCounts{Active: 2, Inactive: 1}) {
		t.Errorf("inactive = %v %+v, want [C] with counts {2 1}", stationIDs(rows), counts)
	}
	rows, counts = list(repository.CatalogueQuery{Q: "central"})
	if !sameIDs(stationIDs(rows), []uint{c.ID}) || counts != (repository.StatusCounts{Active: 0, Inactive: 1}) {
		t.Errorf("q=central = %v %+v, want [C] with counts {0 1}", stationIDs(rows), counts)
	}
	if rows, _ = list(repository.CatalogueQuery{Q: "RAYONG"}); !sameIDs(stationIDs(rows), []uint{c.ID}) {
		t.Errorf("q=RAYONG = %v, want [C]", stationIDs(rows))
	}

	// % and _ are literal, not wildcards.
	for _, q := range []string{"%", "_", "\\"} {
		if rows, _ = list(repository.CatalogueQuery{Q: q}); len(rows) != 0 {
			t.Errorf("q=%q before any name has it = %v, want none", q, stationIDs(rows))
		}
	}
	pct := &models.Station{PublicID: id.New(), NameTH: "ลด 50%", Province: "Rayong", Address: "a", Status: enums.CatalogueStatusActive}
	if err := stations.Create(ctx, pct); err != nil {
		t.Fatal(err)
	}
	if rows, _ = list(repository.CatalogueQuery{Q: "%"}); !sameIDs(stationIDs(rows), []uint{pct.ID}) {
		t.Errorf("q=%% = %v, want only %d", stationIDs(rows), pct.ID)
	}
	if rows, _ = list(repository.CatalogueQuery{Q: "_"}); len(rows) != 0 {
		t.Errorf("q=_ = %v, want none", stationIDs(rows))
	}

	activeRoutes := func() int {
		t.Helper()
		rows, _ := list(repository.CatalogueQuery{})
		for _, r := range rows {
			if r.Station.ID == cat.StationA.ID {
				return r.ActiveRouteCount
			}
		}
		t.Fatal("station A not listed")
		return 0
	}
	if n := activeRoutes(); n != 2 {
		t.Errorf("A active routes = %d, want 2", n)
	}
	mustExec(t, db, "UPDATE routes SET status = 'inactive' WHERE id = ?", cat.RouteBA.ID)
	if n := activeRoutes(); n != 1 {
		t.Errorf("A active routes after BA inactive = %d, want 1", n)
	}
}

func TestStationUsage(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	stations := repository.NewStationRepository(db)

	u, err := stations.Usage(ctx, cat.StationA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if u.AllRoutes != 2 || u.ActiveRoutes != 2 || len(u.Routes) != 2 || len(u.HomeStaff) != 0 {
		t.Fatalf("usage = %+v, want 2 routes, 2 active, no staff", u)
	}
	if u.Routes[0].Route.ID != cat.RouteAB.ID || u.Routes[1].Route.ID != cat.RouteBA.ID || u.Routes[1].Origin.NameTH != "B" {
		t.Errorf("routes = %+v, want AB then BA with stations", u.Routes)
	}

	staff := newStaff(t, db, "s@example.com", "Somchai", enums.StaffPresetChecker)
	if err := repository.NewStaffAccessRepository(db).AddHomeStation(ctx, staff.ID, cat.StationA.ID, staff.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, "UPDATE routes SET status = 'inactive' WHERE id = ?", cat.RouteAB.ID)
	u, err = stations.Usage(ctx, cat.StationA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if u.AllRoutes != 2 || u.ActiveRoutes != 1 {
		t.Errorf("after AB inactive: all %d active %d, want 2 and 1", u.AllRoutes, u.ActiveRoutes)
	}
	if len(u.HomeStaff) != 1 || u.HomeStaff[0] != (repository.StaffRef{PublicID: staff.PublicID, Name: "Somchai"}) {
		t.Errorf("home staff = %+v, want Somchai", u.HomeStaff)
	}
}

// routeUsageFixture puts on route AB an active and an inactive slot and seven
// trips around now; the upcoming ones are returned in departure, id order.
type routeUsageFixture struct {
	cat      *testsupport.Catalogue
	now      time.Time
	upcoming []*models.Trip
	active   *models.TripSchedule
}

func newRouteUsageFixture(t *testing.T) (routeUsageFixture, context.Context) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	now := time.Date(2030, 1, 10, 3, 0, 0, 0, time.UTC)
	active := cat.Schedule(t, cat.RouteAB, cat.Buses[0], "18:00", 120, []int{1, 3}, "650.00", true)
	cat.Schedule(t, cat.RouteAB, cat.Buses[1], "06:30", 120, []int{2}, "650.00", false)

	trip := func(bus int, dep time.Time, status enums.TripStatus) *models.Trip {
		return cat.Trip(t, cat.RouteAB, dep, func(tr *models.Trip) {
			tr.BusID = cat.Buses[bus].ID
			tr.Status = status
		})
	}
	day := 24 * time.Hour
	soon := trip(0, now.Add(time.Second), enums.TripStatusScheduled) // Review Focus 4
	departed := trip(0, now.Add(day), enums.TripStatusDeparted)      // early depart, still ahead
	trip(0, now.Add(2*day), enums.TripStatusCancelled)
	// A completed trip still ahead counts: an early depart can be completed
	// and then undone step by step back to scheduled.
	completed := trip(0, now.Add(3*day), enums.TripStatusCompleted)
	trip(2, now, enums.TripStatusScheduled) // departs exactly at now: not upcoming
	trip(3, now.Add(-day), enums.TripStatusScheduled)
	sameTime := trip(1, now.Add(day), enums.TripStatusScheduled)
	return routeUsageFixture{cat: cat, now: now, upcoming: []*models.Trip{soon, departed, sameTime, completed}, active: active}, ctx
}

func TestRouteListAdmin(t *testing.T) {
	f, ctx := newRouteUsageFixture(t)
	cat := f.cat
	routes := repository.NewRouteRepository(cat.DB)

	list := func(q repository.CatalogueQuery) ([]repository.RouteListRow, repository.StatusCounts) {
		t.Helper()
		rows, counts, err := routes.ListAdmin(ctx, q, f.now)
		if err != nil {
			t.Fatalf("ListAdmin(%+v): %v", q, err)
		}
		return rows, counts
	}
	rows, counts := list(repository.CatalogueQuery{})
	if len(rows) != 2 || rows[0].Route.ID != cat.RouteAB.ID || rows[1].Route.ID != cat.RouteBA.ID {
		t.Fatalf("rows = %+v, want AB, BA", rows)
	}
	if counts != (repository.StatusCounts{Active: 2}) {
		t.Errorf("counts = %+v, want {2 0}", counts)
	}
	ab, ba := rows[0], rows[1]
	if !ab.HasReverse || !ba.HasReverse {
		t.Errorf("HasReverse AB %v BA %v, want both true", ab.HasReverse, ba.HasReverse)
	}
	if ab.Origin.NameTH != "A" || ab.Destination.NameTH != "B" {
		t.Errorf("AB stations = %q -> %q", ab.Origin.NameTH, ab.Destination.NameTH)
	}
	if ab.ActiveScheduleCount != 1 || ba.ActiveScheduleCount != 0 {
		t.Errorf("active slots AB %d BA %d, want 1 and 0", ab.ActiveScheduleCount, ba.ActiveScheduleCount)
	}
	if ab.UpcomingTripCount != 4 || ba.UpcomingTripCount != 0 {
		t.Errorf("upcoming trips AB %d BA %d, want 4 and 0", ab.UpcomingTripCount, ba.UpcomingTripCount)
	}

	mustExec(t, cat.DB, "UPDATE routes SET status = 'inactive' WHERE id = ?", cat.RouteBA.ID)
	mustExec(t, cat.DB, "UPDATE stations SET name_en = 'Bang_Saen' WHERE id = ?", cat.StationB.ID)
	rows, counts = list(repository.CatalogueQuery{Status: statusPtr(enums.CatalogueStatusInactive)})
	if len(rows) != 1 || rows[0].Route.ID != cat.RouteBA.ID || counts != (repository.StatusCounts{Active: 1, Inactive: 1}) {
		t.Errorf("inactive = %+v %+v, want [BA] {1 1}", rows, counts)
	}
	// q matches either station (B is the destination of AB, the origin of BA).
	if rows, _ = list(repository.CatalogueQuery{Q: "bang_"}); len(rows) != 2 {
		t.Errorf("q=bang_ = %d rows, want 2", len(rows))
	}
	if rows, _ = list(repository.CatalogueQuery{Q: "_"}); len(rows) != 2 {
		t.Errorf("q=_ = %d rows, want 2", len(rows))
	}
	if rows, _ = list(repository.CatalogueQuery{Q: "%"}); len(rows) != 0 {
		t.Errorf("q=%% = %d rows, want 0", len(rows))
	}

	if err := routes.Delete(ctx, cat.RouteBA.ID); err != nil {
		t.Fatalf("delete BA: %v", err)
	}
	rows, _ = list(repository.CatalogueQuery{})
	if len(rows) != 1 || rows[0].HasReverse {
		t.Errorf("after BA deleted = %+v, want AB without reverse", rows)
	}
}

func TestRouteUsage(t *testing.T) {
	f, ctx := newRouteUsageFixture(t)
	cat := f.cat
	mustExec(t, cat.DB, "UPDATE trip_seats SET status = 'booked' WHERE trip_id = ? AND seat_no IN ('1A','1B')", f.upcoming[0].ID)
	mustExec(t, cat.DB, "UPDATE trip_seats SET status = 'blocked' WHERE trip_id = ? AND seat_no = '1C'", f.upcoming[0].ID)

	u, err := repository.NewRouteRepository(cat.DB).Usage(ctx, cat.RouteAB.ID, f.now)
	if err != nil {
		t.Fatal(err)
	}
	if u.AllTrips != 7 || u.AllSchedules != 2 {
		t.Errorf("all trips %d slots %d, want 7 and 2", u.AllTrips, u.AllSchedules)
	}
	want := repository.ScheduleUsageRow{PublicID: f.active.PublicID, DepartureTime: "18:00", Weekdays: f.active.Weekdays, BusPlate: cat.Buses[0].PlateNumber}
	if len(u.ActiveSchedules) != 1 || u.ActiveSchedules[0] != want {
		t.Errorf("active slots = %+v, want [%+v]", u.ActiveSchedules, want)
	}
	if len(u.UpcomingTrips) != len(f.upcoming) {
		t.Fatalf("upcoming = %+v, want %d trips", u.UpcomingTrips, len(f.upcoming))
	}
	for i, tr := range f.upcoming {
		got := u.UpcomingTrips[i]
		if got.PublicID != tr.PublicID || !got.DepartureAt.Equal(tr.DepartureAt) {
			t.Errorf("upcoming[%d] = %+v, want trip %s at %s", i, got, tr.PublicID, tr.DepartureAt)
		}
	}
	if u.UpcomingTrips[0].Booked != 2 || u.UpcomingTrips[1].Booked != 0 {
		t.Errorf("booked = %d, %d; want 2, 0", u.UpcomingTrips[0].Booked, u.UpcomingTrips[1].Booked)
	}

	empty, err := repository.NewRouteRepository(cat.DB).Usage(ctx, cat.RouteBA.ID, f.now)
	if err != nil || empty.AllTrips != 0 || empty.AllSchedules != 0 || empty.ActiveSchedules == nil || empty.UpcomingTrips == nil {
		t.Errorf("BA usage = %+v, %v; want zero counts and empty (non-nil) lists", empty, err)
	}
}

func TestRouteDelete_ReferencedIsErrReferenced(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	cat.Trip(t, cat.RouteAB, time.Date(2030, 1, 10, 3, 0, 0, 0, time.UTC))
	routes := repository.NewRouteRepository(db)
	if err := routes.Delete(ctx, cat.RouteAB.ID); !errors.Is(err, repository.ErrReferenced) {
		t.Fatalf("delete route with a trip: err = %v, want ErrReferenced", err)
	}
	if err := routes.Delete(ctx, cat.RouteBA.ID); err != nil {
		t.Fatalf("delete unused route: %v", err)
	}
	if err := routes.Delete(ctx, cat.RouteBA.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("delete again: err = %v, want ErrNotFound", err)
	}
}

func TestStationDelete_ReferencedIsErrReferenced(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	stations := repository.NewStationRepository(db)
	if err := stations.Delete(ctx, cat.StationA.ID); !errors.Is(err, repository.ErrReferenced) {
		t.Fatalf("delete station with routes: err = %v, want ErrReferenced", err)
	}
	lone := newStation(t, db, "Lone", nil)
	if err := stations.Delete(ctx, lone.ID); err != nil {
		t.Fatalf("delete unused station: %v", err)
	}
	if _, err := stations.FindByPublicID(ctx, lone.PublicID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("after delete: err = %v, want ErrNotFound", err)
	}
}

func TestStationAndRouteUpdate(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	stations := repository.NewStationRepository(db)
	routes := repository.NewRouteRepository(db)

	s := *cat.StationA
	before := s.UpdatedAt
	s.NameTH, s.NameEN, s.Province, s.Address, s.Status = "เอ", ptr("Ay"), "Rayong", "9 New Road", enums.CatalogueStatusInactive
	if err := stations.Update(ctx, &s); err != nil {
		t.Fatalf("Update station: %v", err)
	}
	got, err := stations.FindByPublicID(ctx, s.PublicID)
	if err != nil || got.NameTH != "เอ" || got.NameEN == nil || *got.NameEN != "Ay" || got.Province != "Rayong" ||
		got.Address != "9 New Road" || got.Status != enums.CatalogueStatusInactive || !got.UpdatedAt.After(before) {
		t.Fatalf("after update = %+v, %v", got, err)
	}
	s.NameEN = nil
	if err := stations.Update(ctx, &s); err != nil {
		t.Fatal(err)
	}
	if got, _ = stations.FindByPublicID(ctx, s.PublicID); got.NameEN != nil {
		t.Errorf("name_en = %v, want cleared", *got.NameEN)
	}
	s.NameTH = "B"
	s.Province = "Chonburi"
	if err := stations.Update(ctx, &s); !errors.Is(err, repository.ErrStationNameTHTaken) {
		t.Errorf("update onto B's name: err = %v, want ErrStationNameTHTaken", err)
	}

	c := newStation(t, db, "C", nil)
	r := *cat.RouteAB
	r.DestinationStationID, r.Status = c.ID, enums.CatalogueStatusInactive
	if err := routes.Update(ctx, &r); err != nil {
		t.Fatalf("Update route: %v", err)
	}
	row, err := routes.FindByID(ctx, r.ID)
	if err != nil || row.Destination.ID != c.ID || row.Route.Status != enums.CatalogueStatusInactive || !row.Route.UpdatedAt.After(cat.RouteAB.UpdatedAt) {
		t.Fatalf("route after update = %+v, %v", row, err)
	}
	r.OriginStationID, r.DestinationStationID = cat.StationB.ID, cat.StationA.ID
	if err := routes.Update(ctx, &r); !errors.Is(err, repository.ErrRouteExists) {
		t.Errorf("update onto BA's pair: err = %v, want ErrRouteExists", err)
	}
}

func TestCatalogueLocks(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	stations := repository.NewStationRepository(db)
	routes := repository.NewRouteRepository(db)

	err := db.InTx(ctx, func(ctx context.Context) error {
		s, err := stations.FindByPublicIDForUpdate(ctx, cat.StationB.PublicID)
		if err != nil || s.ID != cat.StationB.ID {
			t.Errorf("station for update = %+v, %v", s, err)
		}
		if _, err := stations.FindByPublicIDForUpdate(ctx, id.New()); !errors.Is(err, repository.ErrNotFound) {
			t.Errorf("unknown station for update: err = %v", err)
		}
		locked, err := stations.LockForShare(ctx, []uint{cat.StationB.ID, cat.StationA.ID})
		if err != nil || len(locked) != 2 || locked[0].ID != cat.StationA.ID || locked[1].ID != cat.StationB.ID {
			t.Errorf("LockForShare = %+v, %v; want A, B", locked, err)
		}
		if got, err := stations.LockForShare(ctx, nil); err != nil || len(got) != 0 {
			t.Errorf("LockForShare(nil) = %v, %v", got, err)
		}
		for name, find := range map[string]func() (*repository.RouteRow, error){
			"update":      func() (*repository.RouteRow, error) { return routes.FindByPublicIDForUpdate(ctx, cat.RouteAB.PublicID) },
			"share":       func() (*repository.RouteRow, error) { return routes.FindByPublicIDForShare(ctx, cat.RouteAB.PublicID) },
			"share by id": func() (*repository.RouteRow, error) { return routes.FindByIDForShare(ctx, cat.RouteAB.ID) },
		} {
			row, err := find()
			if err != nil || row.Route.ID != cat.RouteAB.ID || row.Origin.ID != cat.StationA.ID || row.Destination.ID != cat.StationB.ID {
				t.Errorf("route %s = %+v, %v", name, row, err)
			}
		}
		if _, err := routes.FindByPublicIDForUpdate(ctx, id.New()); !errors.Is(err, repository.ErrNotFound) {
			t.Errorf("unknown route for update: err = %v", err)
		}
		if _, err := routes.FindByIDForShare(ctx, 999999); !errors.Is(err, repository.ErrNotFound) {
			t.Errorf("unknown route for share: err = %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// The route row lock is taken on routes only.
	err = db.InTx(ctx, func(ctx context.Context) error {
		if _, err := routes.FindByIDForShare(ctx, cat.RouteAB.ID); err != nil {
			return err
		}
		var locks int64
		err := db.Raw(`SELECT count(*) FROM pg_locks l JOIN pg_class c ON c.oid = l.relation
			WHERE c.relname = 'routes' AND l.mode = 'RowShareLock'`).Scan(&locks).Error
		if err != nil || locks == 0 {
			t.Errorf("RowShareLock on routes = %d, %v; want held", locks, err)
		}
		// OF routes: the joined stations are read, not locked.
		err = db.Raw(`SELECT count(*) FROM pg_locks l JOIN pg_class c ON c.oid = l.relation
			WHERE c.relname = 'stations' AND l.mode = 'RowShareLock'`).Scan(&locks).Error
		if err != nil || locks != 0 {
			t.Errorf("RowShareLock on stations = %d, %v; want none", locks, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Thai dictionary order: a leading vowel (เ แ โ ใ ไ) is skipped when sorting,
// so เชียงราย sorts under ช after ชลบุรี and before ตาก (code point order puts
// it after every consonant).
func TestCatalogue_ThaiDictionaryOrder(t *testing.T) {
	db, ctx := setup(t)
	stations := repository.NewStationRepository(db)
	routes := repository.NewRouteRepository(db)
	mk := func(province, name string) *models.Station {
		t.Helper()
		s := &models.Station{PublicID: id.New(), NameTH: name, Province: province, Address: "a",
			Status: enums.CatalogueStatusActive}
		if err := stations.Create(ctx, s); err != nil {
			t.Fatalf("create %s %s: %v", province, name, err)
		}
		return s
	}
	cr := mk("เชียงราย", "เชียงราย")
	cb := mk("ชลบุรี", "ชลบุรี")
	bkk := mk("กรุงเทพมหานคร", "กรุงเทพ")
	tak := mk("ตาก", "ตาก")
	want := []uint{bkk.ID, cb.ID, cr.ID, tak.ID}

	rows, _, err := stations.ListAdmin(ctx, repository.CatalogueQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if got := stationIDs(rows); !sameIDs(got, want) {
		t.Errorf("ListAdmin = %v, want %v (กรุงเทพมหานคร, ชลบุรี, เชียงราย, ตาก)", got, want)
	}

	active, err := stations.ListActive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]uint, len(active))
	for i, s := range active {
		got[i] = s.ID
	}
	if !sameIDs(got, want) {
		t.Errorf("ListActive = %v, want %v", got, want)
	}

	// Routes: origin province first, then destination name.
	for _, pair := range [][2]uint{{cr.ID, cb.ID}, {cb.ID, cr.ID}, {cb.ID, bkk.ID}, {bkk.ID, cr.ID}, {bkk.ID, cb.ID}, {cb.ID, tak.ID}, {tak.ID, cb.ID}} {
		if _, err := newRoute(t, db, pair[0], pair[1]); err != nil {
			t.Fatal(err)
		}
	}
	routeOrder := func(rows []repository.RouteRow) [][2]uint {
		out := make([][2]uint, len(rows))
		for i, r := range rows {
			out[i] = [2]uint{r.Route.OriginStationID, r.Route.DestinationStationID}
		}
		return out
	}
	wantRoutes := [][2]uint{{bkk.ID, cb.ID}, {bkk.ID, cr.ID}, {cb.ID, bkk.ID}, {cb.ID, cr.ID}, {cb.ID, tak.ID},
		{cr.ID, cb.ID}, {tak.ID, cb.ID}}
	all, err := routes.ListAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := routeOrder(all); !equalPairs(got, wantRoutes) {
		t.Errorf("ListAll = %v, want %v", got, wantRoutes)
	}
	usage, err := stations.Usage(ctx, cb.ID)
	if err != nil {
		t.Fatal(err)
	}
	wantUsage := [][2]uint{{bkk.ID, cb.ID}, {cb.ID, bkk.ID}, {cb.ID, cr.ID}, {cb.ID, tak.ID}, {cr.ID, cb.ID}, {tak.ID, cb.ID}}
	if got := routeOrder(usage.Routes); !equalPairs(got, wantUsage) {
		t.Errorf("Usage routes = %v, want %v", got, wantUsage)
	}
}

func equalPairs(a, b [][2]uint) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// The timetable list and staff home stations use the same Thai dictionary
// order (ThaiCollate) as the station and route lists.
func TestThaiDictionaryOrder_SchedulesAndHomeStations(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	stations := repository.NewStationRepository(db)
	mk := func(name string) *models.Station {
		t.Helper()
		s := &models.Station{PublicID: id.New(), NameTH: name, Province: name, Address: "a",
			Status: enums.CatalogueStatusActive}
		if err := stations.Create(ctx, s); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		return s
	}
	kk, cr, tak := mk("ขอนแก่น"), mk("เชียงราย"), mk("ตาก")
	route := func(from, to *models.Station) *models.Route {
		t.Helper()
		r, err := newRoute(t, db, from.ID, to.ID)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	// Code point order would put origin เชียงราย after ตาก and destination
	// เชียงราย after ตาก.
	takKK := cat.Schedule(t, route(tak, kk), cat.Buses[0], "06:00", 60, []int{1}, "100.00", true)
	crTak := cat.Schedule(t, route(cr, tak), cat.Buses[0], "07:00", 60, []int{1}, "100.00", true)
	kkTak := cat.Schedule(t, route(kk, tak), cat.Buses[0], "08:00", 60, []int{1}, "100.00", true)
	kkCR := cat.Schedule(t, route(kk, cr), cat.Buses[0], "09:00", 60, []int{1}, "100.00", true)
	crKK := cat.Schedule(t, route(cr, kk), cat.Buses[0], "10:00", 60, []int{1}, "100.00", true)
	want := []uint{kkCR.ID, kkTak.ID, crKK.ID, crTak.ID, takKK.ID}
	mine := map[uint]bool{}
	for _, id := range want {
		mine[id] = true
	}

	all, err := repository.NewTripScheduleRepository(db).ListAll(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []uint
	for _, row := range all {
		if mine[row.Schedule.ID] {
			got = append(got, row.Schedule.ID)
		}
	}
	if !sameIDs(got, want) {
		t.Errorf("schedules ListAll = %v, want %v (ขอนแก่น→เชียงราย, ขอนแก่น→ตาก, เชียงราย→ขอนแก่น, เชียงราย→ตาก, ตาก→ขอนแก่น)", got, want)
	}

	staff := newStaff(t, db, "order@x.test", "Order", enums.StaffPresetChecker)
	access := repository.NewStaffAccessRepository(db)
	for _, s := range []*models.Station{tak, cr, kk} {
		if err := access.AddHomeStation(ctx, staff.ID, s.ID, staff.ID, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	homes, err := access.HomeStations(ctx, []uint{staff.ID})
	if err != nil {
		t.Fatal(err)
	}
	got = nil
	for _, h := range homes[staff.ID] {
		got = append(got, h.Station.ID)
	}
	if want := []uint{kk.ID, cr.ID, tak.ID}; !sameIDs(got, want) {
		t.Errorf("HomeStations = %v, want %v (ขอนแก่น, เชียงราย, ตาก)", got, want)
	}
}
