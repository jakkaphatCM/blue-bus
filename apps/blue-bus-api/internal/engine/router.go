package engine

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RouterGroup mirrors gin.RouterGroup but registers engine handlers.
type RouterGroup struct {
	group  *gin.RouterGroup
	routes *routeTable // shared with the Engine and all sub-groups
}

// Gin returns the underlying *gin.RouterGroup, for registering plain Gin
// handlers or middleware.
func (g *RouterGroup) Gin() *gin.RouterGroup { return g.group }

// BasePath returns the group's base path.
func (g *RouterGroup) BasePath() string { return g.group.BasePath() }

// Group creates a sub-group with the given path prefix and middleware.
func (g *RouterGroup) Group(relativePath string, handlers ...HandlerFunc) *RouterGroup {
	return &RouterGroup{group: g.group.Group(relativePath, WrapAll(handlers...)...), routes: g.routes}
}

// Use adds middleware to the group.
func (g *RouterGroup) Use(middleware ...HandlerFunc) *RouterGroup {
	g.group.Use(WrapAll(middleware...)...)
	return g
}

// Handle registers handlers for the given HTTP method and path. The returned
// *Route records the full path (group prefixes included); plugins attach
// metadata to it (e.g. plugin-docs adds Route.Doc).
func (g *RouterGroup) Handle(method, relativePath string, handlers ...HandlerFunc) *Route {
	g.group.Handle(method, relativePath, WrapAll(handlers...)...)
	return g.routes.add(method, joinPaths(g.group.BasePath(), relativePath))
}

// Any registers handlers for all HTTP methods.
func (g *RouterGroup) Any(relativePath string, handlers ...HandlerFunc) *RouterGroup {
	g.group.Any(relativePath, WrapAll(handlers...)...)
	return g
}

func (g *RouterGroup) GET(p string, h ...HandlerFunc) *Route {
	return g.Handle(http.MethodGet, p, h...)
}

func (g *RouterGroup) POST(p string, h ...HandlerFunc) *Route {
	return g.Handle(http.MethodPost, p, h...)
}

func (g *RouterGroup) PUT(p string, h ...HandlerFunc) *Route {
	return g.Handle(http.MethodPut, p, h...)
}

func (g *RouterGroup) PATCH(p string, h ...HandlerFunc) *Route {
	return g.Handle(http.MethodPatch, p, h...)
}

func (g *RouterGroup) DELETE(p string, h ...HandlerFunc) *Route {
	return g.Handle(http.MethodDelete, p, h...)
}

func (g *RouterGroup) HEAD(p string, h ...HandlerFunc) *Route {
	return g.Handle(http.MethodHead, p, h...)
}

func (g *RouterGroup) OPTIONS(p string, h ...HandlerFunc) *Route {
	return g.Handle(http.MethodOptions, p, h...)
}
