//go:build integration

package routers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/worker"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/paysig"
)

const paymentTestSecret = "integration-payment-secret-32-bytes-long"

// pay posts a payment on the order with the given Idempotency-Key header
// ("" omits it).
func (h *holdHarness) pay(tok, orderID, key string, body any) holdReply {
	h.t.Helper()
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(body); err != nil {
		h.t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders/"+orderID+"/payments", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tok)
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	return h.serve(req)
}

func (h *holdHarness) serve(req *http.Request) holdReply {
	h.t.Helper()
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, req)
	r := holdReply{Status: w.Code, Raw: w.Body.String()}
	if w.Body.Len() > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &r.Body); err != nil {
			h.t.Fatalf("decode %q: %v", r.Raw, err)
		}
	}
	return r
}

// callback posts raw to the callback route, signing with ts/secret unless sig is overridden.
func (h *holdHarness) callback(raw []byte, headers map[string]string) holdReply {
	h.t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/callback", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return h.serve(req)
}

func signedHeaders(raw []byte) map[string]string {
	ts := seatNow.Unix()
	return map[string]string{
		paysig.HeaderTimestamp: strconv.FormatInt(ts, 10),
		paysig.HeaderSignature: paysig.Sign([]byte(paymentTestSecret), ts, raw),
	}
}

// paidOrder creates a one-way order for tok, pays for it through the signed
// callback and returns the order and its confirmed booking's IDs.
func (h *holdHarness) paidOrder(tok string) (orderID, bookingID string) {
	h.t.Helper()
	orderID, bookingID = h.order(tok)
	r := h.pay(tok, orderID, "key-12345678", map[string]any{"outcome": "success"})
	paymentID, _ := r.Body.Data.Item["id"].(string)
	raw, _ := json.Marshal(map[string]any{"paymentId": paymentID, "outcome": "success"})
	r = h.callback(raw, signedHeaders(raw))
	if r.Status != http.StatusOK || r.Body.Data.Item["status"] != "succeeded" {
		h.t.Fatalf("callback = %d %s", r.Status, r.Raw)
	}
	return orderID, bookingID
}

func TestPaymentRoutes_CreateThenSameKey(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	orderID, _ := h.order(tok)
	body := map[string]any{"outcome": "success"}

	r := h.pay(tok, orderID, "key-12345678", body)
	if r.Status != http.StatusCreated || r.Body.Data.Kind != "payment" {
		t.Fatalf("create = %d %s", r.Status, r.Raw)
	}
	it := r.Body.Data.Item
	id, _ := it["id"].(string)
	if len(id) != 26 || it["status"] != "pending" || it["amount"] != "1300.00" || it["failureReason"] != nil || it["resolvedAt"] != nil || it["createdAt"] == nil {
		t.Fatalf("item = %v", it)
	}

	r = h.pay(tok, orderID, "key-12345678", body)
	if r.Status != http.StatusOK || r.Body.Data.Item["id"] != id {
		t.Fatalf("same key = %d %s, want 200 with id %s", r.Status, r.Raw, id)
	}
}

func TestPaymentRoutes_Validation(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	orderID, _ := h.order(tok)

	r := h.pay(tok, orderID, "", map[string]any{"outcome": "success"})
	if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" ||
		len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Field != "Idempotency-Key" || r.Body.Error.Fields[0].Code != "REQUIRED" {
		t.Fatalf("missing key = %d %s", r.Status, r.Raw)
	}
	r = h.pay(tok, orderID, "key-12345678", map[string]any{"outcome": "failure"})
	if r.Status != http.StatusBadRequest || len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Field != "failureReason" {
		t.Fatalf("failure without reason = %d %s", r.Status, r.Raw)
	}
}

func TestPaymentRoutes_OwnershipAndRole(t *testing.T) {
	h := newHoldHarness(t)
	owner := h.token("c@example.com", enums.RoleCustomer)
	other := h.token("d@example.com", enums.RoleCustomer)
	staff := h.token("s@example.com", enums.RoleStaff)
	orderID, bookingID := h.order(owner)
	body := map[string]any{"outcome": "success"}

	if r := h.pay(other, orderID, "key-12345678", body); r.Status != http.StatusNotFound || r.Body.Error.Code != "ORDER_NOT_FOUND" {
		t.Errorf("other customer = %d %s", r.Status, r.Raw)
	}
	// A booking's ID does not name its order.
	if r := h.pay(owner, bookingID, "key-12345678", body); r.Status != http.StatusNotFound || r.Body.Error.Code != "ORDER_NOT_FOUND" {
		t.Errorf("booking id = %d %s", r.Status, r.Raw)
	}
	if r := h.pay(staff, orderID, "key-12345678", body); r.Status != http.StatusForbidden {
		t.Errorf("staff = %d %s", r.Status, r.Raw)
	}
	if r := h.pay("", orderID, "key-12345678", body); r.Status != http.StatusUnauthorized {
		t.Errorf("anonymous = %d %s", r.Status, r.Raw)
	}
}

