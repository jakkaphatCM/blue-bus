//go:build integration

package routers_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ticketqr"
)

// checkInFixture is a confirmed booking on a trip whose check-in window is open.
type checkInFixture struct {
	tripID, bookingID, reference, passenger string
	ticketIDs                               []string
	token                                   string // QR token of ticketIDs[0]
	customer                                string
}

func (h *holdHarness) checkInFixture() checkInFixture {
	h.t.Helper()
	cust := h.token("cust@example.com", enums.RoleCustomer)
	bookingID := confirmedBooking(h.t, h, cust)
	r := h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, cust, nil)
	legs, _ := r.Body.Data.Item["legs"].([]any)
	tripID := legs[0].(map[string]any)["trip"].(map[string]any)["id"].(string)
	// Move departure to one hour after the fixed clock so check-in is open.
	dep := seatNow.Add(time.Hour)
	if err := h.db.Exec(`UPDATE trips SET departure_at = ?, arrival_at = ? WHERE public_id = ?`, dep, dep.Add(2*time.Hour), tripID).Error; err != nil {
		h.t.Fatal(err)
	}
	f := checkInFixture{tripID: tripID, bookingID: bookingID, reference: r.Body.Data.Item["reference"].(string), customer: cust, passenger: "Somchai Jaidee"}
	for _, x := range r.Body.Data.Item["tickets"].([]any) {
		f.ticketIDs = append(f.ticketIDs, x.(map[string]any)["id"].(string))
	}
	f.token = ticketqr.Sign([]byte(paymentTestSecret+"-ticket"), f.ticketIDs[0])
	return f
}

func (h *holdHarness) setPreset(email, preset string) {
	h.t.Helper()
	if err := h.db.Exec(`UPDATE users SET staff_preset = ? WHERE email = ?`, preset, email).Error; err != nil {
		h.t.Fatal(err)
	}
}

func TestCheckInRoutes_Roles(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	customer := h.token("c@example.com", enums.RoleCustomer)
	trip := id.New()
	base := "/api/v1/trips/" + trip
	sbase := "/api/v1/staff/trips/" + trip
	routes := []struct {
		method, path string
		body         any
		adminOK      bool
	}{
		{http.MethodGet, "/api/v1/staff/trips/upcoming", nil, false},
		{http.MethodGet, base + "/manifest", nil, true},
		{http.MethodGet, base + "/check-ins", nil, true},
		{http.MethodPost, sbase + "/verify", map[string]any{"token": "x"}, false},
		{http.MethodGet, sbase + "/lookup?reference=ABC123", nil, false},
		{http.MethodPost, sbase + "/check-ins", map[string]any{"ticketIds": []string{id.New()}, "method": "qr"}, false},
	}
	for _, rt := range routes {
		if r := h.do(rt.method, rt.path, "", rt.body); r.Status != http.StatusUnauthorized {
			t.Errorf("%s %s no token = %d", rt.method, rt.path, r.Status)
		}
		if r := h.do(rt.method, rt.path, customer, rt.body); r.Status != http.StatusForbidden {
			t.Errorf("%s %s customer = %d, want 403", rt.method, rt.path, r.Status)
		}
		got := h.do(rt.method, rt.path, admin, rt.body).Status
		if rt.adminOK {
			// An unknown trip is 404 for Admin: the role passed.
			if got != http.StatusNotFound {
				t.Errorf("%s %s admin = %d, want 404 (role allowed, trip unknown)", rt.method, rt.path, got)
			}
		} else if got != http.StatusForbidden {
			t.Errorf("%s %s admin = %d, want 403", rt.method, rt.path, got)
		}
	}

	staff := h.token("staff@example.com", enums.RoleStaff)
	r := h.do(http.MethodGet, "/api/v1/staff/trips/upcoming", staff, nil)
	if r.Status != http.StatusOK || !strings.Contains(r.Raw, `"kind":"staff.trip"`) {
		t.Errorf("upcoming = %d %s", r.Status, r.Raw)
	}
}

func TestCheckInRoutes_CheckerWithoutCoverage(t *testing.T) {
	h := newHoldHarness(t)
	f := h.checkInFixture()
	checker := h.token("checker@example.com", enums.RoleStaff)
	sbase := "/api/v1/staff/trips/" + f.tripID
	calls := []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/api/v1/trips/" + f.tripID + "/manifest", nil},
		{http.MethodGet, "/api/v1/trips/" + f.tripID + "/check-ins", nil},
		{http.MethodPost, sbase + "/verify", map[string]any{"token": f.token}},
		{http.MethodGet, sbase + "/lookup?reference=" + f.reference, nil},
		{http.MethodPost, sbase + "/check-ins", map[string]any{"ticketIds": f.ticketIDs[:1], "method": "qr"}},
	}
	for _, c := range calls {
		r := h.do(c.method, c.path, checker, c.body)
		if r.Status != http.StatusNotFound || r.Body.Error.Code != "TRIP_NOT_FOUND" {
			t.Errorf("%s %s = %d %s, want 404 TRIP_NOT_FOUND", c.method, c.path, r.Status, r.Raw)
		}
		if strings.Contains(r.Raw, f.passenger) {
			t.Errorf("%s %s leaks the passenger name: %s", c.method, c.path, r.Raw)
		}
	}
}

