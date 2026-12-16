package usecase

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models/composeModel"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/password"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/google"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

// The real adapters and the fakes must satisfy the ports. The production
// package does not import engine; only this test file does.
var (
	_ TxRunner                           = (*repo.DB)(nil)
	_ TokenIssuer                        = (*engine.JWT)(nil)
	_ TxRunner                           = (*fakeTx)(nil)
	_ TokenIssuer                        = (*fakeTokens)(nil)
	_ repository.UserRepository          = (*fakeUserRepo)(nil)
	_ repository.SessionRepository       = (*fakeSessionRepo)(nil)
	_ repository.PasswordResetRepository = (*fakeResetRepo)(nil)
	_ mailer.Mailer                      = (*fakeMailer)(nil)
	_ google.Verifier                    = (*fakeGoogle)(nil)
)

// testNow is the fixed clock used by the auth usecase tests.
var testNow = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

// ---------------------------------------------------------------------------
// Transactions

// fakeTx runs fn directly. It counts calls so tests can assert that a flow
// ran inside a transaction. It never rolls back: writes made before fn fails
// stay in the fakes, so no test may assert "nothing persisted after a
// mid-transaction failure" through it (that belongs in an integration test).
type fakeTx struct {
	mu     sync.Mutex
	calls  int
	active int // transactions currently running fn
}

// InReadSnapshot runs fn directly: the fakes have no snapshots.
func (f *fakeTx) InReadSnapshot(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func (f *fakeTx) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	f.mu.Lock()
	f.calls++
	f.active++
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.active--
		f.mu.Unlock()
	}()
	return fn(ctx)
}

// inTx reports whether a transaction is running.
func (f *fakeTx) inTx() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.active > 0
}

// ---------------------------------------------------------------------------
// Users

// fakeUserRepo mirrors the users table: unique email and google_sub, and the
// CHECK that email is already trimmed and lowercased.
type fakeUserRepo struct {
	mu     sync.Mutex
	nextID uint
	users  map[uint]*models.User
	err    error // when set, every call returns it

	// lockCalls counts FindByIDForUpdate calls.
	lockCalls int
	// onLockForUpdate, when set, runs on the stored user inside
	// FindByIDForUpdate before it is read: it simulates a transaction that
	// committed while the caller was waiting for the row lock.
	onLockForUpdate func(stored *models.User)
	// beforeLink, when set, runs on the stored user inside LinkGoogle before
	// the guard is checked: it simulates a concurrent change that lands
	// between the caller's lookup and the guarded UPDATE.
	beforeLink func(stored *models.User)
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: map[uint]*models.User{}}
}

func (r *fakeUserRepo) Create(_ context.Context, u *models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	if u.Email != strings.ToLower(strings.TrimSpace(u.Email)) {
		return errors.New("fake users: email check constraint violated")
	}
	for _, existing := range r.users {
		if existing.Email == u.Email {
			return repository.ErrEmailTaken
		}
		if u.GoogleSub != nil && existing.GoogleSub != nil && *existing.GoogleSub == *u.GoogleSub {
			return repository.ErrGoogleSubTaken
		}
	}
	r.nextID++
	u.ID = r.nextID
	if u.Status == "" {
		u.Status = enums.UserStatusActive
	}
	r.users[u.ID] = cloneUser(u)
	return nil
}

// cloneUser deep-copies u, including its pointer fields, so neither the fake
// nor a caller can change the other's copy through a shared pointer.
func cloneUser(u *models.User) *models.User {
	c := *u
	c.PasswordHash = clonePtr(u.PasswordHash)
	c.GoogleSub = clonePtr(u.GoogleSub)
	return &c
}

func clonePtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func (r *fakeUserRepo) FindByID(_ context.Context, userID uint) (*models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	u, ok := r.users[userID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return cloneUser(u), nil
}

// FindByIDForUpdate stands in for SELECT ... FOR UPDATE. The fake has no
// real lock; onLockForUpdate lets a test change the row "while waiting".
func (r *fakeUserRepo) FindByIDForUpdate(_ context.Context, userID uint) (*models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lockCalls++
	if r.err != nil {
		return nil, r.err
	}
	u, ok := r.users[userID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	if r.onLockForUpdate != nil {
		r.onLockForUpdate(u)
	}
	return cloneUser(u), nil
}

func (r *fakeUserRepo) FindByEmail(_ context.Context, email string) (*models.User, error) {
	return r.find(func(u *models.User) bool { return u.Email == email })
}

func (r *fakeUserRepo) FindByGoogleSub(_ context.Context, sub string) (*models.User, error) {
	return r.find(func(u *models.User) bool { return u.GoogleSub != nil && *u.GoogleSub == sub })
}

func (r *fakeUserRepo) find(match func(*models.User) bool) (*models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	for _, u := range r.users {
		if match(u) {
			return cloneUser(u), nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *fakeUserRepo) SetPasswordHash(_ context.Context, userID uint, hash *string) error {
	return r.update(userID, func(u *models.User) error {
		u.PasswordHash = clonePtr(hash)
		return nil
	})
}

func (r *fakeUserRepo) SetStatus(_ context.Context, userID uint, status enums.UserStatus) error {
	return r.update(userID, func(u *models.User) error {
		u.Status = status
		return nil
	})
}

func (r *fakeUserRepo) SetName(_ context.Context, userID uint, name string) error {
	return r.update(userID, func(u *models.User) error {
		u.Name = name
		return nil
	})
}

func (r *fakeUserRepo) UpdateProfile(_ context.Context, userID uint, name string, phone *string, language string) error {
	return r.update(userID, func(u *models.User) error {
		u.Name = name
		u.Phone = phone
		u.Language = &language
		return nil
	})
}

func (r *fakeUserRepo) UpdateLanguage(_ context.Context, userID uint, language string) error {
	return r.update(userID, func(u *models.User) error {
		u.Language = &language
		return nil
	})
}

// LinkGoogle mirrors the real guarded UPDATE: it only links an active
// customer with no Google account yet, and otherwise (including a missing
// user) returns ErrLinkRefused.
func (r *fakeUserRepo) LinkGoogle(_ context.Context, userID uint, sub string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	u, ok := r.users[userID]
	if !ok {
		return repository.ErrLinkRefused
	}
	if r.beforeLink != nil {
		r.beforeLink(u)
	}
	if u.GoogleSub != nil || u.Role != enums.RoleCustomer || u.Status != enums.UserStatusActive {
		return repository.ErrLinkRefused
	}
	for _, other := range r.users {
		if other.ID != userID && other.GoogleSub != nil && *other.GoogleSub == sub {
			return repository.ErrGoogleSubTaken
		}
	}
	u.GoogleSub = &sub
	u.PasswordHash = nil
	return nil
}

func (r *fakeUserRepo) update(userID uint, fn func(*models.User) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	u, ok := r.users[userID]
	if !ok {
		return repository.ErrNotFound
	}
	return fn(u)
}

// get returns a copy of the stored user, or nil.
func (r *fakeUserRepo) get(userID uint) *models.User {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[userID]
	if !ok {
		return nil
	}
	return cloneUser(u)
}

func (r *fakeUserRepo) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.users)
}

// ---------------------------------------------------------------------------
// Sessions

// fakeSessionRepo mirrors the real SessionRepository filters: a session is
// active when revoked_at IS NULL, expires_at > now and absolute_expires_at >
// now, judged against the now the caller passes. It joins users through the
// fakeUserRepo it was built with.
type fakeSessionRepo struct {
	mu       sync.Mutex
	nextID   uint
	sessions []*models.Session
	users    *fakeUserRepo
	clock    func() time.Time // fills CreatedAt/LastUsedAt like DB defaults
	err      error
	// onRevokeAll, when set, runs at the start of RevokeAllForUser.
	onRevokeAll func()
}

func newFakeSessionRepo(users *fakeUserRepo, clock func() time.Time) *fakeSessionRepo {
	return &fakeSessionRepo{users: users, clock: clock}
}

func (r *fakeSessionRepo) Create(_ context.Context, s *models.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	for _, existing := range r.sessions {
		if bytes.Equal(existing.RefreshTokenHash, s.RefreshTokenHash) {
			return errors.New("fake sessions: duplicate refresh_token_hash")
		}
		if existing.PublicID == s.PublicID {
			return errors.New("fake sessions: duplicate public_id")
		}
	}
	r.nextID++
	s.ID = r.nextID
	now := r.clock()
	if s.CreatedAt.IsZero() {
		s.CreatedAt = now
	}
	if s.LastUsedAt.IsZero() {
		s.LastUsedAt = now
	}
	stored := *s
	stored.RefreshTokenHash = append([]byte(nil), s.RefreshTokenHash...)
	r.sessions = append(r.sessions, &stored)
	return nil
}

func fakeSessionActive(s *models.Session, now time.Time) bool {
	return s.RevokedAt == nil && s.ExpiresAt.After(now) && s.AbsoluteExpiresAt.After(now)
}

func (r *fakeSessionRepo) findAuthContext(match func(*models.Session) bool, now time.Time) (*composeModel.AuthContext, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	for _, s := range r.sessions {
		if !match(s) || !fakeSessionActive(s, now) {
			continue
		}
		u := r.users.get(s.UserID)
		if u == nil {
			return nil, repository.ErrNotFound
		}
		sc := *s
		sc.RefreshTokenHash = append([]byte(nil), s.RefreshTokenHash...)
		return &composeModel.AuthContext{Session: sc, User: *u}, nil
	}
	return nil, repository.ErrNotFound
}

func (r *fakeSessionRepo) FindAuthContext(_ context.Context, sessionPublicID string, now time.Time) (*composeModel.AuthContext, error) {
	return r.findAuthContext(func(s *models.Session) bool { return s.PublicID == sessionPublicID }, now)
}

func (r *fakeSessionRepo) FindActiveByRefreshHash(_ context.Context, hash []byte, now time.Time) (*composeModel.AuthContext, error) {
	return r.findAuthContext(func(s *models.Session) bool { return bytes.Equal(s.RefreshTokenHash, hash) }, now)
}

// Rotate is a compare-and-swap like the real UPDATE ... WHERE id = ? AND
// refresh_token_hash = ? AND revoked_at IS NULL. Like the real query it does
// not look at expiry.
func (r *fakeSessionRepo) Rotate(_ context.Context, sessionID uint, oldHash, newHash []byte, newExpiresAt, now time.Time) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return false, r.err
	}
	for _, s := range r.sessions {
		if s.ID == sessionID && s.RevokedAt == nil && bytes.Equal(s.RefreshTokenHash, oldHash) {
			s.PreviousRefreshTokenHash = s.RefreshTokenHash
			at := now
			s.RotatedAt = &at
			s.RefreshTokenHash = append([]byte(nil), newHash...)
			s.ExpiresAt = newExpiresAt
			s.LastUsedAt = now
			return true, nil
		}
	}
	return false, nil
}

