//go:build integration

package routers_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

const busesBase = adminBase + "/buses"

func TestBusAdminRoutes_CRUD(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)

	r := h.do(http.MethodPost, busesBase, admin, map[string]any{"plate": " 11-9001 ", "type": "vip", "layout": "2-2", "rowCount": 6})
	if r.Status != http.StatusCreated || r.Body.Data.Kind != "admin.bus" {
		t.Fatalf("create = %d %s", r.Status, r.Raw)
	}
	it := r.Body.Data.Item
	bid, _ := it["id"].(string)
	seats, _ := it["seats"].([]any)
	if len(bid) != 26 || it["plate"] != "11-9001" || it["type"] != "vip" || it["layout"] != "2-2" ||
		it["rowCount"] != float64(6) || it["capacity"] != float64(24) || it["status"] != "active" || len(seats) != 24 {
		t.Errorf("created = %v", it)
	}
	for _, k := range []string{"activeSchedules", "upcomingTrips"} {
		if a, ok := it[k].([]any); !ok || len(a) != 0 {
			t.Errorf("%s = %v, want []", k, it[k])
		}
	}
	lv, _ := it["layoutVerdict"].(map[string]any)
	if lv["allowed"] != true || lv["reason"] != nil || lv["tripCount"] != float64(0) {
		t.Errorf("layoutVerdict = %v", lv)
	}
	del, _ := it["delete"].(map[string]any)
	if del["allowed"] != true || del["reason"] != nil || del["tripCount"] != float64(0) || del["scheduleCount"] != float64(0) {
		t.Errorf("delete = %v", del)
	}
	first, _ := seats[0].(map[string]any)
	if first["seatNo"] == nil || first["row"] == nil || first["col"] == nil {
		t.Errorf("seat = %v", first)
	}

	one := busesBase + "/" + bid
	if r = h.do(http.MethodPatch, one, admin, map[string]any{"plate": "11-9002"}); r.Status != http.StatusOK || r.Body.Data.Item["plate"] != "11-9002" {
		t.Fatalf("patch = %d %s", r.Status, r.Raw)
	}
	if r = h.do(http.MethodPost, one+"/deactivate", admin, nil); r.Status != http.StatusOK || r.Body.Data.Item["status"] != "inactive" {
		t.Fatalf("deactivate = %d %s", r.Status, r.Raw)
	}
	if r = h.do(http.MethodPost, one+"/activate", admin, nil); r.Status != http.StatusOK || r.Body.Data.Item["status"] != "active" {
		t.Fatalf("activate = %d %s", r.Status, r.Raw)
	}
	if r = h.do(http.MethodGet, one, admin, nil); r.Status != http.StatusOK || r.Body.Data.Item["plate"] != "11-9002" {
		t.Fatalf("get = %d %s", r.Status, r.Raw)
	}
	if r = h.do(http.MethodDelete, one, admin, nil); r.Status != http.StatusNoContent {
		t.Fatalf("delete = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodGet, one, admin, nil)
	if r.Status != http.StatusNotFound || r.Body.Error.Code != "BUS_NOT_FOUND" {
		t.Errorf("get after delete = %d %s", r.Status, r.Raw)
	}

	// The static /buses/usage still wins over /buses/:busId.
	if r = h.do(http.MethodGet, busesBase+"/usage", admin, nil); r.Status != http.StatusOK || r.Body.Data.Kind != "admin.busUsage" {
		t.Errorf("usage = %d %s", r.Status, r.Raw)
	}
}

// TestBusAdminRoutes_DetailStationRefs checks the slots and trips of the bus
// detail name their stations with the standard station ref (id, names,
// province, address).
func TestBusAdminRoutes_DetailStationRefs(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	bus := h.cat.Buses[0]
	h.cat.Schedule(t, h.cat.RouteAB, bus, "08:00", 120, []int{1, 2, 3, 4, 5, 6, 7}, "650.00", true)
	h.cat.Trip(t, h.cat.RouteAB, seatNow.Add(48*time.Hour), func(tr *models.Trip) { tr.BusID = bus.ID })

	r := h.do(http.MethodGet, busesBase+"/"+bus.PublicID, admin, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("get = %d %s", r.Status, r.Raw)
	}
	for _, k := range []string{"activeSchedules", "upcomingTrips"} {
		list, _ := r.Body.Data.Item[k].([]any)
		if len(list) == 0 {
			t.Fatalf("%s = %v", k, r.Body.Data.Item[k])
		}
		row, _ := list[0].(map[string]any)
		for end, st := range map[string]*models.Station{"origin": h.cat.StationA, "destination": h.cat.StationB} {
			ref, _ := row[end].(map[string]any)
			if ref["id"] != st.PublicID || ref["nameTh"] != st.NameTH || ref["province"] != st.Province ||
				ref["address"] != st.Address {
				t.Errorf("%s[0].%s = %v", k, end, ref)
			}
			if _, ok := ref["nameEn"]; !ok {
				t.Errorf("%s[0].%s lacks nameEn: %v", k, end, ref)
			}
		}
	}
}

func TestBusAdminRoutes_ErrorShapes(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)

	// A used bus: its layout is locked and it cannot be deleted.
	used := h.cat.Buses[0]
	h.cat.Trip(t, h.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok), func(tr *models.Trip) { tr.BusID = used.ID })
	r := h.do(http.MethodPatch, busesBase+"/"+used.PublicID, admin, map[string]any{"rowCount": 5})
	wantBlocked(t, r, "BUS_LAYOUT_LOCKED", "bus", "has_trips")
	r = h.do(http.MethodDelete, busesBase+"/"+used.PublicID, admin, nil)
	wantBlocked(t, r, "BUS_NOT_DELETABLE", "bus", "has_trips")

	r = h.do(http.MethodPost, busesBase, admin, map[string]any{"plate": used.PlateNumber, "type": "standard", "layout": "2-2", "rowCount": 5})
	if r.Status != http.StatusConflict || r.Body.Error.Code != "BUS_PLATE_TAKEN" || len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Field != "plate" {
		t.Errorf("plate taken = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodPost, busesBase, admin, map[string]any{"plate": "11-9100", "type": "luxury", "layout": "2-2", "rowCount": 99})
	if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" || len(r.Body.Error.Fields) != 2 {
		t.Errorf("bad create = %d %s", r.Status, r.Raw)
	}
}

