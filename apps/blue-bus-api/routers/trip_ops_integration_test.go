//go:build integration

package routers_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func TestTripOpsRoutes_Detail(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	trip := h.cat.Trip(t, h.cat.RouteAB, seatNow.Add(48*time.Hour))
	path := adminBase + "/trips/" + trip.PublicID

	if r := h.do(http.MethodGet, path, "", nil); r.Status != http.StatusUnauthorized {
		t.Errorf("no token = %d", r.Status)
	}
	for name, tok := range map[string]string{"customer": customer, "staff": staff} {
		if r := h.do(http.MethodGet, path, tok, nil); r.Status != http.StatusForbidden {
			t.Errorf("%s = %d, want 403", name, r.Status)
		}
	}

	r := h.do(http.MethodGet, adminBase+"/trips/"+id.New(), admin, nil)
	if r.Status != http.StatusNotFound {
		t.Fatalf("unknown trip = %d %s", r.Status, r.Raw)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(r.Raw), &errBody); err != nil || errBody.Error.Code != "TRIP_NOT_FOUND" {
		t.Fatalf("unknown trip body = %s", r.Raw)
	}

	r = h.do(http.MethodGet, path, admin, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("admin = %d %s", r.Status, r.Raw)
	}
	var body struct {
		Data struct {
			Kind string `json:"kind"`
			Item struct {
				ID           string   `json:"id"`
				Price        string   `json:"price"`
				Source       string   `json:"source"`
				Overdue      bool     `json:"overdue"`
				AllowedSteps []string `json:"allowedSteps"`
				DeleteBlock  *string  `json:"deleteBlock"`
				Coverage     []any    `json:"coverage"`
				Seats        struct {
					Sold     int `json:"sold"`
					Free     int `json:"free"`
					Capacity int `json:"capacity"`
				} `json:"seats"`
				Locks struct {
					Bus bool `json:"bus"`
				} `json:"locks"`
			} `json:"item"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(r.Raw), &body); err != nil {
		t.Fatal(err)
	}
	it := body.Data.Item
	if body.Data.Kind != "admin.trip" || it.ID != trip.PublicID || it.Price != "650.00" || it.Source != "manual" ||
		it.Seats.Sold != 0 || it.Seats.Free != 40 || it.Seats.Capacity != 40 || it.Overdue ||
		it.AllowedSteps == nil || len(it.AllowedSteps) != 0 || it.DeleteBlock != nil || it.Coverage == nil || it.Locks.Bus {
		t.Fatalf("detail body = %s", r.Raw)
	}
}

func TestTripOpsRoutes_SetStatus(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	trip := h.cat.Trip(t, h.cat.RouteAB, seatNow.Add(4*time.Minute))
	path := "/api/v1/trips/" + trip.PublicID + "/status"
	body := map[string]string{"to": "departed"}

	if r := h.do(http.MethodPost, path, "", body); r.Status != http.StatusUnauthorized {
		t.Errorf("no token = %d", r.Status)
	}
	if r := h.do(http.MethodPost, path, customer, body); r.Status != http.StatusForbidden {
		t.Errorf("customer = %d", r.Status)
	}
	// A Checker with no coverage of the trip sees it as unknown.
	if r := h.do(http.MethodPost, path, staff, body); r.Status != http.StatusNotFound {
		t.Errorf("uncovered staff = %d %s", r.Status, r.Raw)
	}
	if r := h.do(http.MethodPost, path, admin, map[string]string{"to": "cancelled"}); r.Status != http.StatusBadRequest {
		t.Errorf("bad target = %d %s", r.Status, r.Raw)
	}
	if r := h.do(http.MethodPost, path, admin, map[string]string{"to": "completed"}); r.Status != http.StatusConflict {
		t.Errorf("invalid step = %d %s", r.Status, r.Raw)
	}
	r := h.do(http.MethodPost, path, admin, body)
	if r.Status != http.StatusOK {
		t.Fatalf("admin = %d %s", r.Status, r.Raw)
	}
	var out struct {
		Data struct {
			Kind string `json:"kind"`
			Item struct {
				Status       string   `json:"status"`
				AllowedSteps []string `json:"allowedSteps"`
			} `json:"item"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(r.Raw), &out); err != nil {
		t.Fatal(err)
	}
	if out.Data.Kind != "admin.trip" || out.Data.Item.Status != "departed" || len(out.Data.Item.AllowedSteps) != 2 {
		t.Fatalf("body = %s", r.Raw)
	}
}

func TestTripOpsRoutes_SetBookingOpen(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	trip := h.cat.Trip(t, h.cat.RouteAB, seatNow.Add(48*time.Hour))
	path := adminBase + "/trips/" + trip.PublicID + "/booking"

	if r := h.do(http.MethodPost, path, "", map[string]bool{"open": false}); r.Status != http.StatusUnauthorized {
		t.Errorf("no token = %d", r.Status)
	}
	for name, tok := range map[string]string{"customer": customer, "staff": staff} {
		if r := h.do(http.MethodPost, path, tok, map[string]bool{"open": false}); r.Status != http.StatusForbidden {
			t.Errorf("%s = %d, want 403", name, r.Status)
		}
	}
	if r := h.do(http.MethodPost, path, admin, map[string]string{}); r.Status != http.StatusBadRequest {
		t.Errorf("missing open = %d %s", r.Status, r.Raw)
	}
	r := h.do(http.MethodPost, path, admin, map[string]bool{"open": false})
	if r.Status != http.StatusOK {
		t.Fatalf("admin = %d %s", r.Status, r.Raw)
	}
	var body struct {
		Data struct {
			Item struct {
				BookingOpen bool   `json:"bookingOpen"`
				Source      string `json:"source"`
			} `json:"item"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(r.Raw), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data.Item.BookingOpen || body.Data.Item.Source != "override" {
		t.Errorf("body = %s", r.Raw)
	}
}

func TestTripOpsRoutes_EditTrip(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	trip := h.cat.Trip(t, h.cat.RouteAB, seatNow.Add(48*time.Hour)) // bus 0
	path := adminBase + "/trips/" + trip.PublicID
	dep := seatNow.Add(50 * time.Hour).UTC()
	body := map[string]string{
		"routeId": h.cat.RouteAB.PublicID, "busId": h.cat.Buses[0].PublicID, "price": "720.00",
		"departureAt": dep.Format(time.RFC3339), "arrivalAt": dep.Add(2 * time.Hour).Format(time.RFC3339),
	}

	if r := h.do(http.MethodPatch, path, "", body); r.Status != http.StatusUnauthorized {
		t.Errorf("no token = %d", r.Status)
	}
	for name, tok := range map[string]string{"customer": customer, "staff": staff} {
		if r := h.do(http.MethodPatch, path, tok, body); r.Status != http.StatusForbidden {
			t.Errorf("%s = %d, want 403", name, r.Status)
		}
	}
	if r := h.do(http.MethodPatch, path, admin, map[string]string{}); r.Status != http.StatusBadRequest ||
		r.Body.Error.Code != "VALIDATION_FAILED" || len(r.Body.Error.Fields) != 5 {
		t.Errorf("empty body = %d %s", r.Status, r.Raw)
	}
	if r := h.do(http.MethodPatch, adminBase+"/trips/"+id.New(), admin, body); r.Status != http.StatusNotFound {
		t.Errorf("unknown trip = %d %s", r.Status, r.Raw)
	}

	r := h.do(http.MethodPatch, path, admin, body)
	if r.Status != http.StatusOK {
		t.Fatalf("admin = %d %s", r.Status, r.Raw)
	}
	var out struct {
		Data struct {
			Kind string `json:"kind"`
			Item struct {
				ID          string `json:"id"`
				Price       string `json:"price"`
				Source      string `json:"source"`
				DepartureAt string `json:"departureAt"`
			} `json:"item"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(r.Raw), &out); err != nil {
		t.Fatal(err)
	}
	it := out.Data.Item
	if out.Data.Kind != "admin.trip" || it.ID != trip.PublicID || it.Price != "720.00" || it.Source != "override" {
		t.Fatalf("body = %s", r.Raw)
	}
	if got, err := time.Parse(time.RFC3339, it.DepartureAt); err != nil || !got.Equal(dep) {
		t.Errorf("departureAt = %q, want %s", it.DepartureAt, dep)
	}
}

func TestBusesRoute_ExcludeTrip(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	dep := seatNow.Add(48 * time.Hour)
	trip := h.cat.Trip(t, h.cat.RouteAB, dep) // bus 0, dep .. dep+2h
	probe := "?departureAt=" + url.QueryEscape(dep.Add(30*time.Minute).Format(time.RFC3339)) +
		"&arrivalAt=" + url.QueryEscape(dep.Add(150*time.Minute).Format(time.RFC3339))

	conflicts := func(q string) []string {
		t.Helper()
		r := h.do(http.MethodGet, adminBase+"/buses"+q, admin, nil)
		if r.Status != http.StatusOK {
			t.Fatalf("%s = %d %s", q, r.Status, r.Raw)
		}
		var b struct {
			Data struct {
				Items []struct {
					ID            string `json:"id"`
					TripConflicts []struct {
						TripID string `json:"tripId"`
					} `json:"tripConflicts"`
				} `json:"items"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(r.Raw), &b); err != nil {
			t.Fatal(err)
		}
		for _, it := range b.Data.Items {
			if it.ID != h.cat.Buses[0].PublicID {
				continue
			}
			out := []string{}
			for _, c := range it.TripConflicts {
				out = append(out, c.TripID)
			}
			return out
		}
		t.Fatalf("bus 0 missing: %s", r.Raw)
		return nil
	}
	if got := conflicts(probe); len(got) != 1 || got[0] != trip.PublicID {
		t.Errorf("without exclusion = %v, want [%s]", got, trip.PublicID)
	}
	if got := conflicts(probe + "&excludeTripId=" + trip.PublicID); len(got) != 0 {
		t.Errorf("with the trip excluded = %v, want none", got)
	}
	if r := h.do(http.MethodGet, adminBase+"/buses?excludeTripId="+trip.PublicID, admin, nil); r.Status != http.StatusBadRequest {
		t.Errorf("excludeTripId without times = %d %s", r.Status, r.Raw)
	}
}

func TestTripOpsRoutes_CancelPreview(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	trip := h.cat.Trip(t, h.cat.RouteAB, seatNow.Add(48*time.Hour))
	path := adminBase + "/trips/" + trip.PublicID + "/cancel-preview"

	if r := h.do(http.MethodGet, path, "", nil); r.Status != http.StatusUnauthorized {
		t.Errorf("no token = %d", r.Status)
	}
	for name, tok := range map[string]string{"customer": customer, "staff": staff} {
		if r := h.do(http.MethodGet, path, tok, nil); r.Status != http.StatusForbidden {
			t.Errorf("%s = %d, want 403", name, r.Status)
		}
	}
	if r := h.do(http.MethodGet, adminBase+"/trips/"+id.New()+"/cancel-preview", admin, nil); r.Status != http.StatusNotFound {
		t.Errorf("unknown trip = %d %s", r.Status, r.Raw)
	}
	if r := h.do(http.MethodPost, "/api/v1/holds", customer, holdBody(trip.PublicID, "1A")); r.Status != http.StatusCreated {
		t.Fatalf("hold = %d %s", r.Status, r.Raw)
	}

	r := h.do(http.MethodGet, path, admin, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("admin = %d %s", r.Status, r.Raw)
	}
	var body struct {
		Data struct {
			Kind string         `json:"kind"`
			Item map[string]any `json:"item"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(r.Raw), &body); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"paid": float64(0), "pending": float64(0), "liveHolds": float64(1), "pendingRequests": float64(0),
		"emails": float64(0), "overdue": false,
	}
	if body.Data.Kind != "admin.tripCancelPreview" || len(body.Data.Item) != len(want) {
		t.Fatalf("body = %s", r.Raw)
	}
	if _, ok := body.Data.Item["roundTrips"]; ok {
		t.Errorf("preview still has roundTrips: %s", r.Raw)
	}
	for k, v := range want {
		if body.Data.Item[k] != v {
			t.Errorf("%s = %v, want %v", k, body.Data.Item[k], v)
		}
	}
}

func TestTripOpsRoutes_CancelTrip(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	trip := h.cat.Trip(t, h.cat.RouteAB, seatNow.Add(48*time.Hour))
	path := adminBase + "/trips/" + trip.PublicID + "/cancel"

	if r := h.do(http.MethodPost, path, "", nil); r.Status != http.StatusUnauthorized {
		t.Errorf("no token = %d", r.Status)
	}
	for name, tok := range map[string]string{"customer": customer, "staff": staff} {
		if r := h.do(http.MethodPost, path, tok, nil); r.Status != http.StatusForbidden {
			t.Errorf("%s = %d, want 403", name, r.Status)
		}
	}
	if r := h.do(http.MethodPost, adminBase+"/trips/"+id.New()+"/cancel", admin, nil); r.Status != http.StatusNotFound {
		t.Errorf("unknown trip = %d %s", r.Status, r.Raw)
	}
	departed := h.cat.Trip(t, h.cat.RouteBA, seatNow.Add(-time.Hour))
	if err := h.db.Exec("UPDATE trips SET status = 'departed' WHERE id = ?", departed.ID).Error; err != nil {
		t.Fatal(err)
	}
	r := h.do(http.MethodPost, adminBase+"/trips/"+departed.PublicID+"/cancel", admin, nil)
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(r.Raw), &errBody); err != nil || r.Status != http.StatusConflict || errBody.Error.Code != "TRIP_NOT_CANCELLABLE" {
		t.Fatalf("departed = %d %s", r.Status, r.Raw)
	}

	for run := range 2 { // the second call is a re-run on the cancelled trip
		r = h.do(http.MethodPost, path, admin, nil)
		if r.Status != http.StatusOK {
			t.Fatalf("run %d = %d %s", run, r.Status, r.Raw)
		}
		var body struct {
			Data struct {
				Kind string `json:"kind"`
				Item struct {
					Status           string `json:"status"`
					Source           string `json:"source"`
					Cancellable      bool   `json:"cancellable"`
					UnfinishedCancel int    `json:"unfinishedCancel"`
				} `json:"item"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(r.Raw), &body); err != nil {
			t.Fatal(err)
		}
		it := body.Data.Item
		if body.Data.Kind != "admin.trip" || it.Status != "cancelled" || it.Source != "override" || it.Cancellable || it.UnfinishedCancel != 0 {
			t.Fatalf("run %d body = %s", run, r.Raw)
		}
	}
}

func TestStaffTripsRoute(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	const path = "/api/v1/staff/trips"

	if r := h.do(http.MethodGet, path, "", nil); r.Status != http.StatusUnauthorized {
		t.Errorf("no token = %d", r.Status)
	}
	for name, tok := range map[string]string{"admin": admin, "customer": customer} {
		if r := h.do(http.MethodGet, path, tok, nil); r.Status != http.StatusForbidden {
			t.Errorf("%s = %d, want 403", name, r.Status)
		}
	}
	r := h.do(http.MethodGet, path+"?date=07-12-2026", staff, nil)
	if r.Status != http.StatusBadRequest || len(r.Body.Error.Fields) != 1 ||
		r.Body.Error.Fields[0].Field != "date" || r.Body.Error.Fields[0].Code != "INVALID_VALUE" {
		t.Errorf("bad date = %d %s", r.Status, r.Raw)
	}
	// A new Checker has no home station or assignment: an empty list.
	r = h.do(http.MethodGet, path+"?date=2026-12-10", staff, nil)
	if r.Status != http.StatusOK || !strings.Contains(r.Raw, `"items":[]`) {
		t.Errorf("staff = %d %s", r.Status, r.Raw)
	}
}

func TestTripSeatsRoutes(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	trip := h.cat.Trip(t, h.cat.RouteAB, seatNow.Add(48*time.Hour))
	base := adminBase + "/trips/" + trip.PublicID + "/seats"
	seats := map[string][]string{"seatNos": {"7A", "7B"}}
	routes := []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, base, nil},
		{http.MethodPost, base + "/block", seats},
		{http.MethodPost, base + "/unblock", seats},
	}
	for _, rt := range routes {
		if r := h.do(rt.method, rt.path, "", rt.body); r.Status != http.StatusUnauthorized {
			t.Errorf("%s %s no token = %d", rt.method, rt.path, r.Status)
		}
		for name, tok := range map[string]string{"customer": customer, "staff": staff} {
			if r := h.do(rt.method, rt.path, tok, rt.body); r.Status != http.StatusForbidden {
				t.Errorf("%s %s %s = %d, want 403", rt.method, rt.path, name, r.Status)
			}
		}
		unknown := strings.Replace(rt.path, trip.PublicID, id.New(), 1)
		if r := h.do(rt.method, unknown, admin, rt.body); r.Status != http.StatusNotFound || r.Body.Error.Code != "TRIP_NOT_FOUND" {
			t.Errorf("%s unknown trip = %d %s", rt.method, r.Status, r.Raw)
		}
	}

	type seatMap struct {
		Data struct {
			Kind string `json:"kind"`
			Item struct {
				Rows          int    `json:"rows"`
				AisleAfterCol int    `json:"aisleAfterCol"`
				ServerTime    string `json:"serverTime"`
				Seats         []struct {
					SeatNo           string  `json:"seatNo"`
					Row              int     `json:"row"`
					Col              int     `json:"col"`
					State            string  `json:"state"`
					Version          int64   `json:"version"`
					PendingPayment   bool    `json:"pendingPayment"`
					BookingReference *string `json:"bookingReference"`
				} `json:"seats"`
			} `json:"item"`
		} `json:"data"`
	}
	decode := func(raw string) seatMap {
		t.Helper()
		var m seatMap
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	stateOf := func(m seatMap, seatNo string) string {
		for _, s := range m.Data.Item.Seats {
			if s.SeatNo == seatNo {
				return s.State
			}
		}
		return ""
	}

	r := h.do(http.MethodGet, base, admin, nil)
	if r.Status != http.StatusOK {
		t.Fatalf("GET = %d %s", r.Status, r.Raw)
	}
	m := decode(r.Raw)
	if m.Data.Kind != "admin.tripSeats" || m.Data.Item.Rows != 10 || m.Data.Item.AisleAfterCol != 1 ||
		len(m.Data.Item.Seats) != 40 || m.Data.Item.ServerTime == "" || stateOf(m, "7A") != "available" {
		t.Fatalf("GET body = %s", r.Raw)
	}
	if !strings.Contains(r.Raw, `"bookingReference":null`) || !strings.Contains(r.Raw, `"pendingPayment":false`) {
		t.Errorf("seat fields missing: %s", r.Raw)
	}

	if r := h.do(http.MethodPost, base+"/block", admin, map[string]any{}); r.Status != http.StatusBadRequest ||
		len(r.Body.Error.Fields) == 0 || r.Body.Error.Fields[0].Field != "seatNos" {
		t.Errorf("missing seatNos = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodPost, base+"/block", admin, map[string][]string{"seatNos": {"99Z"}})
	if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" ||
		!strings.Contains(r.Raw, `"code":"UNKNOWN_SEAT"`) || !strings.Contains(r.Raw, `"seatNos":["99Z"]`) {
		t.Errorf("unknown seat = %d %s", r.Status, r.Raw)
	}

	r = h.do(http.MethodPost, base+"/block", admin, seats)
	if r.Status != http.StatusOK {
		t.Fatalf("block = %d %s", r.Status, r.Raw)
	}
	m = decode(r.Raw)
	if m.Data.Kind != "admin.tripSeats" || stateOf(m, "7A") != "blocked" || stateOf(m, "7B") != "blocked" {
		t.Fatalf("block body = %s", r.Raw)
	}

	d := h.do(http.MethodGet, adminBase+"/trips/"+trip.PublicID, admin, nil)
	if d.Status != http.StatusOK || !strings.Contains(d.Raw, `"blocked":2`) {
		t.Errorf("detail seats.blocked = %d %s", d.Status, d.Raw)
	}

	r = h.do(http.MethodPost, base+"/unblock", admin, seats)
	if r.Status != http.StatusOK {
		t.Fatalf("unblock = %d %s", r.Status, r.Raw)
	}
	if m = decode(r.Raw); stateOf(m, "7A") != "available" || stateOf(m, "7B") != "available" {
		t.Fatalf("unblock body = %s", r.Raw)
	}

	if err := h.db.Exec(`UPDATE trips SET status = 'departed' WHERE id = ?`, trip.ID).Error; err != nil {
		t.Fatal(err)
	}
	if r := h.do(http.MethodPost, base+"/block", admin, seats); r.Status != http.StatusConflict || r.Body.Error.Code != "TRIP_NOT_EDITABLE" {
		t.Errorf("departed block = %d %s", r.Status, r.Raw)
	}

	e, ok := h.h.(*engine.Engine)
	if !ok {
		t.Fatalf("harness handler is %T, want *engine.Engine", h.h)
	}
	spec, err := e.OpenAPI(engine.DocsInfo{Title: "test", Version: "0"})
	if err != nil {
		t.Fatalf("build spec: %v", err)
	}
	for path, method := range map[string]string{
		"/api/v1/admin/trips/{tripId}/seats":         "get",
		"/api/v1/admin/trips/{tripId}/seats/block":   "post",
		"/api/v1/admin/trips/{tripId}/seats/unblock": "post",
	} {
		if _, ok := spec.Paths.MapOfPathItemValues[path].MapOfOperationValues[method]; !ok {
			t.Errorf("%s %s is not documented", method, path)
		}
	}
}
