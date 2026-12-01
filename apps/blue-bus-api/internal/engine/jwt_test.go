package engine

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestJWTMiddlewareAndRoles(t *testing.T) {
	access := NewJWT("access-secret", time.Minute)

	r := New()
	api := r.Group("/api", access.Middleware())
	api.GET("/me", func(c *Context) {
		cl, _ := c.Claims()
		c.String(http.StatusOK, cl.Subject)
	})
	api.GET("/admin", RequireRole(RoleAdmin), func(c *Context) { c.Status(http.StatusOK) })

	call := func(path, auth string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", path, nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		r.ServeHTTP(w, req)
		return w
	}

	user, _ := access.Issue("u-1", RoleNormal)
	admin, _ := access.Issue("u-2", RoleAdmin)

	if w := call("/api/me", "Bearer "+user); w.Code != 200 || w.Body.String() != "u-1" {
		t.Fatalf("me: %d %s", w.Code, w.Body)
	}
	if w := call("/api/me", ""); w.Code != 401 {
		t.Fatalf("no token: %d", w.Code)
	}
	if w := call("/api/me", "Basic abc"); w.Code != 401 {
		t.Fatalf("wrong scheme: %d", w.Code)
	}
	if w := call("/api/admin", "bearer "+user); w.Code != 403 {
		t.Fatalf("normal on admin: %d", w.Code)
	}
	if w := call("/api/admin", "Bearer "+admin); w.Code != 200 {
		t.Fatalf("admin: %d", w.Code)
	}

	// Token signed with another secret (e.g. a refresh token) is rejected.
	refresh, _ := NewJWT("refresh-secret", time.Minute).Issue("u-1", RoleNormal)
	if w := call("/api/me", "Bearer "+refresh); w.Code != 401 {
		t.Fatalf("other secret: %d", w.Code)
	}
}

func TestJWTRejectsExpiredAndAlgSwap(t *testing.T) {
	j := NewJWT("s", time.Minute)
	tok, _ := j.Issue("u", RoleNormal)

	j.now = func() time.Time { return time.Now().Add(2 * time.Minute) }
	if _, err := j.Parse(tok); err == nil {
		t.Fatal("expired token accepted")
	}

	j.now = time.Now
	hs256, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute))},
	}).SignedString([]byte("s"))
	if _, err := j.Parse(hs256); err == nil {
		t.Fatal("unexpected algorithm accepted")
	}
}

func TestIssueSession_SetsJTIAndExpiry(t *testing.T) {
	j := NewJWT("secret", 15*time.Minute)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	j.now = func() time.Time { return now }

	tok, exp, err := j.IssueSession("user-ulid", "01JSESSION")
	if err != nil {
		t.Fatal(err)
	}
	if !exp.Equal(now.Add(15 * time.Minute)) {
		t.Fatalf("expiresAt = %v", exp)
	}
	claims, err := j.Parse(tok)
	if err != nil {
		t.Fatal(err)
	}
	if claims.ID != "01JSESSION" || claims.Subject != "user-ulid" || claims.Role != 0 {
		t.Fatalf("claims: %+v", claims)
	}
	if !claims.ExpiresAt.Time.Equal(exp) {
		t.Fatalf("exp claim %v vs %v", claims.ExpiresAt, exp)
	}
}
