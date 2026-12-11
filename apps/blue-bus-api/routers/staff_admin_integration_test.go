//go:build integration

package routers_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

const staffBase = "/api/v1/admin/staff"

type staffList struct {
	Data struct {
		Kind       string           `json:"kind"`
		Items      []map[string]any `json:"items"`
		Pagination map[string]any   `json:"pagination"`
	} `json:"data"`
}

func (h *holdHarness) list2(tok, path string) (holdReply, staffList) {
	h.t.Helper()
	r := h.do(http.MethodGet, path, tok, nil)
	var b staffList
	if r.Status == http.StatusOK {
		if err := json.Unmarshal([]byte(r.Raw), &b); err != nil {
			h.t.Fatal(err)
		}
	}
	return r, b
}

// staffID finds the public ID of the staff member with email via the API.
func (h *holdHarness) staffID(admin, email string) string {
	h.t.Helper()
	_, l := h.list2(admin, staffBase)
	for _, it := range l.Data.Items {
		if it["email"] == email {
			return it["id"].(string)
		}
	}
	h.t.Fatalf("staff %s not listed", email)
	return ""
}

func TestStaffAdminRoutes_Roles(t *testing.T) {
	h := newHoldHarness(t)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	s, st, tr := id.New(), id.New(), id.New()
	routes := []struct{ method, path string }{
		{http.MethodGet, staffBase},
		{http.MethodGet, staffBase + "/" + s},
		{http.MethodPatch, staffBase + "/" + s},
		{http.MethodPut, staffBase + "/" + s + "/stations/" + st},
		{http.MethodDelete, staffBase + "/" + s + "/stations/" + st},
		{http.MethodGet, staffBase + "/" + s + "/trips"},
		{http.MethodPut, staffBase + "/" + s + "/trips/" + tr},
		{http.MethodDelete, staffBase + "/" + s + "/trips/" + tr},
		{http.MethodGet, "/api/v1/admin/trips?date=2026-12-03"},
		{http.MethodPost, staffBase},
		{http.MethodPost, staffBase + "/" + s + "/deactivate"},
		{http.MethodPost, staffBase + "/" + s + "/activate"},
		{http.MethodPost, staffBase + "/" + s + "/password"},
	}
	for _, rt := range routes {
		if r := h.do(rt.method, rt.path, "", map[string]any{"preset": "checker"}); r.Status != http.StatusUnauthorized {
			t.Errorf("%s %s without token = %d, want 401", rt.method, rt.path, r.Status)
		}
		for name, tok := range map[string]string{"customer": customer, "staff": staff} {
			if r := h.do(rt.method, rt.path, tok, map[string]any{"preset": "checker"}); r.Status != http.StatusForbidden {
				t.Errorf("%s %s as %s = %d, want 403", rt.method, rt.path, name, r.Status)
			}
		}
	}
}

