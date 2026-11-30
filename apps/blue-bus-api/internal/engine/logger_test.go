package engine

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestRequestLogger(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	l := zap.New(core)

	r := New()
	r.Use(RequestLogger(l))
	r.GET("/ok", func(c *Context) {
		c.Logger().Info("inside")
		c.Status(http.StatusOK)
	})
	r.GET("/fail", func(c *Context) {
		_ = c.Context.Error(errors.New("db down"))
		c.Status(http.StatusInternalServerError)
	})

	for _, p := range []string{"/ok", "/fail"} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", p, nil))
	}

	if logs.FilterMessage("inside").Len() != 1 {
		t.Fatal("c.Logger() should use the request logger")
	}
	errs := logs.FilterMessage("request").FilterField(zap.Int("status", 500)).All()
	if len(errs) != 1 || errs[0].Level != zap.ErrorLevel || errs[0].ContextMap()["errors"] == nil {
		t.Fatalf("5xx entry: %+v", errs)
	}

	if _, err := NewLogger(true); err != nil {
		t.Fatal(err)
	}
}
