//go:build integration

package routers_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

const (
	stationsBase = adminBase + "/stations"
	routesBase   = adminBase + "/routes"
)

type catalogueList struct {
	Data struct {
		Kind   string           `json:"kind"`
		Items  []map[string]any `json:"items"`
		Counts map[string]any   `json:"counts"`
	} `json:"data"`
}

func (h *holdHarness) catalogueList(tok, path string) catalogueList {
	h.t.Helper()
	r := h.do(http.MethodGet, path, tok, nil)
	if r.Status != http.StatusOK {
		h.t.Fatalf("GET %s = %d %s", path, r.Status, r.Raw)
	}
	var b catalogueList
	if err := json.Unmarshal([]byte(r.Raw), &b); err != nil {
		h.t.Fatal(err)
	}
	return b
}

// createStation creates an active station through the API and returns its ID.
func (h *holdHarness) createStation(tok, nameTH string) string {
	h.t.Helper()
	r := h.do(http.MethodPost, stationsBase, tok, map[string]any{
		"nameTh": nameTH, "province": "ชลบุรี", "address": "1 ถนนสุขุมวิท",
	})
	if r.Status != http.StatusCreated {
		h.t.Fatalf("create station %s = %d %s", nameTH, r.Status, r.Raw)
	}
	return r.Body.Data.Item["id"].(string)
}

func wantBlocked(t *testing.T, r holdReply, code, field, reason string) {
	t.Helper()
	if r.Status != http.StatusConflict || r.Body.Error.Code != code || len(r.Body.Error.Fields) != 1 {
		t.Fatalf("want 409 %s, got %d %s", code, r.Status, r.Raw)
	}
	f := r.Body.Error.Fields[0]
	if f.Field != field || f.Code != "CATALOGUE_BLOCKED" || f.Params["reason"] != reason {
		t.Errorf("fields[0] = %+v, want %s CATALOGUE_BLOCKED %s", f, field, reason)
	}
}

func TestCatalogueAdminRoutes_Roles(t *testing.T) {
	h := newHoldHarness(t)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	sid, rid := id.New(), id.New()
	routes := []struct{ method, path string }{
		{http.MethodGet, stationsBase},
		{http.MethodPost, stationsBase},
		{http.MethodGet, stationsBase + "/" + sid},
		{http.MethodPatch, stationsBase + "/" + sid},
		{http.MethodPost, stationsBase + "/" + sid + "/deactivate"},
		{http.MethodPost, stationsBase + "/" + sid + "/activate"},
		{http.MethodDelete, stationsBase + "/" + sid},
		{http.MethodGet, routesBase},
		{http.MethodPost, routesBase},
		{http.MethodGet, routesBase + "/" + rid},
		{http.MethodPatch, routesBase + "/" + rid},
		{http.MethodPost, routesBase + "/" + rid + "/deactivate"},
		{http.MethodPost, routesBase + "/" + rid + "/activate"},
		{http.MethodDelete, routesBase + "/" + rid},
	}
	for _, rt := range routes {
		if r := h.do(rt.method, rt.path, "", map[string]any{}); r.Status != http.StatusUnauthorized {
			t.Errorf("%s %s without token = %d, want 401", rt.method, rt.path, r.Status)
		}
		for name, tok := range map[string]string{"customer": customer, "staff": staff} {
			if r := h.do(rt.method, rt.path, tok, map[string]any{}); r.Status != http.StatusForbidden {
				t.Errorf("%s %s as %s = %d, want 403", rt.method, rt.path, name, r.Status)
			}
		}
	}
}

