package usecase

import (
	"context"
	"errors"
	"strings"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/password"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/securetoken"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/google"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

// errNotImplemented marks flows that later tasks fill in.
var errNotImplemented = errors.New("not implemented")

// AuthDeps are the auth usecase's dependencies, injected by fx.
type AuthDeps struct {
	fx.In

	Tx       TxRunner
	Users    repository.UserRepository
	Sessions repository.SessionRepository
	Resets   repository.PasswordResetRepository
	Mailer   mailer.Mailer
	Google   google.Verifier
	Tokens   TokenIssuer
	Clock    clock.Clock
	Config   *config.Config
	Log      *zap.Logger
}

type authUsecase struct {
	tx       TxRunner
	users    repository.UserRepository
	sessions repository.SessionRepository
	resets   repository.PasswordResetRepository
	mailer   mailer.Mailer
	google   google.Verifier
	tokens   TokenIssuer
	now      clock.Clock
	cfg      *config.Config
	log      *zap.Logger
}

// NewAuthUsecase builds the AuthUsecase.
func NewAuthUsecase(p AuthDeps) AuthUsecase {
	return &authUsecase{
		tx:       p.Tx,
		users:    p.Users,
		sessions: p.Sessions,
		resets:   p.Resets,
		mailer:   p.Mailer,
		google:   p.Google,
		tokens:   p.Tokens,
		now:      p.Clock,
		cfg:      p.Config,
		log:      p.Log,
	}
}

// CreateUser validates, hashes and stores a password account. It reports
// every invalid field at once.
func (uc *authUsecase) CreateUser(ctx context.Context, in CreateUserInput) (*models.User, error) {
	user, err := newPasswordUser(in)
	if err != nil {
		return nil, err
	}
	if err := uc.insertUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// Register creates a customer and signs them in, in one transaction. The
// argon2 hash is computed before the transaction opens so it does not hold a
// pooled connection.
func (uc *authUsecase) Register(ctx context.Context, in RegisterInput) (*AuthResult, error) {
	user, err := newPasswordUser(CreateUserInput{
		Name:     in.Name,
		Email:    in.Email,
		Password: in.Password,
		Role:     enums.RoleCustomer,
	})
	if err != nil {
		return nil, err
	}

	var result *AuthResult
	err = uc.tx.InTx(ctx, func(ctx context.Context) error {
		if err := uc.insertUser(ctx, user); err != nil {
			return err
		}
		result, err = uc.issueSession(ctx, user, in.UserAgent, in.IP)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// newPasswordUser validates in and builds an unsaved active user with a
// hashed password. It reports every invalid field at once.
func newPasswordUser(in CreateUserInput) (*models.User, error) {
	name := strings.TrimSpace(in.Name)
	email := normalizeEmail(in.Email)

	var fields []apperror.FieldError
	fields = append(fields, validateName(name)...)
	fields = append(fields, validateEmail(email)...)
	fields = append(fields, validatePassword(in.Password)...)
	if !validRole(in.Role) {
		fields = append(fields, apperror.InvalidValue("role"))
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields...)
	}

	hash, err := password.Hash(in.Password)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &models.User{
		PublicID:     id.New(),
		Name:         name,
		Email:        email,
		PasswordHash: &hash,
		Role:         in.Role,
		Status:       enums.UserStatusActive,
	}, nil
}

// insertUser stores user, mapping a duplicate email to EMAIL_TAKEN.
func (uc *authUsecase) insertUser(ctx context.Context, user *models.User) error {
	if err := uc.users.Create(ctx, user); err != nil {
		if errors.Is(err, repository.ErrEmailTaken) {
			return apperror.ErrEmailTaken
		}
		return apperror.Internal(err)
	}
	return nil
}

// Login checks a password sign-in. Unknown email, no password, wrong password
// and a role the app does not serve all return INVALID_CREDENTIALS (D13); the
// role check comes before the status check so a disabled account is only
// revealed to someone who has the password and the right app (D23).
func (uc *authUsecase) Login(ctx context.Context, in LoginInput) (*AuthResult, error) {
	if !in.App.Valid() {
		return nil, apperror.Validation(apperror.InvalidValue("app"))
	}

	user, err := uc.users.FindByEmail(ctx, normalizeEmail(in.Email))
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.Internal(err)
	}
	if user == nil || user.PasswordHash == nil {
		// Spend the same time as a real verify so timing does not reveal
		// whether the email exists (D15).
		password.VerifyDummy(in.Password)
		return nil, apperror.ErrInvalidCredentials
	}

	ok, err := password.Verify(in.Password, *user.PasswordHash)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if !ok || !in.App.Allows(user.Role) {
		return nil, apperror.ErrInvalidCredentials
	}
	if user.Status == enums.UserStatusInactive {
		return nil, apperror.ErrAccountDisabled
	}
	return uc.issueSession(ctx, user, in.UserAgent, in.IP)
}

// issueSession stores a new session for user and returns its tokens. The
// refresh window is capped by the absolute session lifetime.
func (uc *authUsecase) issueSession(ctx context.Context, user *models.User, userAgent, ip string) (*AuthResult, error) {
	now := uc.now()
	refreshPlain, refreshHash, err := securetoken.New()
	if err != nil {
		return nil, apperror.Internal(err)
	}

	absolute := now.Add(uc.cfg.SessionMaxAge)
	expires := now.Add(uc.cfg.RefreshTokenTTL)
	if absolute.Before(expires) {
		expires = absolute
	}

	session := &models.Session{
		PublicID:          id.New(),
		UserID:            user.ID,
		RefreshTokenHash:  refreshHash,
		ExpiresAt:         expires,
		AbsoluteExpiresAt: absolute,
		LastUsedAt:        now,
		UserAgent:         userAgent,
		IP:                ip,
	}
	if err := uc.sessions.Create(ctx, session); err != nil {
		return nil, apperror.Internal(err)
	}

	access, accessExpires, err := uc.tokens.IssueSession(user.PublicID, session.PublicID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &AuthResult{
		AccessToken:           access,
		AccessTokenExpiresAt:  accessExpires,
		RefreshToken:          refreshPlain,
		RefreshTokenExpiresAt: expires,
		User:                  *user,
	}, nil
}

// LoginWithGoogle is implemented in Task 8.
func (uc *authUsecase) LoginWithGoogle(ctx context.Context, in GoogleLoginInput) (*AuthResult, error) {
	return nil, errNotImplemented
}

// Refresh is implemented in Task 8.
func (uc *authUsecase) Refresh(ctx context.Context, refreshToken string) (*AuthResult, error) {
	return nil, errNotImplemented
}

// Logout is implemented in Task 8.
func (uc *authUsecase) Logout(ctx context.Context, p *Principal) error {
	return errNotImplemented
}

// Authenticate is implemented in Task 8.
func (uc *authUsecase) Authenticate(ctx context.Context, sessionPublicID string) (*Principal, error) {
	return nil, errNotImplemented
}

// RequestPasswordReset is implemented in Task 9.
func (uc *authUsecase) RequestPasswordReset(ctx context.Context, email string) error {
	return errNotImplemented
}

// ResetPassword is implemented in Task 9.
func (uc *authUsecase) ResetPassword(ctx context.Context, token, newPassword string) error {
	return errNotImplemented
}
