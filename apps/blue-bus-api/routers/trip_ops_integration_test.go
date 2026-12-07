//go:build integration

package routers_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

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
