//go:build integration

package repository_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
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
