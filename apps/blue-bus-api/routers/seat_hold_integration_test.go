//go:build integration

package routers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/httpserver"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/routers"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// seatNow is 01:30 on 3 Dec 2026 in Bangkok.
var seatNow = time.Date(2026, 12, 2, 18, 30, 0, 0, time.UTC)

// seatHarness serves the catalogue routes on bluebus_test with a fixed clock.
type seatHarness struct {
	t   *testing.T
	db  *repo.DB
	h   http.Handler
	cat *testsupport.Catalogue
}

func newSeatHarness(t *testing.T) *seatHarness {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)
	now := func() time.Time { return seatNow }

	catalogue := usecase.NewCatalogueUsecase(
		repository.NewStationRepository(db),
		repository.NewTripRepository(db),
		repository.NewTripSeatRepository(db),
		now,
	)
	e := httpserver.NewEngine(&config.Config{AppEnv: "development"}, zap.NewNop())
	routers.RegisterCatalogueRoutes(e, handler.NewCatalogueHandler(catalogue))
	return &seatHarness{t: t, db: db, h: e, cat: testsupport.NewCatalogue(t, db)}
}

// seatReply is one response with a loosely decoded envelope.
type seatReply struct {
	Status int
	Header http.Header
	Body   struct {
		Data struct {
			Kind  string           `json:"kind"`
			Item  map[string]any   `json:"item"`
			Items []map[string]any `json:"items"`
		} `json:"data"`
		Error struct {
			Code   string `json:"code"`
			Fields []struct {
				Field string `json:"field"`
				Code  string `json:"code"`
			} `json:"fields"`
		} `json:"error"`
	}
}

func (s *seatHarness) get(path string) seatReply {
	s.t.Helper()
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	r := seatReply{Status: w.Code, Header: w.Header()}
	if err := json.Unmarshal(w.Body.Bytes(), &r.Body); err != nil {
		s.t.Fatalf("GET %s: decode %q: %v", path, w.Body.String(), err)
	}
	return r
}

func TestStations_PublicAndShape(t *testing.T) {
	s := newSeatHarness(t)
	r := s.get("/api/v1/stations")
	if r.Status != http.StatusOK || r.Body.Data.Kind != "station.list" || len(r.Body.Data.Items) != 2 {
		t.Fatalf("GET stations = %d %q with %d items", r.Status, r.Body.Data.Kind, len(r.Body.Data.Items))
	}
	it := r.Body.Data.Items[0]
	if it["id"] != s.cat.StationA.PublicID || it["nameTh"] != "A" || it["province"] != "Chonburi" {
		t.Errorf("items[0] = %v", it)
	}
	if v, ok := it["nameEn"]; !ok || v != nil {
		t.Errorf("items[0].nameEn = %v (present %v), want null", v, ok)
	}
}

func TestTripSearch_PublicAndShape(t *testing.T) {
	s := newSeatHarness(t)
	trip := s.cat.Trip(t, s.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok))
	q := url.Values{"from": {s.cat.StationA.PublicID}, "to": {s.cat.StationB.PublicID}, "date": {"2026-12-03"}}

	r := s.get("/api/v1/trips?" + q.Encode())
	if r.Status != http.StatusOK || r.Body.Data.Kind != "trip.list" || len(r.Body.Data.Items) != 1 {
		t.Fatalf("search = %d %q with %d items", r.Status, r.Body.Data.Kind, len(r.Body.Data.Items))
	}
	it := r.Body.Data.Items[0]
	origin, _ := it["origin"].(map[string]any)
	dest, _ := it["destination"].(map[string]any)
	if it["id"] != trip.PublicID || it["price"] != "650.00" || it["busType"] != "standard" ||
		it["departureAt"] != "2026-12-03T01:00:00Z" || it["arrivalAt"] != "2026-12-03T03:00:00Z" ||
		it["seatsLeft"] != float64(40) || it["capacity"] != float64(40) {
		t.Errorf("items[0] = %v", it)
	}
	if origin["id"] != s.cat.StationA.PublicID || origin["nameTh"] != "A" || dest["id"] != s.cat.StationB.PublicID {
		t.Errorf("origin = %v, destination = %v", origin, dest)
	}

	q.Set("to", s.cat.StationA.PublicID)
	r = s.get("/api/v1/trips?" + q.Encode())
	if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" ||
		len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Field != "to" || r.Body.Error.Fields[0].Code != "SAME_AS_ORIGIN" {
		t.Errorf("from == to = %d %+v", r.Status, r.Body.Error)
	}
}

func TestSeatMap_NoStoreHeader(t *testing.T) {
	s := newSeatHarness(t)
	trip := s.cat.Trip(t, s.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok))

	r := s.get("/api/v1/trips/" + trip.PublicID + "/seats")
	if r.Status != http.StatusOK || r.Body.Data.Kind != "trip.seatMap" {
		t.Fatalf("seat map = %d %q", r.Status, r.Body.Data.Kind)
	}
	if got := r.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	it := r.Body.Data.Item
	tr, _ := it["trip"].(map[string]any)
	seats, _ := it["seats"].([]any)
	if tr["id"] != trip.PublicID || it["bookable"] != true || it["layout"] != "2-2" || it["rows"] != float64(10) ||
		it["aisleAfterCol"] != float64(1) || it["serverTime"] != "2026-12-02T18:30:00Z" || len(seats) != 40 {
		t.Errorf("item = %v", it)
	}
	if len(seats) > 0 {
		first, _ := seats[0].(map[string]any)
		if first["seatNo"] != "1A" || first["row"] != float64(1) || first["col"] != float64(0) ||
			first["status"] != "available" || first["version"] != float64(0) {
			t.Errorf("seats[0] = %v", first)
		}
	}

	r = s.get("/api/v1/trips/" + id.New() + "/seats")
	if r.Status != http.StatusNotFound || r.Body.Error.Code != "TRIP_NOT_FOUND" {
		t.Errorf("unknown trip = %d %q, want 404 TRIP_NOT_FOUND", r.Status, r.Body.Error.Code)
	}
}
