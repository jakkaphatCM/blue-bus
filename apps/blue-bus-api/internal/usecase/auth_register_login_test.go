package usecase

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/securetoken"
)

const goodPassword = "correct-horse"

func register(t *testing.T, e *authEnv, name, email string) (*AuthResult, error) {
	t.Helper()
	return e.uc.Register(context.Background(), RegisterInput{
		Name: name, Email: email, Password: goodPassword, UserAgent: "test-agent", IP: "203.0.113.7",
	})
}

func login(e *authEnv, email, plain string, app enums.App) (*AuthResult, error) {
	return e.uc.Login(context.Background(), LoginInput{
		Email: email, Password: plain, App: app, UserAgent: "test-agent", IP: "203.0.113.7",
	})
}

func asAppError(t *testing.T, err error) *apperror.AppError {
	t.Helper()
	var ae *apperror.AppError
	if !errors.As(err, &ae) {
		t.Fatalf("error %v (%T) is not an *apperror.AppError", err, err)
	}
	return ae
}

func requireErrIs(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

// --- Register ---------------------------------------------------------------

func TestRegister_CreatesCustomerAndSession(t *testing.T) {
	e := newAuthEnv(t)

	res, err := register(t, e, "Somchai", "somchai@example.com")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if res.User.Role != enums.RoleCustomer {
		t.Errorf("Role = %q, want customer", res.User.Role)
	}
	if res.User.Status != enums.UserStatusActive {
		t.Errorf("Status = %q, want active", res.User.Status)
	}
	if len(res.User.PublicID) != 26 {
		t.Errorf("PublicID = %q, want a 26-char ULID", res.User.PublicID)
	}
	if want := testNow.Add(168 * time.Hour); !res.RefreshTokenExpiresAt.Equal(want) {
		t.Errorf("RefreshTokenExpiresAt = %v, want %v", res.RefreshTokenExpiresAt, want)
	}
	if want := testNow.Add(e.cfg.AccessTokenTTL); !res.AccessTokenExpiresAt.Equal(want) {
		t.Errorf("AccessTokenExpiresAt = %v, want %v", res.AccessTokenExpiresAt, want)
	}
	if res.RefreshToken == "" || res.AccessToken == "" {
		t.Fatalf("tokens missing: %+v", res)
	}
	if e.tx.calls != 1 {
		t.Errorf("InTx calls = %d, want 1", e.tx.calls)
	}

	sessions := e.sessions.all()
	if len(sessions) != 1 {
		t.Fatalf("sessions stored = %d, want 1", len(sessions))
	}
	s := sessions[0]
	if s.UserID != res.User.ID {
		t.Errorf("session.UserID = %d, want %d", s.UserID, res.User.ID)
	}
	if string(s.RefreshTokenHash) != string(securetoken.Hash(res.RefreshToken)) {
		t.Error("stored refresh hash does not match the returned refresh token")
	}
	if !s.ExpiresAt.Equal(res.RefreshTokenExpiresAt) {
		t.Errorf("session.ExpiresAt = %v, want %v", s.ExpiresAt, res.RefreshTokenExpiresAt)
	}
	if want := testNow.Add(720 * time.Hour); !s.AbsoluteExpiresAt.Equal(want) {
		t.Errorf("session.AbsoluteExpiresAt = %v, want %v", s.AbsoluteExpiresAt, want)
	}
	if s.UserAgent != "test-agent" || s.IP != "203.0.113.7" {
		t.Errorf("session UA/IP = %q/%q", s.UserAgent, s.IP)
	}
	if len(s.PublicID) != 26 {
		t.Errorf("session.PublicID = %q, want a 26-char ULID", s.PublicID)
	}
	if want := "access:" + res.User.PublicID + ":" + s.PublicID; res.AccessToken != want {
		t.Errorf("AccessToken = %q, want %q", res.AccessToken, want)
	}
}

func TestIssueSession_ExpiresAtCappedBySessionMaxAge(t *testing.T) {
	e := newAuthEnv(t)
	e.cfg.RefreshTokenTTL = 1000 * time.Hour // longer than SessionMaxAge (720h)

	res, err := register(t, e, "Somchai", "somchai@example.com")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if want := testNow.Add(e.cfg.SessionMaxAge); !res.RefreshTokenExpiresAt.Equal(want) {
		t.Errorf("RefreshTokenExpiresAt = %v, want %v", res.RefreshTokenExpiresAt, want)
	}
}

func TestRegister_NormalizesEmail(t *testing.T) {
	e := newAuthEnv(t)

	res, err := register(t, e, "Foo", "  Foo@Example.COM ")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if res.User.Email != "foo@example.com" {
		t.Errorf("returned Email = %q, want foo@example.com", res.User.Email)
	}
	if got := e.users.get(res.User.ID).Email; got != "foo@example.com" {
		t.Errorf("stored Email = %q, want foo@example.com", got)
	}

	_, err = register(t, e, "Foo Again", "FOO@example.com")
	requireErrIs(t, err, apperror.ErrEmailTaken)

	if _, err := login(e, "foo@example.com", goodPassword, enums.AppClient); err != nil {
		t.Errorf("Login with normalized email: %v", err)
	}
	if _, err := login(e, " FOO@EXAMPLE.com  ", goodPassword, enums.AppClient); err != nil {
		t.Errorf("Login with unnormalized email: %v", err)
	}
}

func TestRegister_TrimsName(t *testing.T) {
	e := newAuthEnv(t)

	res, err := register(t, e, "  Somchai  ", "somchai@example.com")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if got := e.users.get(res.User.ID).Name; got != "Somchai" {
		t.Errorf("stored Name = %q, want Somchai", got)
	}
}

func TestRegister_ValidationCollectsAllFields(t *testing.T) {
	e := newAuthEnv(t)

	_, err := e.uc.Register(context.Background(), RegisterInput{Name: "   ", Email: "bad", Password: "short"})
	ae := asAppError(t, err)
	if ae.Code != "VALIDATION_FAILED" {
		t.Fatalf("Code = %q, want VALIDATION_FAILED", ae.Code)
	}
	want := []apperror.FieldError{
		apperror.Required("name"),
		apperror.InvalidEmail("email"),
		apperror.TooShort("password", 8),
	}
	if !reflect.DeepEqual(ae.Fields, want) {
		t.Errorf("Fields = %+v, want %+v", ae.Fields, want)
	}
	if e.users.count() != 0 || len(e.sessions.all()) != 0 {
		t.Error("nothing should be stored on validation failure")
	}
}

func TestValidateName(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []apperror.FieldError
	}{
		{"blank", "   ", []apperror.FieldError{apperror.Required("name")}},
		{"one char", "ก", nil},
		{"100 runes", strings.Repeat("ก", 100), nil},
		{"101 runes", strings.Repeat("ก", 101), []apperror.FieldError{apperror.TooLong("name", 100)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := validateName(strings.TrimSpace(tc.in)); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("validateName(%q) = %+v, want %+v", tc.in, got, tc.want)
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	cases := []struct {
		in   string
		want []apperror.FieldError
	}{
		{"", []apperror.FieldError{apperror.Required("email")}},
		{"bad", []apperror.FieldError{apperror.InvalidEmail("email")}},
		{"Foo <foo@example.com>", []apperror.FieldError{apperror.InvalidEmail("email")}},
		{"foo@example.com", nil},
	}
	for _, tc := range cases {
		if got := validateEmail(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("validateEmail(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := normalizeEmail("  Foo@Example.COM \t"); got != "foo@example.com" {
		t.Errorf("normalizeEmail = %q", got)
	}
}

func TestValidatePassword_CountsRunes(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []apperror.FieldError
	}{
		{"8 thai runes (24 bytes)", strings.Repeat("ก", 8), nil},
		{"7 thai runes", strings.Repeat("ก", 7), []apperror.FieldError{apperror.TooShort("password", 8)}},
		{"129 runes", strings.Repeat("a", 129), []apperror.FieldError{apperror.TooLong("password", 128)}},
		{"128 runes", strings.Repeat("a", 128), nil},
		{"empty", "", []apperror.FieldError{apperror.Required("password")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := validatePassword(tc.in); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("validatePassword = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// --- CreateUser -------------------------------------------------------------

func TestCreateUser_RejectsUnknownRole(t *testing.T) {
	e := newAuthEnv(t)

	_, err := e.uc.CreateUser(context.Background(), CreateUserInput{
		Name: "Root", Email: "root@example.com", Password: goodPassword, Role: enums.Role("superuser"),
	})
	ae := asAppError(t, err)
	if ae.Code != "VALIDATION_FAILED" {
		t.Fatalf("Code = %q, want VALIDATION_FAILED", ae.Code)
	}
	if want := []apperror.FieldError{apperror.InvalidValue("role")}; !reflect.DeepEqual(ae.Fields, want) {
		t.Errorf("Fields = %+v, want %+v", ae.Fields, want)
	}
	if e.users.count() != 0 {
		t.Error("no user should be stored")
	}
}

func TestCreateUser_StaffWithoutSession(t *testing.T) {
	e := newAuthEnv(t)

	u, err := e.uc.CreateUser(context.Background(), CreateUserInput{
		Name: "Staff", Email: " Staff@Example.com", Password: goodPassword, Role: enums.RoleStaff,
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if u.Role != enums.RoleStaff || u.Status != enums.UserStatusActive || u.Email != "staff@example.com" {
		t.Errorf("user = %+v", u)
	}
	if u.PasswordHash == nil || *u.PasswordHash == goodPassword {
		t.Error("password must be stored hashed")
	}
	if len(e.sessions.all()) != 0 {
		t.Error("CreateUser must not create a session")
	}
}

func TestCreateUser_DuplicateEmailIsEmailTaken(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("A", "a@example.com", goodPassword, enums.RoleAdmin, enums.UserStatusActive, "")

	_, err := e.uc.CreateUser(context.Background(), CreateUserInput{
		Name: "B", Email: "A@example.com", Password: goodPassword, Role: enums.RoleStaff,
	})
	requireErrIs(t, err, apperror.ErrEmailTaken)
	if apperror.ErrEmailTaken.Err != nil {
		t.Error("sentinel ErrEmailTaken was mutated")
	}
}

// --- Login ------------------------------------------------------------------

func TestLogin_WrongPasswordAndUnknownEmailGiveSameError(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")

	_, errWrong := login(e, "c@example.com", "wrong-password", enums.AppClient)
	requireErrIs(t, errWrong, apperror.ErrInvalidCredentials)

	_, errUnknown := login(e, "nobody@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, errUnknown, apperror.ErrInvalidCredentials)

	if errWrong.Error() != errUnknown.Error() {
		t.Errorf("errors differ: %q vs %q", errWrong, errUnknown)
	}
	if len(e.sessions.all()) != 0 {
		t.Error("no session should be created")
	}
}

func TestLogin_GoogleOnlyAccountWithPassword_IsInvalidCredentials(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("G", "g@example.com", "", enums.RoleCustomer, enums.UserStatusActive, "google-sub-1")

	_, err := login(e, "g@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
}

func TestLogin_StaffOnClientApp_IsInvalidCredentials(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("S", "s@example.com", goodPassword, enums.RoleStaff, enums.UserStatusActive, "")

	_, err := login(e, "s@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
}

func TestLogin_CustomerOnBackofficeApp_IsInvalidCredentials(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")

	_, err := login(e, "c@example.com", goodPassword, enums.AppBackoffice)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
}

func TestLogin_InactiveWithCorrectPassword_IsAccountDisabled(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusInactive, "")

	_, err := login(e, "c@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrAccountDisabled)

	_, err = login(e, "c@example.com", "wrong-password", enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
}

func TestLogin_InactiveStaffOnClientApp_IsInvalidCredentials(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("S", "s@example.com", goodPassword, enums.RoleStaff, enums.UserStatusInactive, "")

	_, err := login(e, "s@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
}

func TestLogin_AdminOnBackoffice_Succeeds(t *testing.T) {
	e := newAuthEnv(t)
	admin := e.seedUser("A", "admin@example.com", goodPassword, enums.RoleAdmin, enums.UserStatusActive, "")

	res, err := e.uc.Login(context.Background(), LoginInput{
		Email: "Admin@Example.com ", Password: goodPassword, App: enums.AppBackoffice, UserAgent: "ua", IP: "198.51.100.1",
	})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if res.User.ID != admin.ID || res.User.Role != enums.RoleAdmin {
		t.Errorf("User = %+v", res.User)
	}
	sessions := e.sessions.forUser(admin.ID)
	if len(sessions) != 1 {
		t.Fatalf("sessions = %d, want 1", len(sessions))
	}
	if sessions[0].UserAgent != "ua" || sessions[0].IP != "198.51.100.1" {
		t.Errorf("session UA/IP = %q/%q", sessions[0].UserAgent, sessions[0].IP)
	}
	if want := testNow.Add(e.cfg.RefreshTokenTTL); !res.RefreshTokenExpiresAt.Equal(want) {
		t.Errorf("RefreshTokenExpiresAt = %v, want %v", res.RefreshTokenExpiresAt, want)
	}
}

func TestLogin_InvalidApp_IsValidationError(t *testing.T) {
	e := newAuthEnv(t)

	_, err := login(e, "a@example.com", goodPassword, enums.App("mobile"))
	ae := asAppError(t, err)
	if ae.Code != "VALIDATION_FAILED" {
		t.Fatalf("Code = %q", ae.Code)
	}
	if want := []apperror.FieldError{apperror.InvalidValue("app")}; !reflect.DeepEqual(ae.Fields, want) {
		t.Errorf("Fields = %+v, want %+v", ae.Fields, want)
	}
}

func TestRegister_InvalidInputDoesNotOpenTransaction(t *testing.T) {
	e := newAuthEnv(t)

	_, err := register(t, e, "   ", "not-an-email")
	if ae := asAppError(t, err); ae.Code != "VALIDATION_FAILED" {
		t.Fatalf("code = %q, want VALIDATION_FAILED", ae.Code)
	}
	if e.tx.calls != 0 {
		t.Errorf("InTx calls = %d, want 0: validation and hashing run before the transaction", e.tx.calls)
	}
}

func TestFakeUserRepo_DoesNotSharePointers(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("A", "a@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "sub-a")
	*u.PasswordHash = "tampered"
	*u.GoogleSub = "tampered"

	got, err := e.users.FindByID(context.Background(), u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if *got.PasswordHash == "tampered" || *got.GoogleSub == "tampered" {
		t.Fatal("stored user changed through the caller's pointer")
	}
	*got.GoogleSub = "tampered-again"
	if s := *e.users.get(u.ID).GoogleSub; s != "sub-a" {
		t.Fatalf("stored GoogleSub = %q, want sub-a", s)
	}
}

// --- Login vs concurrent revoke-all ----------------------------------------

// The hooks below run inside FindByIDForUpdate, i.e. after Login verified the
// password against the row it read first. They stand in for a Google link or
// a password reset that committed during the argon2 verify.

func TestLogin_PasswordChangedDuringVerify_IsInvalidCredentials(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	e.users.onLockForUpdate = func(stored *models.User) {
		changed := "$argon2id$changed-by-reset"
		stored.PasswordHash = &changed
	}

	_, err := login(e, "c@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
	if n := len(e.sessions.forUser(u.ID)); n != 0 {
		t.Errorf("sessions = %d, want 0", n)
	}
	if e.users.lockCalls != 1 {
		t.Errorf("FindByIDForUpdate calls = %d, want 1", e.users.lockCalls)
	}
}

func TestLogin_PasswordClearedByGoogleLinkDuringVerify_IsInvalidCredentials(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	e.users.onLockForUpdate = func(stored *models.User) {
		sub := "sub-linked"
		stored.GoogleSub = &sub
		stored.PasswordHash = nil
	}

	_, err := login(e, "c@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
	if n := len(e.sessions.forUser(u.ID)); n != 0 {
		t.Errorf("sessions = %d, want 0", n)
	}
}

func TestLogin_RoleChangedDuringVerify_IsInvalidCredentials(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	e.users.onLockForUpdate = func(stored *models.User) { stored.Role = enums.RoleStaff }

	_, err := login(e, "c@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
	if n := len(e.sessions.forUser(u.ID)); n != 0 {
		t.Errorf("sessions = %d, want 0", n)
	}
}

func TestLogin_DeactivatedDuringVerify_IsAccountDisabled(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	e.users.onLockForUpdate = func(stored *models.User) { stored.Status = enums.UserStatusInactive }

	_, err := login(e, "c@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrAccountDisabled)
	if n := len(e.sessions.forUser(u.ID)); n != 0 {
		t.Errorf("sessions = %d, want 0", n)
	}
}

func TestLogin_IssuesSessionInsideLockingTransaction(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")

	res, err := login(e, "c@example.com", goodPassword, enums.AppClient)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if e.tx.calls != 1 || e.users.lockCalls != 1 {
		t.Errorf("InTx calls = %d, lock calls = %d; want 1 and 1", e.tx.calls, e.users.lockCalls)
	}
	if res.User.ID != u.ID || len(e.sessions.forUser(u.ID)) != 1 {
		t.Errorf("want one session for user %d, got user %d and %d sessions", u.ID, res.User.ID, len(e.sessions.forUser(u.ID)))
	}
}

// A password longer than any that registration accepts cannot be right, so
// login answers INVALID_CREDENTIALS without a database lookup, after a dummy
// verify that keeps the timing of a normal miss (D15).
func TestLogin_OverlongPasswordIsInvalidWithoutLookup(t *testing.T) {
	e := newAuthEnv(t)
	long := strings.Repeat("ก", passwordMaxRunes+1) // runes, not bytes
	e.seedUser("C", "c@example.com", long, enums.RoleCustomer, enums.UserStatusActive, "")

	_, err := login(e, "c@example.com", long, enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
	if len(e.sessions.all()) != 0 {
		t.Error("no session may be issued")
	}

	// Any repository call would now fail with an internal error.
	e.users.err = errors.New("users repo must not be called")
	_, err = login(e, "c@example.com", long, enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
}

func TestLogin_MaxLengthPasswordStillWorks(t *testing.T) {
	e := newAuthEnv(t)
	pw := strings.Repeat("ก", passwordMaxRunes)
	e.seedUser("C", "c@example.com", pw, enums.RoleCustomer, enums.UserStatusActive, "")
	if _, err := login(e, "c@example.com", pw, enums.AppClient); err != nil {
		t.Fatal(err)
	}
}

func TestCreateUser_StaffPreset(t *testing.T) {
	supervisor := enums.StaffPresetSupervisor
	boss := enums.StaffPreset("boss")

	t.Run("supervisor kept for staff", func(t *testing.T) {
		e := newAuthEnv(t)
		u, err := e.uc.CreateUser(context.Background(), CreateUserInput{
			Name: "Staff", Email: "s@example.com", Password: goodPassword, Role: enums.RoleStaff, StaffPreset: &supervisor,
		})
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		if u.StaffPreset == nil || *u.StaffPreset != enums.StaffPresetSupervisor {
			t.Errorf("StaffPreset = %v, want supervisor", u.StaffPreset)
		}
	})

	for name, tc := range map[string]struct {
		role   enums.Role
		preset *enums.StaffPreset
	}{
		"preset with admin":     {enums.RoleAdmin, &supervisor},
		"preset with customer":  {enums.RoleCustomer, &supervisor},
		"unknown preset":        {enums.RoleStaff, &boss},
		"unknown preset, admin": {enums.RoleAdmin, &boss},
	} {
		t.Run(name, func(t *testing.T) {
			e := newAuthEnv(t)
			_, err := e.uc.CreateUser(context.Background(), CreateUserInput{
				Name: "X", Email: "x@example.com", Password: goodPassword, Role: tc.role, StaffPreset: tc.preset,
			})
			ae := asAppError(t, err)
			if ae.Code != "VALIDATION_FAILED" {
				t.Fatalf("Code = %q, want VALIDATION_FAILED", ae.Code)
			}
			if want := []apperror.FieldError{apperror.InvalidValue("staffPreset")}; !reflect.DeepEqual(ae.Fields, want) {
				t.Errorf("Fields = %+v, want %+v", ae.Fields, want)
			}
			if e.users.count() != 0 {
				t.Error("no user should be stored")
			}
		})
	}
}

func TestRegister_StoresLanguage(t *testing.T) {
	e := newAuthEnv(t)
	res, err := e.uc.Register(context.Background(), RegisterInput{Name: "Somchai", Email: "lang@example.com", Password: goodPassword, Language: "en"})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if res.User.Language == nil || *res.User.Language != "en" {
		t.Fatalf("returned Language = %v, want en", res.User.Language)
	}
	if u := storedUserByEmail(t, e, "lang@example.com"); u.Language == nil || *u.Language != "en" {
		t.Fatalf("stored Language = %v, want en", u.Language)
	}
}

func TestRegister_NoLanguage(t *testing.T) {
	e := newAuthEnv(t)
	res, err := e.uc.Register(context.Background(), RegisterInput{Name: "Somchai", Email: "nolang@example.com", Password: goodPassword})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if res.User.Language != nil {
		t.Fatalf("Language = %v, want nil", *res.User.Language)
	}
}

func TestRegister_BadLanguage(t *testing.T) {
	e := newAuthEnv(t)
	_, err := e.uc.Register(context.Background(), RegisterInput{Name: "Somchai", Email: "bad@example.com", Password: "short", Language: "fr"})
	ae := asAppError(t, err)
	if ae.Code != "VALIDATION_FAILED" {
		t.Fatalf("Code = %q, want VALIDATION_FAILED", ae.Code)
	}
	want := []apperror.FieldError{apperror.TooShort("password", 8), apperror.InvalidValue("language")}
	if !reflect.DeepEqual(ae.Fields, want) {
		t.Errorf("Fields = %+v, want %+v", ae.Fields, want)
	}
	if e.users.count() != 0 {
		t.Error("nothing should be stored on validation failure")
	}
}
