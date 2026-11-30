package engine

import (
	"path"
	"strings"
	"sync"
)

// Route is a registered route, returned by GET, POST, Handle, ... It is the
// extension point plugins hang per-route metadata on (see Value/SetValue).
type Route struct {
	method string
	path   string
	values map[any]any
}

// Method returns the route's HTTP method.
func (r *Route) Method() string { return r.method }

// Path returns the route's full Gin path, including group prefixes,
// e.g. /api/v1/users/:id.
func (r *Route) Path() string { return r.path }

// Value returns the metadata stored under key, or nil.
func (r *Route) Value(key any) any { return r.values[key] }

// SetValue stores plugin metadata under key. Use an unexported key type
// to avoid collisions. Routes are meant to be configured at startup, before
// serving; SetValue is not safe for concurrent use.
func (r *Route) SetValue(key, val any) {
	if r.values == nil {
		r.values = map[any]any{}
	}
	r.values[key] = val
}

// Routes returns every route registered through the engine and its groups,
// in registration order.
func (e *Engine) Routes() []*Route {
	return e.routes.snapshot()
}

type routeTable struct {
	mu     sync.Mutex
	routes []*Route
}

func (t *routeTable) add(method, path string) *Route {
	r := &Route{method: method, path: path}
	t.mu.Lock()
	t.routes = append(t.routes, r)
	t.mu.Unlock()
	return r
}

func (t *routeTable) snapshot() []*Route {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]*Route(nil), t.routes...)
}

// joinPaths mirrors Gin's unexported helper: path.Join, but keeps a
// trailing slash from relativePath.
func joinPaths(absolutePath, relativePath string) string {
	if relativePath == "" {
		return absolutePath
	}
	final := path.Join(absolutePath, relativePath)
	if strings.HasSuffix(relativePath, "/") && !strings.HasSuffix(final, "/") {
		return final + "/"
	}
	return final
}
