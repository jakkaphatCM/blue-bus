//go:build integration

package routers_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func TestDeleteTrip_Route(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	staff := h.token("staff@example.com", enums.RoleStaff)
	trip := h.cat.Trip(t, h.cat.RouteAB, time.Date(2026, 12, 20, 8, 0, 0, 0, clock.Bangkok))
	generated := h.cat.Trip(t, h.cat.RouteBA, time.Date(2026, 12, 21, 8, 0, 0, 0, clock.Bangkok))
	slot := h.cat.Schedule(t, h.cat.RouteBA, h.cat.Buses[3], "10:00", 120, []int{1, 2, 3, 4, 5, 6, 7}, "650", true)
	if err := h.db.Exec(`UPDATE trips SET schedule_id = ?, service_date = '2026-12-21' WHERE id = ?`, slot.ID, generated.ID).Error; err != nil {
		t.Fatal(err)
	}
	path := func(tripID string) string { return "/api/v1/admin/trips/" + tripID }

	if r := h.do(http.MethodDelete, path(trip.PublicID), "", nil); r.Status != http.StatusUnauthorized {
		t.Errorf("no token = %d", r.Status)
	}
	if r := h.do(http.MethodDelete, path(trip.PublicID), staff, nil); r.Status != http.StatusForbidden {
		t.Errorf("staff = %d, want 403", r.Status)
	}
	r := h.do(http.MethodDelete, path(generated.PublicID), admin, nil)
	if r.Status != http.StatusConflict || r.Body.Error.Code != "TRIP_NOT_DELETABLE" ||
		len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Params["reason"] != "generated" {
		t.Fatalf("generated = %d %s", r.Status, r.Raw)
	}
	if r := h.do(http.MethodDelete, path(trip.PublicID), admin, nil); r.Status != http.StatusNoContent || r.Raw != "" {
		t.Fatalf("delete = %d %q", r.Status, r.Raw)
	}
	if r := h.do(http.MethodDelete, path(trip.PublicID), admin, nil); r.Status != http.StatusNotFound || r.Body.Error.Code != "TRIP_NOT_FOUND" {
		t.Errorf("again = %d %s", r.Status, r.Raw)
	}
	if r := h.do(http.MethodDelete, path(id.New()), admin, nil); r.Status != http.StatusNotFound {
		t.Errorf("unknown = %d", r.Status)
	}
}
