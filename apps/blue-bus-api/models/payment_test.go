package models

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// The tests below cover the deprecated booking-keyed wrappers (ShownStatus,
// PaymentSummary) over ShownStatusOn and ShownPaymentStatus; Task 9 deletes
// them with the wrappers. The rules themselves are tested in order_test.go.

func TestPaymentShownStatus_BookingWrapper(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	live := Booking{Status: enums.BookingStatusPendingPayment, ExpiresAt: now.Add(time.Minute)}
	past := Booking{Status: enums.BookingStatusPendingPayment, ExpiresAt: now}
	cancelled := Booking{Status: enums.BookingStatusCancelled, ExpiresAt: now.Add(time.Minute)}
	tests := []struct {
		name    string
		status  enums.PaymentStatus
		booking Booking
		want    enums.PaymentStatus
	}{
		{"pending with live booking", enums.PaymentStatusPending, live, enums.PaymentStatusPending},
		{"pending past deadline", enums.PaymentStatusPending, past, enums.PaymentStatusExpired},
		{"pending on cancelled booking", enums.PaymentStatusPending, cancelled, enums.PaymentStatusExpired},
		{"failed stays failed after deadline", enums.PaymentStatusFailed, past, enums.PaymentStatusFailed},
		{"refund required stays", enums.PaymentStatusRefundRequired, past, enums.PaymentStatusRefundRequired},
		{"succeeded stays on confirmed booking", enums.PaymentStatusSucceeded, Booking{Status: enums.BookingStatusConfirmed, ExpiresAt: now.Add(-time.Hour)}, enums.PaymentStatusSucceeded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := (Payment{Status: tc.status}).ShownStatus(tc.booking, now); got != tc.want {
				t.Fatalf("ShownStatus = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPaymentSummary_BookingWrapper(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	live := Booking{Status: enums.BookingStatusPendingPayment, ExpiresAt: now.Add(time.Minute)}
	expired := Booking{Status: enums.BookingStatusPendingPayment, ExpiresAt: now}
	cancelled := Booking{Status: enums.BookingStatusCancelled, ExpiresAt: now.Add(time.Minute)}
	confirmed := Booking{Status: enums.BookingStatusConfirmed, ExpiresAt: now.Add(-time.Hour)}
	p := func(s enums.PaymentStatus) Payment { return Payment{Status: s} }
	tests := []struct {
		name    string
		booking Booking
		ps      []Payment // newest first
		want    enums.PaymentStatus
	}{
		{"no attempts, live", live, nil, enums.PaymentStatusPending},
		{"latest failed, live", live, []Payment{p(enums.PaymentStatusFailed)}, enums.PaymentStatusFailed},
		{"failed then pending", live, []Payment{p(enums.PaymentStatusPending), p(enums.PaymentStatusFailed)}, enums.PaymentStatusPending},
		{"any succeeded", confirmed, []Payment{p(enums.PaymentStatusSucceeded), p(enums.PaymentStatusFailed)}, enums.PaymentStatusSucceeded},
		{"refund required, expired booking", expired, []Payment{p(enums.PaymentStatusRefundRequired)}, enums.PaymentStatusRefundRequired},
		{"failed, expired booking", expired, []Payment{p(enums.PaymentStatusFailed)}, enums.PaymentStatusExpired},
		{"failed, cancelled booking", cancelled, []Payment{p(enums.PaymentStatusFailed)}, enums.PaymentStatusExpired},
		{"no attempts, expired booking", expired, nil, enums.PaymentStatusExpired},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := PaymentSummary(tc.booking, tc.ps, now); got != tc.want {
				t.Fatalf("PaymentSummary = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPaymentSummary_BookingWrapperRefunded(t *testing.T) {
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	cancelled := Booking{Status: enums.BookingStatusCancelled, ExpiresAt: now.Add(-time.Hour)}
	p := func(s enums.PaymentStatus) Payment { return Payment{Status: s} }
	for name, ps := range map[string][]Payment{
		"refunded":                  {p(enums.PaymentStatusRefunded)},
		"refunded and failed":       {p(enums.PaymentStatusRefunded), p(enums.PaymentStatusFailed)},
		"refunded, refund_required": {p(enums.PaymentStatusRefundRequired), p(enums.PaymentStatusRefunded)},
	} {
		t.Run(name, func(t *testing.T) {
			if got := PaymentSummary(cancelled, ps, now); got != enums.PaymentStatusRefunded {
				t.Fatalf("PaymentSummary = %q, want refunded", got)
			}
		})
	}
}
