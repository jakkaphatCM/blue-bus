package usecase

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"go.uber.org/zap/zapcore"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/google"
)

func googleLogin(e *authEnv, idToken string) (*AuthResult, error) {
	return e.uc.LoginWithGoogle(context.Background(), GoogleLoginInput{
		IDToken: idToken, UserAgent: "test-agent", IP: "203.0.113.7",
	})
}

// requireWorkingSession checks that res is a stored, active session that
// authenticates as res.User.
func requireWorkingSession(t *testing.T, e *authEnv, res *AuthResult) *Principal {
	t.Helper()
	if res.AccessToken == "" || res.RefreshToken == "" {
		t.Fatalf("tokens missing: %+v", res)
	}
	p, err := e.uc.Authenticate(context.Background(), sessionIDOf(t, res))
	if err != nil {
		t.Fatalf("new session does not authenticate: %v", err)
	}
	if p.User.PublicID != res.User.PublicID {
		t.Fatalf("session user = %s, want %s", p.User.PublicID, res.User.PublicID)
	}
	return p
}

func storedUserByEmail(t *testing.T, e *authEnv, email string) *models.User {
	t.Helper()
	u, err := e.users.FindByEmail(context.Background(), email)
	if err != nil {
		t.Fatalf("FindByEmail(%q): %v", email, err)
	}
	return u
}

func TestGoogle_NewEmailCreatesCustomerWithoutPassword(t *testing.T) {
	e := newAuthEnv(t)
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: "  New.User@Example.COM ", Name: "  Somsri Jaidee  ", EmailVerified: true})

	res, err := googleLogin(e, "tok")
	if err != nil {
		t.Fatalf("LoginWithGoogle: %v", err)
	}
	requireWorkingSession(t, e, res)

	u := storedUserByEmail(t, e, "new.user@example.com")
	if u.Role != enums.RoleCustomer || u.Status != enums.UserStatusActive {
		t.Errorf("role/status = %s/%s, want customer/active", u.Role, u.Status)
	}
	if u.PasswordHash != nil {
		t.Error("PasswordHash should be nil for a Google-created account")
	}
	if u.GoogleSub == nil || *u.GoogleSub != "sub-1" {
		t.Errorf("GoogleSub = %v, want sub-1", u.GoogleSub)
	}
	if u.Name != "Somsri Jaidee" {
		t.Errorf("Name = %q, want trimmed Google name", u.Name)
	}
	if len(u.PublicID) != 26 || res.User.PublicID != u.PublicID {
		t.Errorf("PublicID = %q / result %q", u.PublicID, res.User.PublicID)
	}

	// A password login on this account is refused like any wrong password.
	_, err = login(e, "new.user@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
}

func TestGoogle_NewUserNameFallsBackToEmailLocalPart(t *testing.T) {
	e := newAuthEnv(t)
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: "Nameless@example.com", Name: "   ", EmailVerified: true})

	if _, err := googleLogin(e, "tok"); err != nil {
		t.Fatal(err)
	}
	if got := storedUserByEmail(t, e, "nameless@example.com").Name; got != "nameless" {
		t.Errorf("Name = %q, want the normalized email local part", got)
	}
}

func TestGoogle_NewUserNameTruncatedTo100Runes(t *testing.T) {
	e := newAuthEnv(t)
	long := strings.Repeat("ก", 150)
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: "long@example.com", Name: long, EmailVerified: true})

	if _, err := googleLogin(e, "tok"); err != nil {
		t.Fatal(err)
	}
	got := storedUserByEmail(t, e, "long@example.com").Name
	if utf8.RuneCountInString(got) != 100 || !utf8.ValidString(got) || got != strings.Repeat("ก", 100) {
		t.Errorf("Name has %d runes (valid=%v), want the first 100", utf8.RuneCountInString(got), utf8.ValidString(got))
	}
}

func TestGoogle_ExistingSubSignsIn(t *testing.T) {
	e := newAuthEnv(t)
	seeded := e.seedUser("Linked", "linked@example.com", "", enums.RoleCustomer, enums.UserStatusActive, "sub-1")
	// Google may report a changed email; the sub is what identifies the user.
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: "renamed@example.com", Name: "Linked", EmailVerified: true})

	res, err := googleLogin(e, "tok")
	if err != nil {
		t.Fatalf("LoginWithGoogle: %v", err)
	}
	if res.User.PublicID != seeded.PublicID {
		t.Errorf("signed in as %s, want %s", res.User.PublicID, seeded.PublicID)
	}
	requireWorkingSession(t, e, res)
	if e.users.count() != 1 {
		t.Errorf("users = %d, want 1 (no new account)", e.users.count())
	}
}

