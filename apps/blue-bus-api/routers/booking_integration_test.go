//go:build integration

package routers_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

const sampleNationalID = "1103701234521"

func bookingBody(holdID, tripID string) map[string]any {
	seat := func(no string) []map[string]any { return []map[string]any{{"tripId": tripID, "seatNo": no}} }
	return map[string]any{
		"holdId":  holdID,
		"contact": map[string]any{"phone": "081-234-5678", "email": "Somchai@Example.com"},
		"passengers": []map[string]any{
			{"fullName": "Somchai Jaidee", "idType": "national_id", "idNumber": sampleNationalID, "seats": seat("1A")},
			{"fullName": "John O'Neil", "idType": "passport", "idNumber": "AB1234567", "seats": seat("1B")},
		},
	}
}

// heldBooking holds 1A and 1B for the token's user and returns the hold ID and trip ID.
func (h *holdHarness) hold(tok string) (holdID, tripID string) {
	h.t.Helper()
	trip := h.cat.Trip(h.t, h.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok))
	r := h.do(http.MethodPost, "/api/v1/holds", tok, holdBody(trip.PublicID, "1A", "1B"))
	if r.Status != http.StatusCreated {
		h.t.Fatalf("hold = %d %s", r.Status, r.Raw)
	}
	holdID, _ = r.Body.Data.Item["id"].(string)
	return holdID, trip.PublicID
}

func TestBookingRoutes_CreateThenDuplicate(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	holdID, tripID := h.hold(tok)

	r := h.do(http.MethodPost, "/api/v1/bookings", tok, bookingBody(holdID, tripID))
	if r.Status != http.StatusCreated || r.Body.Data.Kind != "booking" {
		t.Fatalf("create = %d %s", r.Status, r.Raw)
	}
	if strings.Contains(r.Raw, sampleNationalID) {
		t.Errorf("response leaks the full ID number: %s", r.Raw)
	}
	it := r.Body.Data.Item
	bookingID, _ := it["id"].(string)
	contact, _ := it["contact"].(map[string]any)
	pax, _ := it["passengers"].([]any)
	legs, _ := it["legs"].([]any)
	if len(bookingID) != 26 || len(it["reference"].(string)) != 6 || it["status"] != "pending_payment" ||
		it["total"] != "1300.00" || it["serverTime"] != "2026-12-02T18:30:00Z" || it["expiresAt"] != "2026-12-02T18:40:00Z" ||
		contact["phone"] != "0812345678" || contact["email"] != "somchai@example.com" || len(pax) != 2 || len(legs) != 1 {
		t.Fatalf("item = %v", it)
	}
	p1, _ := pax[0].(map[string]any)
	if p1["position"] != float64(1) || p1["idType"] != "national_id" || p1["idLast4"] != "4521" || p1["fullName"] != "Somchai Jaidee" {
		t.Errorf("passengers[0] = %v", p1)
	}
	leg, _ := legs[0].(map[string]any)
	seats, _ := leg["seats"].([]any)
	s1, _ := seats[0].(map[string]any)
	lt, _ := leg["trip"].(map[string]any)
	if leg["subtotal"] != "1300.00" || lt["id"] != tripID || len(seats) != 2 || s1["seatNo"] != "1A" ||
		s1["passengerPosition"] != float64(1) || s1["price"] != "650.00" {
		t.Errorf("legs[0] = %v", leg)
	}

	r = h.do(http.MethodPost, "/api/v1/bookings", tok, bookingBody(holdID, tripID))
	if r.Status != http.StatusOK || r.Body.Data.Kind != "booking" || r.Body.Data.Item["id"] != bookingID {
		t.Fatalf("duplicate = %d %s, want 200 with id %s", r.Status, r.Raw, bookingID)
	}
	if strings.Contains(r.Raw, sampleNationalID) {
		t.Errorf("duplicate leaks the full ID number: %s", r.Raw)
	}

	r = h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, tok, nil)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "booking" || r.Body.Data.Item["id"] != bookingID {
		t.Errorf("get = %d %s", r.Status, r.Raw)
	}
}

func TestBookingRoutes_ValidationShape(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	r := h.do(http.MethodPost, "/api/v1/bookings", tok, map[string]any{"passengers": []any{}})
	if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" || len(r.Body.Error.Fields) == 0 {
		t.Errorf("empty body = %d %s", r.Status, r.Raw)
	}
}

func TestBookingRoutes_RequiresCustomer(t *testing.T) {
	h := newHoldHarness(t)
	staff := h.token("staff@example.com", enums.RoleStaff)
	routes := []struct{ method, path string }{
		{http.MethodPost, "/api/v1/bookings"},
		{http.MethodGet, "/api/v1/bookings/current"},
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
	holdID, tripID := h.hold(a)
	r := h.do(http.MethodPost, "/api/v1/bookings", a, bookingBody(holdID, tripID))
	bookingID, _ := r.Body.Data.Item["id"].(string)

	r = h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, b, nil)
	if r.Status != http.StatusNotFound || r.Body.Error.Code != "BOOKING_NOT_FOUND" {
		t.Errorf("other's booking = %d %s, want 404 BOOKING_NOT_FOUND", r.Status, r.Raw)
	}
}

func TestBookingRoutes_Current(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)

	r := h.do(http.MethodGet, "/api/v1/bookings/current", tok, nil)
	if want := `"data":{"kind":"booking.current","item":{"booking":null}}`; r.Status != http.StatusOK || !strings.Contains(r.Raw, want) {
		t.Fatalf("before = %d %s, want it to contain %s", r.Status, r.Raw, want)
	}

	holdID, tripID := h.hold(tok)
	created := h.do(http.MethodPost, "/api/v1/bookings", tok, bookingBody(holdID, tripID))
	r = h.do(http.MethodGet, "/api/v1/bookings/current", tok, nil)
	b, _ := r.Body.Data.Item["booking"].(map[string]any)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "booking.current" || b["id"] != created.Body.Data.Item["id"] {
		t.Errorf("after = %d %s", r.Status, r.Raw)
	}
	if strings.Contains(r.Raw, sampleNationalID) {
		t.Errorf("current leaks the full ID number: %s", r.Raw)
	}
}

func TestHoldRoutes_PendingBookingExists(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	holdID, tripID := h.hold(tok)
	created := h.do(http.MethodPost, "/api/v1/bookings", tok, bookingBody(holdID, tripID))
	bookingID, _ := created.Body.Data.Item["id"].(string)

	r := h.do(http.MethodPost, "/api/v1/holds", tok, holdBody(tripID, "2A"))
	e := r.Body.Error
	if r.Status != http.StatusConflict || e.Code != "PENDING_BOOKING_EXISTS" || len(e.Fields) != 1 ||
		e.Fields[0].Field != "replaceBookingId" || e.Fields[0].Params["bookingId"] != bookingID {
		t.Fatalf("without consent = %d %s", r.Status, r.Raw)
	}

	body := holdBody(tripID, "2A")
	body["replaceBookingId"] = bookingID
	if r = h.do(http.MethodPost, "/api/v1/holds", tok, body); r.Status != http.StatusCreated {
		t.Fatalf("with consent = %d %s", r.Status, r.Raw)
	}
	if r = h.do(http.MethodGet, "/api/v1/bookings/current", tok, nil); r.Body.Data.Item["booking"] != nil {
		t.Errorf("replaced booking still current: %s", r.Raw)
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
