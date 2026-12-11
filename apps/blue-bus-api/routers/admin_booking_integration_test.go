//go:build integration

package routers_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

const adminBookingsBase = "/api/v1/admin/bookings"

func TestAdminBookings_Roles(t *testing.T) {
	h := newHoldHarness(t)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	bookingID := confirmedBooking(t, h, customer)

	routes := []struct{ method, path string }{
		{http.MethodGet, adminBookingsBase},
		{http.MethodGet, adminBookingsBase + "/" + bookingID},
		{http.MethodPost, adminBookingsBase + "/" + bookingID + "/cancel"},
	}
	body := map[string]any{"note": "x"}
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
}

func TestAdminBookings_Summary(t *testing.T) {
	h := newHoldHarness(t)
	customer := h.token("c@example.com", enums.RoleCustomer)
	staff := h.token("staff@example.com", enums.RoleStaff)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	bookingID := confirmedBooking(t, h, customer)
	path := adminBookingsBase + "/summary?from=2000-01-01&to=2100-01-01"

	if r := h.do(http.MethodGet, path, "", nil); r.Status != http.StatusUnauthorized {
		t.Errorf("summary without token = %d, want 401", r.Status)
	}
	for name, tok := range map[string]string{"customer": customer, "staff": staff} {
		if r := h.do(http.MethodGet, path, tok, nil); r.Status != http.StatusForbidden {
			t.Errorf("summary as %s = %d, want 403", name, r.Status)
		}
	}
	r := h.do(http.MethodGet, path, admin, nil)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "admin.bookingSummary" {
		t.Fatalf("summary = %d %s", r.Status, r.Raw)
	}
	it := r.Body.Data.Item
	by, _ := it["byStatus"].(map[string]any)
	if it["total"] != float64(1) || it["serverTime"] == nil || len(by) != 5 {
		t.Fatalf("summary = %s", r.Raw)
	}
	for _, k := range []string{"pending_payment", "confirmed", "travelled", "cancelled", "expired"} {
		if _, ok := by[k]; !ok {
			t.Errorf("byStatus lacks %s: %s", k, r.Raw)
		}
	}
	if by["confirmed"] != float64(1) {
		t.Errorf("confirmed = %v, want 1", by["confirmed"])
	}
	if r := h.do(http.MethodGet, adminBookingsBase+"/summary?from=2026-13-01", admin, nil); r.Status != http.StatusBadRequest {
		t.Errorf("bad from = %d, want 400", r.Status)
	}
	// the static segment must not shadow /:bookingId
	if r := h.do(http.MethodGet, adminBookingsBase+"/"+bookingID, admin, nil); r.Status != http.StatusOK || r.Body.Data.Kind != "admin.bookingDetail" {
		t.Errorf("get after summary route = %d %s", r.Status, r.Raw)
	}
}

func TestAdminBookings_ListValidation(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)

	r := h.do(http.MethodGet, adminBookingsBase+"?status=nope&perPage=0&from=2026-13-01", admin, nil)
	if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" || len(r.Body.Error.Fields) != 3 {
		t.Fatalf("three bad fields = %d %s, want 400 with 3 fields", r.Status, r.Raw)
	}
	got := map[string]string{}
	for _, f := range r.Body.Error.Fields {
		got[f.Field] = f.Code
	}
	for _, f := range []string{"status", "perPage", "from"} {
		if got[f] != "INVALID_VALUE" {
			t.Errorf("field %s = %q, want INVALID_VALUE (all: %v)", f, got[f], got)
		}
	}

	r = h.do(http.MethodGet, adminBookingsBase+"?from=2026-12-12&to=2026-12-11", admin, nil)
	if r.Status != http.StatusBadRequest || len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Field != "to" {
		t.Errorf("from after to = %d %s, want 400 on to", r.Status, r.Raw)
	}
	for _, q := range []string{"?perPage=101", "?page=0", "?paymentStatus=paid"} {
		if r := h.do(http.MethodGet, adminBookingsBase+q, admin, nil); r.Status != http.StatusBadRequest {
			t.Errorf("%s = %d %s, want 400", q, r.Status, r.Raw)
		}
	}
	if r := h.do(http.MethodGet, adminBookingsBase+"?status=confirmed&paymentStatus=refund_required&from=2026-12-11&to=2026-12-11", admin, nil); r.Status != http.StatusOK {
		t.Errorf("valid filters = %d %s, want 200", r.Status, r.Raw)
	}

	// q is capped at 100 code points after trimming, reported with the
	// other field errors.
	r = h.do(http.MethodGet, adminBookingsBase+"?perPage=0&q="+url.QueryEscape(strings.Repeat("ก", 101)), admin, nil)
	got = map[string]string{}
	for _, f := range r.Body.Error.Fields {
		got[f.Field] = f.Code
		if f.Field == "q" && f.Params["max"] != float64(100) {
			t.Errorf("q params = %v, want max 100", f.Params)
		}
	}
	if r.Status != http.StatusBadRequest || len(got) != 2 || got["q"] != "TOO_LONG" || got["perPage"] != "INVALID_VALUE" {
		t.Errorf("101-rune q = %d %s, want 400 with q TOO_LONG and perPage", r.Status, r.Raw)
	}
	if r := h.do(http.MethodGet, adminBookingsBase+"?q="+url.QueryEscape("  "+strings.Repeat("ก", 100)+"  "), admin, nil); r.Status != http.StatusOK {
		t.Errorf("100-rune q with blanks = %d %s, want 200", r.Status, r.Raw)
	}
}

