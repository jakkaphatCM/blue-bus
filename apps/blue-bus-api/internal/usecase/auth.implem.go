package usecase

import (
	"context"
	"errors"
	"net"
	"net/textproto"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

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
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ratelimit"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/securetoken"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/google"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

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
	// goAsync runs fn in the background. Tests replace it to wait for the
	// work to finish.
	goAsync func(fn func())
	// loginLimit counts INVALID_CREDENTIALS answers, registerLimit valid
	// registrations and resetLimit reset requests, all per normalized email
	// (SEC-08, ratelimits.go).
	loginLimit    *ratelimit.Limiter
	registerLimit *ratelimit.Limiter
	resetLimit    *ratelimit.Limiter
	// passwordChangeLimit counts wrong current passwords per user public ID.
	passwordChangeLimit *ratelimit.Limiter
}

// resetMailTimeout bounds one reset mail send, which runs after the request
// has returned.
const resetMailTimeout = 15 * time.Second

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
		goAsync:  func(fn func()) { go fn() },

		loginLimit:    ratelimit.New(LoginFailureLimit, LoginFailureWindow),
		registerLimit: ratelimit.New(RegisterLimit, RegisterWindow),
		resetLimit:    ratelimit.New(PasswordResetRequestLimit, PasswordResetRequestWindow),

		passwordChangeLimit: ratelimit.New(PasswordChangeFailureLimit, PasswordChangeFailureWindow),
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
//
// A valid request counts against its normalized email (SEC-08): beyond
// RegisterLimit within RegisterWindow it is refused with RATE_LIMITED before
// the hash. Invalid input is refused first and does not count.
func (uc *authUsecase) Register(ctx context.Context, in RegisterInput) (*AuthResult, error) {
	var language *string
	if in.Language != "" {
		language = &in.Language
	}
	input := CreateUserInput{
		Name:     in.Name,
		Email:    in.Email,
		Password: in.Password,
		Role:     enums.RoleCustomer,
		Language: language,
	}
	if fields := validatePasswordUser(input); len(fields) > 0 {
		return nil, apperror.Validation(fields...)
	}
	if wait, ok := uc.registerLimit.Allow(normalizeEmail(in.Email), uc.now()); !ok {
		return nil, apperror.RateLimited(wait)
	}
	user, err := buildPasswordUser(input)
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
	if fields := validatePasswordUser(in); len(fields) > 0 {
		return nil, apperror.Validation(fields...)
	}
	return buildPasswordUser(in)
}

// validatePasswordUser returns every invalid field of in.
func validatePasswordUser(in CreateUserInput) []apperror.FieldError {
	name := strings.TrimSpace(in.Name)
	email := normalizeEmail(in.Email)

	var fields []apperror.FieldError
	fields = append(fields, validateName(name)...)
	fields = append(fields, validateEmail(email)...)
	fields = append(fields, validatePassword(in.Password)...)
	if !validRole(in.Role) {
		fields = append(fields, apperror.InvalidValue("role"))
	}
	if in.StaffPreset != nil && (in.Role != enums.RoleStaff || !in.StaffPreset.Valid()) {
		fields = append(fields, apperror.InvalidValue("staffPreset"))
	}
	if in.Language != nil && !validLanguage(*in.Language) {
		fields = append(fields, apperror.InvalidValue("language"))
	}
	return fields
}

