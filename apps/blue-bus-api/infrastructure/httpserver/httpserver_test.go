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
