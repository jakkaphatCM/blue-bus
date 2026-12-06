//go:build integration

package routers_test

import (
	"net/http"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// moveBookingOut moves the booking's trips three days later, so a
// cancellation request is still inside its deadline at seatNow.
func (h *holdHarness) moveBookingOut(bookingID string) {
	h.t.Helper()
	err := h.db.Exec(`UPDATE trips SET departure_at = departure_at + interval '3 days', arrival_at = arrival_at + interval '3 days'
		WHERE id IN (SELECT bi.trip_id FROM booking_items bi JOIN bookings b ON b.id = bi.booking_id WHERE b.public_id = ?)`, bookingID).Error
	if err != nil {
		h.t.Fatal(err)
	}
}

func cancellationRequestPath(bookingID string) string {
	return "/api/v1/bookings/" + bookingID + "/cancellation-request"
}

func TestCancellationRoutes_Validation(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	bookingID := confirmedBooking(t, h, tok)
	h.moveBookingOut(bookingID)
	path := cancellationRequestPath(bookingID)

	for _, c := range []struct {
		name        string
		body        map[string]any
		field, code string
	}{
		{"missing reason", map[string]any{}, "reason", "REQUIRED"},
		{"unknown reason", map[string]any{"reason": "x"}, "reason", "INVALID_VALUE"},
		{"other with a blank note", map[string]any{"reason": "other", "note": "   "}, "note", "REQUIRED"},
		{"501 Thai characters", map[string]any{"reason": "other", "note": strings.Repeat("ก", 501)}, "note", "TOO_LONG"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := h.do(http.MethodPost, path, tok, c.body)
			e := r.Body.Error
			if r.Status != http.StatusBadRequest || e.Code != "VALIDATION_FAILED" || len(e.Fields) != 1 ||
				e.Fields[0].Field != c.field || e.Fields[0].Code != c.code {
				t.Fatalf("= %d %s, want 400 %s/%s", r.Status, r.Raw, c.field, c.code)
			}
			if c.code == "TOO_LONG" && e.Fields[0].Params["max"] != float64(500) {
				t.Errorf("params = %v, want max 500", e.Fields[0].Params)
			}
		})
	}

	note := strings.Repeat("ก", 500)
	r := h.do(http.MethodPost, path, tok, map[string]any{"reason": "other", "note": note})
	if r.Status != http.StatusOK || r.Body.Data.Kind != "booking" {
		t.Fatalf("500 Thai characters = %d %s", r.Status, r.Raw)
	}
	c, _ := r.Body.Data.Item["cancellation"].(map[string]any)
	req, _ := c["request"].(map[string]any)
	if got, _ := req["note"].(string); req["status"] != "pending" || req["reason"] != "other" || utf8.RuneCountInString(got) != 500 {
		t.Errorf("request = %v", req)
	}

	r = h.do(http.MethodPost, path, tok, map[string]any{"reason": "change_of_plans"})
	if r.Status != http.StatusConflict || r.Body.Error.Code != "CANCELLATION_REQUEST_EXISTS" {
		t.Errorf("second request = %d %s, want 409 CANCELLATION_REQUEST_EXISTS", r.Status, r.Raw)
	}

	r = h.do(http.MethodDelete, path, tok, nil)
	c, _ = r.Body.Data.Item["cancellation"].(map[string]any)
	req, _ = c["request"].(map[string]any)
	if r.Status != http.StatusOK || req["status"] != "withdrawn" || c["allowed"] != true {
		t.Errorf("withdraw = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodDelete, path, tok, nil)
	if r.Status != http.StatusConflict || r.Body.Error.Code != "CANCELLATION_REQUEST_NOT_PENDING" {
		t.Errorf("withdraw again = %d %s, want 409 CANCELLATION_REQUEST_NOT_PENDING", r.Status, r.Raw)
	}

	r = h.do(http.MethodPost, "/api/v1/bookings/"+bookingID+"/cancel", tok, nil)
	if r.Status != http.StatusConflict || r.Body.Error.Code != "CANCELLATION_REQUIRES_REQUEST" {
		t.Errorf("cancel confirmed = %d %s, want 409 CANCELLATION_REQUIRES_REQUEST", r.Status, r.Raw)
	}
}

func TestCancellationRoutes_CancelUnpaid(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	bookingID := h.bookedFor(tok)
	path := "/api/v1/bookings/" + bookingID + "/cancel"

	for i := range 2 {
		r := h.do(http.MethodPost, path, tok, nil)
		if r.Status != http.StatusOK || r.Body.Data.Item["status"] != "cancelled" ||
			r.Body.Data.Item["cancellationReason"] != "customer" || r.Body.Data.Item["cancelledAt"] == nil {
			t.Fatalf("cancel #%d = %d %s", i+1, r.Status, r.Raw)
		}
	}

	r := h.do(http.MethodPost, cancellationRequestPath(bookingID), tok, map[string]any{"reason": "change_of_plans"})
	e := r.Body.Error
	if r.Status != http.StatusConflict || e.Code != "CANCELLATION_NOT_ALLOWED" || len(e.Fields) != 1 ||
		e.Fields[0].Field != "booking" || e.Fields[0].Code != "CANCELLATION_BLOCKED" || e.Fields[0].Params["reason"] != "not_cancellable" {
		t.Errorf("request on a cancelled booking = %d %s", r.Status, r.Raw)
	}
}

func TestCancellationRoutes_CancelWhilePaying(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	bookingID := h.bookedFor(tok)
	if r := h.pay(tok, bookingID, "key-12345678", map[string]any{"outcome": "success"}); r.Status != http.StatusCreated {
		t.Fatalf("pay = %d %s", r.Status, r.Raw)
	}
	r := h.do(http.MethodPost, "/api/v1/bookings/"+bookingID+"/cancel", tok, nil)
	e := r.Body.Error
	if r.Status != http.StatusConflict || e.Code != "CANCELLATION_NOT_ALLOWED" || len(e.Fields) != 1 ||
		e.Fields[0].Params["reason"] != "payment_in_progress" {
		t.Errorf("cancel while paying = %d %s", r.Status, r.Raw)
	}
}

func TestCancellationRoutes_RolesAndOwner(t *testing.T) {
	h := newHoldHarness(t)
	owner := h.token("c@example.com", enums.RoleCustomer)
	other := h.token("o@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	bookingID := h.bookedFor(owner)
	body := map[string]any{"reason": "change_of_plans"}
	routes := []struct{ method, path string }{
		{http.MethodPost, "/api/v1/bookings/" + bookingID + "/cancel"},
		{http.MethodPost, cancellationRequestPath(bookingID)},
		{http.MethodDelete, cancellationRequestPath(bookingID)},
	}
	for _, rt := range routes {
		if r := h.do(rt.method, rt.path, "", body); r.Status != http.StatusUnauthorized {
			t.Errorf("%s %s without token = %d, want 401", rt.method, rt.path, r.Status)
		}
		for name, tok := range map[string]string{"staff": staff, "admin": admin} {
			if r := h.do(rt.method, rt.path, tok, body); r.Status != http.StatusForbidden {
				t.Errorf("%s %s as %s = %d, want 403", rt.method, rt.path, name, r.Status)
			}
		}
		if r := h.do(rt.method, rt.path, other, body); r.Status != http.StatusNotFound || r.Body.Error.Code != "BOOKING_NOT_FOUND" {
			t.Errorf("%s %s as another customer = %d %s, want 404 BOOKING_NOT_FOUND", rt.method, rt.path, r.Status, r.Raw)
		}
	}
	unknown := "/api/v1/bookings/" + id.New() + "/cancel"
	if r := h.do(http.MethodPost, unknown, owner, nil); r.Status != http.StatusNotFound || r.Body.Error.Code != "BOOKING_NOT_FOUND" {
		t.Errorf("unknown booking = %d %s", r.Status, r.Raw)
	}
}
