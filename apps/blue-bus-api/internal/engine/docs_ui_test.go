package engine

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func docsUIGet(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestSwaggerAndScalar(t *testing.T) {
	r := New()
	r.GET("/ping", func(c *Context) {}).Doc(Summary("Ping"))

	info := DocsInfo{Title: "Demo <API>", Version: "1"}
	r.Swagger(info)
	r.Scalar(info) // must not re-register the spec route (gin would panic)

	sw := docsUIGet(r, "/docs/swagger")
	if sw.Code != 200 || !strings.Contains(sw.Body.String(), "swagger-ui-bundle.js") ||
		!strings.Contains(sw.Body.String(), `"/docs/openapi.json"`) ||
		!strings.Contains(sw.Body.String(), "Demo &lt;API&gt;") {
		t.Fatalf("swagger: %d %s", sw.Code, sw.Body)
	}

	sc := docsUIGet(r, "/docs/scalar")
	if sc.Code != 200 || !strings.Contains(sc.Body.String(), "@scalar/api-reference") ||
		!strings.Contains(sc.Body.String(), `"/docs/openapi.json"`) {
		t.Fatalf("scalar: %d %s", sc.Code, sc.Body)
	}

	spec := docsUIGet(r, "/docs/openapi.json")
	if spec.Code != 200 || !strings.Contains(spec.Body.String(), `"/ping"`) {
		t.Fatalf("spec: %d %s", spec.Code, spec.Body)
	}
}

func TestScalarAlone(t *testing.T) {
	r := New()
	r.Scalar(DocsInfo{Title: "t", Version: "1"})
	if w := docsUIGet(r, "/docs/openapi.json"); w.Code != 200 {
		t.Fatalf("spec: %d", w.Code)
	}
	if w := docsUIGet(r, "/docs/swagger"); w.Code != 404 {
		t.Fatalf("swagger should not be mounted: %d", w.Code)
	}
}
