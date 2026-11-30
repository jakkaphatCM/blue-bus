package engine

import "github.com/gin-gonic/gin"

// Context is the request context passed to engine handlers.
// It embeds *gin.Context, so all Gin methods are available directly.
type Context struct {
	*gin.Context
}

// HandlerFunc is a request handler that receives a *engine.Context.
type HandlerFunc func(*Context)

// FromGin wraps an existing *gin.Context.
func FromGin(c *gin.Context) *Context {
	return &Context{Context: c}
}

// Wrap converts an engine HandlerFunc into a gin.HandlerFunc, so engine
// handlers can be used anywhere Gin expects one.
func Wrap(h HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		h(FromGin(c))
	}
}

// WrapAll converts multiple engine handlers into gin handlers.
func WrapAll(hs ...HandlerFunc) []gin.HandlerFunc {
	out := make([]gin.HandlerFunc, len(hs))
	for i, h := range hs {
		out[i] = Wrap(h)
	}
	return out
}
