//go:build integration

package routers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/paysig"
)

// Feature 27 (Security): the acceptance criteria of SEC-01..08 checked over
// HTTP, where the per-feature tests check them only in the usecase.

// rawDo sends body as is (no JSON encoding) and returns the recorder, so a
// test can send a malformed body and read the headers.
func rawDo(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "integration-test")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// expectRateLimited fails unless w is 429 RATE_LIMITED with a positive
// Retry-After in whole seconds.
func expectRateLimited(t *testing.T, name string, w *httptest.ResponseRecorder) {
	t.Helper()
	if w.Code != http.StatusTooManyRequests || !strings.Contains(w.Body.String(), `"code":"RATE_LIMITED"`) {
		t.Fatalf("%s = %d %s, want 429 RATE_LIMITED", name, w.Code, w.Body)
	}
	if s, err := strconv.Atoi(w.Header().Get("Retry-After")); err != nil || s <= 0 {
		t.Errorf("%s Retry-After = %q, want whole seconds > 0", name, w.Header().Get("Retry-After"))
	}
}

// SEC-08: after the limit a login is refused with 429, a correct password
// too.
func TestSecurity_LoginRateLimitedOverHTTP(t *testing.T) {
	h := newHarness(t)
	h.createUser("c@example.com", enums.RoleCustomer)
	wrong := `{"email":"c@example.com","password":"not the password","app":"client"}`
	for i := range 5 {
		if w := rawDo(h.h, http.MethodPost, "/api/v1/auth/login", "", wrong); w.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d = %d %s, want 401", i+1, w.Code, w.Body)
		}
	}
	right := `{"email":"c@example.com","password":"` + testPassword + `","app":"client"}`
	expectRateLimited(t, "login after 5 failures", rawDo(h.h, http.MethodPost, "/api/v1/auth/login", "", right))
}

// SEC-08: reset requests per email are limited, an unknown email like a real
// one.
func TestSecurity_ResetRequestRateLimitedOverHTTP(t *testing.T) {
	h := newHarness(t)
	h.createUser("c@example.com", enums.RoleCustomer)
	for _, email := range []string{"c@example.com", "nobody@example.com"} {
		body := `{"email":"` + email + `"}`
		for i := range 5 {
			if w := rawDo(h.h, http.MethodPost, "/api/v1/auth/forgot-password", "", body); w.Code != http.StatusAccepted {
				t.Fatalf("%s request %d = %d %s, want 202", email, i+1, w.Code, w.Body)
			}
		}
		expectRateLimited(t, email+" request 6", rawDo(h.h, http.MethodPost, "/api/v1/auth/forgot-password", "", body))
	}
}

// SEC-08: registrations per email are limited, before the password hash.
func TestSecurity_RegisterRateLimitedOverHTTP(t *testing.T) {
	h := newHarness(t)
	body := `{"name":"N","email":"n@example.com","password":"` + testPassword + `"}`
	want := []int{http.StatusCreated, http.StatusConflict, http.StatusConflict, http.StatusConflict, http.StatusConflict}
	for i, status := range want {
		if w := rawDo(h.h, http.MethodPost, "/api/v1/auth/register", "", body); w.Code != status {
			t.Fatalf("request %d = %d %s, want %d", i+1, w.Code, w.Body, status)
		}
	}
	expectRateLimited(t, "register request 6", rawDo(h.h, http.MethodPost, "/api/v1/auth/register", "", body))
}