func (r *fakeSessionRepo) RevokeReused(_ context.Context, previousHash []byte, rotatedBefore, now time.Time) (*models.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	for _, s := range r.sessions {
		if s.RevokedAt == nil && s.RotatedAt != nil && s.RotatedAt.Before(rotatedBefore) && bytes.Equal(s.PreviousRefreshTokenHash, previousHash) {
			t := now
			s.RevokedAt = &t
			sc := *s
			return &sc, nil
		}
	}
	return nil, nil
}

func (r *fakeSessionRepo) Revoke(_ context.Context, sessionID uint, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	for _, s := range r.sessions {
		if s.ID == sessionID && s.RevokedAt == nil {
			t := now
			s.RevokedAt = &t
		}
	}
	return nil
}

func (r *fakeSessionRepo) RevokeAllForUser(_ context.Context, userID uint, now time.Time) error {
	if r.onRevokeAll != nil {
		r.onRevokeAll()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	for _, s := range r.sessions {
		if s.UserID == userID && s.RevokedAt == nil {
			t := now
			s.RevokedAt = &t
		}
	}
	return nil
}

func (r *fakeSessionRepo) RevokeAllForUserExcept(_ context.Context, userID, keepSessionID uint, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	for _, s := range r.sessions {
		if s.UserID == userID && s.ID != keepSessionID && s.RevokedAt == nil {
			t := now
			s.RevokedAt = &t
		}
	}
	return nil
}

// all returns copies of every stored session in insertion order.
func (r *fakeSessionRepo) all() []models.Session {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]models.Session, 0, len(r.sessions))
	for _, s := range r.sessions {
		c := *s
		c.RefreshTokenHash = append([]byte(nil), s.RefreshTokenHash...)
		out = append(out, c)
	}
	return out
}

