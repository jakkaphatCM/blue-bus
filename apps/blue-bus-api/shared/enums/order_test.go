package enums

import "testing"

func TestOrderStatusValid(t *testing.T) {
	for _, s := range []OrderStatus{OrderStatusPendingPayment, OrderStatusPaid, OrderStatusExpired, OrderStatusCancelled} {
		if !s.Valid() {
			t.Fatalf("OrderStatus %q must be valid", s)
		}
	}
	for _, s := range []OrderStatus{"", "confirmed", "completed"} {
		if s.Valid() {
			t.Fatalf("OrderStatus %q must be invalid", s)
		}
	}
}
