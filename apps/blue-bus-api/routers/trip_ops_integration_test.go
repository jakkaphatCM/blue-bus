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
