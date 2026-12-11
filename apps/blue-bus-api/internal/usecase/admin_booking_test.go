package usecase

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestAdminBookingStatus(t *testing.T) {
	now := time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)
	later, earlier := now.Add(time.Hour), now.Add(-time.Hour)
	cases := []struct {
		name        string
		status      enums.BookingStatus
		expiresAt   time.Time
		lastArrival time.Time
		want        enums.AdminBookingStatus
	}{
		{"pending before deadline", enums.BookingStatusPendingPayment, later, later, enums.AdminBookingStatusPendingPayment},
		{"pending at deadline", enums.BookingStatusPendingPayment, now, later, enums.AdminBookingStatusExpired},
		{"stored expired", enums.BookingStatusExpired, earlier, later, enums.AdminBookingStatusExpired},
		{"confirmed before arrival", enums.BookingStatusConfirmed, earlier, later, enums.AdminBookingStatusConfirmed},
		{"confirmed at arrival", enums.BookingStatusConfirmed, earlier, now, enums.AdminBookingStatusTravelled},
		{"confirmed after arrival", enums.BookingStatusConfirmed, earlier, earlier, enums.AdminBookingStatusTravelled},
		{"cancelled after arrival", enums.BookingStatusCancelled, earlier, earlier, enums.AdminBookingStatusCancelled},
	}
	for _, c := range cases {
		b := models.Booking{Status: c.status, ExpiresAt: c.expiresAt}
		if got := adminBookingStatus(&b, c.lastArrival, now); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}