// SEC-08: hold requests per user are limited, and the refusal leaves the
// current hold as it is.
func TestSecurity_HoldRateLimitedOverHTTP(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	trip := h.cat.Trip(t, h.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok))
	body, _ := json.Marshal(holdBody(trip.PublicID, "1A"))
	for i := range 20 {
		if w := rawDo(h.h, http.MethodPost, "/api/v1/holds", tok, string(body)); w.Code == http.StatusTooManyRequests {
			t.Fatalf("request %d refused early: %s", i+1, w.Body)
		}
	}
	expectRateLimited(t, "hold request 21", rawDo(h.h, http.MethodPost, "/api/v1/holds", tok, string(body)))
	if r := h.do(http.MethodGet, "/api/v1/holds/current", tok, nil); r.Body.Data.Item["hold"] == nil {
		t.Errorf("refused request released the current hold: %s", r.Raw)
	}
}

// SEC-04: a value of the wrong type names its field, a malformed body is
// BAD_REQUEST, and neither writes anything.
func TestSecurity_MalformedBodyWritesNothing(t *testing.T) {
	h := newHarness(t)
	w := rawDo(h.h, http.MethodPost, "/api/v1/auth/register", "", `{"name":"N","email":5,"password":"`+testPassword+`"}`)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), `"fields":[{"field":"email","code":"INVALID_VALUE"}]`) {
		t.Errorf("wrong type = %d %s, want 400 with field email INVALID_VALUE", w.Code, w.Body)
	}
	w = rawDo(h.h, http.MethodPost, "/api/v1/auth/register", "", `{"name":"N","email":"n@example.com","password":`)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), `"code":"BAD_REQUEST"`) {
		t.Errorf("truncated = %d %s, want 400 BAD_REQUEST", w.Code, w.Body)
	}
	var users int64
	if err := h.db.Raw("SELECT count(*) FROM users").Scan(&users).Error; err != nil || users != 0 {
		t.Errorf("users = %d (%v), want 0", users, err)
	}

	hh := newHoldHarness(t)
	tok := hh.token("c@example.com", enums.RoleCustomer)
	w = rawDo(hh.h, http.MethodPost, "/api/v1/holds", tok, `{"legs":"1A"}`)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), `"field":"legs","code":"INVALID_VALUE"`) {
		t.Errorf("hold wrong type = %d %s", w.Code, w.Body)
	}
	var holds int64
	if err := hh.db.Raw("SELECT count(*) FROM holds").Scan(&holds).Error; err != nil || holds != 0 {
		t.Errorf("holds = %d (%v), want 0", holds, err)
	}
}

// SEC-01: the role is read from the database on every request, so a role
// change applies to the next request of an open session.
func TestSecurity_RoleChangeAppliesToNextRequest(t *testing.T) {
	h := newHarness(t)
	h.createUser("s@example.com", enums.RoleStaff)
	tok := h.login("s@example.com", testPassword, "backoffice")
	h.expect(h.do(http.MethodGet, "/probe/staff", tok, nil), http.StatusOK, "probe")
	h.expect(h.do(http.MethodGet, "/probe/admin", tok, nil), http.StatusForbidden, "FORBIDDEN")

	if err := h.db.Exec("UPDATE users SET role = 'admin', staff_preset = NULL WHERE email = ?", "s@example.com").Error; err != nil {
		t.Fatal(err)
	}
	h.expect(h.do(http.MethodGet, "/probe/staff", tok, nil), http.StatusForbidden, "FORBIDDEN")
	h.expect(h.do(http.MethodGet, "/probe/admin", tok, nil), http.StatusOK, "probe")
}

