package models

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestOrderStatusAt(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		status enums.OrderStatus
		expiry time.Time
		want   enums.OrderStatus
	}{
		{"pending before deadline", enums.OrderStatusPendingPayment, now.Add(time.Second), enums.OrderStatusPendingPayment},
		{"pending at deadline", enums.OrderStatusPendingPayment, now, enums.OrderStatusExpired},
		{"pending after deadline", enums.OrderStatusPendingPayment, now.Add(-time.Second), enums.OrderStatusExpired},
		{"paid unchanged", enums.OrderStatusPaid, now.Add(-time.Hour), enums.OrderStatusPaid},
		{"cancelled unchanged", enums.OrderStatusCancelled, now.Add(time.Hour), enums.OrderStatusCancelled},
		{"expired unchanged", enums.OrderStatusExpired, now.Add(time.Hour), enums.OrderStatusExpired},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			o := Order{Status: tc.status, ExpiresAt: tc.expiry}
			if got := o.StatusAt(now); got != tc.want {
				t.Fatalf("StatusAt = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestDeadlineRuleShared pins Booking.StatusAt and Order.StatusAt to one
// deadline rule: at every instant around the deadline they agree.
func TestDeadlineRuleShared(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	for _, d := range []time.Duration{-time.Second, -time.Microsecond, 0, time.Microsecond, time.Second} {
		b := Booking{Status: enums.BookingStatusPendingPayment, ExpiresAt: now.Add(d)}
		o := Order{Status: enums.OrderStatusPendingPayment, ExpiresAt: now.Add(d)}
		bExpired := b.StatusAt(now) == enums.BookingStatusExpired
		oExpired := o.StatusAt(now) == enums.OrderStatusExpired
		if bExpired != oExpired || bExpired != deadlinePassed(now.Add(d), now) {
			t.Fatalf("deadline %v: booking expired %v, order expired %v", d, bExpired, oExpired)
		}
	}
}

func TestPaymentShownStatusOn(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	live := Order{Status: enums.OrderStatusPendingPayment, ExpiresAt: now.Add(time.Minute)}
	past := Order{Status: enums.OrderStatusPendingPayment, ExpiresAt: now}
	cancelled := Order{Status: enums.OrderStatusCancelled, ExpiresAt: now.Add(time.Minute)}
	paid := Order{Status: enums.OrderStatusPaid, ExpiresAt: now.Add(-time.Hour)}
	tests := []struct {
		name   string
		status enums.PaymentStatus
		order  Order
		want   enums.PaymentStatus
	}{
		{"pending with live order", enums.PaymentStatusPending, live, enums.PaymentStatusPending},
		{"pending past deadline", enums.PaymentStatusPending, past, enums.PaymentStatusExpired},
		{"pending on cancelled order", enums.PaymentStatusPending, cancelled, enums.PaymentStatusExpired},
		{"failed stays failed after deadline", enums.PaymentStatusFailed, past, enums.PaymentStatusFailed},
		{"refund required stays", enums.PaymentStatusRefundRequired, past, enums.PaymentStatusRefundRequired},
		{"succeeded stays on paid order", enums.PaymentStatusSucceeded, paid, enums.PaymentStatusSucceeded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := (Payment{Status: tc.status}).ShownStatusOn(tc.order, now); got != tc.want {
				t.Fatalf("ShownStatusOn = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestShownPaymentStatus(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	live := Order{Status: enums.OrderStatusPendingPayment, ExpiresAt: now.Add(time.Minute)}
	expired := Order{Status: enums.OrderStatusPendingPayment, ExpiresAt: now}
	storedExpired := Order{Status: enums.OrderStatusExpired, ExpiresAt: now.Add(-time.Minute)}
	cancelled := Order{Status: enums.OrderStatusCancelled, ExpiresAt: now.Add(time.Minute)}
	paidOrder := Order{Status: enums.OrderStatusPaid, ExpiresAt: now.Add(-time.Hour)}
	p := func(s enums.PaymentStatus) Payment { return Payment{Status: s} }
	tests := []struct {
		name     string
		order    Order
		ps       []Payment // newest first
		refunded bool
		want     enums.PaymentStatus
	}{
		{"no attempts, live", live, nil, false, enums.PaymentStatusPending},
		{"latest failed, live", live, []Payment{p(enums.PaymentStatusFailed)}, false, enums.PaymentStatusFailed},
		{"failed then pending", live, []Payment{p(enums.PaymentStatusPending), p(enums.PaymentStatusFailed)}, false, enums.PaymentStatusPending},
		{"any succeeded", paidOrder, []Payment{p(enums.PaymentStatusSucceeded), p(enums.PaymentStatusFailed)}, false, enums.PaymentStatusSucceeded},
		{"refund required, expired order", expired, []Payment{p(enums.PaymentStatusRefundRequired)}, false, enums.PaymentStatusRefundRequired},
		{"failed, expired order", expired, []Payment{p(enums.PaymentStatusFailed)}, false, enums.PaymentStatusExpired},
		{"failed, stored expired order", storedExpired, []Payment{p(enums.PaymentStatusFailed)}, false, enums.PaymentStatusExpired},
		{"failed, cancelled order", cancelled, []Payment{p(enums.PaymentStatusFailed)}, false, enums.PaymentStatusExpired},
		{"no attempts, expired order", expired, nil, false, enums.PaymentStatusExpired},
		{"refunded attempt", cancelled, []Payment{p(enums.PaymentStatusRefunded)}, false, enums.PaymentStatusRefunded},
		{"refunded and failed", cancelled, []Payment{p(enums.PaymentStatusRefunded), p(enums.PaymentStatusFailed)}, false, enums.PaymentStatusRefunded},
		{"refunded beats refund required", cancelled, []Payment{p(enums.PaymentStatusRefundRequired), p(enums.PaymentStatusRefunded)}, false, enums.PaymentStatusRefunded},
		{"booking refunded wins over succeeded", paidOrder, []Payment{p(enums.PaymentStatusSucceeded)}, true, enums.PaymentStatusRefunded},
		{"order with succeeded, booking not refunded", paidOrder, []Payment{p(enums.PaymentStatusSucceeded)}, false, enums.PaymentStatusSucceeded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ShownPaymentStatus(tc.order, tc.ps, tc.refunded, now); got != tc.want {
				t.Fatalf("ShownPaymentStatus = %q, want %q", got, tc.want)
			}
		})
	}
}
