// Package usecase holds application logic. It must not import engine or gin;
// it reports failures as *apperror.AppError.
package usecase

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// TxRunner runs fn in one transaction; repository calls made with the ctx
// passed to fn join it. *repo.DB satisfies it.
type TxRunner interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
	// InReadSnapshot runs fn in a read-only transaction that sees one
	// committed snapshot, for multi-statement reads that must not mix two
	// moments. It takes no locks.
	InReadSnapshot(ctx context.Context, fn func(ctx context.Context) error) error
}

// TokenIssuer signs an access token for a session. *engine.JWT satisfies it.
type TokenIssuer interface {
	IssueSession(subject, sessionID string) (string, time.Time, error)
}

// CreateUserInput creates a password account with any role (CLI and admin use).
type CreateUserInput struct {
	Name     string
	Email    string
	Password string
	Role     enums.Role
	// StaffPreset is for staff only; nil means the default (checker).
	StaffPreset *enums.StaffPreset
	// Language is the page language (th or en); nil leaves it unset.
	Language *string
}

// RegisterInput is a customer self-registration.
type RegisterInput struct {
	Name      string
	Email     string
	Password  string
	UserAgent string
	IP        string
	// Language is the page language (th or en); "" means not sent.
	Language string
}

// LoginInput is a password sign-in from one of the two frontends.
type LoginInput struct {
	Email     string
	Password  string
	App       enums.App
	UserAgent string
	IP        string
}

// GoogleLoginInput is a sign-in with a Google ID token (client app only).
type GoogleLoginInput struct {
	IDToken   string
	UserAgent string
	IP        string
	// Language is stored on a new account only; "" means not sent.
	Language string
}

// AuthResult is a freshly issued session.
type AuthResult struct {
	AccessToken           string
	AccessTokenExpiresAt  time.Time
	RefreshToken          string
	RefreshTokenExpiresAt time.Time
	User                  models.User
}

// UpdateProfileInput is the caller's own editable profile. An empty Phone
// clears it.
type UpdateProfileInput struct{ Name, Phone, Language string }

// ChangePasswordInput is the caller's current and desired password.
type ChangePasswordInput struct{ CurrentPassword, NewPassword string }

// Principal is the authenticated caller of a request.
type Principal struct {
	User            models.User
	SessionID       uint
	SessionPublicID string
}

// AuthUsecase is the auth module's application logic.
type AuthUsecase interface {
	CreateUser(ctx context.Context, in CreateUserInput) (*models.User, error)
	Register(ctx context.Context, in RegisterInput) (*AuthResult, error)
	Login(ctx context.Context, in LoginInput) (*AuthResult, error)
	LoginWithGoogle(ctx context.Context, in GoogleLoginInput) (*AuthResult, error)
	Refresh(ctx context.Context, refreshToken string) (*AuthResult, error)
	Logout(ctx context.Context, p *Principal) error
	Authenticate(ctx context.Context, sessionPublicID string) (*Principal, error)
	RequestPasswordReset(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
	// SetPasswordByAdmin validates and sets userID's password, invalidates
	// unused reset tokens and revokes every session, then clears the login
	// block. An unknown userID is STAFF_NOT_FOUND.
	SetPasswordByAdmin(ctx context.Context, userID uint, password string) error
	// SetActive sets userID active or inactive; deactivating revokes every
	// session in the same transaction. Idempotent. An unknown userID is
	// STAFF_NOT_FOUND.
	SetActive(ctx context.Context, userID uint, active bool) error
	// UpdateProfile saves the caller's name, phone and language and returns
	// the updated user. Sessions are untouched.
	UpdateProfile(ctx context.Context, p *Principal, in UpdateProfileInput) (*models.User, error)
	// SetLanguage writes only the caller's language (th or en) and returns the
	// updated user. Sessions are untouched.
	SetLanguage(ctx context.Context, p *Principal, language string) (*models.User, error)
	// ChangePassword verifies the caller's current password (5 wrong answers
	// per 15 minutes block the user), sets the new one, invalidates unused
	// reset tokens and revokes every session except the caller's. A
	// Google-only account is PASSWORD_NOT_SET.
	ChangePassword(ctx context.Context, p *Principal, in ChangePasswordInput) (*models.User, error)
}
