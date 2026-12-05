//go:build integration

package routers_test

import (
	"encoding/json"
	"net/http"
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