func TestPaymentRoutes_CallbackConfirmsBooking(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	orderID, bookingID := h.order(tok)
	r := h.pay(tok, orderID, "key-12345678", map[string]any{"outcome": "success"})
	paymentID, _ := r.Body.Data.Item["id"].(string)

	raw, _ := json.Marshal(map[string]any{"paymentId": paymentID, "outcome": "success"})
	r = h.callback(raw, signedHeaders(raw))
	if r.Status != http.StatusOK || r.Body.Data.Kind != "payment.callback" || r.Body.Data.Item["status"] != "succeeded" {
		t.Fatalf("callback = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, tok, nil)
	if r.Body.Data.Item["status"] != "confirmed" || r.Body.Data.Item["paymentStatus"] != "succeeded" {
		t.Fatalf("booking = %s", r.Raw)
	}

	// Redelivery is idempotent.
	r = h.callback(raw, signedHeaders(raw))
	if r.Status != http.StatusOK || r.Body.Data.Item["status"] != "succeeded" {
		t.Errorf("redelivery = %d %s", r.Status, r.Raw)
	}
}

func TestPaymentRoutes_CallbackRejectsBadSignature(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	orderID, bookingID := h.order(tok)
	r := h.pay(tok, orderID, "key-12345678", map[string]any{"outcome": "success"})
	paymentID, _ := r.Body.Data.Item["id"].(string)

	raw, _ := json.Marshal(map[string]any{"paymentId": paymentID, "outcome": "success"})
	hdr := signedHeaders(raw)
	tampered, _ := json.Marshal(map[string]any{"paymentId": paymentID, "outcome": "failure", "failureReason": "card_declined"})
	for name, c := range map[string]struct {
		body []byte
		hdr  map[string]string
	}{
		"tampered body":     {tampered, hdr},
		"missing headers":   {raw, nil},
		"missing signature": {raw, map[string]string{paysig.HeaderTimestamp: hdr[paysig.HeaderTimestamp]}},
	} {
		r := h.callback(c.body, c.hdr)
		if r.Status != http.StatusUnauthorized || r.Body.Error.Code != "INVALID_SIGNATURE" {
			t.Errorf("%s = %d %s", name, r.Status, r.Raw)
		}
	}
	r = h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, tok, nil)
	if r.Body.Data.Item["status"] != "pending_payment" || r.Body.Data.Item["paymentStatus"] != "pending" {
		t.Errorf("booking changed after rejected callbacks: %s", r.Raw)
	}
}

func TestPaymentRoutes_CallbackUnknownPaymentIgnoredAndBadJSON(t *testing.T) {
	h := newHoldHarness(t)
	raw, _ := json.Marshal(map[string]any{"paymentId": "01JDX3M8Q5Z7K2V9W4Y6T1R0ZZ", "outcome": "success"})
	r := h.callback(raw, signedHeaders(raw))
	if r.Status != http.StatusOK || r.Body.Data.Item["status"] != "ignored" {
		t.Fatalf("unknown = %d %s", r.Status, r.Raw)
	}
	bad := []byte("{not json")
	r = h.callback(bad, signedHeaders(bad))
	if r.Status != http.StatusBadRequest {
		t.Errorf("verified bad JSON = %d %s, want 400", r.Status, r.Raw)
	}
}

// A payment attempt becomes a confirmed booking through the worker alone: it
// claims the due row, signs the callback and POSTs it to the real engine
// (the duplicate flag sends it twice in parallel).
func TestPaymentFlow_EndToEnd(t *testing.T) {
	h := newHoldHarness(t)
	srv := httptest.NewServer(h.h)
	defer srv.Close()

	tok := h.token("c@example.com", enums.RoleCustomer)
	orderID, bookingID := h.order(tok)
	r := h.pay(tok, orderID, "key-12345678", map[string]any{"outcome": "success", "duplicateCallback": true})
	if r.Status != http.StatusCreated {
		t.Fatalf("pay = %d %s", r.Status, r.Raw)
	}

	// The attempt is due 2s after seatNow; the worker's usecase reads a clock past that.
	later := func() time.Time { return seatNow.Add(5 * time.Second) }
	db := h.db
	payments := usecase.NewPaymentUsecase(usecase.PaymentDeps{
		Tx: db, Users: repository.NewUserRepository(db), Trips: repository.NewTripRepository(db), Seats: repository.NewTripSeatRepository(db),
		Holds: repository.NewHoldRepository(db), Orders: repository.NewOrderRepository(db),
		Bookings: repository.NewBookingRepository(db), Payments: repository.NewPaymentRepository(db),
		Tickets: repository.NewTicketRepository(db), PaymentRefunds: repository.NewPaymentRefundRepository(db), Clock: later,
	})
	// The signature is stamped with the handler's clock so it verifies.
	sender := worker.NewCallbackSender(srv.URL+"/api/v1/payments/callback", []byte(paymentTestSecret), func() time.Time { return seatNow })

	if n := worker.DeliverDueCallbacks(t.Context(), payments, sender, zap.NewNop()); n != 1 {
		t.Fatalf("delivered = %d, want 1", n)
	}
	r = h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, tok, nil)
	if r.Body.Data.Item["status"] != "confirmed" || r.Body.Data.Item["paymentStatus"] != "succeeded" {
		t.Fatalf("booking = %s", r.Raw)
	}
	if n := worker.DeliverDueCallbacks(t.Context(), payments, sender, zap.NewNop()); n != 0 {
		t.Fatalf("second cycle delivered = %d, want 0 (marked delivered)", n)
	}
}

