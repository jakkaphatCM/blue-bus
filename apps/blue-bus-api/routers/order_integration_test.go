//go:build integration

package routers_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/swaggest/openapi-go/openapi3"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

const sampleNationalID = "1103701234521"

// orderBody names one seat per trip for each passenger: Somchai sits in the
// first seat of every trip, John in the second.
func orderBody(holdID string, trips ...orderTrip) map[string]any {
	seats := func(i int) []map[string]any {
		out := make([]map[string]any, len(trips))
		for j, tr := range trips {
			out[j] = map[string]any{"tripId": tr.id, "seatNo": tr.seats[i]}
		}
		return out
	}
	return map[string]any{
		"holdId":  holdID,
		"contact": map[string]any{"phone": "081-234-5678", "email": "Somchai@Example.com"},
		"passengers": []map[string]any{
			{"fullName": "Somchai Jaidee", "idType": "national_id", "idNumber": sampleNationalID, "seats": seats(0)},
			{"fullName": "John O'Neil", "idType": "passport", "idNumber": "AB1234567", "seats": seats(1)},
		},
	}
}

// orderTrip is one trip of a hold and its two seats.
type orderTrip struct {
	id    string
	seats [2]string
}

// holdTrips holds the seats of every trip for tok and returns the hold ID.
func (h *holdHarness) holdTrips(tok string, trips ...orderTrip) string {
	h.t.Helper()
	legs := make([]map[string]any, len(trips))
	for i, tr := range trips {
		legs[i] = map[string]any{"tripId": tr.id, "seatNos": tr.seats[:]}
	}
	r := h.do(http.MethodPost, "/api/v1/holds", tok, map[string]any{"legs": legs})
	if r.Status != http.StatusCreated {
		h.t.Fatalf("hold = %d %s", r.Status, r.Raw)
	}
	holdID, _ := r.Body.Data.Item["id"].(string)
	return holdID
}

// hold holds 1A and 1B on a new trip for tok and returns the hold and trip IDs.
func (h *holdHarness) hold(tok string) (holdID, tripID string) {
	h.t.Helper()
	trip := h.cat.Trip(h.t, h.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok))
	return h.holdTrips(tok, orderTrip{trip.PublicID, [2]string{"1A", "1B"}}), trip.PublicID
}

// roundTrip holds 1A, 1B out and 2A, 2B back for tok: 650.00 a seat, so each
// booking is 1300.00 and the order 2600.00.
func (h *holdHarness) roundTrip(tok string) (holdID string, out, ret orderTrip) {
	h.t.Helper()
	o := h.cat.Trip(h.t, h.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok))
	r := h.cat.Trip(h.t, h.cat.RouteBA, time.Date(2026, 12, 5, 8, 0, 0, 0, clock.Bangkok))
	out, ret = orderTrip{o.PublicID, [2]string{"1A", "1B"}}, orderTrip{r.PublicID, [2]string{"2A", "2B"}}
	return h.holdTrips(tok, out, ret), out, ret
}

// createOrder posts the order and fails unless it is created.
func (h *holdHarness) createOrder(tok, holdID string, trips ...orderTrip) map[string]any {
	h.t.Helper()
	r := h.do(http.MethodPost, "/api/v1/orders", tok, orderBody(holdID, trips...))
	if r.Status != http.StatusCreated {
		h.t.Fatalf("order = %d %s", r.Status, r.Raw)
	}
	return r.Body.Data.Item
}

// order creates a one-way pending order (1A, 1B, 1300.00) for tok and returns
// its ID and its one booking's ID.
func (h *holdHarness) order(tok string) (orderID, bookingID string) {
	h.t.Helper()
	holdID, tripID := h.hold(tok)
	it := h.createOrder(tok, holdID, orderTrip{tripID, [2]string{"1A", "1B"}})
	orderID, _ = it["id"].(string)
	bookings, _ := it["bookings"].([]any)
	if len(bookings) != 1 {
		h.t.Fatalf("one-way order has %d bookings", len(bookings))
	}
	bookingID, _ = bookings[0].(map[string]any)["id"].(string)
	return orderID, bookingID
}

