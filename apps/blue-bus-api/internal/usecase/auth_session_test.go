package usecase

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/securetoken"
)

const day = 24 * time.Hour

// sessionIDOf reads the session public ID out of a fakeTokens access token
// ("access:<subject>:<sessionID>").
func sessionIDOf(t *testing.T, res *AuthResult) string {
	t.Helper()
	parts := strings.Split(res.AccessToken, ":")
	if len(parts) != 3 || parts[0] != "access" {
		t.Fatalf("unexpected fake access token %q", res.AccessToken)
	}
	return parts[2]
}

// signedInCustomer seeds an active customer and logs them in on the client app.
func signedInCustomer(t *testing.T, e *authEnv, email string) *AuthResult {
	t.Helper()
	e.seedUser("Customer", email, goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	res, err := login(e, email, goodPassword, enums.AppClient)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	return res
}

func refresh(e *authEnv, token string) (*AuthResult, error) {
	return e.uc.Refresh(context.Background(), token)
}

// --- Authenticate -----------------------------------------------------------

func TestAuthenticate_ActiveSessionReturnsPrincipal(t *testing.T) {
	e := newAuthEnv(t)
	res := signedInCustomer(t, e, "a@example.com")
	sid := sessionIDOf(t, res)

	p, err := e.uc.Authenticate(context.Background(), sid)
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	stored := e.sessions.all()[0]
	if p.SessionPublicID != sid || p.SessionID != stored.ID {
		t.Errorf("principal session = (%d, %q), want (%d, %q)", p.SessionID, p.SessionPublicID, stored.ID, sid)
	}
	if p.User.PublicID != res.User.PublicID || p.User.Role != enums.RoleCustomer {
		t.Errorf("principal user = %+v, want %s customer", p.User, res.User.PublicID)
	}
}

func TestAuthenticate_UnknownSessionIsUnauthorized(t *testing.T) {
	e := newAuthEnv(t)
	_, err := e.uc.Authenticate(context.Background(), "01JZZZZZZZZZZZZZZZZZZZZZZZ")
	requireErrIs(t, err, apperror.ErrUnauthorized)
}

func TestAuthenticate_RevokedSessionIsUnauthorized(t *testing.T) {
	e := newAuthEnv(t)
	res := signedInCustomer(t, e, "a@example.com")
	sid := sessionIDOf(t, res)
	if err := e.sessions.Revoke(context.Background(), e.sessions.all()[0].ID, e.now); err != nil {
		t.Fatal(err)
	}

	_, err := e.uc.Authenticate(context.Background(), sid)
	requireErrIs(t, err, apperror.ErrUnauthorized)
}

func TestAuthenticate_ExpiredSessionIsUnauthorized(t *testing.T) {
	e := newAuthEnv(t)
	res := signedInCustomer(t, e, "a@example.com")
	e.now = e.now.Add(e.cfg.RefreshTokenTTL)

	_, err := e.uc.Authenticate(context.Background(), sessionIDOf(t, res))
	requireErrIs(t, err, apperror.ErrUnauthorized)
}

func TestAuthenticate_InactiveUserIsUnauthorized(t *testing.T) {
	e := newAuthEnv(t)
	res := signedInCustomer(t, e, "a@example.com")
	e.users.mu.Lock()
	for _, u := range e.users.users {
		u.Status = enums.UserStatusInactive
	}
	e.users.mu.Unlock()

	_, err := e.uc.Authenticate(context.Background(), sessionIDOf(t, res))
	requireErrIs(t, err, apperror.ErrUnauthorized)
}

// --- Refresh ----------------------------------------------------------------

func TestRefresh_RotatesAndOldTokenStopsWorking(t *testing.T) {
	e := newAuthEnv(t)
	first := signedInCustomer(t, e, "a@example.com")
	e.now = e.now.Add(time.Hour)

	second, err := refresh(e, first.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if second.RefreshToken == "" || second.RefreshToken == first.RefreshToken {
		t.Fatalf("refresh token not rotated: %q", second.RefreshToken)
	}
	if got, want := sessionIDOf(t, second), sessionIDOf(t, first); got != want {
		t.Errorf("access token session = %q, want the same session %q", got, want)
	}
	if !second.AccessTokenExpiresAt.Equal(e.now.Add(e.cfg.AccessTokenTTL)) {
		t.Errorf("AccessTokenExpiresAt = %v", second.AccessTokenExpiresAt)
	}
	if second.User.PublicID != first.User.PublicID {
		t.Errorf("User = %s, want %s", second.User.PublicID, first.User.PublicID)
	}

	sessions := e.sessions.all()
	if len(sessions) != 1 {
		t.Fatalf("sessions = %d, want 1 (rotation must not create a session)", len(sessions))
	}
	if !bytes.Equal(sessions[0].RefreshTokenHash, securetoken.Hash(second.RefreshToken)) {
		t.Error("stored hash is not the hash of the new refresh token")
	}
	if !sessions[0].LastUsedAt.Equal(e.now) {
		t.Errorf("LastUsedAt = %v, want %v", sessions[0].LastUsedAt, e.now)
	}

	_, err = refresh(e, first.RefreshToken)
	requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)

	if _, err := refresh(e, second.RefreshToken); err != nil {
		t.Fatalf("new token should work: %v", err)
	}
}

func TestRefresh_SlidingExpiry(t *testing.T) {
	e := newAuthEnv(t)
	first := signedInCustomer(t, e, "a@example.com")
	e.now = e.now.Add(3 * day)

	res, err := refresh(e, first.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	want := e.now.Add(e.cfg.RefreshTokenTTL)
	if !res.RefreshTokenExpiresAt.Equal(want) {
		t.Errorf("RefreshTokenExpiresAt = %v, want now+7d %v", res.RefreshTokenExpiresAt, want)
	}
	if got := e.sessions.all()[0].ExpiresAt; !got.Equal(want) {
		t.Errorf("stored ExpiresAt = %v, want %v", got, want)
	}
}

func TestRefresh_SlidingExpiryCappedByAbsolute(t *testing.T) {
	e := newAuthEnv(t)
	res := signedInCustomer(t, e, "a@example.com")
	absolute := e.sessions.all()[0].AbsoluteExpiresAt
	if want := testNow.Add(30 * day); !absolute.Equal(want) {
		t.Fatalf("AbsoluteExpiresAt = %v, want %v", absolute, want)
	}

	// Keep the session alive with a refresh every 6 days, then once more on
	// day 25, when only 5 days of the absolute lifetime are left.
	for _, at := range []time.Duration{6 * day, 12 * day, 18 * day, 24 * day, 25 * day} {
		e.now = testNow.Add(at)
		var err error
		if res, err = refresh(e, res.RefreshToken); err != nil {
			t.Fatalf("refresh on day %v: %v", at/day, err)
		}
	}

	if !res.RefreshTokenExpiresAt.Equal(absolute) {
		t.Errorf("RefreshTokenExpiresAt = %v, want the absolute cap %v (not now+7d %v)",
			res.RefreshTokenExpiresAt, absolute, e.now.Add(e.cfg.RefreshTokenTTL))
	}
	if got := e.sessions.all()[0].ExpiresAt; !got.Equal(absolute) {
		t.Errorf("stored ExpiresAt = %v, want %v", got, absolute)
	}

	e.now = absolute
	_, err := refresh(e, res.RefreshToken)
	requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)
}

func TestRefresh_ExpiredTokenFails(t *testing.T) {
	e := newAuthEnv(t)
	res := signedInCustomer(t, e, "a@example.com")
	e.now = e.now.Add(e.cfg.RefreshTokenTTL)

	_, err := refresh(e, res.RefreshToken)
	requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)
}

