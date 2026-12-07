//go:build integration

package routers_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/swaggest/openapi-go/openapi3"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

const adminBase = "/api/v1/admin"

func (h *holdHarness) slotBody(busID string, price string, active bool) map[string]any {
	return map[string]any{
		"routeId": h.cat.RouteAB.PublicID, "departureTime": "08:00", "durationMinutes": 120,
		"weekdays": []int{1, 2, 3, 4, 5}, "busId": busID, "price": price, "active": active,
	}
}

func TestTripAdminRoutes_Roles(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	slot := h.slotBody(h.cat.Buses[0].PublicID, "850.00", true)
	trip := map[string]any{
		"routeId": h.cat.RouteAB.PublicID, "busId": h.cat.Buses[1].PublicID, "price": "500.00",
		"departureAt": seatNow.Add(48 * time.Hour).Format(time.RFC3339), "arrivalAt": seatNow.Add(50 * time.Hour).Format(time.RFC3339),
	}
	sid := id.New()
	routes := []struct {
		method, path string
		body         any
		okStatus     int
	}{
		{http.MethodGet, adminBase + "/schedules", nil, 200},
		{http.MethodPost, adminBase + "/schedules", slot, 201},
		{http.MethodPut, adminBase + "/schedules/" + sid, slot, 404},
		{http.MethodDelete, adminBase + "/schedules/" + sid, nil, 404},
		{http.MethodGet, adminBase + "/routes", nil, 200},
		{http.MethodGet, adminBase + "/buses", nil, 200},
		{http.MethodGet, adminBase + "/buses/usage", nil, 200},
		{http.MethodGet, adminBase + "/trips?date=2026-12-03", nil, 200},
		{http.MethodPost, adminBase + "/trips", trip, 201},
	}
	for _, rt := range routes {
		if r := h.do(rt.method, rt.path, "", rt.body); r.Status != http.StatusUnauthorized {
			t.Errorf("%s %s without token = %d, want 401", rt.method, rt.path, r.Status)
		}
		for name, tok := range map[string]string{"customer": customer, "staff": staff} {
			if r := h.do(rt.method, rt.path, tok, rt.body); r.Status != http.StatusForbidden {
				t.Errorf("%s %s as %s = %d, want 403", rt.method, rt.path, name, r.Status)
			}
		}
		// 404 for the unknown slot IDs still proves the admin got past the role gate.
		if r := h.do(rt.method, rt.path, admin, rt.body); r.Status != rt.okStatus {
			t.Errorf("%s %s as admin = %d %s, want %d", rt.method, rt.path, r.Status, r.Raw, rt.okStatus)
		}
	}
}

type scheduleReply struct {
	Data struct {
		Kind  string `json:"kind"`
		Items []struct {
			ID       string `json:"id"`
			Price    string `json:"price"`
			Weekdays []int  `json:"weekdays"`
		} `json:"items"`
		Item struct {
			Schedule struct {
				ID    string `json:"id"`
				Price string `json:"price"`
			} `json:"schedule"`
			Sync map[string]any `json:"sync"`
		} `json:"item"`
	} `json:"data"`
}

func decodeSchedules(t *testing.T, r holdReply) scheduleReply {
	t.Helper()
	var b scheduleReply
	if err := json.Unmarshal([]byte(r.Raw), &b); err != nil {
		t.Fatalf("decode %q: %v", r.Raw, err)
	}
	return b
}