func TestGoogle_LinksExistingCustomer_ClearsPasswordAndRevokesSessions(t *testing.T) {
	e := newAuthEnv(t)
	old := signedInCustomer(t, e, "cust@example.com")
	txBefore := e.tx.calls
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: " Cust@Example.com", Name: "Ignored", EmailVerified: true})

	res, err := googleLogin(e, "tok")
	if err != nil {
		t.Fatalf("LoginWithGoogle: %v", err)
	}

	_, err = e.uc.Authenticate(context.Background(), sessionIDOf(t, old))
	requireErrIs(t, err, apperror.ErrUnauthorized)
	_, err = refresh(e, old.RefreshToken)
	requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)

	_, err = login(e, "cust@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)

	if res.User.PublicID != old.User.PublicID {
		t.Errorf("linked user = %s, want existing %s", res.User.PublicID, old.User.PublicID)
	}
	requireWorkingSession(t, e, res)

	u := storedUserByEmail(t, e, "cust@example.com")
	if u.PasswordHash != nil || u.GoogleSub == nil || *u.GoogleSub != "sub-1" {
		t.Errorf("stored user = hash %v, sub %v; want nil hash and sub-1", u.PasswordHash, u.GoogleSub)
	}
	if u.Name != "Customer" {
		t.Errorf("Name = %q, linking must not overwrite the existing name", u.Name)
	}
	if res.User.PasswordHash != nil || res.User.GoogleSub == nil || *res.User.GoogleSub != "sub-1" {
		t.Error("returned user should reflect the link")
	}
	if e.tx.calls != txBefore+1 {
		t.Errorf("InTx calls = %d, want %d (link, revoke and issue in one tx)", e.tx.calls, txBefore+1)
	}
	if e.users.count() != 1 {
		t.Errorf("users = %d, want 1", e.users.count())
	}
}

func TestGoogle_UnverifiedEmailIsRejected(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("Cust", "cust@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: "cust@example.com", Name: "X", EmailVerified: false})

	_, err := googleLogin(e, "tok")
	requireErrIs(t, err, apperror.ErrGoogleTokenInvalid)
	if u := storedUserByEmail(t, e, "cust@example.com"); u.GoogleSub != nil || u.PasswordHash == nil {
		t.Error("an unverified email must not link")
	}
	if len(e.sessions.all()) != 0 {
		t.Error("no session may be issued")
	}
}

func TestGoogle_VerifierErrorIsTokenInvalid(t *testing.T) {
	e := newAuthEnv(t)
	// An unknown token makes the fake return a plain (non-AppError) error,
	// like a network failure would.
	_, err := googleLogin(e, "unknown")
	ae := asAppError(t, err)
	if ae.Code != "GOOGLE_TOKEN_INVALID" {
		t.Fatalf("code = %q, want GOOGLE_TOKEN_INVALID", ae.Code)
	}

	e.google.err = apperror.ErrGoogleTokenInvalid
	_, err = googleLogin(e, "anything")
	requireErrIs(t, err, apperror.ErrGoogleTokenInvalid)
}

func TestGoogle_StaffEmailIsNotAllowed(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("Staff", "staff@example.com", goodPassword, enums.RoleStaff, enums.UserStatusActive, "")
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: "staff@example.com", EmailVerified: true})

	_, err := googleLogin(e, "tok")
	requireErrIs(t, err, apperror.ErrGoogleNotAllowedForRole)
	if u := storedUserByEmail(t, e, "staff@example.com"); u.GoogleSub != nil || u.PasswordHash == nil {
		t.Error("staff account must not be linked")
	}
}

func TestGoogle_AdminEmailIsNotAllowed(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("Admin", "admin@example.com", goodPassword, enums.RoleAdmin, enums.UserStatusActive, "")
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: "admin@example.com", EmailVerified: true})

	_, err := googleLogin(e, "tok")
	requireErrIs(t, err, apperror.ErrGoogleNotAllowedForRole)
}