func orderBookings(it map[string]any) []map[string]any {
	raw, _ := it["bookings"].([]any)
	out := make([]map[string]any, len(raw))
	for i, b := range raw {
		out[i], _ = b.(map[string]any)
	}
	return out
}

func TestOrderRoutes_CreateRoundTripThenDuplicate(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	holdID, out, ret := h.roundTrip(tok)

	r := h.do(http.MethodPost, "/api/v1/orders", tok, orderBody(holdID, out, ret))
	if r.Status != http.StatusCreated || r.Body.Data.Kind != "order" {
		t.Fatalf("create = %d %s", r.Status, r.Raw)
	}
	if strings.Contains(r.Raw, sampleNationalID) {
		t.Errorf("response leaks the full ID number: %s", r.Raw)
	}
	it := r.Body.Data.Item
	orderID, _ := it["id"].(string)
	contact, _ := it["contact"].(map[string]any)
	c, _ := it["cancellation"].(map[string]any)
	payments, _ := it["payments"].([]any)
	if len(orderID) != 26 || it["status"] != "pending_payment" || it["total"] != "2600.00" ||
		it["serverTime"] != "2026-12-02T18:30:00Z" || it["expiresAt"] != "2026-12-02T18:40:00Z" ||
		contact["phone"] != "0812345678" || contact["email"] != "somchai@example.com" ||
		it["paymentStatus"] != "pending" || payments == nil || len(payments) != 0 ||
		c["allowed"] != true || c["reason"] != nil {
		t.Fatalf("item = %v", it)
	}
	for _, k := range []string{"paidAt", "cancelledAt", "cancellationReason"} {
		if v, ok := it[k]; !ok || v != nil {
			t.Errorf("%s = %v (present %v), want null", k, v, ok)
		}
	}

	bs := orderBookings(it)
	if len(bs) != 2 {
		t.Fatalf("bookings = %v, want 2", it["bookings"])
	}
	refs := map[string]bool{}
	for i, want := range []orderTrip{out, ret} {
		b := bs[i]
		trip, _ := b["trip"].(map[string]any)
		seats, _ := b["seats"].([]any)
		pax, _ := b["passengers"].([]any)
		ref, _ := b["reference"].(string)
		refs[ref] = true
		if id, _ := b["id"].(string); len(id) != 26 || len(ref) != 6 || b["status"] != "pending_payment" ||
			b["total"] != "1300.00" || trip["id"] != want.id || trip["price"] != "650.00" ||
			len(seats) != 2 || len(pax) != 2 || b["refund"] != nil || b["requestDeadline"] == nil {
			t.Errorf("bookings[%d] = %v", i, b)
			continue
		}
		s1, _ := seats[0].(map[string]any)
		p1, _ := pax[0].(map[string]any)
		if s1["seatNo"] != want.seats[0] || s1["passengerPosition"] != float64(1) || s1["price"] != "650.00" {
			t.Errorf("bookings[%d].seats[0] = %v", i, s1)
		}
		if p1["position"] != float64(1) || p1["fullName"] != "Somchai Jaidee" || p1["idType"] != "national_id" || p1["idLast4"] != "4521" {
			t.Errorf("bookings[%d].passengers[0] = %v", i, p1)
		}
	}
	if len(refs) != 2 {
		t.Errorf("references = %v, want two different ones", refs)
	}

	r = h.do(http.MethodPost, "/api/v1/orders", tok, orderBody(holdID, out, ret))
	if r.Status != http.StatusOK || r.Body.Data.Kind != "order" || r.Body.Data.Item["id"] != orderID {
		t.Fatalf("duplicate = %d %s, want 200 with id %s", r.Status, r.Raw, orderID)
	}
	if strings.Contains(r.Raw, sampleNationalID) {
		t.Errorf("duplicate leaks the full ID number: %s", r.Raw)
	}

	r = h.do(http.MethodGet, "/api/v1/orders/"+orderID, tok, nil)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "order" || r.Body.Data.Item["id"] != orderID || len(orderBookings(r.Body.Data.Item)) != 2 {
		t.Errorf("get = %d %s", r.Status, r.Raw)
	}
	b0, _ := bs[0]["id"].(string)
	r = h.do(http.MethodGet, "/api/v1/bookings/"+b0, tok, nil)
	if r.Status != http.StatusOK || r.Body.Data.Item["orderId"] != orderID || r.Body.Data.Item["total"] != "1300.00" {
		t.Errorf("booking = %d %s", r.Status, r.Raw)
	}
}