func TestBusAdminRoutes_StaffForbidden(t *testing.T) {
	h := newHoldHarness(t)
	staff := h.token("staff@example.com", enums.RoleStaff)
	customer := h.token("c@example.com", enums.RoleCustomer)
	bid := h.cat.Buses[0].PublicID
	for _, tok := range []string{staff, customer, ""} {
		want := http.StatusForbidden
		if tok == "" {
			want = http.StatusUnauthorized
		}
		for _, rt := range []struct{ method, path string }{
			{http.MethodPost, busesBase}, {http.MethodGet, busesBase + "/" + bid}, {http.MethodPatch, busesBase + "/" + bid},
			{http.MethodDelete, busesBase + "/" + bid}, {http.MethodPost, busesBase + "/" + bid + "/deactivate"},
			{http.MethodPost, busesBase + "/" + bid + "/activate"},
		} {
			if r := h.do(rt.method, rt.path, tok, nil); r.Status != want {
				t.Errorf("%s %s = %d, want %d", rt.method, rt.path, r.Status, want)
			}
		}
	}
}

func TestAdminBusesList_QTypeCounts(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	for _, p := range []string{"11-7001", "11-7002"} {
		if r := h.do(http.MethodPost, busesBase, admin, map[string]any{"plate": p, "type": "vip", "layout": "2-1", "rowCount": 4}); r.Status != http.StatusCreated {
			t.Fatal(r.Raw)
		}
	}
	b := h.catalogueList(admin, busesBase+"?q=11-&type=vip")
	if len(b.Data.Items) != 2 || b.Data.Counts["active"] != float64(2) || b.Data.Counts["inactive"] != float64(0) {
		t.Errorf("list = %+v", b.Data)
	}
	it := b.Data.Items[0]
	for _, k := range []string{"rowCount", "activeScheduleCount", "upcomingTripCount"} {
		if _, ok := it[k]; !ok {
			t.Errorf("item lacks %s: %v", k, it)
		}
	}
	for _, q := range []string{"?type=luxury", "?status=bogus"} {
		r := h.do(http.MethodGet, busesBase+q, admin, nil)
		if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" {
			t.Errorf("%s = %d %s", q, r.Status, r.Raw)
		}
	}
}

func TestBusAdminRoutes_OpenAPISpec(t *testing.T) {
	h := newHoldHarness(t)
	e := h.h.(*engine.Engine)
	spec, err := e.OpenAPI(engine.DocsInfo{Title: "test", Version: "0"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"/api/v1/admin/buses":                    {"get", "post"},
		"/api/v1/admin/buses/usage":              {"get"},
		"/api/v1/admin/buses/{busId}":            {"get", "patch", "delete"},
		"/api/v1/admin/buses/{busId}/deactivate": {"post"},
		"/api/v1/admin/buses/{busId}/activate":   {"post"},
	}
	for path, methods := range want {
		for _, m := range methods {
			if _, ok := spec.Paths.MapOfPathItemValues[path].MapOfOperationValues[m]; !ok {
				t.Errorf("%s %s is not documented", m, path)
			}
		}
	}
}