func TestGoogle_StaffLinkedBySubIsNotAllowed(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("Staff", "staff@example.com", "", enums.RoleStaff, enums.UserStatusActive, "sub-1")
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: "staff@example.com", EmailVerified: true})

	_, err := googleLogin(e, "tok")
	requireErrIs(t, err, apperror.ErrGoogleNotAllowedForRole)
	if len(e.sessions.all()) != 0 {
		t.Error("no session may be issued")
	}
}

func TestGoogle_InactiveCustomerIsDisabled(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("Cust", "cust@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusInactive, "")
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: "cust@example.com", EmailVerified: true})

	_, err := googleLogin(e, "tok")
	requireErrIs(t, err, apperror.ErrAccountDisabled)
	if u := storedUserByEmail(t, e, "cust@example.com"); u.GoogleSub != nil || u.PasswordHash == nil {
		t.Error("an inactive account must not be linked")
	}
}

func TestGoogle_InactiveCustomerLinkedBySubIsDisabled(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("Cust", "cust@example.com", "", enums.RoleCustomer, enums.UserStatusInactive, "sub-1")
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: "cust@example.com", EmailVerified: true})

	_, err := googleLogin(e, "tok")
	requireErrIs(t, err, apperror.ErrAccountDisabled)
}

func TestGoogle_EmailLinkedToDifferentSubIsConflict(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("Cust", "cust@example.com", "", enums.RoleCustomer, enums.UserStatusActive, "sub-old")
	e.google.set("tok", google.Identity{Sub: "sub-new", Email: "cust@example.com", EmailVerified: true})

	_, err := googleLogin(e, "tok")
	requireErrIs(t, err, apperror.ErrGoogleAccountConflict)
	if u := storedUserByEmail(t, e, "cust@example.com"); u.GoogleSub == nil || *u.GoogleSub != "sub-old" {
		t.Error("the existing link must not change")
	}
}

// A unique violation on create (a concurrent sign-in or registration won the
// race) maps to GOOGLE_ACCOUNT_CONFLICT, not a 500.
func TestGoogle_CreateRaceIsConflict(t *testing.T) {
	for _, repoErr := range []error{repository.ErrEmailTaken, repository.ErrGoogleSubTaken} {
		e := newAuthEnv(t)
		e.google.set("tok", google.Identity{Sub: "sub-1", Email: "new@example.com", EmailVerified: true})
		racing := &racingUserRepo{fakeUserRepo: e.users, createErr: repoErr}
		e.uc = NewAuthUsecase(AuthDeps{
			Tx: e.tx, Users: racing, Sessions: e.sessions, Resets: e.resets, Mailer: e.mailer,
			Google: e.google, Tokens: e.tokens, Clock: e.tokens.clock, Config: e.cfg, Log: e.uc.(*authUsecase).log,
		})

		_, err := googleLogin(e, "tok")
		if !errors.Is(err, apperror.ErrGoogleAccountConflict) {
			t.Errorf("repo error %v: got %v, want GOOGLE_ACCOUNT_CONFLICT", repoErr, err)
		}
	}
}

// racingUserRepo fails Create with createErr, as if a concurrent request
// inserted the same email or google_sub after this request's lookups.
type racingUserRepo struct {
	*fakeUserRepo
	createErr error
}

func (r *racingUserRepo) Create(context.Context, *models.User) error { return r.createErr }

// A concurrent change (deactivation, role change, another link) that lands
// between the lookup and the guarded UPDATE makes the repository refuse the
// link; the usecase reports a conflict and issues nothing.
func TestGoogle_LinkRefusedByRepositoryIsConflict(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("Cust", "cust@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	e.users.beforeLink = func(stored *models.User) { stored.Status = enums.UserStatusInactive }
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: "cust@example.com", EmailVerified: true})

	_, err := googleLogin(e, "tok")
	requireErrIs(t, err, apperror.ErrGoogleAccountConflict)
	if n := len(e.sessions.forUser(u.ID)); n != 0 {
		t.Errorf("sessions = %d, want 0", n)
	}
	if got := storedUserByEmail(t, e, "cust@example.com"); got.GoogleSub != nil || got.PasswordHash == nil {
		t.Errorf("refused link changed the user: sub %v, hash %v", got.GoogleSub, got.PasswordHash)
	}
}

