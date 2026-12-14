//go:build integration

package usecase

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// catalogueNow is 01:30 on 3 Dec in Bangkok but still 2 Dec in UTC.
var catalogueNow = time.Date(2026, 12, 2, 18, 30, 0, 0, time.UTC)

type catalogueEnv struct {
	db  *repo.DB
	cat *testsupport.Catalogue
	uc  CatalogueUsecase
}

func newCatalogueEnv(t *testing.T) *catalogueEnv {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)
	uc := NewCatalogueUsecase(
		repository.NewStationRepository(db),
		repository.NewTripRepository(db),
		repository.NewTripSeatRepository(db),
		repository.NewBusImageRepository(db),
		testsupport.NewFakeStore("http://img.test"),
		func() time.Time { return catalogueNow },
	)
	return &catalogueEnv{db: db, cat: testsupport.NewCatalogue(t, db), uc: uc}
}

// fieldCodes renders a validation error as "field:CODE" strings in order.
func fieldCodes(t *testing.T, err error) []string {
	t.Helper()
	ae := asAppError(t, err)
	if ae.Code != "VALIDATION_FAILED" || ae.Status != 400 {
		t.Fatalf("err = %v, want 400 VALIDATION_FAILED", err)
	}
	out := make([]string, len(ae.Fields))
	for i, f := range ae.Fields {
		out[i] = f.Field + ":" + f.Code
	}
	return out
}

func TestSearchTrips_MatchesRouteAndBangkokDate(t *testing.T) {
	e := newCatalogueEnv(t)
	c := e.cat
	late := c.Trip(t, c.RouteAB, bangkok(3, 23, 30))
	early := c.Trip(t, c.RouteAB, bangkok(3, 8, 0))
	c.Trip(t, c.RouteAB, bangkok(4, 0, 30)) // 3 Dec 17:30 UTC, but 4 Dec in Bangkok
	c.Trip(t, c.RouteBA, bangkok(3, 9, 0))

	got, err := e.uc.SearchTrips(t.Context(), SearchTripsInput{From: c.StationA.PublicID, To: c.StationB.PublicID, Date: "2026-12-03"})
	if err != nil {
		t.Fatalf("SearchTrips: %v", err)
	}
	if len(got) != 2 || got[0].PublicID != early.PublicID || got[1].PublicID != late.PublicID {
		t.Fatalf("results = %+v, want [%s %s]", got, early.PublicID, late.PublicID)
	}
	g := got[0]
	if g.Origin.PublicID != c.StationA.PublicID || g.Origin.NameTH != "A" || g.Destination.PublicID != c.StationB.PublicID ||
		g.Origin.Address != "1 Main Road" || g.Destination.Address != "1 Main Road" ||
		g.SeatsLeft != 40 || g.Capacity != 40 || g.Price.StringFixed(2) != "650.00" || g.BusType != enums.BusTypeStandard ||
		!g.DepartureAt.Equal(early.DepartureAt) || !g.ArrivalAt.Equal(early.ArrivalAt) {
		t.Errorf("summary = %+v", g)
	}
}

func TestSearchTrips_Validation(t *testing.T) {
	e := newCatalogueEnv(t)
	a, b := e.cat.StationA.PublicID, e.cat.StationB.PublicID
	cases := []struct {
		name string
		in   SearchTripsInput
		want []string
	}{
		{"missing from", SearchTripsInput{To: b, Date: "2026-12-03"}, []string{"from:REQUIRED"}},
		{"from == to", SearchTripsInput{From: a, To: a, Date: "2026-12-03"}, []string{"to:SAME_AS_ORIGIN"}},
		{"bad date", SearchTripsInput{From: a, To: b, Date: "2026-13-01"}, []string{"date:INVALID_VALUE"}},
		{"yesterday in Bangkok", SearchTripsInput{From: a, To: b, Date: "2026-12-02"}, []string{"date:DATE_IN_PAST"}},
		{"all missing", SearchTripsInput{}, []string{"from:REQUIRED", "to:REQUIRED", "date:REQUIRED"}},
		{"several", SearchTripsInput{From: a, To: a, Date: "03/12/2026"}, []string{"to:SAME_AS_ORIGIN", "date:INVALID_VALUE"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := e.uc.SearchTrips(t.Context(), c.in)
			if got := fieldCodes(t, err); !slices.Equal(got, c.want) {
				t.Errorf("fields = %v, want %v", got, c.want)
			}
		})
	}
}