func TestStaffAdminRoutes_Flow(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	h.token("staff@example.com", enums.RoleStaff)

	r, l := h.list2(admin, staffBase)
	if r.Status != http.StatusOK || l.Data.Kind != "staff.member" || len(l.Data.Items) != 1 || l.Data.Pagination == nil {
		t.Fatalf("list = %d %s", r.Status, r.Raw)
	}
	it := l.Data.Items[0]
	if it["preset"] != "checker" || it["status"] != "active" || it["email"] != "staff@example.com" {
		t.Errorf("staff = %v", it)
	}
	if hs, ok := it["homeStations"].([]any); !ok || len(hs) != 0 {
		t.Errorf("homeStations = %#v, want []", it["homeStations"])
	}
	if it["upcomingTrips"] != float64(0) {
		t.Errorf("upcomingTrips = %v", it["upcomingTrips"])
	}
	sid := it["id"].(string)

	if r := h.do(http.MethodGet, staffBase+"/"+sid, admin, nil); r.Status != 200 || r.Body.Data.Kind != "staff.member" || r.Body.Data.Item["id"] != sid {
		t.Fatalf("get = %d %s", r.Status, r.Raw)
	}
	if r := h.do(http.MethodPatch, staffBase+"/"+sid, admin, map[string]any{"preset": "supervisor"}); r.Status != 200 || r.Body.Data.Item["preset"] != "supervisor" {
		t.Fatalf("patch = %d %s", r.Status, r.Raw)
	}

	stA := h.cat.StationA.PublicID
	r = h.do(http.MethodPut, staffBase+"/"+sid+"/stations/"+stA, admin, nil)
	if r.Status != 200 || r.Body.Data.Kind != "staff.homeStation" {
		t.Fatalf("put station = %d %s", r.Status, r.Raw)
	}
	if st := r.Body.Data.Item["station"].(map[string]any); st["id"] != stA {
		t.Errorf("station = %v", st)
	}
	if r.Body.Data.Item["assignedBy"] != "U" {
		t.Errorf("assignedBy = %v", r.Body.Data.Item["assignedBy"])
	}

	dep := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC) // 08:00 Bangkok on the 3rd
	fromA := h.cat.Trip(t, h.cat.RouteAB, dep)
	fromB := h.cat.Trip(t, h.cat.RouteBA, dep.Add(time.Hour))

	r = h.do(http.MethodPut, staffBase+"/"+sid+"/trips/"+fromB.PublicID, admin, nil)
	if r.Status != 200 || r.Body.Data.Kind != "staff.tripAssignment" {
		t.Fatalf("put trip = %d %s", r.Status, r.Raw)
	}
	if tr := r.Body.Data.Item["trip"].(map[string]any); tr["id"] != fromB.PublicID || tr["status"] != "scheduled" || tr["busPlate"] == "" {
		t.Errorf("trip = %v", tr)
	}

	r, l = h.list2(admin, staffBase+"/"+sid+"/trips?scope=upcoming")
	if r.Status != 200 || l.Data.Kind != "staff.tripAssignment" || len(l.Data.Items) != 1 || l.Data.Pagination == nil {
		t.Fatalf("trips = %d %s", r.Status, r.Raw)
	}
	if l.Data.Items[0]["assignedBy"] != "U" {
		t.Errorf("assignedBy = %v", l.Data.Items[0]["assignedBy"])
	}
	if _, l = h.list2(admin, staffBase+"/"+sid+"/trips?scope=past"); len(l.Data.Items) != 0 {
		t.Errorf("past trips = %d, want 0", len(l.Data.Items))
	}

	r, l = h.list2(admin, "/api/v1/admin/trips?date=2026-12-03&staffId="+sid)
	if r.Status != 200 || l.Data.Kind != "admin.trip" || l.Data.Pagination != nil || len(l.Data.Items) != 2 {
		t.Fatalf("picker = %d %s", r.Status, r.Raw)
	}
	for _, p := range l.Data.Items {
		switch p["id"] {
		case fromB.PublicID:
			if p["assigned"] != true || p["coveredByHomeStation"] != false || p["assignable"] != true || p["notAssignableReason"] != nil {
				t.Errorf("assigned trip = %v", p)
			}
		case fromA.PublicID:
			if p["assigned"] != false || p["coveredByHomeStation"] != true {
				t.Errorf("home-station trip = %v", p)
			}
		default:
			t.Errorf("unexpected trip %v", p)
		}
	}
	if _, l = h.list2(admin, "/api/v1/admin/trips?date=2026-12-03"); len(l.Data.Items) != 2 || l.Data.Items[0]["assigned"] != false {
		t.Errorf("picker without staff = %v", l.Data.Items)
	}

	for i := 0; i < 2; i++ {
		if r := h.do(http.MethodDelete, staffBase+"/"+sid+"/trips/"+fromB.PublicID, admin, nil); r.Status != 204 || r.Raw != "" {
			t.Errorf("delete trip #%d = %d %q", i, r.Status, r.Raw)
		}
		if r := h.do(http.MethodDelete, staffBase+"/"+sid+"/stations/"+stA, admin, nil); r.Status != 204 || r.Raw != "" {
			t.Errorf("delete station #%d = %d %q", i, r.Status, r.Raw)
		}
	}
	if _, l = h.list2(admin, staffBase+"/"+sid+"/trips"); len(l.Data.Items) != 0 {
		t.Errorf("trips after delete = %d", len(l.Data.Items))
	}
}

