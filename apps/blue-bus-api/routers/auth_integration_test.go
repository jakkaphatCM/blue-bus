//go:build integration

package routers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/httpserver"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/routers"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/google"
)

const testPassword = "correct horse battery"

// harness is the real engine, routes, middleware, usecase and repositories
// on bluebus_test, with fake mail and Google.
type harness struct {
	t      *testing.T
	db     *repo.DB
	h      http.Handler
	uc     usecase.AuthUsecase
	mailer *testsupport.FakeMailer
	google *testsupport.FakeGoogle
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)

	cfg := &config.Config{
		AppEnv:                "development",
		JWTAccessSecret:       "integration-test-secret",
		AccessTokenTTL:        time.Hour,
		RefreshTokenTTL:       7 * 24 * time.Hour,
		SessionMaxAge:         30 * 24 * time.Hour,
		PasswordResetTTL:      30 * time.Minute,
		PasswordResetCooldown: time.Minute,
		ClientURL:             "http://client.test",
		BackofficeURL:         "http://backoffice.test",
	}
	log := zap.NewNop()
	mail := testsupport.NewFakeMailer()
	goog := testsupport.NewFakeGoogle()
	jwt := engine.NewJWT(cfg.JWTAccessSecret, cfg.AccessTokenTTL)

	uc := usecase.NewAuthUsecase(usecase.AuthDeps{
		Tx:       db,
		Users:    repository.NewUserRepository(db),
		Sessions: repository.NewSessionRepository(db),
		Resets:   repository.NewPasswordResetRepository(db),
		Mailer:   mail,
		Google:   goog,
		Tokens:   jwt,
		Clock:    clock.Real(),
		Config:   cfg,
		Log:      log,
	})
	authn := middlewares.NewAuthenticator(jwt, uc)

	e := httpserver.NewEngine(cfg, log)
	routers.RegisterAuthRoutes(e, handler.NewAuthHandler(uc), authn)

	ok := func(c *engine.Context) { c.OK(engine.Data{Kind: "probe"}) }
	probe := e.Group("/probe", authn.Require())
	probe.GET("/admin", middlewares.RequireRoles(enums.RoleAdmin), ok)
	probe.GET("/staff", middlewares.RequireRoles(enums.RoleStaff), ok)
	probe.GET("/customer", middlewares.RequireRoles(enums.RoleCustomer), ok)

	return &harness{t: t, db: db, h: e, uc: uc, mailer: mail, google: goog}
}

// reply is one HTTP response with its envelope decoded.
type reply struct {
	Status int
	Raw    []byte
	Body   struct {
		Data struct {
			Kind string         `json:"kind"`
			Item map[string]any `json:"item"`
		} `json:"data"`
		Error struct {
			Code   string            `json:"code"`
			Fields []json.RawMessage `json:"fields"`
		} `json:"error"`
	}
}

func (h *harness) do(method, path, token string, body any) reply {
	h.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			h.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "integration-test")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, req)

	r := reply{Status: w.Code, Raw: w.Body.Bytes()}
	if err := json.Unmarshal(r.Raw, &r.Body); err != nil {
		h.t.Fatalf("%s %s: decode %q: %v", method, path, r.Raw, err)
	}
	return r
}

func (h *harness) expect(r reply, status int, kindOrCode string) {
	h.t.Helper()
	got := r.Body.Data.Kind
	if status >= 400 {
		got = r.Body.Error.Code
	}
	if r.Status != status || got != kindOrCode {
		h.t.Fatalf("want %d %s, got %d %s", status, kindOrCode, r.Status, r.Raw)
	}
}

func (h *harness) createUser(email string, role enums.Role) {
	h.t.Helper()
	_, err := h.uc.CreateUser(h.t.Context(), usecase.CreateUserInput{Name: string(role) + " user", Email: email, Password: testPassword, Role: role})
	if err != nil {
		h.t.Fatalf("create %s: %v", email, err)
	}
}

