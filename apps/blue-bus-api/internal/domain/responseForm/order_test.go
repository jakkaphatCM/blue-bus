package responseForm

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestNewOrderResponse_CreatedAt(t *testing.T) {
	created := time.Date(2026, 12, 8, 7, 55, 0, 0, time.UTC)
	m := toJSON(t, NewOrderResponse(&usecase.OrderView{CreatedAt: created}))
	if m["createdAt"] != "2026-12-08T07:55:00Z" {
		t.Errorf("createdAt = %v, want 2026-12-08T07:55:00Z", m["createdAt"])
	}
}

// Each booking of an order says whether its own trip was cancelled and why it
// was cancelled, so the order page marks only that booking as cancelled by
// the operator.
func TestNewOrderResponse_BookingCancellationFacts(t *testing.T) {
	r := enums.CancellationReasonTripCancelled
	m := toJSON(t, NewOrderResponse(&usecase.OrderView{Bookings: []usecase.OrderBookingView{
		{PublicID: "OUT", TripCancelled: true, CancellationReason: &r},
		{PublicID: "RET", CancellationReason: &r},
		{PublicID: "LIVE"},
	}}))
	bs, _ := m["bookings"].([]any)
	if len(bs) != 3 {
		t.Fatalf("bookings = %v", m["bookings"])
	}
	want := []struct {
		tripCancelled bool
		reason        any
	}{{true, "trip_cancelled"}, {false, "trip_cancelled"}, {false, nil}}
	for i, w := range want {
		b := bs[i].(map[string]any)
		if b["tripCancelled"] != w.tripCancelled {
			t.Errorf("bookings[%d].tripCancelled = %v, want %v", i, b["tripCancelled"], w.tripCancelled)
		}
		if v, ok := b["cancellationReason"]; !ok || v != w.reason {
			t.Errorf("bookings[%d].cancellationReason = %v (present %v), want %v", i, v, ok, w.reason)
		}
	}
}