func TestOrderRoutes_ValidationShape(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	r := h.do(http.MethodPost, "/api/v1/orders", tok, map[string]any{"passengers": []any{}})
	if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" || len(r.Body.Error.Fields) == 0 {
		t.Errorf("empty body = %d %s", r.Status, r.Raw)
	}
}

func TestOrderRoutes_Current(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)

	r := h.do(http.MethodGet, "/api/v1/orders/current", tok, nil)
	if want := `"data":{"kind":"order.current","item":{"order":null}}`; r.Status != http.StatusOK || !strings.Contains(r.Raw, want) {
		t.Fatalf("before = %d %s, want it to contain %s", r.Status, r.Raw, want)
	}

	holdID, out, ret := h.roundTrip(tok)
	created := h.createOrder(tok, holdID, out, ret)
	r = h.do(http.MethodGet, "/api/v1/orders/current", tok, nil)
	o, _ := r.Body.Data.Item["order"].(map[string]any)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "order.current" || o["id"] != created["id"] || len(orderBookings(o)) != 2 {
		t.Errorf("after = %d %s", r.Status, r.Raw)
	}
	if strings.Contains(r.Raw, sampleNationalID) {
		t.Errorf("current leaks the full ID number: %s", r.Raw)
	}
}

func TestOrderRoutes_GetOtherUser404(t *testing.T) {
	h := newHoldHarness(t)
	a := h.token("a@example.com", enums.RoleCustomer)
	b := h.token("b@example.com", enums.RoleCustomer)
	orderID, _ := h.order(a)

	for name, path := range map[string]string{
		"other's order": "/api/v1/orders/" + orderID,
		"unknown order": "/api/v1/orders/" + id.New(),
	} {
		if r := h.do(http.MethodGet, path, b, nil); r.Status != http.StatusNotFound || r.Body.Error.Code != "ORDER_NOT_FOUND" {
			t.Errorf("%s = %d %s, want 404 ORDER_NOT_FOUND", name, r.Status, r.Raw)
		}
	}
}

func TestOrderRoutes_CancelUnpaid(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	holdID, out, ret := h.roundTrip(tok)
	orderID, _ := h.createOrder(tok, holdID, out, ret)["id"].(string)
	path := "/api/v1/orders/" + orderID + "/cancel"

	var bookingID string
	for i := range 2 {
		r := h.do(http.MethodPost, path, tok, nil)
		it := r.Body.Data.Item
		c, _ := it["cancellation"].(map[string]any)
		if r.Status != http.StatusOK || r.Body.Data.Kind != "order" || it["status"] != "cancelled" ||
			it["cancellationReason"] != "customer" || it["cancelledAt"] == nil ||
			c["allowed"] != false || c["reason"] != "not_cancellable" {
			t.Fatalf("cancel #%d = %d %s", i+1, r.Status, r.Raw)
		}
		for _, b := range orderBookings(it) {
			if b["status"] != "cancelled" {
				t.Errorf("cancel #%d: booking %v status %v, want cancelled", i+1, b["reference"], b["status"])
			}
		}
		bookingID, _ = orderBookings(it)[1]["id"].(string)
	}

	r := h.do(http.MethodPost, cancellationRequestPath(bookingID), tok, map[string]any{"reason": "change_of_plans"})
	e := r.Body.Error
	if r.Status != http.StatusConflict || e.Code != "CANCELLATION_NOT_ALLOWED" || len(e.Fields) != 1 ||
		e.Fields[0].Field != "booking" || e.Fields[0].Code != "CANCELLATION_BLOCKED" || e.Fields[0].Params["reason"] != "not_cancellable" {
		t.Errorf("request on a cancelled booking = %d %s", r.Status, r.Raw)
	}
}