// login signs in and returns the access token.
func (h *harness) login(email, password, app string) string {
	h.t.Helper()
	r := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]string{"email": email, "password": password, "app": app})
	h.expect(r, http.StatusOK, "auth.session")
	return r.Body.Data.Item["accessToken"].(string)
}

// assertUser checks a serialized user: exactly the public fields, a ULID id,
// and nothing internal (no integer id, no password hash, no google sub).
func assertUser(t *testing.T, item map[string]any, email string, role enums.Role, hasPassword bool) {
	t.Helper()
	keys := make([]string, 0, len(item))
	for k := range item {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if want := []string{"email", "hasPassword", "id", "language", "name", "phone", "role"}; !reflect.DeepEqual(keys, want) {
		t.Fatalf("user keys = %v, want %v (%v)", keys, want, item)
	}
	if id, ok := item["id"].(string); !ok || len(id) != 26 {
		t.Errorf("id = %#v, want a 26-char ULID string", item["id"])
	}
	if v, ok := item["phone"]; !ok || v != nil {
		t.Errorf("phone = %#v, want null", v)
	}
	if v, ok := item["language"]; !ok || v != nil {
		t.Errorf("language = %#v, want null", v)
	}
	if item["email"] != email || item["role"] != string(role) || item["hasPassword"] != hasPassword {
		t.Errorf("user = %v, want email %s role %s hasPassword %v", item, email, role, hasPassword)
	}
}

func TestFlow_RegisterMeRefreshLogout(t *testing.T) {
	h := newHarness(t)

	r := h.do(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"name": "Somchai", "email": "  Somchai@Example.COM ", "password": testPassword,
	})
	h.expect(r, http.StatusCreated, "auth.session")
	session := r.Body.Data.Item
	for _, k := range []string{"accessToken", "accessTokenExpiresAt", "refreshToken", "refreshTokenExpiresAt"} {
		if s, _ := session[k].(string); s == "" {
			t.Fatalf("register item %s missing: %s", k, r.Raw)
		}
	}
	assertUser(t, session["user"].(map[string]any), "somchai@example.com", enums.RoleCustomer, true)
	access := session["accessToken"].(string)

	r = h.do(http.MethodGet, "/api/v1/auth/me", access, nil)
	h.expect(r, http.StatusOK, "auth.user")
	assertUser(t, r.Body.Data.Item, "somchai@example.com", enums.RoleCustomer, true)
	if bytes.Contains(r.Raw, []byte("assword_hash")) || bytes.Contains(r.Raw, []byte("passwordHash")) || bytes.Contains(r.Raw, []byte("PasswordHash")) {
		t.Fatalf("/me leaks the password hash: %s", r.Raw)
	}

	r = h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": session["refreshToken"].(string)})
	h.expect(r, http.StatusOK, "auth.session")
	if r.Body.Data.Item["refreshToken"] == session["refreshToken"] {
		t.Fatal("refresh did not rotate the refresh token")
	}
	access = r.Body.Data.Item["accessToken"].(string)

	r = h.do(http.MethodPost, "/api/v1/auth/logout", access, nil)
	h.expect(r, http.StatusOK, "auth.logout")

	r = h.do(http.MethodGet, "/api/v1/auth/me", access, nil)
	h.expect(r, http.StatusUnauthorized, "UNAUTHORIZED")
}

