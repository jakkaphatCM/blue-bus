package engine

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

func do(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}

func TestRouteReceivesEngineContext(t *testing.T) {
	r := New()
	r.GET("/ping", func(c *Context) { c.String(http.StatusOK, "pong") })

	w := do(t, r, http.MethodGet, "/ping")
	if w.Code != http.StatusOK || w.Body.String() != "pong" {
		t.Fatalf("got %d %q", w.Code, w.Body.String())
	}
}

func TestMiddlewareAndGroups(t *testing.T) {
	r := New()
	r.Use(func(c *Context) { c.Set("global", "yes"); c.Next() })

	api := r.Group("/api", func(c *Context) { c.Set("group", "yes"); c.Next() })
	api.GET("/v", func(c *Context) {
		c.String(http.StatusOK, c.GetString("global")+","+c.GetString("group"))
	})

	w := do(t, r, http.MethodGet, "/api/v")
	if w.Body.String() != "yes,yes" {
		t.Fatalf("got %q", w.Body.String())
	}
}

func TestNoRoute(t *testing.T) {
	r := New()
	r.NoRoute(func(c *Context) { c.String(http.StatusNotFound, "nope") })

	w := do(t, r, http.MethodGet, "/missing")
	if w.Code != http.StatusNotFound || w.Body.String() != "nope" {
		t.Fatalf("got %d %q", w.Code, w.Body.String())
	}
}

func TestWrapWorksWithPlainGin(t *testing.T) {
	g := gin.New()
	g.GET("/x", Wrap(func(c *Context) { c.Status(http.StatusTeapot) }))

	if w := do(t, g, http.MethodGet, "/x"); w.Code != http.StatusTeapot {
		t.Fatalf("got %d", w.Code)
	}
}

func TestRoutesRecordFullPath(t *testing.T) {
	r := New()
	v1 := r.Group("/api").Group("/v1")
	route := v1.GET("/users/:id", func(c *Context) {})
	r.POST("/login", func(c *Context) {})

	if route.Method() != http.MethodGet || route.Path() != "/api/v1/users/:id" {
		t.Fatalf("route = %s %s", route.Method(), route.Path())
	}
	if all := r.Routes(); len(all) != 2 || all[1].Path() != "/login" {
		t.Fatalf("routes = %v", all)
	}

	type key struct{}
	route.SetValue(key{}, "meta")
	if route.Value(key{}) != "meta" || r.Routes()[0].Value(key{}) != "meta" {
		t.Fatal("route values")
	}
}