func TestStaffAdminRoutes_Validation(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	h.token("staff@example.com", enums.RoleStaff)
	sid := h.staffID(admin, "staff@example.com")

	check := func(method, path string, body any, field, code string) {
		t.Helper()
		r := h.do(method, path, admin, body)
		if r.Status != 400 || r.Body.Error.Code != "VALIDATION_FAILED" {
			t.Errorf("%s %s = %d %s, want 400 VALIDATION_FAILED", method, path, r.Status, r.Raw)
			return
		}
		for _, f := range r.Body.Error.Fields {
			if f.Field == field && f.Code == code {
				return
			}
		}
		t.Errorf("%s %s fields = %+v, want %s %s", method, path, r.Body.Error.Fields, field, code)
	}
	check(http.MethodGet, staffBase+"?status=gone", nil, "status", "INVALID_VALUE")
	check(http.MethodGet, staffBase+"?page=0", nil, "page", "INVALID_VALUE")
	check(http.MethodGet, staffBase+"/"+sid+"/trips?scope=x", nil, "scope", "INVALID_VALUE")
	check(http.MethodGet, staffBase+"/"+sid+"/trips?perPage=0", nil, "perPage", "INVALID_VALUE")
	check(http.MethodGet, "/api/v1/admin/trips", nil, "date", "REQUIRED")
	check(http.MethodGet, "/api/v1/admin/trips?date=nope", nil, "date", "INVALID_VALUE")
	check(http.MethodPatch, staffBase+"/"+sid, map[string]any{"preset": "boss"}, "preset", "INVALID_VALUE")
	check(http.MethodPatch, staffBase+"/"+sid, map[string]any{}, "name", "REQUIRED")
}

func TestStaffAdminRoutes_Errors(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	h.token("staff@example.com", enums.RoleStaff)
	h.token("c@example.com", enums.RoleCustomer)
	sid := h.staffID(admin, "staff@example.com")

	var cust models.User
	if err := h.db.Where("email = ?", "c@example.com").First(&cust).Error; err != nil {
		t.Fatal(err)
	}
	for _, uid := range []string{id.New(), cust.PublicID} {
		if r := h.do(http.MethodGet, staffBase+"/"+uid, admin, nil); r.Status != 404 || r.Body.Error.Code != "STAFF_NOT_FOUND" {
			t.Errorf("get %s = %d %s", uid, r.Status, r.Raw)
		}
	}
	if r := h.do(http.MethodPut, staffBase+"/"+sid+"/stations/"+id.New(), admin, nil); r.Status != 404 || r.Body.Error.Code != "STATION_NOT_FOUND" {
		t.Errorf("unknown station = %d %s", r.Status, r.Raw)
	}
	if r := h.do(http.MethodPut, staffBase+"/"+sid+"/trips/"+id.New(), admin, nil); r.Status != 404 || r.Body.Error.Code != "TRIP_NOT_FOUND" {
		t.Errorf("unknown trip = %d %s", r.Status, r.Raw)
	}
	dep := time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC)
	cancelled := h.cat.Trip(t, h.cat.RouteAB, dep, func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })
	r := h.do(http.MethodPut, staffBase+"/"+sid+"/trips/"+cancelled.PublicID, admin, nil)
	if r.Status != 409 || r.Body.Error.Code != "TRIP_NOT_ASSIGNABLE" || len(r.Body.Error.Fields) == 0 || r.Body.Error.Fields[0].Params["reason"] != "cancelled" {
		t.Errorf("cancelled trip = %d %s", r.Status, r.Raw)
	}
}