func TestFlow_ForgotResetEndsSessions(t *testing.T) {
	h := newHarness(t)
	h.createUser("reset@example.com", enums.RoleCustomer)
	oldAccess := h.login("reset@example.com", testPassword, "client")

	r := h.do(http.MethodPost, "/api/v1/auth/forgot-password", "", map[string]string{"email": "reset@example.com"})
	h.expect(r, http.StatusAccepted, "auth.passwordResetRequested")
	mail := h.mailer.Next(t)
	if mail.To != "reset@example.com" {
		t.Fatalf("mail to %q", mail.To)
	}

	const newPassword = "a brand new password"
	r = h.do(http.MethodPost, "/api/v1/auth/reset-password", "", map[string]string{"token": mail.Token(t), "password": newPassword})
	h.expect(r, http.StatusOK, "auth.passwordReset")

	r = h.do(http.MethodGet, "/api/v1/auth/me", oldAccess, nil)
	h.expect(r, http.StatusUnauthorized, "UNAUTHORIZED")

	h.login("reset@example.com", newPassword, "client")
}

func TestForgot_UnknownEmailSameResponse(t *testing.T) {
	h := newHarness(t)
	h.createUser("known@example.com", enums.RoleCustomer)

	known := h.do(http.MethodPost, "/api/v1/auth/forgot-password", "", map[string]string{"email": "known@example.com"})
	unknown := h.do(http.MethodPost, "/api/v1/auth/forgot-password", "", map[string]string{"email": "nobody@example.com"})

	h.expect(known, http.StatusAccepted, "auth.passwordResetRequested")
	if unknown.Status != known.Status || !bytes.Equal(unknown.Raw, known.Raw) {
		t.Fatalf("known %d %s, unknown %d %s", known.Status, known.Raw, unknown.Status, unknown.Raw)
	}
	h.mailer.Next(t) // the known account was mailed
}

func TestRegister_FieldErrorsShape(t *testing.T) {
	h := newHarness(t)
	r := h.do(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"name": "Somchai", "email": "short@example.com", "password": "short",
	})
	h.expect(r, http.StatusBadRequest, "VALIDATION_FAILED")
	if len(r.Body.Error.Fields) == 0 {
		t.Fatalf("no fields: %s", r.Raw)
	}
	var got, want any
	_ = json.Unmarshal(r.Body.Error.Fields[0], &got)
	_ = json.Unmarshal([]byte(`{"field":"password","code":"TOO_SHORT","params":{"min":8}}`), &want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fields[0] = %s", r.Body.Error.Fields[0])
	}
}

func TestRegister_BindingErrorsUseFieldCodes(t *testing.T) {
	h := newHarness(t)
	r := h.do(http.MethodPost, "/api/v1/auth/register", "", map[string]string{"name": "N", "email": "n@example.com"})
	h.expect(r, http.StatusBadRequest, "VALIDATION_FAILED")
	if !bytes.Contains(r.Raw, []byte(`{"field":"password","code":"REQUIRED"}`)) {
		t.Fatalf("binding fields: %s", r.Raw)
	}

	r = h.do(http.MethodPost, "/api/v1/auth/register", "", map[string]string{"name": "N", "email": "not-an-email", "password": testPassword})
	h.expect(r, http.StatusBadRequest, "VALIDATION_FAILED")
	if !bytes.Contains(r.Raw, []byte(`{"field":"email","code":"INVALID_EMAIL"}`)) {
		t.Fatalf("email field: %s", r.Raw)
	}

	r = h.do(http.MethodPost, "/api/v1/auth/register", "", "not an object")
	h.expect(r, http.StatusBadRequest, "BAD_REQUEST")
}

func TestLogin_UnknownAppIsInvalidValue(t *testing.T) {
	h := newHarness(t)
	r := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]string{"email": "a@example.com", "password": testPassword, "app": "mobile"})
	h.expect(r, http.StatusBadRequest, "VALIDATION_FAILED")
	if !bytes.Contains(r.Raw, []byte(`{"field":"app","code":"INVALID_VALUE"}`)) {
		t.Fatalf("fields: %s", r.Raw)
	}
}

