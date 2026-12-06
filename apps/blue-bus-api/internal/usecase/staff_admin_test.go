package usecase

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

func TestTripAssignability(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, clock.Bangkok)
	start := clock.StartOfDay(now)
	cases := []struct {
		name   string
		status enums.TripStatus
		dep    time.Time
		ok     bool
		reason string
	}{
		{"scheduled at start of day", enums.TripStatusScheduled, start, true, ""},
		{"scheduled just before start of day", enums.TripStatusScheduled, start.Add(-time.Nanosecond), false, "past"},
		{"departed today", enums.TripStatusDeparted, now.Add(-2 * time.Hour), true, ""},
		{"cancelled tomorrow", enums.TripStatusCancelled, now.Add(24 * time.Hour), false, "cancelled"},
		{"completed today", enums.TripStatusCompleted, now.Add(-3 * time.Hour), false, "completed"},
		{"cancelled yesterday", enums.TripStatusCancelled, now.Add(-24 * time.Hour), false, "cancelled"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ok, reason := tripAssignability(models.Trip{Status: tc.status, DepartureAt: tc.dep}, now)
			if ok != tc.ok || reason != tc.reason {
				t.Fatalf("got %v %q, want %v %q", ok, reason, tc.ok, tc.reason)
			}
		})
	}
}
