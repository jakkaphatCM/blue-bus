//go:build integration

package routers_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

type listBody struct {
	Data struct {
		Kind       string           `json:"kind"`
		Items      []map[string]any `json:"items"`
		Pagination struct {
			Total       int64 `json:"total"`
			CurrentPage int64 `json:"currentPage"`
		} `json:"pagination"`
	} `json:"data"`
}

func (h *holdHarness) list(tok, query string) (holdReply, listBody) {
	r := h.do(http.MethodGet, "/api/v1/bookings"+query, tok, nil)
	var b listBody
	_ = json.Unmarshal([]byte(r.Raw), &b)
	return r, b
}

func (h *holdHarness) pendingBooking(tok string) {
	h.t.Helper()
	holdID, tripID := h.hold(tok)
	if r := h.do(http.MethodPost, "/api/v1/bookings", tok, bookingBody(holdID, tripID)); r.Status != http.StatusCreated {
		h.t.Fatalf("create = %d %s", r.Status, r.Raw)
	}
}

func TestBookingList_PendingThenConfirmed(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	h.pendingBooking(tok)

	r, b := h.list(tok, "?tab=upcoming")
	if r.Status != http.StatusOK || b.Data.Kind != "booking.summary" || len(b.Data.Items) != 1 {
		t.Fatalf("list = %d %s", r.Status, r.Raw)
	}
	it := b.Data.Items[0]
	legs, _ := it["legs"].([]any)
	if it["status"] != "pending_payment" || it["total"] != "1300.00" || it["passengerCount"] != float64(2) ||
		it["serverTime"] != "2026-12-02T18:30:00Z" || it["latestPaymentStatus"] != nil || len(legs) != 1 {
		t.Errorf("item = %v", it)
	}
	trip, _ := legs[0].(map[string]any)["trip"].(map[string]any)
	origin, _ := trip["origin"].(map[string]any)
	if s, _ := origin["province"].(string); s == "" {
		t.Errorf("origin.province missing: %v", trip)
	}
	if b.Data.Pagination.Total != 1 || b.Data.Pagination.CurrentPage != 1 {
		t.Errorf("pagination = %+v", b.Data.Pagination)
	}
	if _, hist := h.list(tok, "?tab=history"); len(hist.Data.Items) != 0 {
		t.Errorf("history = %v, want none", hist.Data.Items)
	}
}

func TestBookingList_NoSensitiveFields(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	h.pendingBooking(tok)
	r, _ := h.list(tok, "?tab=upcoming")
	for _, s := range []string{`"passengers"`, `"qrToken"`, `"contact"`, `"tickets"`, sampleNationalID, "Somchai Jaidee"} {
		if strings.Contains(r.Raw, s) {
			t.Errorf("list body contains %s: %s", s, r.Raw)
		}
	}
}

func TestBookingList_AuthAndRoles(t *testing.T) {
	h := newHoldHarness(t)
	if r := h.do(http.MethodGet, "/api/v1/bookings?tab=upcoming", "", nil); r.Status != http.StatusUnauthorized {
		t.Errorf("no token = %d, want 401", r.Status)
	}
	for _, role := range []enums.Role{enums.RoleStaff, enums.RoleAdmin} {
		tok := h.token(string(role)+"@example.com", role)
		if r := h.do(http.MethodGet, "/api/v1/bookings?tab=upcoming", tok, nil); r.Status != http.StatusForbidden {
			t.Errorf("%s = %d, want 403", role, r.Status)
		}
	}
}

func TestBookingList_Validation(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	r, _ := h.list(tok, "?tab=all&perPage=99")
	if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" {
		t.Fatalf("= %d %s", r.Status, r.Raw)
	}
	got := map[string]string{}
	for _, f := range r.Body.Error.Fields {
		got[f.Field] = f.Code
	}
	if got["tab"] != "INVALID_VALUE" || got["perPage"] != "INVALID_VALUE" || len(got) != 2 {
		t.Errorf("fields = %v", got)
	}
}

func TestBookingList_OtherUserNotListed(t *testing.T) {
	h := newHoldHarness(t)
	a := h.token("a@example.com", enums.RoleCustomer)
	b := h.token("b@example.com", enums.RoleCustomer)
	h.pendingBooking(a)
	for _, tab := range []string{"upcoming", "history"} {
		if _, l := h.list(b, "?tab="+tab); len(l.Data.Items) != 0 {
			t.Errorf("user B %s = %v, want none", tab, l.Data.Items)
		}
	}
}

// pendingRequest inserts a pending cancellation request for the booking.
func (h *holdHarness) pendingRequest(bookingID string) {
	h.t.Helper()
	err := h.db.Exec(`INSERT INTO cancellation_requests (public_id, booking_id, user_id, reason, status)
		SELECT ?, id, user_id, 'change_of_plans', 'pending' FROM bookings WHERE public_id = ?`, id.New(), bookingID).Error
	if err != nil {
		h.t.Fatal(err)
	}
}

func TestBookingList_CancellationRequestPending(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	bookingID := confirmedBooking(t, h, tok)

	_, b := h.list(tok, "?tab=upcoming")
	if len(b.Data.Items) != 1 || b.Data.Items[0]["cancellationRequestPending"] != false {
		t.Fatalf("before request: %v", b.Data.Items)
	}
	h.pendingRequest(bookingID)
	_, b = h.list(tok, "?tab=upcoming")
	if len(b.Data.Items) != 1 || b.Data.Items[0]["cancellationRequestPending"] != true {
		t.Fatalf("with request: %v", b.Data.Items)
	}
}

func TestBookingList_CancellationReason(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	h.pendingBooking(tok)

	_, b := h.list(tok, "?tab=upcoming")
	if len(b.Data.Items) != 1 || b.Data.Items[0]["cancellationReason"] != nil {
		t.Fatalf("before cancel: %v", b.Data.Items)
	}
	err := h.db.Exec(`UPDATE bookings SET status = 'cancelled', cancelled_at = now(),
		cancellation_reason = 'trip_cancelled'`).Error
	if err != nil {
		t.Fatal(err)
	}
	_, b = h.list(tok, "?tab=history")
	if len(b.Data.Items) != 1 || b.Data.Items[0]["cancellationReason"] != "trip_cancelled" {
		t.Fatalf("after cancel: %v", b.Data.Items)
	}
}
