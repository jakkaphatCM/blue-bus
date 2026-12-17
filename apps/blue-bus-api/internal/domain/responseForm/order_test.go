package responseForm

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestNewOrderResponse_CreatedAt(t *testing.T) {
	created := time.Date(2026, 12, 8, 7, 55, 0, 0, time.UTC)
	m := toJSON(t, NewOrderResponse(&usecase.OrderView{CreatedAt: created}, "simulator"))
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
	}}, "simulator"))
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

// The order names the configured gateway, and an attempt carries its
// authorize URI (null when none).
func TestNewOrderResponse_PaymentGatewayAndAuthorizeURI(t *testing.T) {
	uri := "https://pay.test/3ds"
	m := toJSON(t, NewOrderResponse(&usecase.OrderView{Payments: []usecase.PaymentView{
		{PublicID: "P2", AuthorizeURI: &uri}, {PublicID: "P1"},
	}}, "omise"))
	if m["paymentGateway"] != "omise" {
		t.Errorf("paymentGateway = %v, want omise", m["paymentGateway"])
	}
	ps, _ := m["payments"].([]any)
	if len(ps) != 2 {
		t.Fatalf("payments = %v", m["payments"])
	}
	p0, p1 := ps[0].(map[string]any), ps[1].(map[string]any)
	if p0["authorizeUri"] != uri {
		t.Errorf("payments[0].authorizeUri = %v, want %s", p0["authorizeUri"], uri)
	}
	if v, ok := p1["authorizeUri"]; !ok || v != nil {
		t.Errorf("payments[1].authorizeUri = %v (present %v), want null", v, ok)
	}
}
