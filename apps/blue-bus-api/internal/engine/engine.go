package engine

import "github.com/gin-gonic/gin"

// Engine wraps *gin.Engine. Routing methods (GET, POST, Group, ...) take
// engine handlers; all other gin.Engine methods (Run, ServeHTTP, ...) are
// available through the embedded *gin.Engine.
type Engine struct {
	*gin.Engine
	RouterGroup
	drain *drainSignal
}

// New returns a new Engine without any middleware attached.
func New() *Engine {
	return wrapEngine(gin.New())
}

// Default returns a new Engine with Gin's Logger and Recovery middleware.
func Default() *Engine {
	return wrapEngine(gin.Default())
}

// FromGinEngine wraps an existing *gin.Engine.
func FromGinEngine(e *gin.Engine) *Engine {
	return wrapEngine(e)
}

func wrapEngine(e *gin.Engine) *Engine {
	return &Engine{
		Engine:      e,
		RouterGroup: RouterGroup{group: &e.RouterGroup, routes: &routeTable{}},
		drain:       &drainSignal{ch: make(chan struct{})},
	}
}

// Use adds global middleware.
func (e *Engine) Use(middleware ...HandlerFunc) *Engine {
	e.Engine.Use(WrapAll(middleware...)...)
	return e
}

// NoRoute sets handlers for requests that match no route (404).
func (e *Engine) NoRoute(handlers ...HandlerFunc) {
	e.Engine.NoRoute(WrapAll(handlers...)...)
}

// NoMethod sets handlers for requests whose method is not allowed (405).
// Requires e.HandleMethodNotAllowed = true.
func (e *Engine) NoMethod(handlers ...HandlerFunc) {
	e.Engine.NoMethod(WrapAll(handlers...)...)
}
