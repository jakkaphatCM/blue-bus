//go:build integration

package routers_test

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

const adminDashboardPath = "/api/v1/admin/dashboard"

func TestAdminDashboard_Roles(t *testing.T) {
	h := newHoldHarness(t)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)

	if r := h.do(http.MethodGet, adminDashboardPath, "", nil); r.Status != http.StatusUnauthorized {
		t.Errorf("without token = %d, want 401", r.Status)
	}
	for name, tok := range map[string]string{"customer": customer, "staff": staff} {
		if r := h.do(http.MethodGet, adminDashboardPath, tok, nil); r.Status != http.StatusForbidden {
			t.Errorf("as %s = %d, want 403", name, r.Status)
		}
	}
}

func TestAdminDashboard_Admin(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)

	r := h.do(http.MethodGet, adminDashboardPath, admin, nil)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "admin.dashboard" {
		t.Fatalf("dashboard = %d %s", r.Status, r.Raw)
	}
	it := r.Body.Data.Item
	rev, _ := it["revenue"].(map[string]any)
	money := regexp.MustCompile(`^\d+\.\d{2}$`)
	for _, k := range []string{"today", "last7Days", "allTime"} {
		s, _ := rev[k].(string)
		if !money.MatchString(s) {
			t.Errorf("revenue.%s = %v, want a money string", k, rev[k])
		}
	}
	trips, ok := it["upcomingTrips"].([]any)
	if !ok {
		t.Fatalf("upcomingTrips = %v, want an array: %s", it["upcomingTrips"], r.Raw)
	}
	if len(trips) != 0 {
		t.Errorf("upcomingTrips has %d entries, want 0 on the empty harness DB: %s", len(trips), r.Raw)
	}
	ci, _ := it["checkInToday"].(map[string]any)
	for _, k := range []string{"checkedIn", "expected", "trips"} {
		if _, ok := ci[k].(float64); !ok {
			t.Errorf("checkInToday.%s = %v, want a number", k, ci[k])
		}
	}
	if it["serverTime"] == nil {
		t.Errorf("serverTime missing: %s", r.Raw)
	}
}