func TestOrderRoutes_CancelWhilePaying(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	orderID, bookingID := h.order(tok)
	if r := h.pay(tok, orderID, "key-12345678", map[string]any{"outcome": "success"}); r.Status != http.StatusCreated {
		t.Fatalf("pay = %d %s", r.Status, r.Raw)
	}
	r := h.do(http.MethodPost, "/api/v1/orders/"+orderID+"/cancel", tok, nil)
	e := r.Body.Error
	if r.Status != http.StatusConflict || e.Code != "CANCELLATION_NOT_ALLOWED" || len(e.Fields) != 1 ||
		e.Fields[0].Field != "order" || e.Fields[0].Code != "CANCELLATION_BLOCKED" || e.Fields[0].Params["reason"] != "payment_in_progress" {
		t.Errorf("cancel while paying = %d %s", r.Status, r.Raw)
	}
	if r := h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, tok, nil); r.Body.Data.Item["status"] != "pending_payment" {
		t.Errorf("booking after the refused cancel = %s", r.Raw)
	}
}

func TestOrderRoutes_CancelPaidRequiresRequest(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	orderID, _ := h.paidOrder(tok)
	r := h.do(http.MethodPost, "/api/v1/orders/"+orderID+"/cancel", tok, nil)
	if r.Status != http.StatusConflict || r.Body.Error.Code != "CANCELLATION_REQUIRES_REQUEST" {
		t.Errorf("cancel paid = %d %s, want 409 CANCELLATION_REQUIRES_REQUEST", r.Status, r.Raw)
	}
}

func TestOrderRoutes_RequiresCustomer(t *testing.T) {
	h := newHoldHarness(t)
	owner := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	other := h.token("o@example.com", enums.RoleCustomer)
	orderID, _ := h.order(owner)
	routes := []struct{ method, path string }{
		{http.MethodPost, "/api/v1/orders"},
		{http.MethodGet, "/api/v1/orders/current"},
		{http.MethodGet, "/api/v1/orders/" + orderID},
		{http.MethodPost, "/api/v1/orders/" + orderID + "/cancel"},
		{http.MethodPost, "/api/v1/orders/" + orderID + "/payments"},
	}
	for _, rt := range routes {
		if r := h.do(rt.method, rt.path, "", nil); r.Status != http.StatusUnauthorized {
			t.Errorf("%s %s without token = %d, want 401", rt.method, rt.path, r.Status)
		}
		for name, tok := range map[string]string{"staff": staff, "admin": admin} {
			if r := h.do(rt.method, rt.path, tok, nil); r.Status != http.StatusForbidden {
				t.Errorf("%s %s as %s = %d, want 403", rt.method, rt.path, name, r.Status)
			}
		}
	}
	if r := h.do(http.MethodPost, "/api/v1/orders/"+orderID+"/cancel", other, nil); r.Status != http.StatusNotFound || r.Body.Error.Code != "ORDER_NOT_FOUND" {
		t.Errorf("cancel as another customer = %d %s, want 404 ORDER_NOT_FOUND", r.Status, r.Raw)
	}
	if r := h.do(http.MethodPost, "/api/v1/orders/"+id.New()+"/cancel", owner, nil); r.Status != http.StatusNotFound || r.Body.Error.Code != "ORDER_NOT_FOUND" {
		t.Errorf("cancel unknown = %d %s, want 404 ORDER_NOT_FOUND", r.Status, r.Raw)
	}
}