func TestRoleProbes(t *testing.T) {
	h := newHarness(t)
	h.createUser("admin@example.com", enums.RoleAdmin)
	h.createUser("staff@example.com", enums.RoleStaff)
	h.createUser("customer@example.com", enums.RoleCustomer)
	admin := h.login("admin@example.com", testPassword, "backoffice")
	staff := h.login("staff@example.com", testPassword, "backoffice")
	customer := h.login("customer@example.com", testPassword, "client")

	t.Run("admin on admin probe is 200", func(t *testing.T) {
		h.expect(h.do(http.MethodGet, "/probe/admin", admin, nil), http.StatusOK, "probe")
	})
	t.Run("admin on staff probe is 403", func(t *testing.T) {
		h.expect(h.do(http.MethodGet, "/probe/staff", admin, nil), http.StatusForbidden, "FORBIDDEN")
	})
	t.Run("admin on customer probe is 403", func(t *testing.T) {
		h.expect(h.do(http.MethodGet, "/probe/customer", admin, nil), http.StatusForbidden, "FORBIDDEN")
	})
	t.Run("staff on admin probe is 403", func(t *testing.T) {
		h.expect(h.do(http.MethodGet, "/probe/admin", staff, nil), http.StatusForbidden, "FORBIDDEN")
	})
	t.Run("staff on staff probe is 200", func(t *testing.T) {
		h.expect(h.do(http.MethodGet, "/probe/staff", staff, nil), http.StatusOK, "probe")
	})
	t.Run("staff on customer probe is 403", func(t *testing.T) {
		h.expect(h.do(http.MethodGet, "/probe/customer", staff, nil), http.StatusForbidden, "FORBIDDEN")
	})
	t.Run("customer on admin probe is 403", func(t *testing.T) {
		h.expect(h.do(http.MethodGet, "/probe/admin", customer, nil), http.StatusForbidden, "FORBIDDEN")
	})
	t.Run("customer on staff probe is 403", func(t *testing.T) {
		h.expect(h.do(http.MethodGet, "/probe/staff", customer, nil), http.StatusForbidden, "FORBIDDEN")
	})
	t.Run("customer on customer probe is 200", func(t *testing.T) {
		h.expect(h.do(http.MethodGet, "/probe/customer", customer, nil), http.StatusOK, "probe")
	})
}

func TestDeactivatedUserLosesAccessImmediately(t *testing.T) {
	h := newHarness(t)
	h.createUser("gone@example.com", enums.RoleStaff)
	access := h.login("gone@example.com", testPassword, "backoffice")
	h.expect(h.do(http.MethodGet, "/api/v1/auth/me", access, nil), http.StatusOK, "auth.user")

	if err := h.db.Exec("UPDATE users SET status = 'inactive' WHERE email = ?", "gone@example.com").Error; err != nil {
		t.Fatal(err)
	}
	h.expect(h.do(http.MethodGet, "/api/v1/auth/me", access, nil), http.StatusUnauthorized, "UNAUTHORIZED")
}

func TestLogin_StaffOnClientApp_GenericError(t *testing.T) {
	h := newHarness(t)
	h.createUser("staff@example.com", enums.RoleStaff)

	wrongApp := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]string{"email": "staff@example.com", "password": testPassword, "app": "client"})
	h.expect(wrongApp, http.StatusUnauthorized, "INVALID_CREDENTIALS")

	wrongPassword := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]string{"email": "staff@example.com", "password": "not the password", "app": "backoffice"})
	if !bytes.Equal(wrongApp.Raw, wrongPassword.Raw) {
		t.Fatalf("wrong app %s differs from wrong password %s", wrongApp.Raw, wrongPassword.Raw)
	}
}

func TestGoogle_SignInCreatesCustomer(t *testing.T) {
	h := newHarness(t)
	h.google.Add("good-id-token", google.Identity{Sub: "g-1", Email: "g@example.com", Name: "G User", EmailVerified: true})

	r := h.do(http.MethodPost, "/api/v1/auth/google", "", map[string]string{"idToken": "good-id-token"})
	h.expect(r, http.StatusOK, "auth.session")
	assertUser(t, r.Body.Data.Item["user"].(map[string]any), "g@example.com", enums.RoleCustomer, false)

	r = h.do(http.MethodPost, "/api/v1/auth/google", "", map[string]string{"idToken": "forged"})
	h.expect(r, http.StatusUnauthorized, "GOOGLE_TOKEN_INVALID")
}