func TestStaffAdminRoutes_NoInternalIDs(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	h.token("staff@example.com", enums.RoleStaff)
	sid := h.staffID(admin, "staff@example.com")
	trip := h.cat.Trip(t, h.cat.RouteAB, time.Date(2026, 12, 3, 1, 0, 0, 0, time.UTC))
	h.do(http.MethodPut, staffBase+"/"+sid+"/stations/"+h.cat.StationA.PublicID, admin, nil)
	h.do(http.MethodPut, staffBase+"/"+sid+"/trips/"+trip.PublicID, admin, nil)

	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, c := range x {
				if k == "id" {
					if s, ok := c.(string); !ok || len(s) != 26 {
						t.Errorf("%s.id = %#v, want a 26-char ULID", path, c)
					}
				}
				if k == "routeId" || k == "scheduleId" {
					// Public-ID references the Admin trip list names by design.
					if s, ok := c.(string); c != nil && (!ok || len(s) != 26) {
						t.Errorf("%s.%s = %#v, want a 26-char ULID or null", path, k, c)
					}
				} else if strings.HasSuffix(k, "Id") || strings.HasSuffix(k, "ID") || k == "userId" {
					t.Errorf("%s.%s: internal id key", path, k)
				}
				walk(path+"."+k, c)
			}
		case []any:
			for _, c := range x {
				walk(path+"[]", c)
			}
		}
	}
	for _, p := range []string{
		staffBase, staffBase + "/" + sid, staffBase + "/" + sid + "/trips",
		"/api/v1/admin/trips?date=2026-12-03&staffId=" + sid,
	} {
		r := h.do(http.MethodGet, p, admin, nil)
		var raw map[string]any
		if err := json.Unmarshal([]byte(r.Raw), &raw); err != nil || r.Status != 200 {
			t.Fatalf("%s = %d %s", p, r.Status, r.Raw)
		}
		walk(p, raw["data"])
	}
	r := h.do(http.MethodPut, staffBase+"/"+sid+"/stations/"+h.cat.StationA.PublicID, admin, nil)
	var raw map[string]any
	_ = json.Unmarshal([]byte(r.Raw), &raw)
	walk("put station", raw["data"])
}

func TestStaffDeactivate_EndsOpenSession(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	if _, err := h.auth.CreateUser(t.Context(), usecase.CreateUserInput{Name: "S", Email: "staff@example.com", Password: testPassword, Role: enums.RoleStaff}); err != nil {
		t.Fatal(err)
	}
	r := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]string{"email": "staff@example.com", "password": testPassword, "app": "backoffice"})
	if r.Status != http.StatusOK {
		t.Fatalf("login = %d %s", r.Status, r.Raw)
	}
	access, refresh := r.Body.Data.Item["accessToken"].(string), r.Body.Data.Item["refreshToken"].(string)
	if r := h.do(http.MethodGet, "/api/v1/staff/trips", access, nil); r.Status != http.StatusOK {
		t.Fatalf("before = %d %s", r.Status, r.Raw)
	}

	id := h.staffID(admin, "staff@example.com")
	if r := h.do(http.MethodPost, staffBase+"/"+id+"/deactivate", admin, nil); r.Status != http.StatusOK ||
		r.Body.Data.Item["status"] != "inactive" {
		t.Fatalf("deactivate = %d %s", r.Status, r.Raw)
	}
	if r := h.do(http.MethodGet, "/api/v1/staff/trips", access, nil); r.Status != http.StatusUnauthorized {
		t.Fatalf("after = %d %s, want 401", r.Status, r.Raw)
	}
	if r := h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": refresh}); r.Status != http.StatusUnauthorized {
		t.Fatalf("refresh = %d %s, want 401", r.Status, r.Raw)
	}
}