type adminListBody struct {
	Data struct {
		Kind       string           `json:"kind"`
		Items      []map[string]any `json:"items"`
		Pagination map[string]any   `json:"pagination"`
	} `json:"data"`
}

func TestAdminBookings_ListAndGet(t *testing.T) {
	h := newHoldHarness(t)
	customer := h.token("c@example.com", enums.RoleCustomer)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	bookingID := confirmedBooking(t, h, customer)

	r := h.do(http.MethodGet, adminBookingsBase, admin, nil)
	var l adminListBody
	if err := json.Unmarshal([]byte(r.Raw), &l); err != nil || r.Status != http.StatusOK {
		t.Fatalf("list = %d %s (%v)", r.Status, r.Raw, err)
	}
	if l.Data.Kind != "admin.booking" || len(l.Data.Items) != 1 || l.Data.Pagination["total"] != float64(1) || l.Data.Pagination["perPage"] != float64(20) {
		t.Fatalf("list = %s, want 1 item, perPage 20", r.Raw)
	}
	it := l.Data.Items[0]
	cust, _ := it["customer"].(map[string]any)
	trip, _ := it["trip"].(map[string]any)
	if it["id"] != bookingID || it["total"] != "1300.00" || it["status"] != "confirmed" || it["paymentStatus"] != "succeeded" ||
		cust["email"] != "c@example.com" || trip["id"] == nil || trip["departureAt"] == nil || trip["origin"] == nil || trip["destination"] == nil ||
		it["matchedPassenger"] != nil || it["hasPendingRequest"] != false || it["reference"] == nil || it["createdAt"] == nil {
		t.Errorf("item = %v", it)
	}

	r = h.do(http.MethodGet, adminBookingsBase+"/"+bookingID, admin, nil)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "admin.bookingDetail" {
		t.Fatalf("get = %d %s", r.Status, r.Raw)
	}
	d := r.Body.Data.Item
	ac, _ := d["adminCancel"].(map[string]any)
	attempts, _ := d["attempts"].([]any)
	timeline, _ := d["timeline"].([]any)
	order, _ := d["order"].(map[string]any)
	if ac["allowed"] != true || len(attempts) != 1 || len(timeline) == 0 || d["cancelledBy"] != nil || d["cancellationNote"] != nil ||
		d["tripStatus"] != "scheduled" || d["busPlate"] == "" || d["customer"] == nil || order["total"] != "1300.00" || d["serverTime"] == nil || d["id"] != bookingID {
		t.Errorf("detail = %s", r.Raw)
	}

	r = h.do(http.MethodGet, adminBookingsBase+"/"+id.New(), admin, nil)
	if r.Status != http.StatusNotFound || r.Body.Error.Code != "BOOKING_NOT_FOUND" {
		t.Errorf("unknown = %d %s, want 404 BOOKING_NOT_FOUND", r.Status, r.Raw)
	}
}

func TestAdminBookings_Cancel(t *testing.T) {
	h := newHoldHarness(t)
	customer := h.token("c@example.com", enums.RoleCustomer)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	bookingID := confirmedBooking(t, h, customer)
	path := adminBookingsBase + "/" + bookingID + "/cancel"

	r := h.do(http.MethodPost, path, admin, map[string]any{"note": ""})
	if r.Status != http.StatusBadRequest || len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Field != "note" || r.Body.Error.Fields[0].Code != "REQUIRED" {
		t.Fatalf("empty note = %d %s, want 400 note REQUIRED", r.Status, r.Raw)
	}

	r = h.do(http.MethodPost, path, admin, map[string]any{"note": "ลูกค้าแจ้งเปลี่ยนแผน"})
	if r.Status != http.StatusOK {
		t.Fatalf("cancel = %d %s", r.Status, r.Raw)
	}
	by, _ := r.Body.Data.Item["cancelledBy"].(map[string]any)
	if r.Body.Data.Item["status"] != "cancelled" || r.Body.Data.Item["cancellationReason"] != "admin" || by["kind"] != "person" ||
		r.Body.Data.Item["cancellationNote"] != "ลูกค้าแจ้งเปลี่ยนแผน" {
		t.Errorf("cancelled = %s", r.Raw)
	}

	r = h.do(http.MethodPost, path, admin, map[string]any{"note": "again"})
	var reason any
	if len(r.Body.Error.Fields) > 0 {
		reason = r.Body.Error.Fields[0].Params["reason"]
	}
	if r.Status != http.StatusConflict || r.Body.Error.Code != "CANCELLATION_NOT_ALLOWED" || reason != "not_confirmed" {
		t.Errorf("repeat = %d %s, want 409 CANCELLATION_NOT_ALLOWED not_confirmed", r.Status, r.Raw)
	}
}

func TestAdminBookings_OpenAPISpec(t *testing.T) {
	h := newHoldHarness(t)
	e, ok := h.h.(*engine.Engine)
	if !ok {
		t.Fatalf("harness handler is %T, want *engine.Engine", h.h)
	}
	spec, err := e.OpenAPI(engine.DocsInfo{Title: "test", Version: "0"})
	if err != nil {
		t.Fatalf("build spec: %v", err)
	}
	raw, _ := json.Marshal(spec)
	for _, p := range []string{adminBookingsBase + `"`, adminBookingsBase + "/{bookingId}", adminBookingsBase + "/{bookingId}/cancel"} {
		if !strings.Contains(string(raw), p) {
			t.Errorf("spec lacks %s", p)
		}
	}
}
