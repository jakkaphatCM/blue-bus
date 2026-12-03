package models

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestBookingStatusAt(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		status enums.BookingStatus
		expiry time.Time
		want   enums.BookingStatus
	}{
		{"pending before deadline", enums.BookingStatusPendingPayment, now.Add(time.Second), enums.BookingStatusPendingPayment},
		{"pending at deadline", enums.BookingStatusPendingPayment, now, enums.BookingStatusExpired},
		{"pending after deadline", enums.BookingStatusPendingPayment, now.Add(-time.Second), enums.BookingStatusExpired},
		{"cancelled unchanged", enums.BookingStatusCancelled, now.Add(-time.Hour), enums.BookingStatusCancelled},
		{"confirmed unchanged", enums.BookingStatusConfirmed, now.Add(-time.Hour), enums.BookingStatusConfirmed},
		{"expired unchanged", enums.BookingStatusExpired, now.Add(time.Hour), enums.BookingStatusExpired},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := Booking{Status: tc.status, ExpiresAt: tc.expiry}
			if got := b.StatusAt(now); got != tc.want {
				t.Fatalf("StatusAt = %q, want %q", got, tc.want)
			}
		})
	}
}
