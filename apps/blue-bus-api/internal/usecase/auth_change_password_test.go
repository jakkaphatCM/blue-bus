package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/password"
)

// cpEnv seeds a customer with a password, signs them in and returns the
// principal of that session (as the auth middleware would build it).
func cpEnv(t *testing.T, email string) (*authEnv, *Principal, *AuthResult) {
	t.Helper()
	e := newAuthEnv(t)
	res := signedInCustomer(t, e, email)
	return e, principalOf(t, e, email, res), res
}

func principalOf(t *testing.T, e *authEnv, email string, res *AuthResult) *Principal {
	t.Helper()
	u, err := e.users.FindByEmail(context.Background(), email)
	if err != nil {
		t.Fatal(err)
	}
	pub := sessionIDOf(t, res)
	for _, s := range e.sessions.forUser(u.ID) {
		if s.PublicID == pub {
			return &Principal{User: *u, SessionID: s.ID, SessionPublicID: pub}
		}
	}
	t.Fatal("session not found")
	return nil
}

func changePw(e *authEnv, p *Principal, cur, next string) (*models.User, error) {
	return e.uc.ChangePassword(context.Background(), p, ChangePasswordInput{CurrentPassword: cur, NewPassword: next})
}

func wantAppCode(t *testing.T, err error, code, field, fcode string) {
	t.Helper()
	var ae *apperror.AppError
	if !errors.As(err, &ae) || ae.Code != code {
		t.Fatalf("err = %v, want %s", err, code)
	}
	if field == "" {
		return
	}
	if len(ae.Fields) != 1 || ae.Fields[0].Field != field || ae.Fields[0].Code != fcode {
		t.Fatalf("fields = %+v, want {%s %s}", ae.Fields, field, fcode)
	}
}

