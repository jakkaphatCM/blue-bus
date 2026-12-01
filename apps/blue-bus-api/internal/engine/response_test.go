package engine

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func respServe(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	h.ServeHTTP(w, req)
	return w
}

func TestResponseEnvelope(t *testing.T) {
	r := New().UseDefaultErrors()
	r.GET("/ok", func(c *Context) {
		p := NewPagination(1, 10, 23)
		c.OK(Data{Title: "App Data", Items: []int{1, 2}, Pagination: &p})
	})
	r.GET("/boom", func(c *Context) { c.InternalError(errors.New("db down")) })
	r.POST("/bind", func(c *Context) {
		var body struct {
			Name string `json:"name" binding:"required"`
		}
		if !c.BindOrFail(&body) {
			return
		}
		c.Created(Data{Item: body})
	})

	w := respServe(t, r, http.MethodGet, "/ok", "")
	var ok SuccessResponse
	json.Unmarshal(w.Body.Bytes(), &ok)
	if w.Code != 200 || ok.APIVersion != APIVersion || ok.Data.Title != "App Data" || ok.Data.Pagination.Total != 23 {
		t.Fatalf("ok: %d %s", w.Code, w.Body)
	}
	if strings.Contains(w.Body.String(), `"item"`) || strings.Contains(w.Body.String(), `"kind"`) {
		t.Fatalf("empty fields must be omitted: %s", w.Body)
	}

	w = respServe(t, r, http.MethodGet, "/boom", "")
	if w.Code != 500 || !strings.Contains(w.Body.String(), ErrInternalServerError) || strings.Contains(w.Body.String(), "db down") {
		t.Fatalf("boom: %d %s", w.Code, w.Body)
	}

	if w = respServe(t, r, http.MethodPost, "/bind", `{}`); w.Code != 400 || !strings.Contains(w.Body.String(), ErrBadRequest) {
		t.Fatalf("bind fail: %d %s", w.Code, w.Body)
	}
	if w = respServe(t, r, http.MethodPost, "/bind", `{"name":"a"}`); w.Code != 201 {
		t.Fatalf("bind ok: %d %s", w.Code, w.Body)
	}

	if w = respServe(t, r, http.MethodGet, "/nope", ""); w.Code != 404 || !strings.Contains(w.Body.String(), ErrEndpointNotFound) {
		t.Fatalf("404: %d %s", w.Code, w.Body)
	}
	if w = respServe(t, r, http.MethodDelete, "/ok", ""); w.Code != 405 || !strings.Contains(w.Body.String(), ErrMethodNotAllow) {
		t.Fatalf("405: %d %s", w.Code, w.Body)
	}
}

func TestNewPagination(t *testing.T) {
	val := func(p *int64) int64 {
		if p == nil {
			return -1
		}
		return *p
	}
	cases := []struct {
		page, per, total int64
		prev, next, last int64 // -1 = null
	}{
		{1, 10, 23, -1, 2, 3},
		{2, 10, 23, 1, 3, 3},
		{3, 10, 23, 2, -1, 3},
		{9, 10, 23, 3, -1, 3}, // past the end
		{1, 10, 0, -1, -1, -1},
	}
	for _, tc := range cases {
		p := NewPagination(tc.page, tc.per, tc.total)
		if val(p.PreviousPage) != tc.prev || val(p.NextPage) != tc.next || val(p.LastPage) != tc.last {
			t.Errorf("NewPagination(%d,%d,%d) = prev %d next %d last %d", tc.page, tc.per, tc.total,
				val(p.PreviousPage), val(p.NextPage), val(p.LastPage))
		}
	}
	if Offset(3, 10) != 20 || Offset(0, 10) != 0 {
		t.Fatal("offset")
	}
}

func TestFailFields_WritesFieldsArray(t *testing.T) {
	r := New()
	r.POST("/f", func(c *Context) {
		c.FailFields(400, "VALIDATION_FAILED", "", []FieldError{{Field: "password", Code: "TOO_SHORT", Params: map[string]any{"min": 8}}})
	})
	w := respServe(t, r, http.MethodPost, "/f", "")
	want := `{"apiVersion":"1.0.0","error":{"code":"VALIDATION_FAILED","fields":[{"field":"password","code":"TOO_SHORT","params":{"min":8}}]}}`
	if w.Code != 400 || w.Body.String() != want {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}
}

func TestFail_OmitsFieldsWhenEmpty(t *testing.T) {
	r := New()
	r.GET("/f", func(c *Context) { c.Fail(400, ErrBadRequest, "x") })
	w := respServe(t, r, http.MethodGet, "/f", "")
	if strings.Contains(w.Body.String(), "fields") {
		t.Fatalf("fields present: %s", w.Body)
	}
}

func TestSuccessStatus_WritesEnvelopeWithStatus(t *testing.T) {
	r := New()
	r.POST("/later", func(c *Context) { c.SuccessStatus(http.StatusAccepted, Data{Kind: "job.queued"}) })
	w := respServe(t, r, http.MethodPost, "/later", "")
	if want := `{"apiVersion":"1.0.0","data":{"kind":"job.queued"}}`; w.Code != http.StatusAccepted || w.Body.String() != want {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}
