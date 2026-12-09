//go:build integration

package routers_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

const reviewBase = "/api/v1/admin/cancellation-requests"

// requestedBooking books and pays for tok, moves the trip out and files a
// cancellation request. It returns the booking and request public IDs.
func (h *holdHarness) requestedBooking(tok string) (bookingID, requestID string) {
	h.t.Helper()
	bookingID = confirmedBooking(h.t, h, tok)
	h.moveBookingOut(bookingID)
	r := h.do(http.MethodPost, cancellationRequestPath(bookingID), tok, map[string]any{"reason": "change_of_plans"})
	c, _ := r.Body.Data.Item["cancellation"].(map[string]any)
	req, _ := c["request"].(map[string]any)
	requestID, _ = req["id"].(string)
	if r.Status != http.StatusOK || requestID == "" {
		h.t.Fatalf("request = %d %s", r.Status, r.Raw)
	}
	return bookingID, requestID
}

type queueBody struct {
	Data struct {
		Kind       string           `json:"kind"`
		Items      []map[string]any `json:"items"`
		Pagination map[string]any   `json:"pagination"`
	} `json:"data"`
}

func (h *holdHarness) queue(tok, query string) (holdReply, queueBody) {
	h.t.Helper()
	r := h.do(http.MethodGet, reviewBase+query, tok, nil)
	var b queueBody
	if r.Status == http.StatusOK {
		if err := json.Unmarshal([]byte(r.Raw), &b); err != nil {
			h.t.Fatal(err)
		}
	}
	return r, b
}

func TestCancellationReviewRoutes_Roles(t *testing.T) {
	h := newHoldHarness(t)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	_, requestID := h.requestedBooking(customer)

	routes := []struct{ method, path string }{
		{http.MethodGet, reviewBase},
		{http.MethodGet, reviewBase + "/count"},
		{http.MethodGet, reviewBase + "/" + requestID},
		{http.MethodPost, reviewBase + "/" + requestID + "/approve"},
		{http.MethodPost, reviewBase + "/" + requestID + "/reject"},
	}
	body := map[string]any{"note": "no"}
	for _, rt := range routes {
		if r := h.do(rt.method, rt.path, "", body); r.Status != http.StatusUnauthorized {
			t.Errorf("%s %s without token = %d, want 401", rt.method, rt.path, r.Status)
		}
		for name, tok := range map[string]string{"customer": customer, "staff": staff} {
			if r := h.do(rt.method, rt.path, tok, body); r.Status != http.StatusForbidden {
				t.Errorf("%s %s as %s = %d, want 403", rt.method, rt.path, name, r.Status)
			}
		}
	}

	unknown := reviewBase + "/" + id.New()
	for _, rt := range []struct{ method, path string }{
		{http.MethodGet, unknown},
		{http.MethodPost, unknown + "/approve"},
		{http.MethodPost, unknown + "/reject"},
	} {
		if r := h.do(rt.method, rt.path, admin, body); r.Status != http.StatusNotFound || r.Body.Error.Code != "CANCELLATION_REQUEST_NOT_FOUND" {
			t.Errorf("%s %s unknown = %d %s, want 404 CANCELLATION_REQUEST_NOT_FOUND", rt.method, rt.path, r.Status, r.Raw)
		}
	}
}