func TestScheduleRoutes_RoundTrip(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	bus := h.cat.Buses[0].PublicID

	r := h.do(http.MethodPost, adminBase+"/schedules", admin, h.slotBody(bus, "850.00", true))
	if r.Status != http.StatusCreated {
		t.Fatalf("create = %d %s", r.Status, r.Raw)
	}
	created := decodeSchedules(t, r)
	slotID := created.Data.Item.Schedule.ID
	if slotID == "" || created.Data.Item.Schedule.Price != "850.00" || created.Data.Item.Sync["created"].(float64) <= 0 {
		t.Fatalf("create body = %s", r.Raw)
	}
	for _, key := range []string{"created", "removed", "repriced", "kept", "skipped", "unassigned"} {
		if _, ok := created.Data.Item.Sync[key]; !ok {
			t.Errorf("sync lacks %q: %s", key, r.Raw)
		}
	}

	list := decodeSchedules(t, h.do(http.MethodGet, adminBase+"/schedules", admin, nil))
	if len(list.Data.Items) != 1 || list.Data.Items[0].ID != slotID || list.Data.Items[0].Price != "850.00" ||
		len(list.Data.Items[0].Weekdays) != 5 || list.Data.Items[0].Weekdays[0] != 1 || list.Data.Items[0].Weekdays[4] != 5 {
		t.Fatalf("list = %+v", list.Data.Items)
	}

	r = h.do(http.MethodPut, adminBase+"/schedules/"+slotID, admin, h.slotBody(bus, "900.00", true))
	if r.Status != http.StatusOK {
		t.Fatalf("put = %d %s", r.Status, r.Raw)
	}
	upd := decodeSchedules(t, r)
	if upd.Data.Item.Schedule.Price != "900.00" || upd.Data.Item.Sync["repriced"].(float64) <= 0 {
		t.Fatalf("put body = %s", r.Raw)
	}

	r = h.do(http.MethodDelete, adminBase+"/schedules/"+slotID, admin, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("delete = %d %s", r.Status, r.Raw)
	}
	del := decodeSchedules(t, r)
	if _, ok := del.Data.Item.Sync["removed"]; !ok {
		t.Fatalf("delete body = %s", r.Raw)
	}
	if got := decodeSchedules(t, h.do(http.MethodGet, adminBase+"/schedules", admin, nil)); len(got.Data.Items) != 0 {
		t.Errorf("list after delete = %+v", got.Data.Items)
	}

	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		r = h.do(method, adminBase+"/schedules/"+slotID, admin, h.slotBody(bus, "900.00", true))
		if r.Status != http.StatusNotFound || r.Body.Error.Code != "SCHEDULE_NOT_FOUND" {
			t.Errorf("%s unknown = %d %s", method, r.Status, r.Raw)
		}
	}
}

func TestBusesRoute_ProbeValidation(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	dep := seatNow.Add(48 * time.Hour).Format(time.RFC3339)
	arr := seatNow.Add(50 * time.Hour).Format(time.RFC3339)

	bad := map[string]string{
		"departureTime without weekdays": "?departureTime=08:00&durationMinutes=120",
		"both probes":                    "?departureTime=08:00&durationMinutes=120&weekdays=1,2&departureAt=" + url.QueryEscape(dep) + "&arrivalAt=" + url.QueryEscape(arr),
		"malformed weekdays":             "?departureTime=08:00&durationMinutes=120&weekdays=1,x",
		"departureAt alone":              "?departureAt=" + url.QueryEscape(dep),
		"bad status":                     "?status=gone",
	}
	for name, q := range bad {
		if r := h.do(http.MethodGet, adminBase+"/buses"+q, admin, nil); r.Status != 400 || r.Body.Error.Code != "VALIDATION_FAILED" {
			t.Errorf("%s = %d %s, want 400 VALIDATION_FAILED", name, r.Status, r.Raw)
		}
	}
	r := h.do(http.MethodGet, adminBase+"/buses?weekdays=1,x&departureTime=08:00&durationMinutes=60", admin, nil)
	if len(r.Body.Error.Fields) == 0 || r.Body.Error.Fields[0].Field != "weekdays" {
		t.Errorf("weekdays fields = %+v", r.Body.Error.Fields)
	}

	for name, q := range map[string]string{
		"slot probe": "?departureTime=08:00&durationMinutes=120&weekdays=1,2",
		"trip probe": "?departureAt=" + url.QueryEscape(dep) + "&arrivalAt=" + url.QueryEscape(arr),
		"no probe":   "",
		"active":     "?status=active",
	} {
		if r := h.do(http.MethodGet, adminBase+"/buses"+q, admin, nil); r.Status != 200 {
			t.Errorf("%s = %d %s", name, r.Status, r.Raw)
		}
	}
}

