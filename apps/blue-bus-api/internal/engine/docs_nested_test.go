package engine

import (
	"encoding/json"
	"net/http"
	"testing"
)

type address struct {
	City string `json:"city" required:"true"`
	Zip  string `json:"zip"`
}

type lineItem struct {
	SKU   string   `json:"sku" required:"true"`
	Qty   int      `json:"qty" minimum:"1"`
	Price float64  `json:"price"`
	Tags  []string `json:"tags"`
}

type createOrderIn struct {
	ShopID   string     `path:"shopId"`
	DryRun   bool       `query:"dryRun"`
	Customer string     `json:"customer" required:"true"`
	Ship     address    `json:"ship"`
	Bill     *address   `json:"bill,omitempty"`
	Items    []lineItem `json:"items" minItems:"1"`
}

type orderOut struct {
	ID    string            `json:"id"`
	Items []lineItem        `json:"items"`
	Meta  map[string]string `json:"meta"`
}

type orderListOut struct {
	Data []orderOut `json:"data"`
	Next *string    `json:"next"`
}

// specDoc is a loose view of the generated spec for assertions.
type specDoc struct {
	Paths      map[string]map[string]map[string]any `json:"paths"`
	Components struct {
		Schemas map[string]specSchema `json:"schemas"`
	} `json:"components"`
}

type specSchema struct {
	Ref        string                `json:"$ref"`
	Type       string                `json:"type"`
	Required   []string              `json:"required"`
	Properties map[string]specSchema `json:"properties"`
	Items      *specSchema           `json:"items"`
	Nullable   bool                  `json:"nullable"`
	MinItems   *int                  `json:"minItems"`
	AddProps   *specSchema           `json:"additionalProperties"`
}

func buildSpec(t *testing.T, r *Engine) specDoc {
	t.Helper()
	r.ServeSpec("/docs/openapi.json", DocsInfo{Title: "t", Version: "1"})
	w := do(t, r, http.MethodGet, "/docs/openapi.json")
	if w.Code != http.StatusOK {
		t.Fatalf("spec code %d: %s", w.Code, w.Body.String())
	}
	var s specDoc
	if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil {
		t.Fatal(err)
	}
	return s
}

// resolve follows a "#/components/schemas/X" ref.
func (s specDoc) resolve(t *testing.T, sc specSchema) specSchema {
	t.Helper()
	if sc.Ref == "" {
		return sc
	}
	const prefix = "#/components/schemas/"
	got, ok := s.Components.Schemas[sc.Ref[len(prefix):]]
	if !ok {
		t.Fatalf("unresolved ref %q", sc.Ref)
	}
	return got
}

func docsContains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

func TestDocNestedStructsAndItems(t *testing.T) {
	r := New()
	shops := r.Group("/shops/:shopId")
	shops.POST("/orders", func(c *Context) {}).Doc(
		In[createOrderIn](),
		Out[orderOut](http.StatusCreated),
	)
	shops.GET("/orders", func(c *Context) {}).Doc(
		Out[orderListOut](http.StatusOK),
	)

	s := buildSpec(t, r)

	// Request body: path/query fields become parameters, json fields the body.
	post := s.Paths["/shops/{shopId}/orders"]["post"]
	if post == nil {
		t.Fatalf("missing POST op, paths: %v", s.Paths)
	}
	params, _ := post["parameters"].([]any)
	if len(params) != 2 {
		t.Fatalf("want 2 params (shopId, dryRun), got %v", params)
	}

	raw, _ := json.Marshal(post["requestBody"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"])
	var bodyRef specSchema
	_ = json.Unmarshal(raw, &bodyRef)
	body := s.resolve(t, bodyRef)

	if _, leaked := body.Properties["shopId"]; leaked {
		t.Fatal("path param leaked into body")
	}
	if !docsContains(body.Required, "customer") {
		t.Fatalf("customer not required: %v", body.Required)
	}

	// Nested struct.
	ship := s.resolve(t, body.Properties["ship"])
	if ship.Type != "object" || ship.Properties["city"].Type != "string" || !docsContains(ship.Required, "city") {
		t.Fatalf("ship = %+v", ship)
	}

	// Pointer to struct -> same specSchema, nullable.
	bill := body.Properties["bill"]
	if bill.Ref == "" && !bill.Nullable {
		t.Fatalf("bill = %+v", bill)
	}
	if s.resolve(t, bill).Properties["zip"].Type != "string" {
		t.Fatalf("bill not resolved to address: %+v", bill)
	}

	// Slice of structs -> array with items.
	items := body.Properties["items"]
	if items.Type != "array" || items.Items == nil || items.MinItems == nil || *items.MinItems != 1 {
		t.Fatalf("items = %+v", items)
	}
	item := s.resolve(t, *items.Items)
	if item.Properties["qty"].Type != "integer" || item.Properties["price"].Type != "number" {
		t.Fatalf("item = %+v", item)
	}
	if tags := item.Properties["tags"]; tags.Type != "array" || tags.Items == nil || tags.Items.Type != "string" {
		t.Fatalf("tags = %+v", tags)
	}

	// Response: 201 with nested slice + map.
	resp := post["responses"].(map[string]any)
	if _, ok := resp["201"]; !ok {
		t.Fatalf("missing 201: %v", resp)
	}
	order := s.Components.Schemas[findSchema(t, s, "OrderOut")]
	if m := order.Properties["meta"]; m.Type != "object" || m.AddProps == nil || m.AddProps.Type != "string" {
		t.Fatalf("meta = %+v", m)
	}

	// GET has no In[T]; shopId from the group path is auto-declared.
	getParams, _ := s.Paths["/shops/{shopId}/orders"]["get"]["parameters"].([]any)
	if len(getParams) != 1 || getParams[0].(map[string]any)["name"] != "shopId" ||
		getParams[0].(map[string]any)["in"] != "path" {
		t.Fatalf("get params = %v", getParams)
	}

	// List response: array of nested objects.
	list := s.Components.Schemas[findSchema(t, s, "OrderListOut")]
	data := list.Properties["data"]
	if data.Type != "array" || data.Items == nil || s.resolve(t, *data.Items).Properties["items"].Type != "array" {
		t.Fatalf("data = %+v", data)
	}
}

// findSchema returns the component name ending in suffix (names are
// package-prefixed, e.g. EngineOrderOut).
func findSchema(t *testing.T, s specDoc, suffix string) string {
	t.Helper()
	for name := range s.Components.Schemas {
		if len(name) >= len(suffix) && name[len(name)-len(suffix):] == suffix {
			return name
		}
	}
	t.Fatalf("no specSchema *%s in %v", suffix, schemaKeys(s.Components.Schemas))
	return ""
}

func schemaKeys(m map[string]specSchema) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