func TestRefresh_UnknownTokenFails(t *testing.T) {
	e := newAuthEnv(t)
	signedInCustomer(t, e, "a@example.com")

	for _, tok := range []string{"", "not-a-real-token"} {
		_, err := refresh(e, tok)
		requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)
	}
}

func TestRefresh_InactiveUserFails(t *testing.T) {
	e := newAuthEnv(t)
	res := signedInCustomer(t, e, "a@example.com")
	e.users.mu.Lock()
	for _, u := range e.users.users {
		u.Status = enums.UserStatusInactive
	}
	e.users.mu.Unlock()

	_, err := refresh(e, res.RefreshToken)
	requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)
	if got := e.sessions.all()[0].RefreshTokenHash; !bytes.Equal(got, securetoken.Hash(res.RefreshToken)) {
		t.Error("an inactive user's session must not be rotated")
	}
}

func TestRefresh_AfterLogoutFails(t *testing.T) {
	e := newAuthEnv(t)
	res := signedInCustomer(t, e, "a@example.com")
	p, err := e.uc.Authenticate(context.Background(), sessionIDOf(t, res))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.uc.Logout(context.Background(), p); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	_, err = refresh(e, res.RefreshToken)
	requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)
}

// The CAS loss path: FindActiveByRefreshHash saw the old hash, but a
// concurrent refresh rotated it before this call's Rotate ran.
func TestRefresh_LostRotationRaceFails(t *testing.T) {
	e := newAuthEnv(t)
	res := signedInCustomer(t, e, "a@example.com")
	racing := &racingSessionRepo{fakeSessionRepo: e.sessions}
	e.uc = NewAuthUsecase(AuthDeps{
		Tx: e.tx, Users: e.users, Sessions: racing, Resets: e.resets, Mailer: e.mailer,
		Google: e.google, Tokens: e.tokens, Clock: func() time.Time { return e.now },
		Config: e.cfg, Log: zap.NewNop(),
	})

	_, err := refresh(e, res.RefreshToken)
	requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)
	if !racing.rotatedByOther {
		t.Fatal("the racing rotation did not run")
	}
}