func TestTripsRoute_StaffPickerUnchanged(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	h.token("staff@example.com", enums.RoleStaff)
	sid := h.staffID(admin, "staff@example.com")
	dep := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)
	trip := h.cat.Trip(t, h.cat.RouteAB, dep)

	_, l := h.list2(admin, adminBase+"/trips?date=2026-12-03&staffId="+sid)
	if l.Data.Kind != "admin.trip" || len(l.Data.Items) != 1 {
		t.Fatalf("picker = %+v", l.Data)
	}
	it := l.Data.Items[0]
	for _, key := range []string{"id", "departureAt", "arrivalAt", "status", "origin", "destination", "busPlate",
		"assignable", "notAssignableReason", "assigned", "coveredByHomeStation"} {
		if _, ok := it[key]; !ok {
			t.Errorf("picker item lacks %q: %v", key, it)
		}
	}
	if it["id"] != trip.PublicID || it["assignable"] != true || it["assigned"] != false {
		t.Errorf("item = %v", it)
	}
	if origin := it["origin"].(map[string]any); origin["province"] == "" || origin["province"] == nil {
		t.Errorf("origin lacks province: %v", origin)
	}
	for _, key := range []string{"routeId", "price", "bookingOpen", "seatsSold", "capacity", "scheduleId"} {
		if _, ok := it[key]; !ok {
			t.Errorf("list item lacks %q: %v", key, it)
		}
	}
	if it["routeId"] != h.cat.RouteAB.PublicID {
		t.Errorf("routeId = %v", it["routeId"])
	}
}

func TestTripsRoute_Paging(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	for i := 0; i < 5; i++ {
		dep := time.Date(2026, 12, 3, i, 0, 0, 0, time.UTC)
		h.cat.Trip(t, h.cat.RouteAB, dep, func(tr *models.Trip) {
			tr.BusID = h.cat.Buses[0].ID
			tr.ArrivalAt = dep.Add(30 * time.Minute)
		})
	}
	path := adminBase + "/trips?date=2026-12-03"

	_, all := h.list2(admin, path)
	if len(all.Data.Items) != 5 || all.Data.Pagination != nil {
		t.Fatalf("no page = %d items, pagination %v; want the whole day without pagination", len(all.Data.Items), all.Data.Pagination)
	}
	_, p1 := h.list2(admin, path+"&page=1&perPage=2")
	_, p3 := h.list2(admin, path+"&page=3&perPage=2")
	if len(p1.Data.Items) != 2 || p1.Data.Pagination["total"] != float64(5) || p1.Data.Pagination["currentPage"] != float64(1) ||
		p1.Data.Pagination["lastPage"] != float64(3) || p1.Data.Pagination["perPage"] != float64(2) {
		t.Fatalf("page 1 = %d items, %v", len(p1.Data.Items), p1.Data.Pagination)
	}
	if len(p3.Data.Items) != 1 || p3.Data.Items[0]["id"] != all.Data.Items[4]["id"] || p3.Data.Pagination["nextPage"] != nil {
		t.Fatalf("page 3 = %v, %v", p3.Data.Items, p3.Data.Pagination)
	}
	// The default perPage is 20.
	_, d := h.list2(admin, path+"&page=1")
	if len(d.Data.Items) != 5 || d.Data.Pagination["perPage"] != float64(20) {
		t.Fatalf("default perPage = %d items, %v", len(d.Data.Items), d.Data.Pagination)
	}
	_, f := h.list2(admin, path+"&status=cancelled&page=1&perPage=2")
	if len(f.Data.Items) != 0 || f.Data.Pagination["total"] != float64(0) {
		t.Fatalf("filtered = %v, %v", f.Data.Items, f.Data.Pagination)
	}
	for _, q := range []string{"&page=0", "&page=x", "&perPage=0", "&perPage=101", "&page=1&perPage=-1", "&perPage=abc"} {
		r := h.do(http.MethodGet, path+q, admin, nil)
		if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" {
			t.Errorf("%s = %d %s, want 400 VALIDATION_FAILED", q, r.Status, r.Raw)
		}
	}
}