// forUser returns copies of the sessions owned by userID.
func (r *fakeSessionRepo) forUser(userID uint) []models.Session {
	var out []models.Session
	for _, s := range r.all() {
		if s.UserID == userID {
			out = append(out, s)
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Password reset tokens

// fakeResetRepo mirrors the real filters: a token is usable when used_at IS
// NULL and expires_at > now. CreatedAt defaults to the clock like the DB's
// now() default.
type fakeResetRepo struct {
	mu     sync.Mutex
	nextID uint
	tokens []*models.PasswordResetToken
	clock  func() time.Time
	err    error
}

func newFakeResetRepo(clock func() time.Time) *fakeResetRepo {
	return &fakeResetRepo{clock: clock}
}

func (r *fakeResetRepo) Create(_ context.Context, t *models.PasswordResetToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	r.nextID++
	t.ID = r.nextID
	if t.CreatedAt.IsZero() {
		t.CreatedAt = r.clock()
	}
	stored := *t
	stored.TokenHash = append([]byte(nil), t.TokenHash...)
	r.tokens = append(r.tokens, &stored)
	return nil
}

func fakeTokenUsable(t *models.PasswordResetToken, now time.Time) bool {
	return t.UsedAt == nil && t.ExpiresAt.After(now)
}

func (r *fakeResetRepo) LatestUnusedCreatedAt(_ context.Context, userID uint, now time.Time) (*time.Time, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	var latest *time.Time
	for _, t := range r.tokens {
		if t.UserID == userID && fakeTokenUsable(t, now) && (latest == nil || t.CreatedAt.After(*latest)) {
			c := t.CreatedAt
			latest = &c
		}
	}
	return latest, nil
}

func (r *fakeResetRepo) InvalidateUnused(_ context.Context, userID uint, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return r.err
	}
	for _, t := range r.tokens {
		if t.UserID == userID && t.UsedAt == nil {
			n := now
			t.UsedAt = &n
		}
	}
	return nil
}

func (r *fakeResetRepo) FindUsable(_ context.Context, hash []byte, now time.Time) (*models.PasswordResetToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	for _, t := range r.tokens {
		if bytes.Equal(t.TokenHash, hash) && fakeTokenUsable(t, now) {
			c := *t
			return &c, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *fakeResetRepo) Consume(_ context.Context, hash []byte, now time.Time) (*models.PasswordResetToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	for _, t := range r.tokens {
		if bytes.Equal(t.TokenHash, hash) && fakeTokenUsable(t, now) {
			n := now
			t.UsedAt = &n
			c := *t
			return &c, nil
		}
	}
	return nil, repository.ErrNotFound
}

// all returns copies of every stored token in insertion order.
func (r *fakeResetRepo) all() []models.PasswordResetToken {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]models.PasswordResetToken, 0, len(r.tokens))
	for _, t := range r.tokens {
		out = append(out, *t)
	}
	return out
}

// ---------------------------------------------------------------------------
// Mailer

type sentMail struct {
	To, Name, Link string
}

// fakeMailer records every password reset mail. When err is set it records
// nothing and returns err. Like the SMTP mailer it fails on a done context
// and rejects CR/LF in the recipient and name. onSend, when set, runs before
// each send with the ctx the mailer was given.
type fakeMailer struct {
	mu     sync.Mutex
	sent   []sentMail
	err    error
	onSend func(ctx context.Context)
}

func (m *fakeMailer) SendPasswordReset(ctx context.Context, to, name, link string) error {
	if m.onSend != nil {
		m.onSend(ctx)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	if strings.ContainsAny(to+name, "\r\n") {
		return errors.New("fake mailer: CR/LF not allowed in header fields")
	}
	m.sent = append(m.sent, sentMail{To: to, Name: name, Link: link})
	return nil
}

func (m *fakeMailer) Send(context.Context, mailer.Message) error { return nil }

func (m *fakeMailer) mails() []sentMail {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]sentMail(nil), m.sent...)
}

// ---------------------------------------------------------------------------
// Google

// fakeGoogle returns the identity configured for an ID token. Unknown tokens
// return errUnknownGoogleToken; err, when set, is returned for every token.
type fakeGoogle struct {
	mu         sync.Mutex
	identities map[string]*google.Identity
	err        error
}

var errUnknownGoogleToken = errors.New("fake google: unknown id token")

func newFakeGoogle() *fakeGoogle {
	return &fakeGoogle{identities: map[string]*google.Identity{}}
}

func (g *fakeGoogle) set(idToken string, ident google.Identity) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.identities[idToken] = &ident
}