func TestCatalogueAdminRoutes_StationRoundTrip(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)

	r := h.do(http.MethodPost, stationsBase, admin, map[string]any{
		"nameTh": "  บขส. พัทยา ", "nameEn": "Pattaya", "province": "ชลบุรี", "address": "1 ถนนสุขุมวิท",
	})
	if r.Status != http.StatusCreated || r.Body.Data.Kind != "admin.station" {
		t.Fatalf("create = %d %s", r.Status, r.Raw)
	}
	it := r.Body.Data.Item
	sid, _ := it["id"].(string)
	if len(sid) != 26 || it["nameTh"] != "บขส. พัทยา" || it["nameEn"] != "Pattaya" || it["status"] != "active" ||
		it["activeRouteCount"] != float64(0) {
		t.Errorf("created = %v", it)
	}
	if routes, ok := it["routes"].([]any); !ok || len(routes) != 0 {
		t.Errorf("routes = %v, want []", it["routes"])
	}
	deact, _ := it["deactivate"].(map[string]any)
	if deact["allowed"] != true || deact["reason"] != nil || deact["activeRouteCount"] != float64(0) {
		t.Errorf("deactivate = %v", deact)
	}
	del, _ := it["delete"].(map[string]any)
	if del["allowed"] != true || del["reason"] != nil || del["routeCount"] != float64(0) {
		t.Errorf("delete = %v", del)
	}
	if hs, ok := del["homeStaff"].([]any); !ok || len(hs) != 0 {
		t.Errorf("homeStaff = %v, want []", del["homeStaff"])
	}

	// A bad body reports every field; a taken name is STATION_NAME_TAKEN.
	r = h.do(http.MethodPost, stationsBase, admin, map[string]any{"nameTh": "", "province": "Nowhere", "address": "x"})
	if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" || len(r.Body.Error.Fields) != 2 {
		t.Errorf("bad create = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodPost, stationsBase, admin, map[string]any{"nameTh": "บขส. พัทยา", "province": "ชลบุรี", "address": "x"})
	if r.Status != http.StatusConflict || r.Body.Error.Code != "STATION_NAME_TAKEN" ||
		len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Field != "nameTh" || r.Body.Error.Fields[0].Code != "NAME_TAKEN" {
		t.Errorf("taken = %d %s", r.Status, r.Raw)
	}

	// The list matches q on the name; counts ignore status.
	l := h.catalogueList(admin, stationsBase+"?q="+url.QueryEscape("พัทยา"))
	if l.Data.Kind != "admin.station" || len(l.Data.Items) != 1 || l.Data.Items[0]["id"] != sid ||
		l.Data.Counts["active"] != float64(1) || l.Data.Counts["inactive"] != float64(0) {
		t.Errorf("list q = %+v", l.Data)
	}
	if l = h.catalogueList(admin, stationsBase+"?status=inactive"); len(l.Data.Items) != 0 || l.Data.Counts["active"] != float64(3) {
		t.Errorf("list inactive = %+v", l.Data)
	}
	if r = h.do(http.MethodGet, stationsBase+"?status=gone", admin, nil); r.Status != http.StatusBadRequest {
		t.Errorf("bad status = %d %s", r.Status, r.Raw)
	}

	if r = h.do(http.MethodGet, stationsBase+"/"+sid, admin, nil); r.Status != http.StatusOK || r.Body.Data.Item["id"] != sid {
		t.Errorf("get = %d %s", r.Status, r.Raw)
	}
	if r = h.do(http.MethodGet, stationsBase+"/"+id.New(), admin, nil); r.Status != http.StatusNotFound || r.Body.Error.Code != "STATION_NOT_FOUND" {
		t.Errorf("get unknown = %d %s", r.Status, r.Raw)
	}

	// Omitting nameEn keeps it; null clears it.
	r = h.do(http.MethodPatch, stationsBase+"/"+sid, admin, map[string]any{"address": "2 ถนนเลียบชายหาด"})
	if r.Status != http.StatusOK || r.Body.Data.Item["nameEn"] != "Pattaya" || r.Body.Data.Item["address"] != "2 ถนนเลียบชายหาด" {
		t.Errorf("patch keep = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodPatch, stationsBase+"/"+sid, admin, map[string]any{"nameEn": nil})
	if r.Status != http.StatusOK || r.Body.Data.Item["nameEn"] != nil || r.Body.Data.Item["nameTh"] != "บขส. พัทยา" {
		t.Errorf("patch clear = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodPatch, stationsBase+"/"+sid, admin, map[string]any{"nameEn": "  "})
	if r.Status != http.StatusBadRequest || len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Field != "nameEn" ||
		r.Body.Error.Fields[0].Code != "REQUIRED" {
		t.Errorf("patch blank nameEn = %d %s", r.Status, r.Raw)
	}

	r = h.do(http.MethodPost, stationsBase+"/"+sid+"/deactivate", admin, nil)
	if r.Status != http.StatusOK || r.Body.Data.Item["status"] != "inactive" {
		t.Errorf("deactivate = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodPost, stationsBase+"/"+sid+"/activate", admin, nil)
	if r.Status != http.StatusOK || r.Body.Data.Item["status"] != "active" {
		t.Errorf("activate = %d %s", r.Status, r.Raw)
	}
	if r = h.do(http.MethodDelete, stationsBase+"/"+sid, admin, nil); r.Status != http.StatusNoContent {
		t.Errorf("delete = %d %s", r.Status, r.Raw)
	}
	if r = h.do(http.MethodGet, stationsBase+"/"+sid, admin, nil); r.Status != http.StatusNotFound {
		t.Errorf("get deleted = %d %s", r.Status, r.Raw)
	}
}

func TestCatalogueAdminRoutes_StationRefusals(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	a := h.cat.StationA.PublicID

	wantBlocked(t, h.do(http.MethodPost, stationsBase+"/"+a+"/deactivate", admin, nil), "STATION_NOT_DEACTIVATABLE", "station", "has_active_routes")
	wantBlocked(t, h.do(http.MethodDelete, stationsBase+"/"+a, admin, nil), "STATION_NOT_DELETABLE", "station", "has_routes")

	r := h.do(http.MethodGet, stationsBase+"/"+a, admin, nil)
	it := r.Body.Data.Item
	deact, _ := it["deactivate"].(map[string]any)
	del, _ := it["delete"].(map[string]any)
	if deact["allowed"] != false || deact["reason"] != "has_active_routes" || deact["activeRouteCount"] != float64(2) ||
		del["allowed"] != false || del["reason"] != "has_routes" || del["routeCount"] != float64(2) {
		t.Errorf("detail verdicts = %v / %v", deact, del)
	}
	if routes, _ := it["routes"].([]any); len(routes) != 2 {
		t.Errorf("routes = %v", it["routes"])
	}
}

func TestCatalogueAdminRoutes_RouteRoundTrip(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	c, d := h.createStation(admin, "C"), h.createStation(admin, "D")

	r := h.do(http.MethodPost, routesBase, admin, map[string]any{"originId": c, "destinationId": c})
	if r.Status != http.StatusBadRequest || r.Body.Error.Fields[0].Code != "SAME_AS_ORIGIN" {
		t.Errorf("same station = %d %s", r.Status, r.Raw)
	}

	r = h.do(http.MethodPost, routesBase, admin, map[string]any{"originId": c, "destinationId": d, "createReverse": true})
	if r.Status != http.StatusCreated || r.Body.Data.Kind != "admin.route" {
		t.Fatalf("create = %d %s", r.Status, r.Raw)
	}
	it := r.Body.Data.Item
	cd, _ := it["id"].(string)
	rev, _ := it["reverse"].(map[string]any)
	dc, _ := rev["id"].(string)
	if len(cd) != 26 || len(dc) != 26 || rev["created"] != true || rev["status"] != "active" ||
		it["status"] != "active" || it["usable"] != true || it["stationsEditable"] != true {
		t.Errorf("created = %v", it)
	}
	if o, _ := it["origin"].(map[string]any); o["id"] != c || o["address"] != "1 ถนนสุขุมวิท" {
		t.Errorf("origin = %v", it["origin"])
	}

	r = h.do(http.MethodPost, routesBase, admin, map[string]any{"originId": c, "destinationId": d})
	if r.Status != http.StatusConflict || r.Body.Error.Code != "ROUTE_EXISTS" || r.Body.Error.Fields[0].Field != "destinationId" {
		t.Errorf("exists = %d %s", r.Status, r.Raw)
	}

	r = h.do(http.MethodGet, routesBase+"/"+cd, admin, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("get = %d %s", r.Status, r.Raw)
	}
	it = r.Body.Data.Item
	rev, _ = it["reverse"].(map[string]any)
	deact, _ := it["deactivate"].(map[string]any)
	del, _ := it["delete"].(map[string]any)
	if rev["id"] != dc || rev["status"] != "active" || deact["allowed"] != true || del["allowed"] != true ||
		del["tripCount"] != float64(0) || del["scheduleCount"] != float64(0) {
		t.Errorf("detail = %v", it)
	}
	if s, ok := deact["activeSchedules"].([]any); !ok || len(s) != 0 {
		t.Errorf("activeSchedules = %v, want []", deact["activeSchedules"])
	}
	if s, ok := deact["upcomingTrips"].([]any); !ok || len(s) != 0 {
		t.Errorf("upcomingTrips = %v, want []", deact["upcomingTrips"])
	}

	r = h.do(http.MethodPost, routesBase+"/"+cd+"/deactivate", admin, nil)
	if r.Status != http.StatusOK || r.Body.Data.Item["status"] != "inactive" || r.Body.Data.Item["usable"] != false {
		t.Errorf("deactivate = %d %s", r.Status, r.Raw)
	}

	// No params: both statuses, each with usable (the timetable page relies on it).
	l := h.catalogueList(admin, routesBase)
	if l.Data.Kind != "admin.route" || len(l.Data.Items) != 4 || l.Data.Counts["active"] != float64(3) || l.Data.Counts["inactive"] != float64(1) {
		t.Fatalf("list = %+v", l.Data)
	}
	for _, item := range l.Data.Items {
		if _, ok := item["usable"].(bool); !ok {
			t.Errorf("item without usable: %v", item)
		}
		if item["id"] == cd && (item["status"] != "inactive" || item["usable"] != false || item["hasReverse"] != true ||
			item["activeScheduleCount"] != float64(0) || item["upcomingTripCount"] != float64(0)) {
			t.Errorf("CD item = %v", item)
		}
	}
	if l = h.catalogueList(admin, routesBase+"?status=inactive&q=C"); len(l.Data.Items) != 1 || l.Data.Items[0]["id"] != cd {
		t.Errorf("filtered = %+v", l.Data)
	}

	// Station change, activate, delete.
	e := h.createStation(admin, "E")
	r = h.do(http.MethodPatch, routesBase+"/"+cd, admin, map[string]any{"originId": c, "destinationId": e})
	if dst, _ := r.Body.Data.Item["destination"].(map[string]any); r.Status != http.StatusOK || dst["id"] != e {
		t.Errorf("patch = %d %s", r.Status, r.Raw)
	}
	if r = h.do(http.MethodPost, routesBase+"/"+cd+"/activate", admin, nil); r.Status != http.StatusOK || r.Body.Data.Item["status"] != "active" {
		t.Errorf("activate = %d %s", r.Status, r.Raw)
	}
	if r = h.do(http.MethodDelete, routesBase+"/"+cd, admin, nil); r.Status != http.StatusNoContent {
		t.Errorf("delete = %d %s", r.Status, r.Raw)
	}
	if r = h.do(http.MethodGet, routesBase+"/"+cd, admin, nil); r.Status != http.StatusNotFound || r.Body.Error.Code != "ROUTE_NOT_FOUND" {
		t.Errorf("get deleted = %d %s", r.Status, r.Raw)
	}
}

func TestCatalogueAdminRoutes_RouteRefusals(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	ab, ba := h.cat.RouteAB.PublicID, h.cat.RouteBA.PublicID

	// An active slot on AB blocks first; an upcoming trip on BA blocks next.
	if r := h.do(http.MethodPost, adminBase+"/schedules", admin, h.slotBody(h.cat.Buses[0].PublicID, "850.00", true)); r.Status != http.StatusCreated {
		t.Fatalf("slot = %d %s", r.Status, r.Raw)
	}
	trip := h.cat.Trip(t, h.cat.RouteBA, time.Date(2026, 12, 3, 14, 0, 0, 0, clock.Bangkok))

	wantBlocked(t, h.do(http.MethodPost, routesBase+"/"+ab+"/deactivate", admin, nil), "ROUTE_NOT_DEACTIVATABLE", "route", "has_active_schedules")
	wantBlocked(t, h.do(http.MethodPost, routesBase+"/"+ba+"/deactivate", admin, nil), "ROUTE_NOT_DEACTIVATABLE", "route", "has_upcoming_trips")
	wantBlocked(t, h.do(http.MethodDelete, routesBase+"/"+ba, admin, nil), "ROUTE_NOT_DELETABLE", "route", "has_trips")
	wantBlocked(t, h.do(http.MethodPatch, routesBase+"/"+ba, admin,
		map[string]any{"originId": h.cat.StationB.PublicID, "destinationId": h.createStation(admin, "F")}), "ROUTE_STATIONS_LOCKED", "route", "has_trips")

	r := h.do(http.MethodGet, routesBase+"/"+ab, admin, nil)
	deact, _ := r.Body.Data.Item["deactivate"].(map[string]any)
	scheds, _ := deact["activeSchedules"].([]any)
	if r.Body.Data.Item["stationsEditable"] != false || deact["allowed"] != false || deact["reason"] != "has_active_schedules" || len(scheds) != 1 {
		t.Fatalf("AB detail = %s", r.Raw)
	}
	s, _ := scheds[0].(map[string]any)
	if wd, _ := json.Marshal(s["weekdays"]); string(wd) != "[1,2,3,4,5]" || s["departureTime"] != "08:00" || s["busPlate"] != h.cat.Buses[0].PlateNumber {
		t.Errorf("schedule = %v", s)
	}

	r = h.do(http.MethodGet, routesBase+"/"+ba, admin, nil)
	deact, _ = r.Body.Data.Item["deactivate"].(map[string]any)
	trips, _ := deact["upcomingTrips"].([]any)
	if len(trips) != 1 {
		t.Fatalf("BA detail = %s", r.Raw)
	}
	tr, _ := trips[0].(map[string]any)
	if tr["id"] != trip.PublicID || tr["departureAt"] != "2026-12-03T07:00:00Z" || tr["booked"] != float64(0) {
		t.Errorf("trip = %v", tr)
	}

	// Activating a route needs both stations active.
	c, d := h.createStation(admin, "C"), h.createStation(admin, "D")
	r = h.do(http.MethodPost, routesBase, admin, map[string]any{"originId": c, "destinationId": d})
	cd, _ := r.Body.Data.Item["id"].(string)
	h.do(http.MethodPost, routesBase+"/"+cd+"/deactivate", admin, nil)
	h.do(http.MethodPost, stationsBase+"/"+d+"/deactivate", admin, nil)
	r = h.do(http.MethodPost, routesBase+"/"+cd+"/activate", admin, nil)
	if r.Status != http.StatusConflict || r.Body.Error.Code != "ROUTE_STATION_INACTIVE" ||
		r.Body.Error.Fields[0].Field != "destinationId" || r.Body.Error.Fields[0].Code != "STATION_INACTIVE" {
		t.Errorf("activate with inactive station = %d %s", r.Status, r.Raw)
	}
}

func TestCatalogueAdminRoutes_OpenAPISpec(t *testing.T) {
	h := newHoldHarness(t)
	e, ok := h.h.(*engine.Engine)
	if !ok {
		t.Fatalf("harness handler is %T, want *engine.Engine", h.h)
	}
	spec, err := e.OpenAPI(engine.DocsInfo{Title: "test", Version: "0"})
	if err != nil {
		t.Fatalf("build spec: %v", err)
	}
	want := map[string][]string{
		"/api/v1/admin/stations":                        {"get", "post"},
		"/api/v1/admin/stations/{stationId}":            {"get", "patch", "delete"},
		"/api/v1/admin/stations/{stationId}/deactivate": {"post"},
		"/api/v1/admin/stations/{stationId}/activate":   {"post"},
		"/api/v1/admin/routes":                          {"get", "post"},
		"/api/v1/admin/routes/{routeId}":                {"get", "patch", "delete"},
		"/api/v1/admin/routes/{routeId}/deactivate":     {"post"},
		"/api/v1/admin/routes/{routeId}/activate":       {"post"},
	}
	for path, methods := range want {
		for _, m := range methods {
			if _, ok := spec.Paths.MapOfPathItemValues[path].MapOfOperationValues[m]; !ok {
				t.Errorf("%s %s is not documented", m, path)
			}
		}
	}
	del := spec.Paths.MapOfPathItemValues["/api/v1/admin/stations/{stationId}"].MapOfOperationValues["delete"]
	if _, ok := del.Responses.MapOfResponseOrRefValues["204"]; !ok {
		t.Errorf("DELETE /admin/stations/{stationId} documents no 204")
	}
}