func TestTripsRoute_CreateOneOff(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	body := map[string]any{
		"routeId": h.cat.RouteAB.PublicID, "busId": h.cat.Buses[0].PublicID, "price": "500.00",
		"departureAt": seatNow.Add(48 * time.Hour).Format(time.RFC3339), "arrivalAt": seatNow.Add(50 * time.Hour).Format(time.RFC3339),
	}
	r := h.do(http.MethodPost, adminBase+"/trips", admin, body)
	if r.Status != http.StatusCreated || r.Body.Data.Kind != "admin.trip" || r.Body.Data.Item["price"] != "500.00" || r.Body.Data.Item["scheduleId"] != nil {
		t.Fatalf("create = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodPost, adminBase+"/trips", admin, body)
	if r.Status != http.StatusConflict || r.Body.Error.Code != "TRIP_BUS_OVERLAP" {
		t.Fatalf("overlap = %d %s", r.Status, r.Raw)
	}
}

func TestTripAdminRoutes_OpenAPISpec(t *testing.T) {
	h := newHoldHarness(t)
	e, ok := h.h.(*engine.Engine)
	if !ok {
		t.Fatalf("harness handler is %T, want *engine.Engine", h.h)
	}
	spec, err := e.OpenAPI(engine.DocsInfo{Title: "test", Version: "0"})
	if err != nil {
		t.Fatalf("build spec: %v", err)
	}
	paramNames := func(ps []openapi3.ParameterOrRef) []string {
		var out []string
		for _, p := range ps {
			if p.Parameter != nil && p.Parameter.In == openapi3.ParameterInPath {
				out = append(out, p.Parameter.Name)
			}
		}
		return out
	}

	create, ok := spec.Paths.MapOfPathItemValues["/api/v1/admin/schedules"].MapOfOperationValues["post"]
	if !ok {
		t.Fatal("POST /api/v1/admin/schedules is not documented")
	}
	if got := paramNames(create.Parameters); len(got) != 0 {
		t.Errorf("POST /schedules path params = %v, want none", got)
	}
	update, ok := spec.Paths.MapOfPathItemValues["/api/v1/admin/schedules/{scheduleId}"].MapOfOperationValues["put"]
	if !ok {
		t.Fatal("PUT /api/v1/admin/schedules/{scheduleId} is not documented")
	}
	if got := paramNames(update.Parameters); len(got) != 1 || got[0] != "scheduleId" {
		t.Errorf("PUT /schedules/{scheduleId} path params = %v, want [scheduleId]", got)
	}

	staffTrips, ok := spec.Paths.MapOfPathItemValues["/api/v1/staff/trips"].MapOfOperationValues["get"]
	if !ok {
		t.Fatal("GET /api/v1/staff/trips is not documented")
	}
	var query []string
	for _, p := range staffTrips.Parameters {
		if p.Parameter != nil && p.Parameter.In == openapi3.ParameterInQuery {
			query = append(query, p.Parameter.Name)
		}
	}
	if len(query) != 1 || query[0] != "date" {
		t.Errorf("GET /staff/trips query params = %v, want [date]", query)
	}
	del, ok := spec.Paths.MapOfPathItemValues["/api/v1/admin/trips/{tripId}"].MapOfOperationValues["delete"]
	if !ok {
		t.Fatal("DELETE /api/v1/admin/trips/{tripId} is not documented")
	}
	if _, ok := del.Responses.MapOfResponseOrRefValues["204"]; !ok {
		t.Errorf("DELETE /admin/trips/{tripId} documents no 204")
	}
}