func (g *fakeGoogle) Verify(_ context.Context, idToken string) (*google.Identity, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.err != nil {
		return nil, g.err
	}
	ident, ok := g.identities[idToken]
	if !ok {
		return nil, errUnknownGoogleToken
	}
	c := *ident
	return &c, nil
}

// ---------------------------------------------------------------------------
// Token issuer

// fakeTokens issues "access:<subject>:<sessionID>" expiring at clock+ttl.
type fakeTokens struct {
	clock func() time.Time
	ttl   time.Duration
	err   error
}

func (f *fakeTokens) IssueSession(subject, sessionID string) (string, time.Time, error) {
	if f.err != nil {
		return "", time.Time{}, f.err
	}
	return "access:" + subject + ":" + sessionID, f.clock().Add(f.ttl), nil
}

// ---------------------------------------------------------------------------
// Test environment

// authEnv wires an AuthUsecase to fakes. now is the clock's current value;
// tests may advance it.
type authEnv struct {
	t        *testing.T
	now      time.Time
	cfg      *config.Config
	tx       *fakeTx
	users    *fakeUserRepo
	sessions *fakeSessionRepo
	resets   *fakeResetRepo
	mailer   *fakeMailer
	google   *fakeGoogle
	tokens   *fakeTokens
	logs     *observer.ObservedLogs
	async    sync.WaitGroup // background work started by the usecase
	uc       AuthUsecase
}

// waitAsync blocks until every background task the usecase started (the
// reset mail) has finished.
func (e *authEnv) waitAsync() { e.async.Wait() }

func testConfig() *config.Config {
	return &config.Config{
		AccessTokenTTL:        24 * time.Hour,
		RefreshTokenTTL:       168 * time.Hour,
		SessionMaxAge:         720 * time.Hour,
		PasswordResetTTL:      30 * time.Minute,
		PasswordResetCooldown: time.Minute,
		ClientURL:             "http://localhost:3000",
		BackofficeURL:         "http://localhost:3001",
	}
}

func newAuthEnv(t *testing.T) *authEnv {
	t.Helper()
	e := &authEnv{t: t, now: testNow, cfg: testConfig()}
	clk := func() time.Time { return e.now }
	e.tx = &fakeTx{}
	e.users = newFakeUserRepo()
	e.sessions = newFakeSessionRepo(e.users, clk)
	e.resets = newFakeResetRepo(clk)
	e.mailer = &fakeMailer{}
	e.google = newFakeGoogle()
	e.tokens = &fakeTokens{clock: clk, ttl: e.cfg.AccessTokenTTL}
	core, logs := observer.New(zap.DebugLevel)
	e.logs = logs
	e.uc = NewAuthUsecase(AuthDeps{
		Tx:       e.tx,
		Users:    e.users,
		Sessions: e.sessions,
		Resets:   e.resets,
		Mailer:   e.mailer,
		Google:   e.google,
		Tokens:   e.tokens,
		Clock:    clk,
		Config:   e.cfg,
		Log:      zap.New(core),
	})
	e.uc.(*authUsecase).goAsync = func(fn func()) {
		e.async.Add(1)
		go func() {
			defer e.async.Done()
			fn()
		}()
	}
	return e
}

// seedUser stores a user directly in the fake repo. An empty plain password
// leaves PasswordHash nil; a non-empty googleSub links Google.
func (e *authEnv) seedUser(name, email, plain string, role enums.Role, status enums.UserStatus, googleSub string) *models.User {
	e.t.Helper()
	u := &models.User{PublicID: id.New(), Name: name, Email: email, Role: role, Status: status}
	if plain != "" {
		h, err := password.Hash(plain)
		if err != nil {
			e.t.Fatalf("hash: %v", err)
		}
		u.PasswordHash = &h
	}
	if googleSub != "" {
		u.GoogleSub = &googleSub
	}
	if err := e.users.Create(context.Background(), u); err != nil {
		e.t.Fatalf("seed user: %v", err)
	}
	return u
}
