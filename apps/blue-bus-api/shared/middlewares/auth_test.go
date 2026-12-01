package middlewares_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
)

const testSecret = "middleware-test-secret"

// fakeAuth implements only Authenticate; any other method panics through the
// nil embedded interface.
type fakeAuth struct {
	usecase.AuthUsecase
	principals map[string]*usecase.Principal // by session public ID
	err        error                         // when set, Authenticate returns it
	calls      []string
}

func (f *fakeAuth) Authenticate(_ context.Context, sessionPublicID string) (*usecase.Principal, error) {
	f.calls = append(f.calls, sessionPublicID)
	if f.err != nil {
		return nil, f.err
	}
	p, ok := f.principals[sessionPublicID]
	if !ok {
		return nil, apperror.ErrUnauthorized
	}
	return p, nil
}

func principal(role enums.Role, sessionPublicID string) *usecase.Principal {
	return &usecase.Principal{
		User:            models.User{ID: 7, PublicID: "01USER", Name: "U", Email: "u@example.com", Role: role, Status: enums.UserStatusActive},
		SessionID:       3,
		SessionPublicID: sessionPublicID,
	}
}

func issue(t *testing.T, j *engine.JWT, sessionPublicID string) string {
	t.Helper()
	tok, _, err := j.IssueSession("01USER", sessionPublicID)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

// newRouter mounts GET /p behind the given guards. The handler echoes the
// principal's session public ID and role.
func newRouter(guards ...engine.HandlerFunc) *engine.Engine {
	r := engine.New()
	h := func(c *engine.Context) {
		p, ok := middlewares.PrincipalFrom(c)
		if !ok {
			c.String(http.StatusTeapot, "no principal")
			return
		}
		c.String(http.StatusOK, p.SessionPublicID+"|"+string(p.User.Role))
	}
	r.GET("/p", append(guards, h)...)
	return r
}

func get(r http.Handler, authz string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/p", nil)
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func assertError(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if w.Code != status || !strings.Contains(w.Body.String(), `"code":"`+code+`"`) {
		t.Fatalf("want %d %s, got %d %s", status, code, w.Code, w.Body)
	}
}

func TestRequire_MissingBearerIs401(t *testing.T) {
	j := engine.NewJWT(testSecret, time.Hour)
	uc := &fakeAuth{principals: map[string]*usecase.Principal{"S1": principal(enums.RoleCustomer, "S1")}}
	r := newRouter(middlewares.NewAuthenticator(j, uc).Require())

	cases := map[string]string{
		"no header":        "",
		"wrong scheme":     "Basic abc",
		"garbage token":    "Bearer not-a-jwt",
		"wrong secret":     "Bearer " + issue(t, engine.NewJWT("other-secret", time.Hour), "S1"),
		"unknown session":  "Bearer " + issue(t, j, "GONE"),
		"expired token":    "Bearer " + issue(t, engine.NewJWT(testSecret, -time.Minute), "S1"),
		"empty bearer val": "Bearer ",
	}
	for name, authz := range cases {
		t.Run(name, func(t *testing.T) {
			assertError(t, get(r, authz), http.StatusUnauthorized, "UNAUTHORIZED")
		})
	}
	for _, sid := range uc.calls {
		if sid != "GONE" {
			t.Errorf("Authenticate called for %q; only a verified token may reach it", sid)
		}
	}
}

func TestRequire_ValidTokenSetsPrincipal(t *testing.T) {
	j := engine.NewJWT(testSecret, time.Hour)
	uc := &fakeAuth{principals: map[string]*usecase.Principal{"S1": principal(enums.RoleStaff, "S1")}}
	r := newRouter(middlewares.NewAuthenticator(j, uc).Require())

	w := get(r, "Bearer "+issue(t, j, "S1"))
	if w.Code != http.StatusOK || w.Body.String() != "S1|staff" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if len(uc.calls) != 1 || uc.calls[0] != "S1" {
		t.Fatalf("Authenticate calls = %v, want [S1] (the jti)", uc.calls)
	}
}

// A database failure while loading the session is a 500, not a 401: a 401
// makes the frontends sign the user out.
func TestRequire_AuthenticateInternalErrorIs500(t *testing.T) {
	j := engine.NewJWT(testSecret, time.Hour)
	uc := &fakeAuth{err: apperror.Internal(errors.New("db down"))}
	r := newRouter(middlewares.NewAuthenticator(j, uc).Require())

	w := get(r, "Bearer "+issue(t, j, "S1"))
	assertError(t, w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR")
	if strings.Contains(w.Body.String(), "db down") {
		t.Fatalf("leaked error detail: %s", w.Body)
	}
}

func TestRequireRoles_WrongRoleIs403(t *testing.T) {
	j := engine.NewJWT(testSecret, time.Hour)
	uc := &fakeAuth{principals: map[string]*usecase.Principal{"S1": principal(enums.RoleCustomer, "S1")}}
	r := newRouter(middlewares.NewAuthenticator(j, uc).Require(), middlewares.RequireRoles(enums.RoleAdmin, enums.RoleStaff))

	assertError(t, get(r, "Bearer "+issue(t, j, "S1")), http.StatusForbidden, "FORBIDDEN")
}

func TestRequireRoles_WithoutPrincipalIs401(t *testing.T) {
	r := newRouter(middlewares.RequireRoles(enums.RoleAdmin))
	assertError(t, get(r, ""), http.StatusUnauthorized, "UNAUTHORIZED")
}

func TestRequireRoles_AllowedRolePasses(t *testing.T) {
	j := engine.NewJWT(testSecret, time.Hour)
	uc := &fakeAuth{principals: map[string]*usecase.Principal{"S1": principal(enums.RoleAdmin, "S1")}}
	r := newRouter(middlewares.NewAuthenticator(j, uc).Require(), middlewares.RequireRoles(enums.RoleAdmin, enums.RoleStaff))

	w := get(r, "Bearer "+issue(t, j, "S1"))
	if w.Code != http.StatusOK || w.Body.String() != "S1|admin" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

// A token whose sub is not the session owner's public ID is refused, even
// though its jti names a live session: sub and jti must agree.
func TestRequire_SubjectMismatchIs401(t *testing.T) {
	j := engine.NewJWT(testSecret, time.Hour)
	uc := &fakeAuth{principals: map[string]*usecase.Principal{"S1": principal(enums.RoleCustomer, "S1")}}
	r := newRouter(middlewares.NewAuthenticator(j, uc).Require())

	tok, _, err := j.IssueSession("01SOMEONEELSE", "S1")
	if err != nil {
		t.Fatal(err)
	}
	assertError(t, get(r, "Bearer "+tok), http.StatusUnauthorized, "UNAUTHORIZED")
}
