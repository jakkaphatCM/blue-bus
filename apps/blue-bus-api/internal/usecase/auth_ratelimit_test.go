package usecase

import (
	"errors"
	"sync"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// failLogins makes n wrong-password logins for email, each INVALID_CREDENTIALS.
func failLogins(t *testing.T, e *authEnv, email string, n int) {
	t.Helper()
	for i := range n {
		_, err := login(e, email, "wrong-password", enums.AppClient)
		if !errors.Is(err, apperror.ErrInvalidCredentials) {
			t.Fatalf("failure %d: err = %v, want INVALID_CREDENTIALS", i+1, err)
		}
	}
}

func TestLogin_RateLimitedAfterFiveFailures(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	failLogins(t, e, "c@example.com", LoginFailureLimit)

	_, err := login(e, "c@example.com", goodPassword, enums.AppClient)
	var ae *apperror.AppError
	if !errors.As(err, &ae) || !errors.Is(err, apperror.ErrRateLimited) || ae.RetryAfter != LoginFailureWindow {
		t.Fatalf("correct password while blocked: err = %v, want RATE_LIMITED retry %v", err, LoginFailureWindow)
	}
	if len(e.sessions.all()) != 0 {
		t.Fatal("a blocked login created a session")
	}

	e.now = e.now.Add(LoginFailureWindow)
	if _, err := login(e, "c@example.com", goodPassword, enums.AppClient); err != nil {
		t.Fatalf("after the window: %v", err)
	}
}

func TestLogin_SuccessResetsFailures(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	failLogins(t, e, "c@example.com", LoginFailureLimit-1)
	if _, err := login(e, "c@example.com", goodPassword, enums.AppClient); err != nil {
		t.Fatalf("success: %v", err)
	}
	failLogins(t, e, "c@example.com", LoginFailureLimit-1)
}

func TestLogin_DisabledAccountDoesNotCount(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusInactive, "")
	for i := range LoginFailureLimit + 1 {
		_, err := login(e, "c@example.com", goodPassword, enums.AppClient)
		if !errors.Is(err, apperror.ErrAccountDisabled) {
			t.Fatalf("attempt %d: err = %v, want ACCOUNT_DISABLED", i+1, err)
		}
	}
}

func TestLogin_RateLimitKeyIsNormalizedEmail(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "user@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	failLogins(t, e, " User@Example.com ", LoginFailureLimit)

	_, err := login(e, "user@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrRateLimited)
}

func TestLogin_UnknownEmailRateLimited(t *testing.T) {
	e := newAuthEnv(t)
	failLogins(t, e, "nobody@example.com", LoginFailureLimit)

	_, err := login(e, "nobody@example.com", "wrong-password", enums.AppClient)
	requireErrIs(t, err, apperror.ErrRateLimited)
}

// requestResets makes n reset requests for email, each answered nil.
func requestResets(t *testing.T, e *authEnv, email string, n int) {
	t.Helper()
	for i := range n {
		if err := e.uc.RequestPasswordReset(t.Context(), email); err != nil {
			t.Fatalf("request %d: %v, want nil", i+1, err)
		}
		e.waitAsync()
	}
}

func requireResetRateLimited(t *testing.T, e *authEnv, email string) {
	t.Helper()
	err := e.uc.RequestPasswordReset(t.Context(), email)
	var ae *apperror.AppError
	if !errors.As(err, &ae) || !errors.Is(err, apperror.ErrRateLimited) ||
		ae.RetryAfter <= 0 || ae.RetryAfter > PasswordResetRequestWindow {
		t.Fatalf("err = %v, want RATE_LIMITED with 0 < retry <= %v", err, PasswordResetRequestWindow)
	}
}

func TestRequestPasswordReset_RateLimited(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	requestResets(t, e, "c@example.com", PasswordResetRequestLimit)
	requireResetRateLimited(t, e, "c@example.com")
}

func TestRequestPasswordReset_UnknownEmailRateLimited(t *testing.T) {
	e := newAuthEnv(t)
	requestResets(t, e, "nobody@example.com", PasswordResetRequestLimit)
	requireResetRateLimited(t, e, "nobody@example.com")
}

// The attempt is recorded before the password verify, so a concurrent burst
// of wrong passwords cannot try more than LoginFailureLimit of them.
func TestLogin_ConcurrentFailuresBounded(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")

	const n = 8
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { _, errs[i] = login(e, "c@example.com", "wrong-password", enums.AppClient) })
	}
	wg.Wait()

	tried, limited := 0, 0
	for _, err := range errs {
		switch {
		case errors.Is(err, apperror.ErrInvalidCredentials):
			tried++
		case errors.Is(err, apperror.ErrRateLimited):
			limited++
		default:
			t.Fatalf("err = %v", err)
		}
	}
	if tried != LoginFailureLimit || limited != n-LoginFailureLimit {
		t.Fatalf("tried %d, limited %d; want %d tried", tried, limited, LoginFailureLimit)
	}
}

// A password reset proves access to the mailbox, so it clears the login
// block: the user signs in with the new password at once.
func TestResetPassword_ClearsLoginBlock(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	failLogins(t, e, "c@example.com", LoginFailureLimit)
	_, err := login(e, "c@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrRateLimited)

	requestReset(t, e, " C@Example.com ")
	if err := resetPassword(e, lastToken(t, e, 1), newPassword); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}

	if _, err := login(e, "c@example.com", newPassword, enums.AppClient); err != nil {
		t.Fatalf("login with the new password after the reset: %v", err)
	}
}

// Every registration that reaches the password hash counts against its
// normalized email (SEC-08): after RegisterLimit of them within
// RegisterWindow that email is refused before the hash. Another email is not
// affected.
func TestRegister_RateLimitedPerEmail(t *testing.T) {
	e := newAuthEnv(t)
	if _, err := register(t, e, "C", "c@example.com"); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < RegisterLimit; i++ {
		if _, err := register(t, e, "C", " C@Example.com "); !errors.Is(err, apperror.ErrEmailTaken) {
			t.Fatalf("attempt %d: err = %v, want EMAIL_TAKEN", i+1, err)
		}
	}
	_, err := register(t, e, "C", "c@example.com")
	var ae *apperror.AppError
	if !errors.As(err, &ae) || !errors.Is(err, apperror.ErrRateLimited) || ae.RetryAfter <= 0 || ae.RetryAfter > RegisterWindow {
		t.Fatalf("err = %v, want RATE_LIMITED with 0 < retry <= %v", err, RegisterWindow)
	}
	if _, err := register(t, e, "D", "d@example.com"); err != nil {
		t.Fatalf("other email: %v", err)
	}
}

// Invalid input is refused before the limit, so a customer's own typos never
// use up their email's registrations.
func TestRegister_InvalidInputNotCounted(t *testing.T) {
	e := newAuthEnv(t)
	for range RegisterLimit + 1 {
		_, err := e.uc.Register(t.Context(), RegisterInput{Name: "C", Email: "c@example.com", Password: "short"})
		if ae := asAppError(t, err); ae.Code != "VALIDATION_FAILED" {
			t.Fatalf("err = %v, want VALIDATION_FAILED", err)
		}
	}
	if _, err := register(t, e, "C", "c@example.com"); err != nil {
		t.Fatalf("valid registration after typos: %v", err)
	}
}