func TestMe_WithoutTokenIs401(t *testing.T) {
	h := newHarness(t)
	h.expect(h.do(http.MethodGet, "/api/v1/auth/me", "", nil), http.StatusUnauthorized, "UNAUTHORIZED")
	h.expect(h.do(http.MethodPost, "/api/v1/auth/logout", "", nil), http.StatusUnauthorized, "UNAUTHORIZED")
}

// RF1: registration normalizes the email before the unique check, so a
// differently cased or padded address is the same account.
func TestRegister_EmailNormalizedEndToEnd(t *testing.T) {
	h := newHarness(t)

	r := h.do(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"name": "Foo", "email": "  Foo@Example.COM ", "password": testPassword,
	})
	h.expect(r, http.StatusCreated, "auth.session")
	assertUser(t, r.Body.Data.Item["user"].(map[string]any), "foo@example.com", enums.RoleCustomer, true)

	h.login("foo@example.com", testPassword, "client")

	r = h.do(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"name": "Foo again", "email": "FOO@example.com", "password": testPassword,
	})
	h.expect(r, http.StatusConflict, "EMAIL_TAKEN")
}

// RF2: a refresh token works once; the rotated-out token is then refused.
func TestRefresh_RotatedOutTokenIsInvalid(t *testing.T) {
	h := newHarness(t)
	r := h.do(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"name": "Rot", "email": "rot@example.com", "password": testPassword,
	})
	h.expect(r, http.StatusCreated, "auth.session")
	original := r.Body.Data.Item["refreshToken"].(string)

	r = h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": original})
	h.expect(r, http.StatusOK, "auth.session")
	rotated := r.Body.Data.Item["refreshToken"].(string)

	r = h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": original})
	h.expect(r, http.StatusUnauthorized, "REFRESH_TOKEN_INVALID")

	// A reuse within RefreshReuseGrace does not revoke the session: the
	// current token still works (after the grace it would, see
	// TestSecurity_RefreshTokenReuseEndsSession).
	r = h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": rotated})
	h.expect(r, http.StatusOK, "auth.session")
}

// RF3: concurrent resets with one token on real Postgres: exactly one wins,
// the rest get RESET_TOKEN_INVALID, and the winner's password is the one set.
func TestResetPassword_ConcurrentUseOfOneTokenOneWins(t *testing.T) {
	h := newHarness(t)
	h.createUser("race@example.com", enums.RoleCustomer)
	if err := h.uc.RequestPasswordReset(t.Context(), "race@example.com"); err != nil {
		t.Fatal(err)
	}
	token := h.mailer.Next(t).Token(t)

	const n = 10
	errs := make([]error, n)
	var start, done sync.WaitGroup
	start.Add(1)
	for i := range n {
		done.Add(1)
		go func() {
			defer done.Done()
			start.Wait()
			errs[i] = h.uc.ResetPassword(context.Background(), token, fmt.Sprintf("new password %02d", i))
		}()
	}
	start.Done()
	done.Wait()

	winner := -1
	for i, err := range errs {
		switch {
		case err == nil:
			if winner >= 0 {
				t.Fatalf("resets %d and %d both succeeded", winner, i)
			}
			winner = i
		case !errors.Is(err, apperror.ErrResetTokenInvalid):
			t.Fatalf("reset %d: %v, want RESET_TOKEN_INVALID", i, err)
		}
	}
	if winner < 0 {
		t.Fatal("no reset succeeded")
	}
	h.login("race@example.com", fmt.Sprintf("new password %02d", winner), "client")
}

