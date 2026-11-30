package engine

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/swaggest/openapi-go"
	"github.com/swaggest/openapi-go/openapi3"
)

type docResponse struct {
	status int
	body   any
}

// routeDoc is the OpenAPI metadata stored on a *Route by Doc.
type routeDoc struct {
	summary string
	desc    string
	tags    []string
	in      any
	outs    []docResponse
}

type docKey struct{}

// Doc attaches OpenAPI metadata to the route. Only routes with Doc appear in
// the generated spec.
//
//	r.GET("/users/:id", authMW, getUser).Doc(
//		engine.Summary("Get user"),
//		engine.In[model.GetUserIn](),
//		engine.Out[model.User](http.StatusOK),
//		engine.Out[model.Error](http.StatusNotFound),
//	)
func (r *Route) Doc(opts ...RouteOption) *Route {
	d, _ := r.Value(docKey{}).(*routeDoc)
	if d == nil {
		d = &routeDoc{}
		r.SetValue(docKey{}, d)
	}
	for _, o := range opts {
		o.apply(d)
	}
	return r
}

// RouteOption configures a route's OpenAPI operation.
type RouteOption interface{ apply(*routeDoc) }

type optionFunc func(*routeDoc)

func (f optionFunc) apply(d *routeDoc) { f(d) }

// In sets the request structure. Field tags decide where each field lives:
// `path:"id"`, `query:"q"`, `header:"X-Key"`, `cookie:"c"`, `json:"field"`
// (request body), `formData:"f"`. Use `description:"..."`, `required:"true"`
// and other jsonschema-go tags for extra schema detail.
func In[T any]() RouteOption {
	var v T
	return optionFunc(func(s *routeDoc) { s.in = v })
}

// Out adds a response structure for the given HTTP status. Call it once per
// status code.
func Out[T any](status int) RouteOption {
	var v T
	return optionFunc(func(s *routeDoc) { s.outs = append(s.outs, docResponse{status, v}) })
}

// Summary sets the operation summary.
func Summary(text string) RouteOption {
	return optionFunc(func(s *routeDoc) { s.summary = text })
}

// Description sets the operation description.
func Description(text string) RouteOption {
	return optionFunc(func(s *routeDoc) { s.desc = text })
}

// Tags groups the operation in Swagger UI.
func Tags(tags ...string) RouteOption {
	return optionFunc(func(s *routeDoc) { s.tags = append(s.tags, tags...) })
}

// DocsInfo describes the API in the generated spec.
type DocsInfo struct {
	Title       string
	Version     string
	Description string
}

// OpenAPI builds an OpenAPI 3.0 spec from every documented route.
func (e *Engine) OpenAPI(info DocsInfo) (*openapi3.Spec, error) {
	ref := openapi3.NewReflector()
	ref.Spec.Info.WithTitle(info.Title).WithVersion(info.Version)
	if info.Description != "" {
		ref.Spec.Info.WithDescription(info.Description)
	}

	for _, rt := range e.Routes() {
		s, _ := rt.Value(docKey{}).(*routeDoc)
		if s == nil {
			continue
		}
		method, p := rt.Method(), rt.Path()
		oc, err := ref.NewOperationContext(method, toOpenAPIPath(p))
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", method, p, err)
		}
		if s.summary != "" {
			oc.SetSummary(s.summary)
		}
		if s.desc != "" {
			oc.SetDescription(s.desc)
		}
		if len(s.tags) > 0 {
			oc.SetTags(s.tags...)
		}
		if s.in != nil {
			oc.AddReqStructure(s.in)
		}
		if missing := missingPathParams(p, s.in); missing != nil {
			oc.AddReqStructure(missing)
		}
		for _, o := range s.outs {
			oc.AddRespStructure(o.body, openapi.WithHTTPStatus(o.status))
		}
		if err := ref.AddOperation(oc); err != nil {
			return nil, fmt.Errorf("%s %s: %w", method, p, err)
		}
	}
	return ref.Spec, nil
}

// ServeSpec serves the OpenAPI JSON at specPath. The spec is built once, on
// the first request, so routes registered after ServeSpec are included.
// UIs (Swagger, Scalar) are added by engine/plugin-docs.
func (e *Engine) ServeSpec(specPath string, info DocsInfo) {
	var (
		once    sync.Once
		body    []byte
		specErr error
	)
	build := func() {
		spec, err := e.OpenAPI(info)
		if err != nil {
			specErr = err
			return
		}
		body, specErr = spec.MarshalJSON()
	}

	e.Engine.GET(specPath, func(c *gin.Context) {
		once.Do(build)
		if specErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": specErr.Error()})
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", body)
	})
}

// missingPathParams returns a value of a generated struct declaring every
// Gin path param in p that in (the In[T] struct, may be nil) does not declare
// via a `path:"..."` tag. Undeclared params are documented as strings, so a
// route under a parameterised group still builds without a full In[T].
// Returns nil when nothing is missing.
func missingPathParams(p string, in any) any {
	declared := map[string]bool{}
	if in != nil {
		collectPathTags(reflect.TypeOf(in), declared)
	}
	var fields []reflect.StructField
	for _, seg := range strings.Split(p, "/") {
		if len(seg) < 2 || (seg[0] != ':' && seg[0] != '*') || declared[seg[1:]] {
			continue
		}
		fields = append(fields, reflect.StructField{
			Name: fmt.Sprintf("P%d", len(fields)),
			Type: reflect.TypeOf(""),
			Tag:  reflect.StructTag(fmt.Sprintf(`path:%q`, seg[1:])),
		})
	}
	if fields == nil {
		return nil
	}
	return reflect.New(reflect.StructOf(fields)).Elem().Interface()
}

func collectPathTags(t reflect.Type, out map[string]bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if name, ok := f.Tag.Lookup("path"); ok {
			out[name] = true
		} else if f.Anonymous {
			collectPathTags(f.Type, out)
		}
	}
}

// toOpenAPIPath converts Gin params to OpenAPI form:
// /users/:id/files/*path -> /users/{id}/files/{path}
func toOpenAPIPath(p string) string {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		if len(s) > 1 && (s[0] == ':' || s[0] == '*') {
			segs[i] = "{" + s[1:] + "}"
		}
	}
	return strings.Join(segs, "/")
}