func TestCancellationReviewRoutes_Flow(t *testing.T) {
	h := newHoldHarness(t)
	customer := h.token("c@example.com", enums.RoleCustomer)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	bookingID, requestID := h.requestedBooking(customer)

	r, q := h.queue(admin, "")
	if r.Status != http.StatusOK || q.Data.Kind != "cancellation.request" || len(q.Data.Items) != 1 || q.Data.Pagination["total"] != float64(1) {
		t.Fatalf("pending queue = %d %s", r.Status, r.Raw)
	}
	it := q.Data.Items[0]
	req, _ := it["request"].(map[string]any)
	firstLeg, _ := it["firstLeg"].(map[string]any)
	if req["id"] != requestID || req["status"] != "pending" || it["bookingId"] != bookingID || it["total"] != "1300.00" ||
		it["customerEmail"] != "c@example.com" || it["passengerCount"] != float64(2) ||
		it["previousRequests"] != float64(0) || it["decidedByName"] != nil || it["pendingCount"] != float64(1) ||
		it["serverTime"] == nil || firstLeg["trip"] == nil {
		t.Errorf("item = %v", it)
	}
	if _, ok := it["roundTrip"]; ok {
		t.Errorf("item has roundTrip: %v", it)
	}
	if r, q := h.queue(admin, "?tab=decided"); r.Status != http.StatusOK || len(q.Data.Items) != 0 {
		t.Errorf("decided queue = %d %s, want empty", r.Status, r.Raw)
	}
	if r, _ := h.queue(admin, "?tab=all"); r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" ||
		len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Field != "tab" || r.Body.Error.Fields[0].Code != "INVALID_VALUE" {
		t.Errorf("bad tab = %d %s, want 400 tab/INVALID_VALUE", r.Status, r.Raw)
	}
	if r, _ := h.queue(admin, "?perPage=51"); r.Status != http.StatusBadRequest {
		t.Errorf("perPage 51 = %d %s, want 400", r.Status, r.Raw)
	}

	r = h.do(http.MethodGet, reviewBase+"/count", admin, nil)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "cancellation.count" || r.Body.Data.Item["pending"] != float64(1) {
		t.Errorf("count = %d %s", r.Status, r.Raw)
	}

	r = h.do(http.MethodGet, reviewBase+"/"+requestID, admin, nil)
	if req, _ := r.Body.Data.Item["request"].(map[string]any); req == nil || req["decidedByName"] != nil {
		t.Errorf("pending detail request = %v, want decidedByName null", req)
	} else if _, ok := req["decidedByName"]; !ok {
		t.Errorf("pending detail request = %v, want a decidedByName key", req)
	}
	cust, _ := r.Body.Data.Item["customer"].(map[string]any)
	prev, _ := cust["previous"].(map[string]any)
	bk, _ := r.Body.Data.Item["booking"].(map[string]any)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "cancellation.review" || cust["email"] != "c@example.com" ||
		cust["paidBookings"] != float64(1) || cust["memberSince"] == nil || prev["rejected"] != float64(0) || bk["id"] != bookingID {
		t.Errorf("detail = %d %s", r.Status, r.Raw)
	}

	r = h.do(http.MethodPost, reviewBase+"/"+requestID+"/reject", admin, map[string]any{"note": "  "})
	if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" || len(r.Body.Error.Fields) != 1 ||
		r.Body.Error.Fields[0].Field != "note" || r.Body.Error.Fields[0].Code != "REQUIRED" {
		t.Errorf("reject without note = %d %s, want 400 note/REQUIRED", r.Status, r.Raw)
	}

	r = h.do(http.MethodPost, reviewBase+"/"+requestID+"/approve", admin, nil)
	bk, _ = r.Body.Data.Item["booking"].(map[string]any)
	req, _ = r.Body.Data.Item["request"].(map[string]any)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "cancellation.review" || req["status"] != "approved" || req["decidedByName"] != "U" ||
		bk["status"] != "cancelled" || bk["cancellationReason"] != "request_approved" || bk["paymentStatus"] != "refunded" {
		t.Errorf("approve = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodPost, reviewBase+"/"+requestID+"/approve", admin, nil)
	if r.Status != http.StatusConflict || r.Body.Error.Code != "CANCELLATION_REQUEST_NOT_PENDING" {
		t.Errorf("approve again = %d %s, want 409 CANCELLATION_REQUEST_NOT_PENDING", r.Status, r.Raw)
	}

	r = h.do(http.MethodGet, reviewBase+"/count", admin, nil)
	if r.Status != http.StatusOK || r.Body.Data.Item["pending"] != float64(0) {
		t.Errorf("count after approve = %d %s", r.Status, r.Raw)
	}
	r, q = h.queue(admin, "?tab=decided")
	if r.Status != http.StatusOK || len(q.Data.Items) != 1 || q.Data.Items[0]["decidedByName"] != "U" {
		t.Errorf("decided after approve = %d %s", r.Status, r.Raw)
	}
}

func TestCancellationReviewRoutes_Reject(t *testing.T) {
	h := newHoldHarness(t)
	customer := h.token("c@example.com", enums.RoleCustomer)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	bookingID, requestID := h.requestedBooking(customer)

	r := h.do(http.MethodPost, reviewBase+"/"+requestID+"/reject", admin, map[string]any{"note": " นอกเงื่อนไข "})
	req, _ := r.Body.Data.Item["request"].(map[string]any)
	if r.Status != http.StatusOK || req["status"] != "rejected" || req["decisionNote"] != "นอกเงื่อนไข" || req["decidedByName"] != "U" {
		t.Fatalf("reject = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodGet, reviewBase+"/"+requestID, admin, nil)
	if req, _ := r.Body.Data.Item["request"].(map[string]any); r.Status != http.StatusOK || req["decidedByName"] != "U" {
		t.Errorf("detail after reject = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, customer, nil)
	c, _ := r.Body.Data.Item["cancellation"].(map[string]any)
	req, _ = c["request"].(map[string]any)
	if r.Status != http.StatusOK || req["status"] != "rejected" || req["decisionNote"] != "นอกเงื่อนไข" || c["reason"] != "request_rejected" {
		t.Errorf("customer view = %d %s", r.Status, r.Raw)
	}
	// The Admin's name is for Admins only.
	if _, ok := req["decidedByName"]; ok {
		t.Errorf("customer view request = %v, must not carry decidedByName", req)
	}
}