// SEC-06: a refresh token rotated out more than RefreshReuseGrace ago and
// presented again ends its session; the access token and the current refresh
// token stop working.
func TestSecurity_RefreshTokenReuseEndsSession(t *testing.T) {
	h := newHarness(t)
	h.createUser("c@example.com", enums.RoleCustomer)
	r := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]string{"email": "c@example.com", "password": testPassword, "app": "client"})
	h.expect(r, http.StatusOK, "auth.session")
	first := r.Body.Data.Item["refreshToken"].(string)
	r = h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": first})
	h.expect(r, http.StatusOK, "auth.session")
	access := r.Body.Data.Item["accessToken"].(string)
	current := r.Body.Data.Item["refreshToken"].(string)

	// Within the grace the previous token is only refused.
	h.expect(h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": first}), http.StatusUnauthorized, "REFRESH_TOKEN_INVALID")
	h.expect(h.do(http.MethodGet, "/api/v1/auth/me", access, nil), http.StatusOK, "auth.user")

	// Move the rotation out of the grace instead of waiting for it.
	if err := h.db.Exec("UPDATE sessions SET rotated_at = rotated_at - interval '2 minutes'").Error; err != nil {
		t.Fatal(err)
	}
	h.expect(h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": first}), http.StatusUnauthorized, "REFRESH_TOKEN_INVALID")
	h.expect(h.do(http.MethodGet, "/api/v1/auth/me", access, nil), http.StatusUnauthorized, "UNAUTHORIZED")
	h.expect(h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": current}), http.StatusUnauthorized, "REFRESH_TOKEN_INVALID")
}

// SEC-02: another customer's resource answers exactly like an unknown one
// (same status, same body), on every customer route that takes an ID, and a
// booking reference is not an ID.
func TestSecurity_OthersResourcesAnswerLikeUnknown(t *testing.T) {
	h := newHoldHarness(t)
	owner := h.token("owner@example.com", enums.RoleCustomer)
	other := h.token("other@example.com", enums.RoleCustomer)
	orderID, bookingID := h.paidOrder(owner)
	r := h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, owner, nil)
	reference, _ := r.Body.Data.Item["reference"].(string)
	if reference == "" {
		t.Fatalf("booking has no reference: %s", r.Raw)
	}
	later := h.cat.Trip(t, h.cat.RouteAB, time.Date(2026, 12, 4, 8, 0, 0, 0, clock.Bangkok))
	holdID := h.holdTrips(owner, orderTrip{later.PublicID, [2]string{"1A", "1B"}})

	payment, _ := json.Marshal(map[string]any{"outcome": "success"})
	request, _ := json.Marshal(map[string]any{"reason": "change_of_plans"})
	routes := []struct {
		name, method, path string
		body               []byte
	}{
		{"booking", http.MethodGet, "/api/v1/bookings/%s", nil},
		{"tickets pdf", http.MethodGet, "/api/v1/bookings/%s/tickets.pdf", nil},
		{"cancellation request", http.MethodPost, "/api/v1/bookings/%s/cancellation-request", request},
		{"withdraw request", http.MethodDelete, "/api/v1/bookings/%s/cancellation-request", nil},
		{"order", http.MethodGet, "/api/v1/orders/%s", nil},
		{"order cancel", http.MethodPost, "/api/v1/orders/%s/cancel", nil},
		{"payment", http.MethodPost, "/api/v1/orders/%s/payments", payment},
		{"hold release", http.MethodDelete, "/api/v1/holds/%s", nil},
	}
	ids := map[string]string{
		"booking": bookingID, "tickets pdf": bookingID, "cancellation request": bookingID, "withdraw request": bookingID,
		"order": orderID, "order cancel": orderID, "payment": orderID, "hold release": holdID,
	}
	send := func(method, path string, body []byte) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+other)
		req.Header.Set("Idempotency-Key", "key-12345678")
		w := httptest.NewRecorder()
		h.h.ServeHTTP(w, req)
		return w
	}
	for _, rt := range routes {
		theirs := send(rt.method, strings.Replace(rt.path, "%s", ids[rt.name], 1), rt.body)
		unknown := send(rt.method, strings.Replace(rt.path, "%s", id.New(), 1), rt.body)
		if theirs.Code != http.StatusNotFound || theirs.Code != unknown.Code || theirs.Body.String() != unknown.Body.String() {
			t.Errorf("%s: other's = %d %s, unknown = %d %s", rt.name, theirs.Code, theirs.Body, unknown.Code, unknown.Body)
		}
	}
	for _, path := range []string{"/api/v1/bookings/" + reference, "/api/v1/bookings/" + reference + "/tickets.pdf"} {
		if w := send(http.MethodGet, path, nil); w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "BOOKING_NOT_FOUND") {
			t.Errorf("by reference %s = %d %s", path, w.Code, w.Body)
		}
	}

	// The owner's resources are untouched.
	if r := h.do(http.MethodGet, "/api/v1/holds/current", owner, nil); r.Body.Data.Item["hold"] == nil {
		t.Errorf("owner's hold was released: %s", r.Raw)
	}
	if r := h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, owner, nil); r.Body.Data.Item["status"] != "confirmed" {
		t.Errorf("owner's booking changed: %s", r.Raw)
	}
}