// A rejected token is logged at Info; a failure that is not a validation
// failure (network, Google's certs) at Warn so outages are visible. The ID
// token itself is never logged.
func TestGoogle_VerifyFailuresAreLoggedWithoutToken(t *testing.T) {
	const token = "eyJ.secret-id-token.sig"
	cases := []struct {
		name  string
		err   error
		level zapcore.Level
	}{
		{"validation", fmt.Errorf("idtoken: token expired: %w", apperror.ErrGoogleTokenInvalid), zapcore.InfoLevel},
		{"unavailable", fmt.Errorf("get certs: connection refused: %w", google.ErrUnavailable), zapcore.WarnLevel},
		{"unknown", errors.New("something else"), zapcore.WarnLevel},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newAuthEnv(t)
			e.google.err = c.err
			_, err := googleLogin(e, token)
			requireErrIs(t, err, apperror.ErrGoogleTokenInvalid)

			entries := e.logs.All()
			if len(entries) != 1 {
				t.Fatalf("log entries = %d, want 1: %+v", len(entries), entries)
			}
			if entries[0].Level != c.level {
				t.Errorf("level = %v, want %v", entries[0].Level, c.level)
			}
			if !strings.Contains(fmt.Sprint(entries[0].ContextMap()), c.err.Error()) {
				t.Errorf("log lacks the error: %v", entries[0].ContextMap())
			}
			if strings.Contains(entries[0].Message, token) || strings.Contains(fmt.Sprint(entries[0].ContextMap()), token) {
				t.Errorf("log leaks the ID token: %+v", entries[0])
			}
		})
	}
}

func googleLoginLang(e *authEnv, idToken, language string) (*AuthResult, error) {
	return e.uc.LoginWithGoogle(context.Background(), GoogleLoginInput{
		IDToken: idToken, UserAgent: "test-agent", IP: "203.0.113.7", Language: language,
	})
}

func TestGoogle_NewAccountStoresLanguage(t *testing.T) {
	e := newAuthEnv(t)
	e.google.set("tok", google.Identity{Sub: "sub-1", Email: "new@example.com", Name: "New", EmailVerified: true})
	res, err := googleLoginLang(e, "tok", "en")
	if err != nil {
		t.Fatalf("LoginWithGoogle: %v", err)
	}
	if res.User.Language == nil || *res.User.Language != "en" {
		t.Fatalf("returned Language = %v, want en", res.User.Language)
	}
	if u := storedUserByEmail(t, e, "new@example.com"); u.Language == nil || *u.Language != "en" {
		t.Fatalf("stored Language = %v, want en", u.Language)
	}
}

func TestGoogle_ExistingAccountKeepsLanguage(t *testing.T) {
	// A password account being linked, and an account already linked by sub.
	for _, linked := range []bool{false, true} {
		e := newAuthEnv(t)
		if _, err := e.uc.Register(context.Background(), RegisterInput{Name: "Cust", Email: "cust@example.com", Password: goodPassword, Language: "th"}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		e.google.set("tok", google.Identity{Sub: "sub-1", Email: "cust@example.com", Name: "Cust", EmailVerified: true})
		if linked {
			if _, err := googleLoginLang(e, "tok", ""); err != nil {
				t.Fatalf("first google login: %v", err)
			}
		}
		res, err := googleLoginLang(e, "tok", "en")
		if err != nil {
			t.Fatalf("LoginWithGoogle (linked=%v): %v", linked, err)
		}
		if res.User.Language == nil || *res.User.Language != "th" {
			t.Errorf("linked=%v returned Language = %v, want th", linked, res.User.Language)
		}
		if u := storedUserByEmail(t, e, "cust@example.com"); u.Language == nil || *u.Language != "th" {
			t.Errorf("linked=%v stored Language = %v, want th", linked, u.Language)
		}
	}
}

func TestGoogle_BadLanguage(t *testing.T) {
	e := newAuthEnv(t)
	// The token is not registered with the fake verifier: a verify call would
	// answer GOOGLE_TOKEN_INVALID, so VALIDATION_FAILED proves the check ran first.
	_, err := googleLoginLang(e, "unknown-token", "fr")
	ae := asAppError(t, err)
	if ae.Code != "VALIDATION_FAILED" {
		t.Fatalf("Code = %q, want VALIDATION_FAILED", ae.Code)
	}
	if want := []apperror.FieldError{apperror.InvalidValue("language")}; !reflect.DeepEqual(ae.Fields, want) {
		t.Errorf("Fields = %+v, want %+v", ae.Fields, want)
	}
}
