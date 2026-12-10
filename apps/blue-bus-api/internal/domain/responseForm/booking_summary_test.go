package responseForm

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestNewBookingSummaryResponse_CancellationReason(t *testing.T) {
	now := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)
	if got := NewBookingSummaryResponse(usecase.BookingListItemView{}, now).CancellationReason; got != nil {
		t.Errorf("no reason = %q, want nil", *got)
	}
	r := enums.CancellationReasonTripCancelled
	got := NewBookingSummaryResponse(usecase.BookingListItemView{CancellationReason: &r}, now).CancellationReason
	if got == nil || *got != "trip_cancelled" {
		t.Errorf("reason = %v, want trip_cancelled", got)
	}
}

// toJSON marshals v and decodes it back into a generic map, so the tests
// assert the wire keys and values.
func toJSON(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func requireJSONEqual(t *testing.T, name string, got any, want string) {
	t.Helper()
	gotRaw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var g, w any
	if err := json.Unmarshal(gotRaw, &g); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	gs, _ := json.Marshal(g)
	ws, _ := json.Marshal(w)
	if string(gs) != string(ws) {
		t.Errorf("%s = %s, want %s", name, gs, ws)
	}
}

func pendingOrder() *usecase.PendingOrderView {
	return &usecase.PendingOrderView{
		Total:  decimal.RequireFromString("2600"),
		Others: []usecase.PendingOrderBookingView{{Reference: "P4R9TB", Total: decimal.RequireFromString("1300")}},
	}
}

func TestNewBookingSummaryResponse_OrderFields(t *testing.T) {
	now := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)
	m := toJSON(t, NewBookingSummaryResponse(usecase.BookingListItemView{OrderID: "01ORDER"}, now))
	if m["orderId"] != "01ORDER" {
		t.Errorf("orderId = %v, want 01ORDER", m["orderId"])
	}
	if v, ok := m["pendingOrder"]; !ok || v != nil {
		t.Errorf("pendingOrder = %v (present %v), want null", v, ok)
	}

	m = toJSON(t, NewBookingSummaryResponse(usecase.BookingListItemView{OrderID: "01ORDER", PendingOrder: pendingOrder()}, now))
	requireJSONEqual(t, "pendingOrder", m["pendingOrder"], `{"total":"2600.00","others":[{"reference":"P4R9TB","total":"1300.00"}]}`)

	m = toJSON(t, NewBookingSummaryResponse(usecase.BookingListItemView{
		PendingOrder: &usecase.PendingOrderView{Total: decimal.RequireFromString("1300")},
	}, now))
	requireJSONEqual(t, "one-way pendingOrder", m["pendingOrder"], `{"total":"1300.00","others":[]}`)
}

func TestNewBookingResponse_OrderPaymentFields(t *testing.T) {
	refundedAt := time.Date(2026, 12, 8, 3, 4, 5, 0, time.UTC)
	latest := enums.PaymentStatusSucceeded
	v := &usecase.BookingView{
		OrderID:             "01ORDER",
		PaymentStatus:       enums.PaymentStatusRefunded,
		LatestPaymentStatus: &latest,
		Refund:              &usecase.BookingRefundView{Amount: decimal.RequireFromString("1300"), RefundedAt: refundedAt},
	}
	m := toJSON(t, NewBookingResponse(v))
	if m["orderId"] != "01ORDER" || m["paymentStatus"] != "refunded" || m["latestPaymentStatus"] != "succeeded" {
		t.Errorf("orderId %v paymentStatus %v latestPaymentStatus %v", m["orderId"], m["paymentStatus"], m["latestPaymentStatus"])
	}
	requireJSONEqual(t, "refund", m["refund"], `{"amount":"1300.00","refundedAt":"2026-12-08T03:04:05Z"}`)
	if _, ok := m["payments"]; ok {
		t.Errorf("payments key present: %v", m["payments"])
	}
	if v, ok := m["pendingOrder"]; !ok || v != nil {
		t.Errorf("pendingOrder = %v (present %v), want null", v, ok)
	}

	m = toJSON(t, NewBookingResponse(&usecase.BookingView{PendingOrder: pendingOrder()}))
	for _, k := range []string{"latestPaymentStatus", "refund"} {
		if v, ok := m[k]; !ok || v != nil {
			t.Errorf("%s = %v (present %v), want null", k, v, ok)
		}
	}
	requireJSONEqual(t, "pendingOrder", m["pendingOrder"], `{"total":"2600.00","others":[{"reference":"P4R9TB","total":"1300.00"}]}`)
}

// tripCancelled is the booking's own trip, apart from cancellationReason: a
// booking cancelled with its order keeps trip_cancelled as its reason while
// its own trip still runs.
func TestTripCancelledOnBookingReads(t *testing.T) {
	now := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)
	for _, tc := range []bool{false, true} {
		if m := toJSON(t, NewBookingResponse(&usecase.BookingView{TripCancelled: tc})); m["tripCancelled"] != tc {
			t.Errorf("booking tripCancelled = %v, want %v", m["tripCancelled"], tc)
		}
		if m := toJSON(t, NewBookingSummaryResponse(usecase.BookingListItemView{TripCancelled: tc}, now)); m["tripCancelled"] != tc {
			t.Errorf("summary tripCancelled = %v, want %v", m["tripCancelled"], tc)
		}
	}
}

// cancelledWith is null unless the booking was cancelled with its order; then
// both reads name the other booking and its cancelled trip, in one shape.
func TestCancelledWithOnBookingReads(t *testing.T) {
	now := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)
	if m := toJSON(t, NewBookingResponse(&usecase.BookingView{})); m["cancelledWith"] != nil {
		t.Errorf("booking cancelledWith = %v, want null", m["cancelledWith"])
	}
	if m := toJSON(t, NewBookingSummaryResponse(usecase.BookingListItemView{}, now)); m["cancelledWith"] != nil {
		t.Errorf("summary cancelledWith = %v, want null", m["cancelledWith"])
	}
	cw := &usecase.CancelledWithView{PublicID: "B2", Reference: "RJ33ZR", Leg: usecase.BookingListLegView{
		TripPublicID: "T2", DepartureAt: time.Date(2026, 12, 12, 14, 0, 0, 0, time.UTC),
		ArrivalAt: time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC), TripCancelled: true,
	}}
	for name, m := range map[string]map[string]any{
		"booking": toJSON(t, NewBookingResponse(&usecase.BookingView{CancelledWith: cw})),
		"summary": toJSON(t, NewBookingSummaryResponse(usecase.BookingListItemView{CancelledWith: cw}, now)),
	} {
		got, _ := m["cancelledWith"].(map[string]any)
		trip, _ := got["trip"].(map[string]any)
		if got["id"] != "B2" || got["reference"] != "RJ33ZR" || trip["id"] != "T2" ||
			trip["departureAt"] != "2026-12-12T14:00:00Z" {
			t.Errorf("%s cancelledWith = %v", name, m["cancelledWith"])
		}
	}
}
