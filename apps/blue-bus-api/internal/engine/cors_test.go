package engine

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func corsServe(h http.Handler, method, origin string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, "/x", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	h.ServeHTTP(w, req)
	return w
}

func TestCORS(t *testing.T) {
	ok := func(c *Context) { c.Status(http.StatusOK) }

	r := New()
	r.Use(CORS(DefaultCORSConfig()))
	r.Any("/x", ok)
	if w := corsServe(r, "GET", "https://a.test"); w.Header().Get("Access-Control-Allow-Origin") != "*" || w.Code != 200 {
		t.Fatalf("default: %d %v", w.Code, w.Header())
	}
	if w := corsServe(r, "OPTIONS", "https://a.test"); w.Code != 204 || w.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Fatalf("preflight: %d %v", w.Code, w.Header())
	}

	cfg := DefaultCORSConfig()
	cfg.AllowOrigins = []string{"https://app.test"}
	cfg.AllowCredentials = true
	r2 := New()
	r2.Use(CORS(cfg))
	r2.Any("/x", ok)
	w := corsServe(r2, "GET", "https://app.test")
	if w.Header().Get("Access-Control-Allow-Origin") != "https://app.test" || w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("listed origin: %v", w.Header())
	}
	if w := corsServe(r2, "GET", "https://evil.test"); w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("unlisted origin must get no CORS headers: %v", w.Header())
	}
	if w := corsServe(r2, "OPTIONS", "https://evil.test"); w.Code != 403 {
		t.Fatalf("unlisted preflight: %d", w.Code)
	}
}

// POST /bookings/{id}/payments sends Idempotency-Key: a preflight that asks
// for it must be allowed, or the browser drops the request.
func TestCORS_AllowsIdempotencyKey(t *testing.T) {
	r := New()
	r.Use(CORS(DefaultCORSConfig()))
	r.Any("/x", func(c *Context) { c.Status(http.StatusOK) })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/x", nil)
	req.Header.Set("Origin", "https://app.test")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "authorization,content-type,idempotency-key")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("preflight: %d", w.Code)
	}
	allowed := map[string]bool{}
	for _, h := range strings.Split(w.Header().Get("Access-Control-Allow-Headers"), ",") {
		allowed[strings.ToLower(strings.TrimSpace(h))] = true
	}
	for _, want := range []string{"authorization", "content-type", "idempotency-key"} {
		if !allowed[want] {
			t.Errorf("Access-Control-Allow-Headers %q lacks %s", w.Header().Get("Access-Control-Allow-Headers"), want)
		}
	}
}
