package engine

import (
	"fmt"
	"html"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Docs UI paths. Edit to move them; both UIs share SpecPath.
const (
	DocsPrefix  = "/docs"
	SpecPath    = DocsPrefix + "/openapi.json"
	SwaggerPath = DocsPrefix + "/swagger"
	ScalarPath  = DocsPrefix + "/scalar"
)

// Swagger serves Swagger UI at /docs/swagger, reading the spec built from
// route.Doc(...) at /docs/openapi.json.
//
//	r.Swagger(engine.DocsInfo{Title: "API", Version: "1.0.0"})
func (e *Engine) Swagger(info DocsInfo) {
	e.ensureSpec(info)
	e.serveHTML(SwaggerPath, fmt.Sprintf(swaggerUIHTML, html.EscapeString(info.Title), SpecPath))
}

// Scalar serves the Scalar API reference at /docs/scalar, reading the spec
// built from route.Doc(...) at /docs/openapi.json.
//
//	r.Scalar(engine.DocsInfo{Title: "API", Version: "1.0.0"})
func (e *Engine) Scalar(info DocsInfo) {
	e.ensureSpec(info)
	e.serveHTML(ScalarPath, fmt.Sprintf(scalarHTML, html.EscapeString(info.Title), SpecPath))
}

// ensureSpec registers SpecPath once, so Swagger and Scalar can both be
// used. The first call's info wins.
func (e *Engine) ensureSpec(info DocsInfo) {
	for _, r := range e.Engine.Routes() {
		if r.Method == http.MethodGet && r.Path == SpecPath {
			return
		}
	}
	e.ServeSpec(SpecPath, info)
}

func (e *Engine) serveHTML(p, page string) {
	b := []byte(page)
	e.Engine.GET(p, func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", b)
	})
}

// UI assets load from public CDNs at pinned versions.
const swaggerUIHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>%s</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
  <script>
    window.ui = SwaggerUIBundle({ url: %q, dom_id: "#swagger-ui" });
  </script>
</body>
</html>`

const scalarHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>%s</title>
</head>
<body>
  <div id="app"></div>
  <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.76.4"></script>
  <script>
    Scalar.createApiReference("#app", { url: %q });
  </script>
</body>
</html>`
