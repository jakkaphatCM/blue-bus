//go:build integration

package routers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ticketqr"
)

// confirmedBooking books for tok, pays through the signed callback and returns
// the confirmed booking's public ID.
func confirmedBooking(t *testing.T, h *holdHarness, tok string) string {
	t.Helper()
	bookingID := h.bookedFor(tok)
	r := h.pay(tok, bookingID, "key-12345678", map[string]any{"outcome": "success"})
	paymentID, _ := r.Body.Data.Item["id"].(string)
	raw, _ := json.Marshal(map[string]any{"paymentId": paymentID, "outcome": "success"})
	r = h.callback(raw, signedHeaders(raw))
	if r.Status != http.StatusOK || r.Body.Data.Item["status"] != "succeeded" {
		t.Fatalf("callback = %d %s", r.Status, r.Raw)
	}
	return bookingID
}

func TestTickets_BookingShowsQRToken(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	bookingID := confirmedBooking(t, h, tok)
	secret := []byte(paymentTestSecret + "-ticket")

	tickets := func() []map[string]any {
		r := h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, tok, nil)
		if r.Status != http.StatusOK {
			t.Fatalf("get booking = %d %s", r.Status, r.Raw)
		}
		raw, _ := r.Body.Data.Item["tickets"].([]any)
		out := make([]map[string]any, len(raw))
		for i, x := range raw {
			out[i], _ = x.(map[string]any)
		}
		return out
	}

	ts := tickets()
	if len(ts) < 2 {
		t.Fatalf("tickets = %v, want at least 2", ts)
	}
	for _, tk := range ts {
		token, _ := tk["qrToken"].(string)
		got, err := ticketqr.Verify(secret, token)
		if err != nil || got != tk["id"] {
			t.Errorf("ticket %v qrToken %q verifies to %q, %v", tk["id"], token, got, err)
		}
	}

	cancelled, _ := ts[0]["id"].(string)
	if err := h.db.Exec(`UPDATE tickets SET status = 'cancelled' WHERE public_id = ?`, cancelled).Error; err != nil {
		t.Fatal(err)
	}
	// A confirmed booking whose tickets were later cancelled still downloads.
	if w := h.pdf(tok, bookingID, ""); w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/pdf" {
		t.Errorf("pdf after cancel = %d %q, want 200 application/pdf", w.Code, w.Header().Get("Content-Type"))
	}
	for _, tk := range tickets() {
		if tk["id"] == cancelled {
			if v, ok := tk["qrToken"]; !ok || v != nil {
				t.Errorf("cancelled ticket qrToken = %v (present %v), want null", v, ok)
			}
		} else if s, _ := tk["qrToken"].(string); s == "" {
			t.Errorf("valid ticket %v lost its qrToken", tk["id"])
		}
	}
}

func (h *holdHarness) pdf(tok, bookingID, query string) *httptest.ResponseRecorder {
	h.t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/bookings/"+bookingID+"/tickets.pdf"+query, nil)
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, req)
	return w
}

func TestTicketsPDF_Access(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	other := h.token("o@example.com", enums.RoleCustomer)
	admin := h.token("a@example.com", enums.RoleAdmin)
	staff := h.token("s@example.com", enums.RoleStaff)
	bookingID := confirmedBooking(t, h, tok)

	w := h.pdf(tok, bookingID, "")
	if w.Code != http.StatusOK || !bytes.HasPrefix(w.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("owner = %d, body %.20q", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q", cc)
	}
	if cd := w.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, `attachment; filename="bluebus-`) || !strings.HasSuffix(cd, `.pdf"`) {
		t.Errorf("Content-Disposition = %q", cd)
	}

	if w := h.pdf(other, bookingID, ""); w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "BOOKING_NOT_FOUND") {
		t.Errorf("other customer = %d %s", w.Code, w.Body.String())
	}
	if w := h.pdf(admin, bookingID, ""); w.Code != http.StatusOK {
		t.Errorf("admin = %d %s", w.Code, w.Body.String())
	}
	if w := h.pdf(admin, "01JDX3M8Q5Z7K2V9W4Y6T1R0PA", ""); w.Code != http.StatusNotFound {
		t.Errorf("admin unknown = %d", w.Code)
	}
	if w := h.pdf(staff, bookingID, ""); w.Code != http.StatusForbidden {
		t.Errorf("staff = %d", w.Code)
	}
	if w := h.pdf("", bookingID, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("anonymous = %d", w.Code)
	}
	if w := h.pdf(tok, bookingID, "?lang=en"); w.Code != http.StatusOK {
		t.Errorf("lang=en = %d", w.Code)
	}
	w = h.pdf(tok, bookingID, "?lang=fr")
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "VALIDATION_FAILED") ||
		!strings.Contains(w.Body.String(), `"field":"lang"`) || !strings.Contains(w.Body.String(), "INVALID_VALUE") {
		t.Errorf("lang=fr = %d %s", w.Code, w.Body.String())
	}

	pending := h.bookedFor(h.token("p@example.com", enums.RoleCustomer))
	if w := h.pdf(admin, pending, ""); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "TICKETS_NOT_AVAILABLE") {
		t.Errorf("pending = %d %s", w.Code, w.Body.String())
	}
}