func TestSearchTrips_UnknownOrInactiveStation(t *testing.T) {
	e := newCatalogueEnv(t)
	inactive := &models.Station{PublicID: id.New(), NameTH: "C", Province: "p", Address: "a", Status: enums.CatalogueStatusInactive}
	if err := repository.NewStationRepository(e.db).Create(t.Context(), inactive); err != nil {
		t.Fatalf("create inactive station: %v", err)
	}
	_, err := e.uc.SearchTrips(t.Context(), SearchTripsInput{From: id.New(), To: e.cat.StationB.PublicID, Date: "2026-12-03"})
	if got := fieldCodes(t, err); !slices.Equal(got, []string{"from:STATION_NOT_FOUND"}) {
		t.Errorf("unknown from: fields = %v", got)
	}
	_, err = e.uc.SearchTrips(t.Context(), SearchTripsInput{From: e.cat.StationA.PublicID, To: inactive.PublicID, Date: "2026-12-03"})
	if got := fieldCodes(t, err); !slices.Equal(got, []string{"to:STATION_NOT_FOUND"}) {
		t.Errorf("inactive to: fields = %v", got)
	}
}

func TestListStations_ActiveOnly(t *testing.T) {
	e := newCatalogueEnv(t)
	en := "Charlie"
	inactive := &models.Station{PublicID: id.New(), NameTH: "C", NameEN: &en, Province: "p", Address: "a", Status: enums.CatalogueStatusInactive}
	if err := repository.NewStationRepository(e.db).Create(t.Context(), inactive); err != nil {
		t.Fatalf("create inactive station: %v", err)
	}
	got, err := e.uc.ListStations(t.Context())
	if err != nil {
		t.Fatalf("ListStations: %v", err)
	}
	if len(got) != 2 || got[0].PublicID != e.cat.StationA.PublicID || got[1].PublicID != e.cat.StationB.PublicID {
		t.Fatalf("stations = %+v, want [A B]", got)
	}
	if got[0].NameTH != "A" || got[0].NameEN != nil || got[0].Province != "Chonburi" {
		t.Errorf("station A = %+v", got[0])
	}
}

func TestSeatMap_NotBookableStill200(t *testing.T) {
	e := newCatalogueEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, bangkok(3, 8, 0), func(tr *models.Trip) { tr.BookingOpen = false })

	got, err := e.uc.SeatMap(t.Context(), trip.PublicID)
	if err != nil {
		t.Fatalf("SeatMap: %v", err)
	}
	if got.Bookable || len(got.Seats) != 40 || got.Trip.PublicID != trip.PublicID {
		t.Fatalf("seat map = bookable %v, %d seats, trip %s; want false, 40, %s", got.Bookable, len(got.Seats), got.Trip.PublicID, trip.PublicID)
	}
	if got.Layout != enums.Layout22 || got.Rows != 10 || got.AisleAfterCol != 1 {
		t.Errorf("layout = %s rows %d aisle %d, want 2-2 rows 10 aisle 1", got.Layout, got.Rows, got.AisleAfterCol)
	}
}

func TestSeatMap_UnknownTrip(t *testing.T) {
	e := newCatalogueEnv(t)
	if _, err := e.uc.SeatMap(t.Context(), id.New()); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Fatalf("err = %v, want ErrTripNotFound", err)
	}
}

func TestSeatMap_Layout21AisleAfterCol1(t *testing.T) {
	e := newCatalogueEnv(t)
	bus21 := e.cat.Buses[3]
	trip := e.cat.Trip(t, e.cat.RouteAB, bangkok(3, 8, 0), func(tr *models.Trip) { tr.BusID = bus21.ID })
	mustExecUC(t, e.db, "UPDATE trip_seats SET status = 'booked' WHERE trip_id = ? AND seat_no = '1C'", trip.ID)

	got, err := e.uc.SeatMap(t.Context(), trip.PublicID)
	if err != nil {
		t.Fatalf("SeatMap: %v", err)
	}
	if got.Layout != enums.Layout21 || got.Rows != 8 || got.AisleAfterCol != 1 || len(got.Seats) != 24 {
		t.Fatalf("layout = %s rows %d aisle %d seats %d, want 2-1 rows 8 aisle 1 seats 24", got.Layout, got.Rows, got.AisleAfterCol, len(got.Seats))
	}
	if !got.Bookable || !got.ServerTime.Equal(catalogueNow) {
		t.Errorf("bookable %v serverTime %v, want true %v", got.Bookable, got.ServerTime, catalogueNow)
	}
	if s := got.Seats[2]; s.SeatNo != "1C" || s.RowNo != 1 || s.ColNo != 2 || s.State != enums.SeatStateBooked {
		t.Errorf("seat[2] = %+v, want 1C row 1 col 2 booked", s)
	}
	if got.Trip.SeatsLeft != 23 || got.Trip.Capacity != 24 {
		t.Errorf("seats left %d/%d, want 23/24", got.Trip.SeatsLeft, got.Trip.Capacity)
	}
}

func mustExecUC(t *testing.T, db *repo.DB, sql string, args ...any) {
	t.Helper()
	if err := db.Exec(sql, args...).Error; err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}