func TestMe_UpdateProfile(t *testing.T) {
	h := newHarness(t)
	h.createUser("p@example.com", enums.RoleCustomer)
	lr := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]string{"email": "p@example.com", "password": testPassword, "app": "client"})
	h.expect(lr, http.StatusOK, "auth.session")
	tok := lr.Body.Data.Item["accessToken"].(string)
	refresh := lr.Body.Data.Item["refreshToken"].(string)

	r := h.do(http.MethodPatch, "/api/v1/auth/me", tok, map[string]string{"name": "New Name", "phone": "081-234 5678", "language": "en"})
	h.expect(r, http.StatusOK, "auth.user")
	if r.Body.Data.Item["name"] != "New Name" || r.Body.Data.Item["language"] != "en" {
		t.Fatalf("patch item = %v", r.Body.Data.Item)
	}

	r = h.do(http.MethodGet, "/api/v1/auth/me", tok, nil)
	h.expect(r, http.StatusOK, "auth.user")
	item := r.Body.Data.Item
	if item["name"] != "New Name" || item["language"] != "en" || item["phone"] != "0812345678" {
		t.Fatalf("GET /me after patch = %v", item)
	}

	rr := h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": refresh})
	h.expect(rr, http.StatusOK, "auth.session")
	u, _ := rr.Body.Data.Item["user"].(map[string]any)
	if u["phone"] != "0812345678" || u["language"] != "en" {
		t.Fatalf("refresh user = %v", rr.Body.Data.Item["user"])
	}

	r = h.do(http.MethodPatch, "/api/v1/auth/me", tok, map[string]string{"name": "New Name", "phone": "123", "language": "en"})
	h.expect(r, http.StatusBadRequest, "VALIDATION_FAILED")
	var f struct{ Field, Code string }
	if len(r.Body.Error.Fields) == 0 {
		t.Fatalf("no fields: %s", r.Raw)
	}
	if err := json.Unmarshal(r.Body.Error.Fields[0], &f); err != nil || f.Field != "phone" || f.Code != "INVALID_PHONE" {
		t.Fatalf("fields[0] = %s", r.Body.Error.Fields[0])
	}
}

func TestAuth_SetLanguage(t *testing.T) {
	h := newHarness(t)
	h.createUser("sl@example.com", enums.RoleCustomer)
	tok := h.login("sl@example.com", testPassword, "client")

	h.expect(h.do(http.MethodPatch, "/api/v1/auth/me", tok, map[string]string{"name": "New Name", "phone": "0812345678", "language": "th"}), http.StatusOK, "auth.user")

	r := h.do(http.MethodPut, "/api/v1/auth/me/language", tok, map[string]string{"language": "en"})
	h.expect(r, http.StatusOK, "auth.user")
	if r.Body.Data.Item["language"] != "en" {
		t.Fatalf("put item = %v", r.Body.Data.Item)
	}

	r = h.do(http.MethodGet, "/api/v1/auth/me", tok, nil)
	h.expect(r, http.StatusOK, "auth.user")
	item := r.Body.Data.Item
	if item["language"] != "en" || item["name"] != "New Name" || item["phone"] != "0812345678" {
		t.Fatalf("GET /me after put = %v", item)
	}

	h.expect(h.do(http.MethodPut, "/api/v1/auth/me/language", tok, map[string]string{"language": "xx"}), http.StatusBadRequest, "VALIDATION_FAILED")
	h.expect(h.do(http.MethodPut, "/api/v1/auth/me/language", "", map[string]string{"language": "en"}), http.StatusUnauthorized, "UNAUTHORIZED")
}