// SEC-02: replaceOrderId naming another customer's pending order cancels
// nothing of theirs.
func TestSecurity_ReplaceOrderIDOfOtherCustomerIgnored(t *testing.T) {
	h := newHoldHarness(t)
	owner := h.token("owner@example.com", enums.RoleCustomer)
	other := h.token("other@example.com", enums.RoleCustomer)
	orderID, _ := h.order(owner)

	trip := h.cat.Trip(t, h.cat.RouteAB, time.Date(2026, 12, 4, 8, 0, 0, 0, clock.Bangkok))
	body := holdBody(trip.PublicID, "1A")
	body["replaceOrderId"] = orderID
	if r := h.do(http.MethodPost, "/api/v1/holds", other, body); r.Status != http.StatusCreated {
		t.Fatalf("hold = %d %s", r.Status, r.Raw)
	}
	if r := h.do(http.MethodGet, "/api/v1/orders/"+orderID, owner, nil); r.Body.Data.Item["status"] != "pending_payment" {
		t.Errorf("owner's order changed: %s", r.Raw)
	}
}

// SEC-07: a callback signed outside the 5-minute window, or signed with
// another secret, is refused and changes nothing; an oversized body is
// refused before it is read.
func TestSecurity_CallbackStaleOrForeignSignatureChangesNothing(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	orderID, bookingID := h.order(tok)
	r := h.pay(tok, orderID, "key-12345678", map[string]any{"outcome": "success"})
	paymentID, _ := r.Body.Data.Item["id"].(string)
	raw, _ := json.Marshal(map[string]any{"paymentId": paymentID, "outcome": "success"})

	signed := func(secret string, at time.Time) map[string]string {
		return map[string]string{
			paysig.HeaderTimestamp: strconv.FormatInt(at.Unix(), 10),
			paysig.HeaderSignature: paysig.Sign([]byte(secret), at.Unix(), raw),
		}
	}
	for name, hdr := range map[string]map[string]string{
		"stale":          signed(paymentTestSecret, seatNow.Add(-6*time.Minute)),
		"future":         signed(paymentTestSecret, seatNow.Add(6*time.Minute)),
		"foreign secret": signed("another-secret-that-is-32-bytes-long!!", seatNow),
	} {
		if r := h.callback(raw, hdr); r.Status != http.StatusUnauthorized || r.Body.Error.Code != "INVALID_SIGNATURE" {
			t.Errorf("%s = %d %s, want 401 INVALID_SIGNATURE", name, r.Status, r.Raw)
		}
	}
	big := append(append([]byte(`{"paymentId":"`+paymentID+`","pad":"`), bytes.Repeat([]byte("x"), 70<<10)...), []byte(`"}`)...)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/callback", bytes.NewReader(big))
	for k, v := range signedHeaders(big) {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized = %d %s, want 413", w.Code, w.Body)
	}

	r = h.do(http.MethodGet, "/api/v1/bookings/"+bookingID, tok, nil)
	if r.Body.Data.Item["status"] != "pending_payment" || r.Body.Data.Item["paymentStatus"] != "pending" {
		t.Errorf("booking changed after refused callbacks: %s", r.Raw)
	}
}
