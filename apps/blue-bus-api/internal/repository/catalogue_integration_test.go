//go:build integration

package repository_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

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

func TestStationRepo_FindByNameTH_IgnoresCaseAndSpaces(t *testing.T) {
	db, ctx := setup(t)
	want := newStation(t, db, "พัทยา", ptr("Pattaya"))

	got, err := repository.NewStationRepository(db).FindByNameTH(ctx, " พัทยา ")
	if err != nil {
		t.Fatalf("FindByNameTH: %v", err)
	}
	if got.ID != want.ID {
		t.Errorf("found station %d, want %d", got.ID, want.ID)
	}
	if _, err := repository.NewStationRepository(db).FindByNameTH(ctx, "ระยอง"); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("missing name: err = %v, want ErrNotFound", err)
	}
}

func TestStationRepo_DuplicateNames_ReturnErrStationNameTaken(t *testing.T) {
	db, ctx := setup(t)
	stations := repository.NewStationRepository(db)
	newStation(t, db, "พัทยา", ptr("Pattaya"))

	dupTH := &models.Station{PublicID: id.New(), NameTH: "พัทยา ", Province: "p", Address: "a", Status: enums.CatalogueStatusActive}
	if err := stations.Create(ctx, dupTH); !errors.Is(err, repository.ErrStationNameTaken) {
		t.Errorf("duplicate name_th: err = %v, want ErrStationNameTaken", err)
	}
	dupEN := &models.Station{PublicID: id.New(), NameTH: "บางแสน", NameEN: ptr("PATTAYA"), Province: "p", Address: "a", Status: enums.CatalogueStatusActive}
	if err := stations.Create(ctx, dupEN); !errors.Is(err, repository.ErrStationNameTaken) {
		t.Errorf("duplicate name_en: err = %v, want ErrStationNameTaken", err)
	}
	newStation(t, db, "ระยอง", nil)
	newStation(t, db, "จันทบุรี", nil)
}

func TestRouteRepo_SameStation_Rejected(t *testing.T) {
	db, _ := setup(t)
	a := newStation(t, db, "A", nil)
	if _, err := newRoute(t, db, a.ID, a.ID); err == nil {
		t.Fatal("route with origin == destination was accepted")
	}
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
	if err == nil {
		t.Fatal("unnormalized plate was accepted")
	}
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