// One payment covers the round-trip order: the callback confirms both
// bookings, each with its own share and tickets.
func TestPaymentRoutes_OnOrder(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	holdID, out, ret := h.roundTrip(tok)
	order := h.createOrder(tok, holdID, out, ret)
	orderID, _ := order["id"].(string)

	r := h.pay(tok, orderID, "key-12345678", map[string]any{"outcome": "success"})
	if r.Status != http.StatusCreated || r.Body.Data.Kind != "payment" || r.Body.Data.Item["amount"] != "2600.00" ||
		r.Body.Data.Item["status"] != "pending" {
		t.Fatalf("pay = %d %s", r.Status, r.Raw)
	}
	paymentID, _ := r.Body.Data.Item["id"].(string)

	r = h.do(http.MethodGet, "/api/v1/orders/"+orderID, tok, nil)
	ps, _ := r.Body.Data.Item["payments"].([]any)
	if r.Body.Data.Item["paymentStatus"] != "pending" || len(ps) != 1 || ps[0].(map[string]any)["id"] != paymentID {
		t.Fatalf("order while paying = %s", r.Raw)
	}

	raw, _ := json.Marshal(map[string]any{"paymentId": paymentID, "outcome": "success"})
	if r = h.callback(raw, signedHeaders(raw)); r.Status != http.StatusOK || r.Body.Data.Item["status"] != "succeeded" {
		t.Fatalf("callback = %d %s", r.Status, r.Raw)
	}

	r = h.do(http.MethodGet, "/api/v1/orders/"+orderID, tok, nil)
	it := r.Body.Data.Item
	ps, _ = it["payments"].([]any)
	if it["status"] != "paid" || it["paidAt"] == nil || it["paymentStatus"] != "succeeded" || it["total"] != "2600.00" ||
		len(ps) != 1 || ps[0].(map[string]any)["status"] != "succeeded" {
		t.Fatalf("order after callback = %s", r.Raw)
	}
	for _, b := range orderBookings(it) {
		if b["status"] != "confirmed" || b["total"] != "1300.00" || b["refund"] != nil {
			t.Errorf("order booking = %v", b)
		}
		bookingID, _ := b["id"].(string)
		r := h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, tok, nil)
		bk := r.Body.Data.Item
		tickets, _ := bk["tickets"].([]any)
		if bk["status"] != "confirmed" || bk["orderId"] != orderID || bk["paymentStatus"] != "succeeded" ||
			bk["latestPaymentStatus"] != "succeeded" || bk["pendingOrder"] != nil || len(tickets) != 2 {
			t.Errorf("booking %s = %s", bookingID, r.Raw)
		}
		if _, ok := bk["payments"]; ok {
			t.Errorf("booking %s carries the order's attempts: %s", bookingID, r.Raw)
		}
	}

	// A paid order cannot be paid again.
	r = h.pay(tok, orderID, "key-87654321", map[string]any{"outcome": "success"})
	e := r.Body.Error
	if r.Status != http.StatusConflict || e.Code != "BOOKING_NOT_PAYABLE" || len(e.Fields) != 1 ||
		e.Fields[0].Field != "orderId" || e.Fields[0].Params["status"] != "paid" {
		t.Errorf("pay again = %d %s", r.Status, r.Raw)
	}
}