func TestChangePassword_Succeeds(t *testing.T) {
	e, p, _ := cpEnv(t, "c@example.com")
	u, err := changePw(e, p, goodPassword, newPassword)
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "c@example.com" {
		t.Fatalf("user = %+v", u)
	}
	if _, err := login(e, "c@example.com", newPassword, enums.AppClient); err != nil {
		t.Fatalf("new password login: %v", err)
	}
	_, err = login(e, "c@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
}

func TestChangePassword_KeepsCallerSessionOnly(t *testing.T) {
	e, p, res := cpEnv(t, "c@example.com")
	other, err := login(e, "c@example.com", goodPassword, enums.AppClient)
	if err != nil {
		t.Fatal(err)
	}
	stranger := signedInCustomer(t, e, "d@example.com")

	if _, err := changePw(e, p, goodPassword, newPassword); err != nil {
		t.Fatal(err)
	}
	if _, err := e.uc.Authenticate(context.Background(), sessionIDOf(t, res)); err != nil {
		t.Fatalf("caller session: %v", err)
	}
	_, err = e.uc.Authenticate(context.Background(), sessionIDOf(t, other))
	requireErrIs(t, err, apperror.ErrUnauthorized)
	if _, err := e.uc.Authenticate(context.Background(), sessionIDOf(t, stranger)); err != nil {
		t.Fatalf("other user's session: %v", err)
	}
}

func TestChangePassword_InvalidatesResetTokens(t *testing.T) {
	e, p, _ := cpEnv(t, "c@example.com")
	requestReset(t, e, "c@example.com")
	token := lastToken(t, e, 1)
	if _, err := changePw(e, p, goodPassword, newPassword); err != nil {
		t.Fatal(err)
	}
	requireErrIs(t, resetPassword(e, token, "another-secret-1"), apperror.ErrResetTokenInvalid)
}

func TestChangePassword_WrongCurrent(t *testing.T) {
	e, p, res := cpEnv(t, "c@example.com")
	other, _ := login(e, "c@example.com", goodPassword, enums.AppClient)
	_, err := changePw(e, p, "wrong-password", newPassword)
	wantAppCode(t, err, "CURRENT_PASSWORD_INVALID", "currentPassword", "CURRENT_PASSWORD_INVALID")
	if len(apperror.ErrCurrentPasswordInvalid.Fields) != 0 {
		t.Fatal("sentinel mutated")
	}
	if _, err := login(e, "c@example.com", goodPassword, enums.AppClient); err != nil {
		t.Fatalf("old password must still work: %v", err)
	}
	for _, r := range []*AuthResult{res, other} {
		if _, err := e.uc.Authenticate(context.Background(), sessionIDOf(t, r)); err != nil {
			t.Fatalf("session revoked: %v", err)
		}
	}
}

func TestChangePassword_RequiresCurrent(t *testing.T) {
	e, p, _ := cpEnv(t, "c@example.com")
	_, err := changePw(e, p, "", newPassword)
	wantAppCode(t, err, "VALIDATION_FAILED", "currentPassword", "REQUIRED")
}

func TestChangePassword_NewPasswordRules(t *testing.T) {
	e, p, _ := cpEnv(t, "c@example.com")
	_, err := changePw(e, p, goodPassword, "1234567")
	wantAppCode(t, err, "VALIDATION_FAILED", "newPassword", "TOO_SHORT")
	long := make([]rune, 129)
	for i := range long {
		long[i] = 'a'
	}
	_, err = changePw(e, p, goodPassword, string(long))
	wantAppCode(t, err, "VALIDATION_FAILED", "newPassword", "TOO_LONG")
}

func TestChangePassword_GoogleOnlyRefused(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("G", "g@example.com", "", enums.RoleCustomer, enums.UserStatusActive, "sub-1")
	txBefore := e.tx.calls
	_, err := changePw(e, &Principal{User: *u}, "whatever-pass", newPassword)
	wantAppCode(t, err, "PASSWORD_NOT_SET", "", "")
	if e.tx.calls != txBefore || e.users.get(u.ID).PasswordHash != nil {
		t.Fatal("nothing may change")
	}
}

func TestChangePassword_RateLimitedAfterFiveFailures(t *testing.T) {
	e, p, _ := cpEnv(t, "c@example.com")
	for i := range PasswordChangeFailureLimit {
		_, err := changePw(e, p, "wrong-password", newPassword)
		if !errors.Is(err, apperror.ErrCurrentPasswordInvalid) {
			t.Fatalf("failure %d: %v", i+1, err)
		}
	}
	_, err := changePw(e, p, goodPassword, newPassword)
	var ae *apperror.AppError
	if !errors.As(err, &ae) || !errors.Is(err, apperror.ErrRateLimited) || ae.RetryAfter != PasswordChangeFailureWindow {
		t.Fatalf("err = %v", err)
	}
}

func TestChangePassword_SuccessResetsFailures(t *testing.T) {
	e, p, _ := cpEnv(t, "c@example.com")
	for range PasswordChangeFailureLimit - 1 {
		_, _ = changePw(e, p, "wrong-password", newPassword)
	}
	if _, err := changePw(e, p, goodPassword, newPassword); err != nil {
		t.Fatal(err)
	}
	p = principalOf(t, e, "c@example.com", &AuthResult{AccessToken: "access:x:" + p.SessionPublicID})
	for i := range PasswordChangeFailureLimit {
		_, err := changePw(e, p, "wrong-password", "third-secret-12")
		if !errors.Is(err, apperror.ErrCurrentPasswordInvalid) {
			t.Fatalf("failure %d after success: %v", i+1, err)
		}
	}
	_, err := changePw(e, p, newPassword, "third-secret-12")
	requireErrIs(t, err, apperror.ErrRateLimited)
}

func TestChangePassword_HashChangedMeanwhile(t *testing.T) {
	e, p, _ := cpEnv(t, "c@example.com")
	changed, err := password.Hash("changed-elsewhere")
	if err != nil {
		t.Fatal(err)
	}
	e.users.onLockForUpdate = func(stored *models.User) { stored.PasswordHash = &changed }
	_, err = changePw(e, p, goodPassword, newPassword)
	wantAppCode(t, err, "CURRENT_PASSWORD_INVALID", "currentPassword", "CURRENT_PASSWORD_INVALID")
	if got := e.users.get(p.User.ID).PasswordHash; got == nil || *got != changed {
		t.Fatal("stored hash must be untouched")
	}
	for _, s := range e.sessions.forUser(p.User.ID) {
		if s.RevokedAt != nil {
			t.Fatal("no session may be revoked")
		}
	}
	// The slot was released: five more wrong attempts are all still answered
	// CURRENT_PASSWORD_INVALID (a leaked slot would make the fifth RATE_LIMITED).
	e.users.onLockForUpdate = nil
	p.User.PasswordHash = e.users.get(p.User.ID).PasswordHash
	for i := range PasswordChangeFailureLimit {
		_, err := changePw(e, p, "wrong-password", newPassword)
		if !errors.Is(err, apperror.ErrCurrentPasswordInvalid) {
			t.Fatalf("attempt %d: %v", i+1, err)
		}
	}
}

func TestChangePassword_DeactivatedWhileWaitingRefused(t *testing.T) {
	e, p, res := cpEnv(t, "c@example.com")
	before := *e.users.get(p.User.ID).PasswordHash
	e.users.onLockForUpdate = func(stored *models.User) { stored.Status = enums.UserStatusInactive }
	_, err := changePw(e, p, goodPassword, newPassword)
	requireErrIs(t, err, apperror.ErrUnauthorized)
	if got := e.users.get(p.User.ID).PasswordHash; got == nil || *got != before {
		t.Fatal("hash must be untouched")
	}
	for _, s := range e.sessions.forUser(p.User.ID) {
		if s.RevokedAt != nil {
			t.Fatal("no session may be revoked")
		}
	}
	_ = res
	// slot released: the failure budget is intact
	e.users.onLockForUpdate = nil
	for i := range PasswordChangeFailureLimit {
		if _, err := changePw(e, p, "wrong-password", newPassword); !errors.Is(err, apperror.ErrCurrentPasswordInvalid) {
			t.Fatalf("attempt %d: %v", i+1, err)
		}
	}
}