func TestCheckInRoutes_SupervisorFlow(t *testing.T) {
	h := newHoldHarness(t)
	f := h.checkInFixture()
	sup := h.token("sup@example.com", enums.RoleStaff)
	h.setPreset("sup@example.com", "supervisor")
	sbase := "/api/v1/staff/trips/" + f.tripID

	r := h.do(http.MethodPost, sbase+"/verify", sup, map[string]any{"token": f.token})
	if r.Status != http.StatusOK || r.Body.Data.Kind != "staff.checkInVerdict" || r.Body.Data.Item["outcome"] != "valid" ||
		r.Body.Data.Item["ticketId"] != f.ticketIDs[0] || r.Body.Data.Item["checkIn"] != nil {
		t.Fatalf("verify = %d %s", r.Status, r.Raw)
	}
	// SEC-05: Staff see name, seat and reference plus the statuses behind the
	// verdict, and nothing else about the passenger or booking.
	verdictKeys := []string{"outcome", "ticketId", "passengerName", "seatNo", "bookingReference", "bookingStatus",
		"paymentStatus", "checkIn", "realTrip", "opensAt"}
	assertKeys(t, "verify", r.Body.Data.Item, verdictKeys...)

	r = h.do(http.MethodGet, sbase+"/lookup?reference="+strings.ToLower(f.reference), sup, nil)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "staff.checkInLookup" || r.Body.Data.Item["bookingReference"] != f.reference ||
		len(r.Body.Data.Item["tickets"].([]any)) != len(f.ticketIDs) {
		t.Fatalf("lookup = %d %s", r.Status, r.Raw)
	}
	assertKeys(t, "lookup", r.Body.Data.Item, "bookingReference", "bookingStatus", "paymentStatus", "outcome", "tickets")
	assertKeys(t, "lookup ticket", r.Body.Data.Item["tickets"].([]any)[0].(map[string]any), verdictKeys...)

	r = h.do(http.MethodPost, sbase+"/check-ins", sup, map[string]any{"ticketIds": f.ticketIDs[:1], "method": "qr"})
	if r.Status != http.StatusOK || !strings.Contains(r.Raw, `"kind":"staff.checkInResult"`) || !strings.Contains(r.Raw, `"outcome":"checked_in"`) ||
		!strings.Contains(r.Raw, `"method":"qr"`) {
		t.Fatalf("check-in = %d %s", r.Status, r.Raw)
	}

	r = h.do(http.MethodGet, "/api/v1/trips/"+f.tripID+"/manifest", sup, nil)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "trip.manifest" || r.Body.Data.Item["checkedIn"] != float64(1) ||
		r.Body.Data.Item["total"] != float64(len(f.ticketIDs)) {
		t.Fatalf("manifest = %d %s", r.Status, r.Raw)
	}
	if steps, ok := r.Body.Data.Item["allowedSteps"].([]any); !ok || len(steps) != 0 || r.Body.Data.Item["overdue"] != false {
		t.Errorf("manifest allowedSteps/overdue = %v/%v", r.Body.Data.Item["allowedSteps"], r.Body.Data.Item["overdue"])
	}
	for _, k := range []string{"trip", "opensAt", "serverTime", "rows"} {
		if _, ok := r.Body.Data.Item[k]; !ok {
			t.Errorf("manifest lacks %q", k)
		}
	}
	assertKeys(t, "manifest row", r.Body.Data.Item["rows"].([]any)[0].(map[string]any),
		"ticketId", "passengerName", "seatNo", "bookingReference", "checkIn", "bookingCancelled")
	layout, _ := r.Body.Data.Item["layout"].(map[string]any)
	assertKeys(t, "manifest layout", layout, "rows", "aisleAfterCol", "seats")
	if seats, _ := layout["seats"].([]any); len(seats) == 0 {
		t.Errorf("layout has no seats: %v", layout)
	} else {
		assertKeys(t, "layout seat", seats[0].(map[string]any), "seatNo", "row", "col")
	}

	r = h.do(http.MethodGet, "/api/v1/trips/"+f.tripID+"/check-ins", sup, nil)
	if r.Status != http.StatusOK || !strings.Contains(r.Raw, `"kind":"trip.checkIn"`) || strings.Count(r.Raw, `"ticketId"`) != 1 {
		t.Fatalf("history = %d %s", r.Status, r.Raw)
	}
	var hist struct {
		Data struct {
			Items []map[string]any `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(r.Raw), &hist); err != nil || len(hist.Data.Items) != 1 {
		t.Fatalf("history items: %v %s", err, r.Raw)
	}
	assertKeys(t, "history", hist.Data.Items[0], "ticketId", "passengerName", "seatNo", "bookingReference",
		"staffId", "staffName", "method", "at", "bookingCancelled")

	r = h.do(http.MethodGet, "/api/v1/bookings/"+f.bookingID, f.customer, nil)
	if !strings.Contains(r.Raw, `"checkedInAt":"2026-12-02T18:30:00Z"`) {
		t.Errorf("booking read lacks checkedInAt: %s", r.Raw)
	}

	r = h.do(http.MethodGet, "/api/v1/staff/trips?date=2026-12-03", sup, nil)
	if r.Status != http.StatusOK || !strings.Contains(r.Raw, `"checkedIn":1`) || !strings.Contains(r.Raw, `"passengers":`) || !strings.Contains(r.Raw, `"checkInOpensAt"`) {
		t.Errorf("staff trips lack check-in counts: %d %s", r.Status, r.Raw)
	}
}

func TestCheckInRoutes_VerifyTamperedTokenLeaksNothing(t *testing.T) {
	h := newHoldHarness(t)
	f := h.checkInFixture()
	sup := h.token("sup@example.com", enums.RoleStaff)
	h.setPreset("sup@example.com", "supervisor")
	tampered := f.token[:len(f.token)-1] + "A"
	if tampered == f.token {
		tampered = f.token[:len(f.token)-1] + "B"
	}
	for _, tok := range []string{tampered, "garbage"} {
		r := h.do(http.MethodPost, "/api/v1/staff/trips/"+f.tripID+"/verify", sup, map[string]any{"token": tok})
		if r.Status != http.StatusOK || !strings.Contains(r.Raw, `"outcome":"invalid_code"`) {
			t.Fatalf("verify %q = %d %s", tok, r.Status, r.Raw)
		}
		for _, leak := range []string{f.passenger, f.reference, f.ticketIDs[0]} {
			if strings.Contains(r.Raw, leak) {
				t.Errorf("invalid_code body leaks %q: %s", leak, r.Raw)
			}
		}
		for _, k := range []string{"passengerName", "seatNo", "bookingReference", "ticketId"} {
			if v := r.Body.Data.Item[k]; v != "" && v != nil {
				t.Errorf("invalid_code %s = %v, want empty", k, v)
			}
		}
	}
}

func TestCheckInRoutes_Validation(t *testing.T) {
	h := newHoldHarness(t)
	f := h.checkInFixture()
	sup := h.token("sup@example.com", enums.RoleStaff)
	h.setPreset("sup@example.com", "supervisor")
	sbase := "/api/v1/staff/trips/" + f.tripID

	r := h.do(http.MethodPost, sbase+"/check-ins", sup, map[string]any{"ticketIds": f.ticketIDs[:1], "method": "nfc"})
	if r.Status != http.StatusBadRequest || len(r.Body.Error.Fields) == 0 || r.Body.Error.Fields[0].Field != "method" || r.Body.Error.Fields[0].Code != "INVALID_VALUE" {
		t.Errorf("method nfc = %d %s", r.Status, r.Raw)
	}
	r = h.do(http.MethodGet, sbase+"/lookup", sup, nil)
	if r.Status != http.StatusBadRequest || len(r.Body.Error.Fields) == 0 || r.Body.Error.Fields[0].Field != "reference" || r.Body.Error.Fields[0].Code != "REQUIRED" {
		t.Errorf("lookup without reference = %d %s", r.Status, r.Raw)
	}
}

func TestCheckInRoutes_OpenAPI(t *testing.T) {
	h := newHoldHarness(t)
	e, ok := h.h.(*engine.Engine)
	if !ok {
		t.Fatalf("harness handler is %T, want *engine.Engine", h.h)
	}
	spec, err := e.OpenAPI(engine.DocsInfo{Title: "test", Version: "0"})
	if err != nil {
		t.Fatalf("build spec: %v", err)
	}
	for method, path := range map[string]string{
		"get /api/v1/staff/trips/upcoming":            "/api/v1/staff/trips/upcoming",
		"get /api/v1/trips/{tripId}/manifest":         "/api/v1/trips/{tripId}/manifest",
		"get /api/v1/trips/{tripId}/check-ins":        "/api/v1/trips/{tripId}/check-ins",
		"post /api/v1/staff/trips/{tripId}/verify":    "/api/v1/staff/trips/{tripId}/verify",
		"get /api/v1/staff/trips/{tripId}/lookup":     "/api/v1/staff/trips/{tripId}/lookup",
		"post /api/v1/staff/trips/{tripId}/check-ins": "/api/v1/staff/trips/{tripId}/check-ins",
	} {
		m := strings.SplitN(method, " ", 2)[0]
		if _, ok := spec.Paths.MapOfPathItemValues[path].MapOfOperationValues[m]; !ok {
			t.Errorf("%s is not documented", method)
		}
	}
}

// assertKeys fails unless m has exactly the keys want.
func assertKeys(t *testing.T, name string, m map[string]any, want ...string) {
	t.Helper()
	got := make([]string, 0, len(m))
	for k := range m {
		got = append(got, k)
	}
	slices.Sort(got)
	w := slices.Clone(want)
	slices.Sort(w)
	if !slices.Equal(got, w) {
		t.Errorf("%s keys = %v, want %v", name, got, w)
	}
}
