package response_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

func serveErr(t *testing.T, err error) *httptest.ResponseRecorder {
	t.Helper()
	r := engine.New()
	r.GET("/e", func(c *engine.Context) { response.WriteError(c, err) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/e", nil))
	return w
}

func TestWriteError_AppErrorUsesItsStatusAndCode(t *testing.T) {
	w := serveErr(t, apperror.ErrEmailTaken)
	if w.Code != 409 || !strings.Contains(w.Body.String(), `"code":"EMAIL_TAKEN"`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestWriteError_WrappedAppError(t *testing.T) {
	w := serveErr(t, fmt.Errorf("x: %w", apperror.ErrInvalidCredentials))
	if w.Code != 401 || !strings.Contains(w.Body.String(), `"code":"INVALID_CREDENTIALS"`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestWriteError_UnknownErrorIs500WithoutLeakingMessage(t *testing.T) {
	w := serveErr(t, fmt.Errorf("secret db detail"))
	if w.Code != 500 || strings.Contains(w.Body.String(), "message") || strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestWriteError_ValidationFields(t *testing.T) {
	w := serveErr(t, apperror.Validation(apperror.TooShort("password", 8)))
	want := `{"apiVersion":"1.0.0","error":{"code":"VALIDATION_FAILED","fields":[{"field":"password","code":"TOO_SHORT","params":{"min":8}}]}}`
	if w.Code != 400 || w.Body.String() != want {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestWriteError_DoesNotMutateSentinel(t *testing.T) {
	serveErr(t, apperror.ErrEmailTaken)
	if apperror.ErrEmailTaken.Fields != nil || apperror.ErrEmailTaken.Err != nil {
		t.Fatal("sentinel mutated")
	}
}

type bindBody struct {
	Email string `json:"email" binding:"required,email"`
	Name  string `json:"name" binding:"required"`
}

func bindErr(t *testing.T, body string) error {
	t.Helper()
	var err error
	r := engine.New()
	r.POST("/b", func(c *engine.Context) {
		var b bindBody
		err = c.ShouldBind(&b)
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/b", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return err
}

func TestFromBinding_MapsTagsToFieldCodes(t *testing.T) {
	e := response.FromBinding(bindErr(t, `{"email":"nope","name":"a"}`))
	if e.Code != "VALIDATION_FAILED" || len(e.Fields) != 1 || e.Fields[0].Field != "email" || e.Fields[0].Code != "INVALID_EMAIL" {
		t.Fatalf("%+v", e)
	}
	e = response.FromBinding(bindErr(t, `{"email":"a@b.co"}`))
	if len(e.Fields) != 1 || e.Fields[0].Field != "name" || e.Fields[0].Code != "REQUIRED" {
		t.Fatalf("%+v", e)
	}
}

func TestFromBinding_MalformedJSONIsBadRequest(t *testing.T) {
	for _, body := range []string{`{`, ``, `5`, `[]`} {
		e := response.FromBinding(bindErr(t, body))
		if e.Status != 400 || e.Code != "BAD_REQUEST" {
			t.Fatalf("%q: %+v", body, e)
		}
	}
}

// A value of the wrong JSON type names its field (SEC-04), like a validator
// error: the JSON name of the innermost field, code INVALID_VALUE.
func TestFromBinding_WrongTypeNamesItsField(t *testing.T) {
	e := response.FromBinding(bindErr(t, `{"email":5,"name":"a"}`))
	if e.Code != "VALIDATION_FAILED" || len(e.Fields) != 1 || e.Fields[0].Field != "email" || e.Fields[0].Code != "INVALID_VALUE" {
		t.Fatalf("%+v", e)
	}
	var nested struct {
		Passengers []struct {
			Name string `json:"fullName"`
		} `json:"passengers"`
	}
	err := json.Unmarshal([]byte(`{"passengers":[{"fullName":7}]}`), &nested)
	e = response.FromBinding(err)
	if e.Code != "VALIDATION_FAILED" || len(e.Fields) != 1 || e.Fields[0].Field != "fullName" || e.Fields[0].Code != "INVALID_VALUE" {
		t.Fatalf("%+v", e)
	}
}

// An AppError with a 5xx status is answered like any internal error: 500,
// no message, and neither its cause nor a custom code reaches the client.
func TestWriteError_5xxAppErrorHidesCause(t *testing.T) {
	cases := map[string]error{
		"Internal":         apperror.Internal(errors.New("secret db detail")),
		"wrapped Internal": fmt.Errorf("ctx: %w", apperror.Internal(errors.New("secret db detail"))),
		"New 503":          &apperror.AppError{Status: http.StatusServiceUnavailable, Code: "SECRET_UPSTREAM", Message: "secret db detail"},
		"New 500":          apperror.New(http.StatusInternalServerError, "SECRET_CODE"),
	}
	for name, err := range cases {
		t.Run(name, func(t *testing.T) {
			w := serveErr(t, err)
			body := w.Body.String()
			if w.Code != http.StatusInternalServerError || !strings.Contains(body, `"code":"INTERNAL_SERVER_ERROR"`) {
				t.Fatalf("%d %s", w.Code, body)
			}
			if strings.Contains(body, "message") || strings.Contains(body, "secret") || strings.Contains(body, "SECRET") {
				t.Fatalf("leaked detail: %s", body)
			}
		})
	}
}

// STORAGE_UNAVAILABLE is the only 5xx whose code reaches the client.
func TestWriteError_StorageUnavailableKeepsItsCode(t *testing.T) {
	w := serveErr(t, fmt.Errorf("x: %w", apperror.ErrStorageUnavailable))
	if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), `"code":"STORAGE_UNAVAILABLE"`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestWriteError_RetryAfter(t *testing.T) {
	w := serveErr(t, apperror.RateLimited(90200*time.Millisecond))
	if w.Code != 429 || w.Header().Get("Retry-After") != "91" ||
		!strings.Contains(w.Body.String(), `"code":"RATE_LIMITED"`) {
		t.Fatalf("%d %q %s", w.Code, w.Header().Get("Retry-After"), w.Body)
	}
	if got := serveErr(t, apperror.RateLimited(100*time.Millisecond)).Header().Get("Retry-After"); got != "1" {
		t.Fatalf("sub-second Retry-After = %q, want 1", got)
	}
	if got := serveErr(t, apperror.ErrInvalidCredentials).Header().Get("Retry-After"); got != "" {
		t.Fatalf("Retry-After on a 401 = %q, want none", got)
	}
}

// A storage outage keeps its cause for the access log (c.Errors) but sends
// only the code.
func TestWriteError_StorageUnavailableRecordsCause(t *testing.T) {
	ae := *apperror.ErrStorageUnavailable
	ae.Err = errors.New("objectstore: unavailable: dial tcp 10.0.0.9:9000: connection refused")
	var logged string
	r := engine.New()
	r.GET("/e", func(c *engine.Context) {
		response.WriteError(c, fmt.Errorf("attach: %w", &ae))
		logged = c.Errors.String()
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/e", nil))
	want := `{"apiVersion":"1.0.0","error":{"code":"STORAGE_UNAVAILABLE"}}`
	if w.Code != http.StatusServiceUnavailable || w.Body.String() != want {
		t.Fatalf("%d %s, want 503 %s", w.Code, w.Body, want)
	}
	if !strings.Contains(logged, "connection refused") {
		t.Fatalf("c.Errors = %q, want the cause recorded", logged)
	}
}
