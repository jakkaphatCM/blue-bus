//go:build integration

package routers_test

import (
	"net/http"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func TestBookingRoutes_RequiresCustomer(t *testing.T) {
	h := newHoldHarness(t)
	staff := h.token("staff@example.com", enums.RoleStaff)
	routes := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/bookings?tab=upcoming"},
		{http.MethodGet, "/api/v1/bookings/01JDX3M8Q5Z7K2V9W4Y6T1R0PA"},
	}
	for _, rt := range routes {
		if r := h.do(rt.method, rt.path, "", nil); r.Status != http.StatusUnauthorized {
			t.Errorf("%s %s without token = %d, want 401", rt.method, rt.path, r.Status)
		}
		if r := h.do(rt.method, rt.path, staff, nil); r.Status != http.StatusForbidden {
			t.Errorf("%s %s as staff = %d, want 403", rt.method, rt.path, r.Status)
		}
	}
}

func TestBookingRoutes_GetOtherUser404(t *testing.T) {
	h := newHoldHarness(t)
	a := h.token("a@example.com", enums.RoleCustomer)
	b := h.token("b@example.com", enums.RoleCustomer)
	_, bookingID := h.order(a)

	if r := h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, a, nil); r.Status != http.StatusOK || r.Body.Data.Kind != "booking" {
		t.Fatalf("owner = %d %s", r.Status, r.Raw)
	}
	r := h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, b, nil)
	if r.Status != http.StatusNotFound || r.Body.Error.Code != "BOOKING_NOT_FOUND" {
		t.Errorf("other's booking = %d %s, want 404 BOOKING_NOT_FOUND", r.Status, r.Raw)
	}
}

// The booking-level checkout paths are gone: creating, the live booking and
// the unpaid cancel moved to /api/v1/orders, and so did payment.
func TestBookingRoutes_RemovedPaths(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	orderID, bookingID := h.order(tok)

	// GET "" still lives on this path, so POST is a wrong method.
	if r := h.do(http.MethodPost, "/api/v1/bookings", tok, orderBody(id.New())); r.Status != http.StatusMethodNotAllowed {
		t.Errorf("POST /bookings = %d %s, want 405", r.Status, r.Raw)
	}
	// "current" now falls through to /:bookingId.
	if r := h.do(http.MethodGet, "/api/v1/bookings/current", tok, nil); r.Status != http.StatusNotFound || r.Body.Error.Code != "BOOKING_NOT_FOUND" {
		t.Errorf("GET /bookings/current = %d %s, want 404 BOOKING_NOT_FOUND", r.Status, r.Raw)
	}
	for _, path := range []string{"/api/v1/bookings/" + bookingID + "/cancel", "/api/v1/bookings/" + bookingID + "/payments"} {
		r := h.do(http.MethodPost, path, tok, map[string]any{"outcome": "success"})
		if r.Status != http.StatusNotFound || r.Body.Error.Code != "ENDPOINT_NOT_FOUND" {
			t.Errorf("POST %s = %d %s, want 404 ENDPOINT_NOT_FOUND", path, r.Status, r.Raw)
		}
	}
	if r := h.do(http.MethodGet, "/api/v1/orders/"+orderID, tok, nil); r.Body.Data.Item["status"] != "pending_payment" {
		t.Errorf("order after the removed paths = %s", r.Raw)
	}
}

func TestBookingRoutes_CancellationShape(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	bookingID := confirmedBooking(t, h, tok)

	get := func() map[string]any {
		r := h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, tok, nil)
		if r.Status != http.StatusOK {
			t.Fatalf("get = %d %s", r.Status, r.Raw)
		}
		return r.Body.Data.Item
	}
	item := get()
	for _, k := range []string{"cancelledAt", "cancellationReason"} {
		if v, ok := item[k]; !ok || v != nil {
			t.Errorf("%s = %v (present %v), want null", k, v, ok)
		}
	}
	c, _ := item["cancellation"].(map[string]any)
	for _, k := range []string{"kind", "allowed", "reason", "deadline", "requestDeadline", "request"} {
		if _, ok := c[k]; !ok {
			t.Errorf("cancellation.%s missing: %v", k, c)
		}
	}
	if c["kind"] != "request" || c["requestDeadline"] == nil || c["request"] != nil {
		t.Errorf("cancellation = %v", c)
	}

	h.pendingRequest(bookingID)
	c, _ = get()["cancellation"].(map[string]any)
	req, _ := c["request"].(map[string]any)
	for _, k := range []string{"id", "status", "reason", "note", "createdAt", "decidedAt", "decisionNote"} {
		if _, ok := req[k]; !ok {
			t.Errorf("cancellation.request.%s missing: %v", k, req)
		}
	}
	if c["reason"] != "request_pending" || c["allowed"] != false || req["status"] != "pending" {
		t.Errorf("with request: %v", c)
	}
}
