package responseForm

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestNewAdminDashboardResponse_NilTripsIsEmptyArray(t *testing.T) {
	b, err := json.Marshal(NewAdminDashboardResponse(&usecase.AdminDashboardView{UpcomingTrips: nil}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"upcomingTrips":[]`) {
		t.Errorf("want upcomingTrips [], got %s", b)
	}
}

func TestNewAdminDashboardResponse_Shape(t *testing.T) {
	dep := time.Date(2026, 12, 12, 1, 0, 0, 0, time.UTC)
	v := &usecase.AdminDashboardView{
		ServerTime:       dep,
		RevenueToday:     decimal.RequireFromString("650"),
		RevenueLast7Days: decimal.RequireFromString("1300.5"),
		RevenueAllTime:   decimal.RequireFromString("52000"),
		UpcomingTrips: []usecase.DashboardTripView{{
			Trip:      usecase.AdminTripView{PublicID: "T1", DepartureAt: dep, ArrivalAt: dep.Add(2 * time.Hour), Status: enums.TripStatus("scheduled"), BusPlate: "11-1101"},
			SeatsSold: 12, Capacity: 45,
		}},
		CheckInToday: usecase.DashboardCheckIn{CheckedIn: 8, Expected: 30, Trips: 3},
	}
	b, err := json.Marshal(NewAdminDashboardResponse(v))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	rev := m["revenue"].(map[string]any)
	for k, want := range map[string]string{"today": "650.00", "last7Days": "1300.50", "allTime": "52000.00"} {
		if rev[k] != want {
			t.Errorf("revenue.%s = %v, want %s", k, rev[k], want)
		}
	}
	trips := m["upcomingTrips"].([]any)
	if len(trips) != 1 {
		t.Fatalf("trips = %d", len(trips))
	}
	trip := trips[0].(map[string]any)
	for _, k := range []string{"id", "departureAt", "origin", "destination", "busPlate", "seatsSold", "capacity"} {
		if _, ok := trip[k]; !ok {
			t.Errorf("trip is missing top-level key %q: %v", k, trip)
		}
	}
	ci := m["checkInToday"].(map[string]any)
	for k, want := range map[string]float64{"checkedIn": 8, "expected": 30, "trips": 3} {
		if ci[k] != want {
			t.Errorf("checkInToday.%s = %v, want %v", k, ci[k], want)
		}
	}
}