// A rotated-out refresh token presented more than RefreshReuseGrace after its
// rotation means two holders of one token family: the session is revoked, so
// the current token dies too, and a warning is logged. The user's other
// sessions stay.
func TestRefresh_ReuseAfterGraceRevokesSession(t *testing.T) {
	e := newAuthEnv(t)
	first := signedInCustomer(t, e, "a@example.com")
	other, err := login(e, "a@example.com", goodPassword, enums.AppClient)
	if err != nil {
		t.Fatal(err)
	}
	e.now = e.now.Add(time.Hour)
	second, err := refresh(e, first.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	e.now = e.now.Add(RefreshReuseGrace + time.Second)

	_, err = refresh(e, first.RefreshToken)
	requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)
	_, err = refresh(e, second.RefreshToken)
	requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)
	if _, err := e.uc.Authenticate(context.Background(), sessionIDOf(t, second)); err == nil {
		t.Error("access token of the revoked session still authenticates")
	}
	if _, err := refresh(e, other.RefreshToken); err != nil {
		t.Errorf("other session: %v", err)
	}
	if n := e.logs.FilterMessage("refresh token reused, session revoked").Len(); n != 1 {
		t.Errorf("reuse warnings = %d, want 1", n)
	}
}

// Within RefreshReuseGrace of the rotation the previous token is only
// refused: concurrent refreshes of one browser (several server instances, a
// render that cannot write the rotated cookie) must not end the session.
func TestRefresh_ReuseWithinGraceKeepsSession(t *testing.T) {
	e := newAuthEnv(t)
	first := signedInCustomer(t, e, "a@example.com")
	second, err := refresh(e, first.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	e.now = e.now.Add(RefreshReuseGrace)

	_, err = refresh(e, first.RefreshToken)
	requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)
	if _, err := refresh(e, second.RefreshToken); err != nil {
		t.Fatalf("current token after a reuse within grace: %v", err)
	}
	if n := e.logs.FilterMessage("refresh token reused, session revoked").Len(); n != 0 {
		t.Errorf("reuse warnings = %d, want 0", n)
	}
}

// Only the token rotated out last is remembered: an older one is refused
// like an unknown token and revokes nothing.
func TestRefresh_OlderTokenRefusedWithoutRevoke(t *testing.T) {
	e := newAuthEnv(t)
	first := signedInCustomer(t, e, "a@example.com")
	second, err := refresh(e, first.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	third, err := refresh(e, second.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	e.now = e.now.Add(RefreshReuseGrace + time.Second)

	_, err = refresh(e, first.RefreshToken)
	requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)
	if _, err := refresh(e, third.RefreshToken); err != nil {
		t.Fatalf("current token after an older token: %v", err)
	}
}

// racingSessionRepo rotates the session to another hash right before the
// usecase's own Rotate, simulating a concurrent refresh that won.
type racingSessionRepo struct {
	*fakeSessionRepo
	rotatedByOther bool
}

func (r *racingSessionRepo) Rotate(ctx context.Context, sessionID uint, oldHash, newHash []byte, newExpiresAt, now time.Time) (bool, error) {
	_, otherHash, err := securetoken.New()
	if err != nil {
		return false, err
	}
	won, err := r.fakeSessionRepo.Rotate(ctx, sessionID, oldHash, otherHash, newExpiresAt, now)
	if err != nil || !won {
		return false, err
	}
	r.rotatedByOther = true
	return r.fakeSessionRepo.Rotate(ctx, sessionID, oldHash, newHash, newExpiresAt, now)
}

// --- Logout -----------------------------------------------------------------

func TestLogout_OnlyRevokesCurrentSession(t *testing.T) {
	e := newAuthEnv(t)
	one := signedInCustomer(t, e, "a@example.com")
	two, err := login(e, "a@example.com", goodPassword, enums.AppClient)
	if err != nil {
		t.Fatal(err)
	}

	p, err := e.uc.Authenticate(context.Background(), sessionIDOf(t, one))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.uc.Logout(context.Background(), p); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	_, err = e.uc.Authenticate(context.Background(), sessionIDOf(t, one))
	requireErrIs(t, err, apperror.ErrUnauthorized)
	if _, err := e.uc.Authenticate(context.Background(), sessionIDOf(t, two)); err != nil {
		t.Fatalf("other session should still authenticate: %v", err)
	}
	if _, err := refresh(e, two.RefreshToken); err != nil {
		t.Fatalf("other session should still refresh: %v", err)
	}
}

func TestLogout_IsIdempotent(t *testing.T) {
	e := newAuthEnv(t)
	res := signedInCustomer(t, e, "a@example.com")
	p, err := e.uc.Authenticate(context.Background(), sessionIDOf(t, res))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := e.uc.Logout(context.Background(), p); err != nil {
			t.Fatalf("Logout #%d: %v", i+1, err)
		}
	}
}
