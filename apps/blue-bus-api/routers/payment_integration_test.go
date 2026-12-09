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

// pay posts a payment with the given Idempotency-Key header ("" omits it).
func (h *holdHarness) pay(tok, bookingID, key string, body any) holdReply {
	h.t.Helper()
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(body); err != nil {
		h.t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/bookings/"+bookingID+"/payments", &buf)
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

// bookedFor creates a hold and a pending booking for tok and returns the booking ID.
func (h *holdHarness) bookedFor(tok string) string {
	h.t.Helper()
	holdID, tripID := h.hold(tok)
	r := h.do(http.MethodPost, "/api/v1/bookings", tok, bookingBody(holdID, tripID))
	if r.Status != http.StatusCreated {
		h.t.Fatalf("booking = %d %s", r.Status, r.Raw)
	}
	id, _ := r.Body.Data.Item["id"].(string)
	return id
}

func TestPaymentRoutes_CreateThenSameKey(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	bookingID := h.bookedFor(tok)
	body := map[string]any{"outcome": "success"}

	r := h.pay(tok, bookingID, "key-12345678", body)
	if r.Status != http.StatusCreated || r.Body.Data.Kind != "payment" {
		t.Fatalf("create = %d %s", r.Status, r.Raw)
	}
	it := r.Body.Data.Item
	id, _ := it["id"].(string)
	if len(id) != 26 || it["status"] != "pending" || it["amount"] != "1300.00" || it["failureReason"] != nil || it["resolvedAt"] != nil || it["createdAt"] == nil {
		t.Fatalf("item = %v", it)
	}

	r = h.pay(tok, bookingID, "key-12345678", body)
	if r.Status != http.StatusOK || r.Body.Data.Item["id"] != id {
		t.Fatalf("same key = %d %s, want 200 with id %s", r.Status, r.Raw, id)
	}
}

func TestPaymentRoutes_Validation(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	bookingID := h.bookedFor(tok)

	r := h.pay(tok, bookingID, "", map[string]any{"outcome": "success"})
	if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" ||
		len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Field != "Idempotency-Key" || r.Body.Error.Fields[0].Code != "REQUIRED" {
		t.Fatalf("missing key = %d %s", r.Status, r.Raw)
	}
	r = h.pay(tok, bookingID, "key-12345678", map[string]any{"outcome": "failure"})
	if r.Status != http.StatusBadRequest || len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Field != "failureReason" {
		t.Fatalf("failure without reason = %d %s", r.Status, r.Raw)
	}
}

func TestPaymentRoutes_OwnershipAndRole(t *testing.T) {
	h := newHoldHarness(t)
	owner := h.token("c@example.com", enums.RoleCustomer)
	other := h.token("d@example.com", enums.RoleCustomer)
	staff := h.token("s@example.com", enums.RoleStaff)
	bookingID := h.bookedFor(owner)
	body := map[string]any{"outcome": "success"}

	if r := h.pay(other, bookingID, "key-12345678", body); r.Status != http.StatusNotFound || r.Body.Error.Code != "BOOKING_NOT_FOUND" {
		t.Errorf("other customer = %d %s", r.Status, r.Raw)
	}
	if r := h.pay(staff, bookingID, "key-12345678", body); r.Status != http.StatusForbidden {
		t.Errorf("staff = %d %s", r.Status, r.Raw)
	}
	if r := h.pay("", bookingID, "key-12345678", body); r.Status != http.StatusUnauthorized {
		t.Errorf("anonymous = %d %s", r.Status, r.Raw)
	}
}

func TestPaymentRoutes_CallbackConfirmsBooking(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	bookingID := h.bookedFor(tok)
	r := h.pay(tok, bookingID, "key-12345678", map[string]any{"outcome": "success"})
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
	bookingID := h.bookedFor(tok)
	r := h.pay(tok, bookingID, "key-12345678", map[string]any{"outcome": "success"})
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
	bookingID := h.bookedFor(tok)
	r := h.pay(tok, bookingID, "key-12345678", map[string]any{"outcome": "success", "duplicateCallback": true})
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
		Tickets: repository.NewTicketRepository(db), Clock: later,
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