func TestHoldRoutes_PendingOrderExists(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	holdID, out, ret := h.roundTrip(tok)
	created := h.createOrder(tok, holdID, out, ret)
	orderID, _ := created["id"].(string)
	bs := orderBookings(created)

	r := h.do(http.MethodPost, "/api/v1/holds", tok, holdBody(out.id, "3A"))
	e := r.Body.Error
	if r.Status != http.StatusConflict || e.Code != "PENDING_BOOKING_EXISTS" || len(e.Fields) != 1 ||
		e.Fields[0].Field != "replaceOrderId" || e.Fields[0].Params["orderId"] != orderID {
		t.Fatalf("without consent = %d %s", r.Status, r.Raw)
	}
	refs, _ := e.Fields[0].Params["references"].([]any)
	if len(refs) != 2 || refs[0] != bs[0]["reference"] || refs[1] != bs[1]["reference"] {
		t.Errorf("references = %v, want both bookings' in departure order", e.Fields[0].Params["references"])
	}

	body := holdBody(out.id, "3A")
	body["replaceOrderId"] = orderID
	if r = h.do(http.MethodPost, "/api/v1/holds", tok, body); r.Status != http.StatusCreated {
		t.Fatalf("with consent = %d %s", r.Status, r.Raw)
	}
	if r = h.do(http.MethodGet, "/api/v1/orders/current", tok, nil); r.Body.Data.Item["order"] != nil {
		t.Errorf("replaced order still current: %s", r.Raw)
	}
	r = h.do(http.MethodGet, "/api/v1/orders/"+orderID, tok, nil)
	if r.Body.Data.Item["status"] != "cancelled" || r.Body.Data.Item["cancellationReason"] != "replaced" {
		t.Errorf("replaced order = %s", r.Raw)
	}
}

// The order routes are documented with the orderId path parameter, and the
// old booking-level payment path is gone from the spec.
func TestOrderRoutes_OpenAPISpec(t *testing.T) {
	h := newHoldHarness(t)
	e, ok := h.h.(*engine.Engine)
	if !ok {
		t.Fatalf("harness handler is %T, want *engine.Engine", h.h)
	}
	spec, err := e.OpenAPI(engine.DocsInfo{Title: "test", Version: "0"})
	if err != nil {
		t.Fatalf("build spec: %v", err)
	}
	for _, c := range []struct {
		path, method string
		params       []string
	}{
		{"/api/v1/orders", "post", nil},
		{"/api/v1/orders/current", "get", nil},
		{"/api/v1/orders/{orderId}", "get", []string{"orderId"}},
		{"/api/v1/orders/{orderId}/cancel", "post", []string{"orderId"}},
		{"/api/v1/orders/{orderId}/payments", "post", []string{"orderId"}},
	} {
		op, ok := spec.Paths.MapOfPathItemValues[c.path].MapOfOperationValues[c.method]
		if !ok {
			t.Errorf("%s %s is not documented", c.method, c.path)
			continue
		}
		var got []string
		for _, p := range op.Parameters {
			if p.Parameter != nil && p.Parameter.In == openapi3.ParameterInPath {
				got = append(got, p.Parameter.Name)
			}
		}
		if strings.Join(got, ",") != strings.Join(c.params, ",") {
			t.Errorf("%s %s path params = %v, want %v", c.method, c.path, got, c.params)
		}
		if len(op.Tags) == 0 || (op.Tags[0] != "orders" && op.Tags[0] != "payments") {
			t.Errorf("%s %s tags = %v", c.method, c.path, op.Tags)
		}
	}
	for _, gone := range []struct{ path, method string }{
		{"/api/v1/bookings/{bookingId}/payments", "post"},
		{"/api/v1/bookings", "post"},
		{"/api/v1/bookings/current", "get"},
		{"/api/v1/bookings/{bookingId}/cancel", "post"},
	} {
		if _, ok := spec.Paths.MapOfPathItemValues[gone.path].MapOfOperationValues[gone.method]; ok {
			t.Errorf("%s %s is still documented", gone.method, gone.path)
		}
	}
	raw, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"ORDER_NOT_FOUND", "CANCELLATION_REQUIRES_REQUEST", "CANCELLATION_NOT_ALLOWED", "BOOKING_NOT_PAYABLE", "PAYMENT_IN_PROGRESS"} {
		if !strings.Contains(string(raw), code) {
			t.Errorf("spec never names %s", code)
		}
	}
}