func TestMe_ChangePassword_EndsOtherSessions(t *testing.T) {
	h := newHarness(t)
	h.createUser("cp@example.com", enums.RoleCustomer)
	login := func() (string, string) {
		r := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]string{"email": "cp@example.com", "password": testPassword, "app": "client"})
		h.expect(r, http.StatusOK, "auth.session")
		return r.Body.Data.Item["accessToken"].(string), r.Body.Data.Item["refreshToken"].(string)
	}
	tokA, _ := login()
	tokB, refB := login()

	r := h.do(http.MethodPost, "/api/v1/auth/me/password", tokA, map[string]string{"currentPassword": testPassword, "newPassword": "another long password"})
	h.expect(r, http.StatusOK, "auth.user")

	h.expect(h.do(http.MethodGet, "/api/v1/auth/me", tokA, nil), http.StatusOK, "auth.user")
	h.expect(h.do(http.MethodGet, "/api/v1/auth/me", tokB, nil), http.StatusUnauthorized, "UNAUTHORIZED")
	h.expect(h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]string{"refreshToken": refB}), http.StatusUnauthorized, "REFRESH_TOKEN_INVALID")
	h.login("cp@example.com", "another long password", "client")
}

func TestMe_ChangePassword_WrongCurrent(t *testing.T) {
	h := newHarness(t)
	h.createUser("wc@example.com", enums.RoleCustomer)
	tok := h.login("wc@example.com", testPassword, "client")
	r := h.do(http.MethodPost, "/api/v1/auth/me/password", tok, map[string]string{"currentPassword": "nope nope nope", "newPassword": "another long password"})
	h.expect(r, http.StatusUnprocessableEntity, "CURRENT_PASSWORD_INVALID")
}

func TestMe_ChangePassword_GoogleOnly(t *testing.T) {
	h := newHarness(t)
	h.google.Add("tok", google.Identity{Sub: "g-2", Email: "go@example.com", Name: "Go", EmailVerified: true})
	r := h.do(http.MethodPost, "/api/v1/auth/google", "", map[string]string{"idToken": "tok"})
	h.expect(r, http.StatusOK, "auth.session")
	tok := r.Body.Data.Item["accessToken"].(string)
	r = h.do(http.MethodPost, "/api/v1/auth/me/password", tok, map[string]string{"currentPassword": "whatever1", "newPassword": "another long password"})
	h.expect(r, http.StatusConflict, "PASSWORD_NOT_SET")
}

func TestMe_StaffAndAdminCanUpdate(t *testing.T) {
	h := newHarness(t)
	h.createUser("a@example.com", enums.RoleAdmin)
	h.createUser("s@example.com", enums.RoleStaff)
	for _, email := range []string{"a@example.com", "s@example.com"} {
		tok := h.login(email, testPassword, "backoffice")
		r := h.do(http.MethodPatch, "/api/v1/auth/me", tok, map[string]string{"name": "Renamed", "language": "th"})
		h.expect(r, http.StatusOK, "auth.user")
	}
}

func TestMe_ProfileRoutesNeedAuth(t *testing.T) {
	h := newHarness(t)
	h.expect(h.do(http.MethodPatch, "/api/v1/auth/me", "", map[string]string{"name": "x", "language": "en"}), http.StatusUnauthorized, "UNAUTHORIZED")
	h.expect(h.do(http.MethodPost, "/api/v1/auth/me/password", "", map[string]string{"currentPassword": "x", "newPassword": "y"}), http.StatusUnauthorized, "UNAUTHORIZED")
}

func TestRegister_StoresLanguage(t *testing.T) {
	h := newHarness(t)
	r := h.do(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"name": "Lang", "email": "lang@example.com", "password": testPassword, "language": "en",
	})
	h.expect(r, http.StatusCreated, "auth.session")
	access := r.Body.Data.Item["accessToken"].(string)
	r = h.do(http.MethodGet, "/api/v1/auth/me", access, nil)
	h.expect(r, http.StatusOK, "auth.user")
	if r.Body.Data.Item["language"] != "en" {
		t.Fatalf("me language = %v, want en: %s", r.Body.Data.Item["language"], r.Raw)
	}
}
