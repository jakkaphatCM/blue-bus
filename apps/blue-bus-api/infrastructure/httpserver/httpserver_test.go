package httpserver

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
)

// readBody posts n bytes to a route that reads the whole body and answers
// 413 if the read hit the limit, 200 otherwise.
func readBody(t *testing.T, n int) int {
	t.Helper()
	e := NewEngine(&config.Config{}, zap.NewNop())
	e.POST("/read", func(c *engine.Context) {
		_, err := io.ReadAll(c.Request.Body)
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			c.String(http.StatusRequestEntityTooLarge, strconv.FormatInt(tooLarge.Limit, 10))
			return
		}
		c.String(http.StatusOK, "ok")
	})
	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/read", strings.NewReader(strings.Repeat("a", n))))
	return w.Code
}

func TestNewEngine_LimitsRequestBody(t *testing.T) {
	if code := readBody(t, maxRequestBodyBytes); code != http.StatusOK {
		t.Errorf("body at the limit: %d, want 200", code)
	}
	if code := readBody(t, maxRequestBodyBytes+1); code != http.StatusRequestEntityTooLarge {
		t.Errorf("body over the limit: %d, want the read to fail", code)
	}
}

// A 429's Retry-After is unreadable by the browser unless CORS exposes it.
func TestNewEngine_CORSExposesRetryAfter(t *testing.T) {
	e := NewEngine(&config.Config{CORSAllowOrigins: []string{"http://localhost:3000"}}, zap.NewNop())
	e.GET("/ping", func(c *engine.Context) { c.String(http.StatusOK, "ok") })
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	expose := w.Header().Get("Access-Control-Expose-Headers")
	if !strings.Contains(expose, "Retry-After") || !strings.Contains(expose, "Content-Length") {
		t.Errorf("Access-Control-Expose-Headers = %q, want Content-Length and Retry-After", expose)
	}
}

// clientIP serves one request from remoteAddr carrying X-Forwarded-For and
// returns the client IP the engine saw.
func clientIP(t *testing.T, cfg *config.Config, remoteAddr, forwarded string) string {
	t.Helper()
	e := NewEngine(cfg, zap.NewNop())
	e.GET("/ip", func(c *engine.Context) { c.String(http.StatusOK, c.ClientIP()) })
	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = remoteAddr
	req.Header.Set("X-Forwarded-For", forwarded)
	req.Header.Set("X-Real-IP", forwarded)
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	return w.Body.String()
}

// By default no proxy is trusted: a client cannot pick its own IP with
// X-Forwarded-For (session IP, access log, any future per-IP limit).
func TestNewEngine_TrustsNoProxyByDefault(t *testing.T) {
	if got := clientIP(t, &config.Config{}, "198.51.100.7:4321", "203.0.113.9"); got != "198.51.100.7" {
		t.Errorf("client IP = %q, want the peer 198.51.100.7", got)
	}
}

// A request from a listed proxy is attributed to the address it forwards.
func TestNewEngine_TrustsListedProxies(t *testing.T) {
	cfg := &config.Config{TrustedProxies: []string{"10.0.0.0/8"}}
	if got := clientIP(t, cfg, "10.1.2.3:4321", "203.0.113.9"); got != "203.0.113.9" {
		t.Errorf("via trusted proxy = %q, want 203.0.113.9", got)
	}
	if got := clientIP(t, cfg, "198.51.100.7:4321", "203.0.113.9"); got != "198.51.100.7" {
		t.Errorf("via untrusted peer = %q, want 198.51.100.7", got)
	}
}
