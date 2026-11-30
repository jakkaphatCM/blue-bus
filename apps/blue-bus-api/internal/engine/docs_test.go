package engine

import (
	"encoding/json"
	"net/http"
	"testing"
)

type userIn struct {
	ID string `path:"id"`
	Q  string `query:"q"`
}

type userOut struct {
	Name string `json:"name"`
}

type errOut struct {
	Error string `json:"error"`
}

func TestDocResolvesGroupPathAndResponses(t *testing.T) {
	r := New()
	mw := func(c *Context) { c.Next() }
	v1 := r.Group("/api", mw).Group("/v1")

	route := v1.GET("/users/:id", mw, mw, func(c *Context) { c.Status(http.StatusOK) }).Doc(
		Summary("Get user"),
		In[userIn](),
		Out[userOut](http.StatusOK),
		Out[errOut](http.StatusNotFound),
	)
	if route.Path() != "/api/v1/users/:id" {
		t.Fatalf("path = %q", route.Path())
	}
	r.GET("/undocumented", func(c *Context) {})
	r.ServeSpec("/docs/openapi.json", DocsInfo{Title: "t", Version: "1"})

	// Route still works with multiple middleware.
	if w := do(t, r, http.MethodGet, "/api/v1/users/7"); w.Code != http.StatusOK {
		t.Fatalf("route code %d", w.Code)
	}

	w := do(t, r, http.MethodGet, "/docs/openapi.json")
	if w.Code != http.StatusOK {
		t.Fatalf("spec code %d: %s", w.Code, w.Body.String())
	}
	var spec struct {
		Paths map[string]map[string]struct {
			Summary    string                      `json:"summary"`
			Parameters []struct{ Name, In string } `json:"parameters"`
			Responses  map[string]any              `json:"responses"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	if len(spec.Paths) != 1 {
		t.Fatalf("want only documented route, got %v", spec.Paths)
	}
	op, ok := spec.Paths["/api/v1/users/{id}"]["get"]
	if !ok {
		t.Fatalf("missing op, paths: %v", spec.Paths)
	}
	if op.Summary != "Get user" || len(op.Parameters) != 2 {
		t.Fatalf("op = %+v", op)
	}
	for _, code := range []string{"200", "404"} {
		if _, ok := op.Responses[code]; !ok {
			t.Fatalf("missing response %s: %v", code, op.Responses)
		}
	}

}

func TestToOpenAPIPath(t *testing.T) {
	got := toOpenAPIPath("/users/:id/files/*path")
	if got != "/users/{id}/files/{path}" {
		t.Fatalf("got %q", got)
	}
}