// buildPasswordUser builds an unsaved active user from a valid in, hashing
// the password.
func buildPasswordUser(in CreateUserInput) (*models.User, error) {
	hash, err := password.Hash(in.Password)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &models.User{
		PublicID:     id.New(),
		Name:         strings.TrimSpace(in.Name),
		Email:        normalizeEmail(in.Email),
		PasswordHash: &hash,
		Role:         in.Role,
		Status:       enums.UserStatusActive,
		StaffPreset:  in.StaffPreset,
		Language:     in.Language,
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

// Login checks a password sign-in. Unknown email, no password, an overlong
// password, wrong password and a role the app does not serve all return
// INVALID_CREDENTIALS (D13); the role check comes before the status check so a disabled account is only
// revealed to someone who has the password and the right app (D23).
//
// Every INVALID_CREDENTIALS counts against the email (SEC-08): after
// LoginFailureLimit of them within LoginFailureWindow the email is refused
// with RATE_LIMITED, before any lookup and even with the right password. A
// successful login clears the count; ACCOUNT_DISABLED does not count. The
// attempt is recorded before the password verify (Acquire), so a concurrent
// burst cannot try more than the limit; an outcome that does not count takes
// it back (Release).
func (uc *authUsecase) Login(ctx context.Context, in LoginInput) (*AuthResult, error) {
	if !in.App.Valid() {
		return nil, apperror.Validation(apperror.InvalidValue("app"))
	}
	key := normalizeEmail(in.Email)
	stamp, wait, ok := uc.loginLimit.Acquire(key, uc.now())
	if !ok {
		return nil, apperror.RateLimited(wait)
	}
	res, err := uc.passwordLogin(ctx, in)
	switch {
	case err == nil:
		uc.loginLimit.Reset(key)
	case errors.Is(err, apperror.ErrInvalidCredentials):
		// the reserved attempt stays as a failure
	default:
		uc.loginLimit.Release(key, stamp)
	}
	return res, err
}

// passwordLogin is Login without the rate limit.
func (uc *authUsecase) passwordLogin(ctx context.Context, in LoginInput) (*AuthResult, error) {
	if utf8.RuneCountInString(in.Password) > passwordMaxRunes {
		// No stored password can be this long (D15), so skip the lookup;
		// the dummy verify keeps the timing of a normal miss.
		password.VerifyDummy(in.Password)
		return nil, apperror.ErrInvalidCredentials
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
	return uc.issuePasswordSession(ctx, user, *user.PasswordHash, in)
}

// issuePasswordSession re-reads the user under a row lock and issues the
// session in the same transaction. A Google link or password reset that
// committed during the argon2 verify changed the hash, so the login fails;
// one that starts later waits for this transaction and then revokes the new
// session with the rest (D7, AUTH-05).
func (uc *authUsecase) issuePasswordSession(ctx context.Context, user *models.User, verifiedHash string, in LoginInput) (*AuthResult, error) {
	var result *AuthResult
	err := uc.tx.InTx(ctx, func(ctx context.Context) error {
		locked, err := uc.users.FindByIDForUpdate(ctx, user.ID)
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.ErrInvalidCredentials
		}
		if err != nil {
			return apperror.Internal(err)
		}
		if locked.PasswordHash == nil || *locked.PasswordHash != verifiedHash || !in.App.Allows(locked.Role) {
			return apperror.ErrInvalidCredentials
		}
		if locked.Status == enums.UserStatusInactive {
			return apperror.ErrAccountDisabled
		}
		result, err = uc.issueSession(ctx, locked, in.UserAgent, in.IP)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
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

// LoginWithGoogle signs a customer in with a verified Google ID token. The
// Google sub identifies a linked account; otherwise a customer with the same
// email is linked (D7), and otherwise a new customer is created. Staff and
// admin accounts are refused so they keep using their password.
func (uc *authUsecase) LoginWithGoogle(ctx context.Context, in GoogleLoginInput) (*AuthResult, error) {
	if in.Language != "" {
		if fields := validateLanguage(in.Language); len(fields) > 0 {
			return nil, apperror.Validation(fields...)
		}
	}
	ident, err := uc.google.Verify(ctx, in.IDToken)
	if err != nil {
		// Network and validation failures alike: the client only learns that
		// the token was not accepted. A failure that is not a verdict on the
		// token (Google unreachable) is a Warn so outages show up. The token
		// is never logged.
		if errors.Is(err, apperror.ErrGoogleTokenInvalid) {
			uc.log.Info("google id token rejected", zap.Error(err))
		} else {
			uc.log.Warn("google id token could not be verified", zap.Error(err))
		}
		return nil, apperror.ErrGoogleTokenInvalid
	}
	if !ident.EmailVerified {
		return nil, apperror.ErrGoogleTokenInvalid
	}

	user, err := uc.users.FindByGoogleSub(ctx, ident.Sub)
	switch {
	case err == nil:
		if err := googleSignInAllowed(user); err != nil {
			return nil, err
		}
		return uc.issueSession(ctx, user, in.UserAgent, in.IP)
	case !errors.Is(err, repository.ErrNotFound):
		return nil, apperror.Internal(err)
	}

	email := normalizeEmail(ident.Email)
	user, err = uc.users.FindByEmail(ctx, email)
	switch {
	case err == nil:
		if err := googleSignInAllowed(user); err != nil {
			return nil, err
		}
		if user.GoogleSub != nil {
			return nil, apperror.ErrGoogleAccountConflict
		}
		return uc.linkGoogle(ctx, user, ident.Sub, in)
	case !errors.Is(err, repository.ErrNotFound):
		return nil, apperror.Internal(err)
	}

	return uc.createGoogleUser(ctx, ident, email, in)
}

// googleSignInAllowed refuses staff and admin accounts, then inactive ones.
func googleSignInAllowed(user *models.User) error {
	if user.Role != enums.RoleCustomer {
		return apperror.ErrGoogleNotAllowedForRole
	}
	if user.Status == enums.UserStatusInactive {
		return apperror.ErrAccountDisabled
	}
	return nil
}

// linkGoogle links sub to an existing customer, clears their password and
// revokes every other session before issuing a new one, in one transaction
// (D7).
func (uc *authUsecase) linkGoogle(ctx context.Context, user *models.User, sub string, in GoogleLoginInput) (*AuthResult, error) {
	var result *AuthResult
	err := uc.tx.InTx(ctx, func(ctx context.Context) error {
		if err := uc.users.LinkGoogle(ctx, user.ID, sub); err != nil {
			return mapGoogleWriteError(err)
		}
		if err := uc.sessions.RevokeAllForUser(ctx, user.ID, uc.now()); err != nil {
			return apperror.Internal(err)
		}
		user.GoogleSub = &sub
		user.PasswordHash = nil
		var err error
		result, err = uc.issueSession(ctx, user, in.UserAgent, in.IP)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// createGoogleUser creates a passwordless customer linked to ident and signs
// them in, in one transaction.
func (uc *authUsecase) createGoogleUser(ctx context.Context, ident *google.Identity, email string, in GoogleLoginInput) (*AuthResult, error) {
	sub := ident.Sub
	user := &models.User{
		PublicID:  id.New(),
		Name:      googleUserName(ident.Name, email),
		Email:     email,
		GoogleSub: &sub,
		Role:      enums.RoleCustomer,
		Status:    enums.UserStatusActive,
	}
	if in.Language != "" {
		language := in.Language
		user.Language = &language
	}
	var result *AuthResult
	err := uc.tx.InTx(ctx, func(ctx context.Context) error {
		if err := uc.users.Create(ctx, user); err != nil {
			return mapGoogleWriteError(err)
		}
		var err error
		result, err = uc.issueSession(ctx, user, in.UserAgent, in.IP)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// mapGoogleWriteError turns a lost race into GOOGLE_ACCOUNT_CONFLICT: a unique
// violation from a concurrent sign-in or registration (the lookups saw
// nothing, the write lost), or a link refused because the account changed
// (deactivated, role changed, linked elsewhere) after the lookup.
func mapGoogleWriteError(err error) error {
	if errors.Is(err, repository.ErrEmailTaken) || errors.Is(err, repository.ErrGoogleSubTaken) ||
		errors.Is(err, repository.ErrLinkRefused) {
		return apperror.ErrGoogleAccountConflict
	}
	return apperror.Internal(err)
}

// googleUserName is the Google profile name trimmed and cut to 100 runes,
// falling back to the email's local part when Google sends no name.
func googleUserName(name, email string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		local, _, _ := strings.Cut(email, "@")
		name = local
	}
	if r := []rune(name); len(r) > nameMaxRunes {
		name = strings.TrimSpace(string(r[:nameMaxRunes]))
	}
	return name
}

// RefreshReuseGrace is how long after a rotation the token rotated out is
// only refused. Later, presenting it revokes the session (SEC-06): two
// holders of one token family. The grace covers concurrent refreshes of one
// browser, which the frontends' per-process single-flight cannot prevent
// across server instances.
const RefreshReuseGrace = time.Minute

// refusePreviousToken answers a refresh token that is not current. When it is
// some session's previous token rotated out more than RefreshReuseGrace ago,
// that session is revoked in one statement and a warning is logged. The
// answer is REFRESH_TOKEN_INVALID either way, so it reveals nothing.
func (uc *authUsecase) refusePreviousToken(ctx context.Context, hash []byte, now time.Time) error {
	s, err := uc.sessions.RevokeReused(ctx, hash, now.Add(-RefreshReuseGrace), now)
	if err != nil {
		return apperror.Internal(err)
	}
	if s != nil {
		uc.log.Warn("refresh token reused, session revoked",
			zap.String("session", s.PublicID), zap.Uint("userId", s.UserID))
	}
	return apperror.ErrRefreshTokenInvalid
}

// Refresh rotates a session's refresh token. The token must belong to an
// active session of an active user; the compare-and-swap in Rotate makes
// exactly one of two concurrent refreshes win. The sliding expiry never
// passes the session's absolute lifetime. A token that is not current is
// refused, and revokes its session when it is the previous one presented
// after RefreshReuseGrace (refusePreviousToken).
func (uc *authUsecase) Refresh(ctx context.Context, refreshToken string) (*AuthResult, error) {
	now := uc.now()
	oldHash := securetoken.Hash(refreshToken)
	ac, err := uc.sessions.FindActiveByRefreshHash(ctx, oldHash, now)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, uc.refusePreviousToken(ctx, oldHash, now)
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if ac.User.Status == enums.UserStatusInactive {
		return nil, apperror.ErrRefreshTokenInvalid
	}

	newPlain, newHash, err := securetoken.New()
	if err != nil {
		return nil, apperror.Internal(err)
	}
	expires := now.Add(uc.cfg.RefreshTokenTTL)
	if ac.Session.AbsoluteExpiresAt.Before(expires) {
		expires = ac.Session.AbsoluteExpiresAt
	}

	won, err := uc.sessions.Rotate(ctx, ac.Session.ID, oldHash, newHash, expires, now)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if !won {
		return nil, apperror.ErrRefreshTokenInvalid
	}

	access, accessExpires, err := uc.tokens.IssueSession(ac.User.PublicID, ac.Session.PublicID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &AuthResult{
		AccessToken:           access,
		AccessTokenExpiresAt:  accessExpires,
		RefreshToken:          newPlain,
		RefreshTokenExpiresAt: expires,
		User:                  ac.User,
	}, nil
}

// Logout revokes only the caller's current session (D24).
func (uc *authUsecase) Logout(ctx context.Context, p *Principal) error {
	if p == nil {
		return apperror.ErrUnauthorized
	}
	if err := uc.sessions.Revoke(ctx, p.SessionID, uc.now()); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

// Authenticate resolves the session named by an access token's jti. A
// missing, revoked or expired session, or an inactive user, is UNAUTHORIZED
// (D23).
func (uc *authUsecase) Authenticate(ctx context.Context, sessionPublicID string) (*Principal, error) {
	ac, err := uc.sessions.FindAuthContext(ctx, sessionPublicID, uc.now())
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.ErrUnauthorized
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if ac.User.Status == enums.UserStatusInactive {
		return nil, apperror.ErrUnauthorized
	}
	return &Principal{
		User:            ac.User,
		SessionID:       ac.Session.ID,
		SessionPublicID: ac.Session.PublicID,
	}, nil
}

// RequestPasswordReset mails a reset link to an active account. It returns
// nil whether or not the email exists, and on every failure except context
// cancellation, so the response never reveals an account (AUTH-05). A new
// token is not created while an unused one is younger than the cooldown
// (D16); otherwise older tokens are invalidated and a new one is stored in
// one transaction that holds the user's row lock, so concurrent requests
// cannot both pass the cooldown. The mail goes out after the commit.
//
// Before any of that, every request counts against the email (SEC-08):
// beyond PasswordResetRequestLimit within PasswordResetRequestWindow it is
// RATE_LIMITED, for an unknown email exactly as for a real one.
func (uc *authUsecase) RequestPasswordReset(ctx context.Context, email string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	key := normalizeEmail(email)
	if wait, ok := uc.resetLimit.Allow(key, uc.now()); !ok {
		return apperror.RateLimited(wait)
	}
	user, err := uc.users.FindByEmail(ctx, key)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return uc.resetRequestFailed(ctx, "", err)
	}
	if user.Status == enums.UserStatusInactive {
		return nil
	}

	plain, hash, err := securetoken.New()
	if err != nil {
		return uc.resetRequestFailed(ctx, user.PublicID, err)
	}
	sent := false
	err = uc.tx.InTx(ctx, func(ctx context.Context) error {
		locked, err := uc.users.FindByIDForUpdate(ctx, user.ID)
		if err != nil {
			return err
		}
		now := uc.now() // after the lock wait, so the cooldown sees the latest token
		if locked.Status == enums.UserStatusInactive {
			return nil
		}
		latest, err := uc.resets.LatestUnusedCreatedAt(ctx, locked.ID, now)
		if err != nil {
			return err
		}
		if latest != nil && now.Sub(*latest) < uc.cfg.PasswordResetCooldown {
			return nil
		}
		if err := uc.resets.InvalidateUnused(ctx, locked.ID, now); err != nil {
			return err
		}
		if err := uc.resets.Create(ctx, &models.PasswordResetToken{
			PublicID:  id.New(),
			UserID:    locked.ID,
			TokenHash: hash,
			ExpiresAt: now.Add(uc.cfg.PasswordResetTTL),
			CreatedAt: now,
		}); err != nil {
			return err
		}
		user, sent = locked, true
		return nil
	})
	if err != nil {
		return uc.resetRequestFailed(ctx, user.PublicID, err)
	}
	if !sent {
		return nil
	}

	uc.sendResetMailAsync(ctx, user, uc.resetLink(user.Role, plain))
	return nil
}

// sendResetMailAsync sends the reset mail in the background, so an existing
// account answers as fast as an unknown email (AUTH-05) and a slow SMTP
// server cannot hold the request. The send outlives the request context (a
// client that disconnects after the commit still gets the mail the cooldown
// would otherwise block for a minute) but is bounded by resetMailTimeout.
// Failures are logged with the user's public ID and a reason class only:
// never the link or the token, since either one resets the password, and
// never the error text, which can echo the recipient address.
func (uc *authUsecase) sendResetMailAsync(ctx context.Context, user *models.User, link string) {
	mailCtx := context.WithoutCancel(ctx)
	to, name, userID := user.Email, mailHeaderName(user.Name), user.PublicID
	uc.goAsync(func() {
		defer func() {
			if r := recover(); r != nil {
				uc.log.Error("password reset mail panicked", zap.String("user", userID), zap.Any("panic", r))
			}
		}()
		ctx, cancel := context.WithTimeout(mailCtx, resetMailTimeout)
		defer cancel()
		if err := uc.mailer.SendPasswordReset(ctx, to, name, link); err != nil {
			uc.log.Error("password reset mail not sent", zap.String("user", userID), zap.String("reason", mailFailureReason(err)))
		}
	})
}

// mailFailureReason classifies a mail send error without its text: SMTP
// replies often echo the recipient address ("550 <a@b.c>: user unknown").
func mailFailureReason(err error) string {
	var smtpErr *textproto.Error
	var netErr net.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.As(err, &smtpErr):
		return "smtp reply " + strconv.Itoa(smtpErr.Code)
	case errors.As(err, &netErr):
		return "network"
	default:
		return "other"
	}
}

// resetRequestFailed logs a failure inside RequestPasswordReset and hides it
// from the caller, except a cancelled or timed-out context.
func (uc *authUsecase) resetRequestFailed(ctx context.Context, userPublicID string, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	fields := []zap.Field{zap.Error(err)}
	if userPublicID != "" {
		fields = append(fields, zap.String("user", userPublicID))
	}
	uc.log.Error("password reset request failed", fields...)
	return nil
}

// resetLink points customers at the client app and staff and admins at the
// backoffice (D9).
func (uc *authUsecase) resetLink(role enums.Role, token string) string {
	base := uc.cfg.BackofficeURL
	if role == enums.RoleCustomer {
		base = uc.cfg.ClientURL
	}
	return strings.TrimRight(base, "/") + "/reset-password?" + url.Values{"token": {token}}.Encode()
}

// mailHeaderName replaces CR and LF, which the mailer rejects to prevent
// header injection, so an odd stored name cannot block reset mail.
func mailHeaderName(name string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(name)
}

// ResetPassword sets a new password with a reset token and ends every session
// of the user (AUTH-05). The token is consumed atomically, so it works once
// and two concurrent uses yield one success. The user row is locked so a
// password login that verified the old hash cannot issue a session after the
// revoke. Google-only accounts may set a first password this way (D9).
//
// Lock order: the user row is locked before the token is consumed, the same
// order RequestPasswordReset uses (user, then InvalidateUnused), so the two
// cannot deadlock. FindUsable only learns which user to lock; Consume then
// decides, so a token used by a concurrent reset during the wait fails.
func (uc *authUsecase) ResetPassword(ctx context.Context, token, newPassword string) error {
	if fields := validatePassword(newPassword); len(fields) > 0 {
		return apperror.Validation(fields...)
	}
	// Hash before the transaction so argon2 does not hold a pooled connection.
	hash, err := password.Hash(newPassword)
	if err != nil {
		return apperror.Internal(err)
	}
	tokenHash := securetoken.Hash(token)

	var email string
	err = uc.tx.InTx(ctx, func(ctx context.Context) error {
		found, err := uc.resets.FindUsable(ctx, tokenHash, uc.now())
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.ErrResetTokenInvalid
		}
		if err != nil {
			return apperror.Internal(err)
		}
		user, err := uc.users.FindByIDForUpdate(ctx, found.UserID)
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.ErrResetTokenInvalid
		}
		if err != nil {
			return apperror.Internal(err)
		}
		now := uc.now() // after the lock wait: a token that expired meanwhile fails
		if _, err := uc.resets.Consume(ctx, tokenHash, now); errors.Is(err, repository.ErrNotFound) {
			return apperror.ErrResetTokenInvalid
		} else if err != nil {
			return apperror.Internal(err)
		}
		if user.Status == enums.UserStatusInactive {
			return apperror.ErrResetTokenInvalid
		}
		if err := uc.users.SetPasswordHash(ctx, user.ID, &hash); err != nil {
			return apperror.Internal(err)
		}
		if err := uc.sessions.RevokeAllForUser(ctx, user.ID, now); err != nil {
			return apperror.Internal(err)
		}
		email = user.Email
		return nil
	})
	if err != nil {
		return err
	}
	// The reset proved access to the mailbox, so the new password may sign
	// in at once (SEC-08 login block cleared after the commit).
	uc.loginLimit.Reset(normalizeEmail(email))
	return nil
}

// SetPasswordByAdmin sets a password on behalf of an Admin. Like
// ResetPassword it hashes outside the transaction, locks the user row first,
// invalidates unused reset tokens (so an old reset link cannot override the
// Admin's choice) and revokes every session; the login block is cleared
// after the commit.
func (uc *authUsecase) SetPasswordByAdmin(ctx context.Context, userID uint, newPassword string) error {
	if fields := validatePassword(newPassword); len(fields) > 0 {
		return apperror.Validation(fields...)
	}
	hash, err := password.Hash(newPassword)
	if err != nil {
		return apperror.Internal(err)
	}

	var email string
	err = uc.tx.InTx(ctx, func(ctx context.Context) error {
		user, err := uc.users.FindByIDForUpdate(ctx, userID)
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.ErrStaffNotFound
		}
		if err != nil {
			return apperror.Internal(err)
		}
		now := uc.now() // after the lock wait
		if err := uc.users.SetPasswordHash(ctx, user.ID, &hash); err != nil {
			return apperror.Internal(err)
		}
		if err := uc.resets.InvalidateUnused(ctx, user.ID, now); err != nil {
			return apperror.Internal(err)
		}
		if err := uc.sessions.RevokeAllForUser(ctx, user.ID, now); err != nil {
			return apperror.Internal(err)
		}
		email = user.Email
		return nil
	})
	if err != nil {
		return err
	}
	uc.loginLimit.Reset(normalizeEmail(email))
	return nil
}

// SetActive activates or deactivates an account. The user row is locked
// first; deactivating writes the status and revokes every session in the
// same transaction. Doing either again is a no-op. Activating restores
// nothing: revoked sessions stay revoked and the password is unchanged.
func (uc *authUsecase) SetActive(ctx context.Context, userID uint, active bool) error {
	return uc.tx.InTx(ctx, func(ctx context.Context) error {
		user, err := uc.users.FindByIDForUpdate(ctx, userID)
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.ErrStaffNotFound
		}
		if err != nil {
			return apperror.Internal(err)
		}
		if active {
			if user.Status == enums.UserStatusActive {
				return nil
			}
			if err := uc.users.SetStatus(ctx, user.ID, enums.UserStatusActive); err != nil {
				return apperror.Internal(err)
			}
			return nil
		}
		if user.Status == enums.UserStatusInactive {
			return nil
		}
		now := uc.now()
		if err := uc.users.SetStatus(ctx, user.ID, enums.UserStatusInactive); err != nil {
			return apperror.Internal(err)
		}
		if err := uc.sessions.RevokeAllForUser(ctx, user.ID, now); err != nil {
			return apperror.Internal(err)
		}
		return nil
	})
}

// UpdateProfile validates first (no DB on failure), then locks the caller's
// user row, writes the profile and re-reads it. Sessions are not touched.
func (uc *authUsecase) UpdateProfile(ctx context.Context, p *Principal, in UpdateProfileInput) (*models.User, error) {
	in, phone, fields := validateProfile(in)
	if len(fields) > 0 {
		return nil, apperror.Validation(fields...)
	}
	var out *models.User
	err := uc.tx.InTx(ctx, func(ctx context.Context) error {
		user, err := uc.users.FindByIDForUpdate(ctx, p.User.ID)
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.ErrUnauthorized
		}
		if err != nil {
			return apperror.Internal(err)
		}
		if user.Status != enums.UserStatusActive {
			return apperror.ErrUnauthorized
		}
		if err := uc.users.UpdateProfile(ctx, user.ID, in.Name, phone, in.Language); err != nil {
			return apperror.Internal(err)
		}
		out, err = uc.users.FindByID(ctx, user.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// SetLanguage validates first (no DB on failure), then locks the caller's
// user row, writes only the language and re-reads the user.
func (uc *authUsecase) SetLanguage(ctx context.Context, p *Principal, language string) (*models.User, error) {
	if fields := validateLanguage(language); len(fields) > 0 {
		return nil, apperror.Validation(fields...)
	}
	var out *models.User
	err := uc.tx.InTx(ctx, func(ctx context.Context) error {
		user, err := uc.users.FindByIDForUpdate(ctx, p.User.ID)
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.ErrUnauthorized
		}
		if err != nil {
			return apperror.Internal(err)
		}
		if user.Status != enums.UserStatusActive {
			return apperror.ErrUnauthorized
		}
		if err := uc.users.UpdateLanguage(ctx, user.ID, language); err != nil {
			return apperror.Internal(err)
		}
		out, err = uc.users.FindByID(ctx, user.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ChangePassword follows the Login pattern: validate, refuse a Google-only
// account, reserve a failure slot (Acquire) before the argon2 verify so a
// concurrent burst cannot exceed the limit, verify and hash outside any
// transaction, then lock the user row and re-check that the hash is still
// the one that was verified (a reset or Admin set that committed meanwhile
// wins). A wrong current password keeps its slot; every other outcome takes
// it back, and success clears it. The caller's session is the only one kept.
func (uc *authUsecase) ChangePassword(ctx context.Context, p *Principal, in ChangePasswordInput) (*models.User, error) {
	var fields []apperror.FieldError
	if in.CurrentPassword == "" {
		fields = append(fields, apperror.Required("currentPassword"))
	}
	fields = append(fields, validatePasswordField("newPassword", in.NewPassword)...)
	if len(fields) > 0 {
		return nil, apperror.Validation(fields...)
	}
	if p.User.PasswordHash == nil {
		return nil, apperror.ErrPasswordNotSet
	}
	verifiedHash := *p.User.PasswordHash

	key := p.User.PublicID
	stamp, wait, ok := uc.passwordChangeLimit.Acquire(key, uc.now())
	if !ok {
		return nil, apperror.RateLimited(wait)
	}
	wrongCurrent := func() error {
		e := *apperror.ErrCurrentPasswordInvalid
		e.Fields = []apperror.FieldError{{Field: "currentPassword", Code: "CURRENT_PASSWORD_INVALID"}}
		return &e
	}
	if utf8.RuneCountInString(in.CurrentPassword) > passwordMaxRunes {
		// No stored password can be this long (D15); keep the timing.
		password.VerifyDummy(in.CurrentPassword)
		return nil, wrongCurrent()
	}
	ok, err := password.Verify(in.CurrentPassword, verifiedHash)
	if err != nil {
		uc.passwordChangeLimit.Release(key, stamp)
		return nil, apperror.Internal(err)
	}
	if !ok {
		return nil, wrongCurrent() // the reserved attempt stays as a failure
	}
	hash, err := password.Hash(in.NewPassword)
	if err != nil {
		uc.passwordChangeLimit.Release(key, stamp)
		return nil, apperror.Internal(err)
	}

	var out *models.User
	err = uc.tx.InTx(ctx, func(ctx context.Context) error {
		locked, err := uc.users.FindByIDForUpdate(ctx, p.User.ID)
		if errors.Is(err, repository.ErrNotFound) {
			return apperror.ErrUnauthorized
		}
		if err != nil {
			return apperror.Internal(err)
		}
		if locked.Status != enums.UserStatusActive {
			return apperror.ErrUnauthorized
		}
		if locked.PasswordHash == nil || *locked.PasswordHash != verifiedHash {
			return wrongCurrent()
		}
		now := uc.now() // after the lock wait
		if err := uc.users.SetPasswordHash(ctx, locked.ID, &hash); err != nil {
			return apperror.Internal(err)
		}
		if err := uc.resets.InvalidateUnused(ctx, locked.ID, now); err != nil {
			return apperror.Internal(err)
		}
		if err := uc.sessions.RevokeAllForUserExcept(ctx, locked.ID, p.SessionID, now); err != nil {
			return apperror.Internal(err)
		}
		out, err = uc.users.FindByID(ctx, locked.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		return nil
	})
	if err != nil {
		uc.passwordChangeLimit.Release(key, stamp)
		return nil, err
	}
	uc.passwordChangeLimit.Reset(key)
	uc.loginLimit.Reset(normalizeEmail(out.Email))
	return out, nil
}
