//go:build integration

package repository_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/securetoken"
)

type sessionOpts struct {
	expiresAt         time.Time
	absoluteExpiresAt time.Time
	revokedAt         *time.Time
}

func newSession(t *testing.T, db *repo.DB, userID uint, hashSeed string, o sessionOpts) *models.Session {
	t.Helper()
	if o.expiresAt.IsZero() {
		o.expiresAt = fixedNow.Add(7 * 24 * time.Hour)
	}
	if o.absoluteExpiresAt.IsZero() {
		o.absoluteExpiresAt = fixedNow.Add(30 * 24 * time.Hour)
	}
	s := &models.Session{
		PublicID:          id.New(),
		UserID:            userID,
		RefreshTokenHash:  securetoken.Hash(hashSeed),
		ExpiresAt:         o.expiresAt,
		AbsoluteExpiresAt: o.absoluteExpiresAt,
		RevokedAt:         o.revokedAt,
		UserAgent:         "test-agent",
		IP:                "127.0.0.1",
	}
	if err := repository.NewSessionRepository(db).Create(t.Context(), s); err != nil {
		t.Fatalf("create session: %v", err)
	}
	return s
}

func TestSessionRepo_Create_SetsTimestamps(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "ts@example.com")
	s := newSession(t, db, u.ID, "ts", sessionOpts{})
	if s.ID == 0 {
		t.Fatal("Create did not set ID")
	}

	var row struct {
		CreatedAt  time.Time
		LastUsedAt time.Time
	}
	if err := db.Conn(ctx).Raw("SELECT created_at, last_used_at FROM sessions WHERE id = ?", s.ID).Scan(&row).Error; err != nil {
		t.Fatal(err)
	}
	if row.CreatedAt.Year() < 2000 || row.LastUsedAt.Year() < 2000 {
		t.Fatalf("stored timestamps look zero: %+v", row)
	}
	if s.CreatedAt.IsZero() || s.LastUsedAt.IsZero() {
		t.Fatalf("model timestamps not populated: created=%v last_used=%v", s.CreatedAt, s.LastUsedAt)
	}
}

func TestSessionRepo_FindAuthContext_ExcludesRevokedAndExpired(t *testing.T) {
	db, ctx := setup(t)
	sessions := repository.NewSessionRepository(db)
	u := newUser(t, db, "ctx@example.com")

	active := newSession(t, db, u.ID, "active", sessionOpts{})
	revoked := newSession(t, db, u.ID, "revoked", sessionOpts{revokedAt: ptr(fixedNow.Add(-time.Minute))})
	expired := newSession(t, db, u.ID, "expired", sessionOpts{expiresAt: fixedNow.Add(-time.Second)})
	absExpired := newSession(t, db, u.ID, "abs-expired", sessionOpts{absoluteExpiresAt: fixedNow})

	got, err := sessions.FindAuthContext(ctx, active.PublicID, fixedNow)
	if err != nil {
		t.Fatalf("active: %v", err)
	}
	if got.Session.ID != active.ID || got.Session.PublicID != active.PublicID {
		t.Fatalf("session = %+v, want id %d", got.Session, active.ID)
	}
	if !bytes.Equal(got.Session.RefreshTokenHash, active.RefreshTokenHash) {
		t.Fatal("refresh token hash not populated")
	}
	if !got.Session.ExpiresAt.Equal(active.ExpiresAt) || !got.Session.AbsoluteExpiresAt.Equal(active.AbsoluteExpiresAt) {
		t.Fatalf("expiry mismatch: %+v", got.Session)
	}
	if got.Session.UserAgent != "test-agent" || got.Session.IP != "127.0.0.1" {
		t.Fatalf("session metadata = %+v", got.Session)
	}
	if got.User.ID != u.ID || got.User.Email != "ctx@example.com" || got.User.PublicID != u.PublicID {
		t.Fatalf("user = %+v", got.User)
	}
	if got.User.Role != u.Role || got.User.Status != u.Status || got.User.Name != u.Name {
		t.Fatalf("user role/status/name = %+v", got.User)
	}

	for name, s := range map[string]*models.Session{"revoked": revoked, "expired": expired, "absolute-expired": absExpired} {
		if _, err := sessions.FindAuthContext(ctx, s.PublicID, fixedNow); !errors.Is(err, repository.ErrNotFound) {
			t.Errorf("%s: err = %v, want ErrNotFound", name, err)
		}
	}
	if _, err := sessions.FindAuthContext(ctx, id.New(), fixedNow); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("unknown id: err = %v, want ErrNotFound", err)
	}
}

func TestSessionRepo_FindActiveByRefreshHash(t *testing.T) {
	db, ctx := setup(t)
	sessions := repository.NewSessionRepository(db)
	u := newUser(t, db, "rt@example.com")
	active := newSession(t, db, u.ID, "rt-active", sessionOpts{})
	newSession(t, db, u.ID, "rt-revoked", sessionOpts{revokedAt: ptr(fixedNow)})

	got, err := sessions.FindActiveByRefreshHash(ctx, securetoken.Hash("rt-active"), fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	if got.Session.ID != active.ID || got.User.Email != "rt@example.com" {
		t.Fatalf("got %+v", got)
	}

	if _, err := sessions.FindActiveByRefreshHash(ctx, securetoken.Hash("rt-revoked"), fixedNow); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("revoked: err = %v, want ErrNotFound", err)
	}
	if _, err := sessions.FindActiveByRefreshHash(ctx, securetoken.Hash("rt-active"), active.ExpiresAt); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("at expiry: err = %v, want ErrNotFound", err)
	}
}

func TestSessionRepo_Rotate_ConcurrentOnlyOneWins(t *testing.T) {
	db, ctx := setup(t)
	sessions := repository.NewSessionRepository(db)
	u := newUser(t, db, "rotate@example.com")
	s := newSession(t, db, u.ID, "old", sessionOpts{})
	oldHash := s.RefreshTokenHash
	newExpiry := fixedNow.Add(8 * 24 * time.Hour)

	const n = 10
	var (
		wg      sync.WaitGroup
		start   = make(chan struct{})
		won     = make([]bool, n)
		errs    = make([]error, n)
		newHash = make([][]byte, n)
	)
	for i := range n {
		newHash[i] = securetoken.Hash(fmt.Sprintf("new-%d", i))
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			won[i], errs[i] = sessions.Rotate(ctx, s.ID, oldHash, newHash[i], newExpiry, fixedNow)
		}()
	}
	close(start)
	wg.Wait()

	winner := -1
	for i := range n {
		if errs[i] != nil {
			t.Fatalf("goroutine %d: %v", i, errs[i])
		}
		if won[i] {
			if winner != -1 {
				t.Fatalf("both %d and %d won", winner, i)
			}
			winner = i
		}
	}
	if winner == -1 {
		t.Fatal("no rotation won")
	}

	got, err := sessions.FindActiveByRefreshHash(ctx, newHash[winner], fixedNow)
	if err != nil {
		t.Fatalf("winner hash not active: %v", err)
	}
	if got.Session.ID != s.ID || !got.Session.ExpiresAt.Equal(newExpiry) || !got.Session.LastUsedAt.Equal(fixedNow) {
		t.Fatalf("rotated session = %+v", got.Session)
	}
	if _, err := sessions.FindActiveByRefreshHash(ctx, oldHash, fixedNow); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("old hash still active: err = %v", err)
	}
	for i := range n {
		if i == winner {
			continue
		}
		if _, err := sessions.FindActiveByRefreshHash(ctx, newHash[i], fixedNow); !errors.Is(err, repository.ErrNotFound) {
			t.Fatalf("loser %d hash is active: err = %v", i, err)
		}
	}
}

func TestSessionRepo_Rotate_RevokedSessionFails(t *testing.T) {
	db, ctx := setup(t)
	sessions := repository.NewSessionRepository(db)
	u := newUser(t, db, "rotrev@example.com")
	s := newSession(t, db, u.ID, "rotrev", sessionOpts{revokedAt: ptr(fixedNow)})

	ok, err := sessions.Rotate(ctx, s.ID, s.RefreshTokenHash, securetoken.Hash("x"), fixedNow.Add(time.Hour), fixedNow)
	if err != nil || ok {
		t.Fatalf("Rotate on revoked = (%v, %v), want (false, nil)", ok, err)
	}
}

// Rotate keeps the token it replaces as the previous one; RevokeReused
// revokes by it only when it was rotated out before the cutoff, once.
func TestSessionRepo_RevokeReused(t *testing.T) {
	db, ctx := setup(t)
	sessions := repository.NewSessionRepository(db)
	u := newUser(t, db, "reuse@example.com")
	s := newSession(t, db, u.ID, "reuse-1", sessionOpts{})
	newHash := securetoken.Hash("reuse-2")
	if ok, err := sessions.Rotate(ctx, s.ID, s.RefreshTokenHash, newHash, fixedNow.Add(time.Hour), fixedNow); err != nil || !ok {
		t.Fatalf("Rotate = (%v, %v)", ok, err)
	}

	// Rotated at fixedNow: a cutoff at fixedNow (inside the grace) matches nothing.
	if got, err := sessions.RevokeReused(ctx, s.RefreshTokenHash, fixedNow, fixedNow); err != nil || got != nil {
		t.Fatalf("inside grace = (%+v, %v), want (nil, nil)", got, err)
	}
	// The current token is not a previous one.
	if got, err := sessions.RevokeReused(ctx, newHash, fixedNow.Add(time.Second), fixedNow); err != nil || got != nil {
		t.Fatalf("current token = (%+v, %v), want (nil, nil)", got, err)
	}
	at := fixedNow.Add(2 * time.Minute)
	got, err := sessions.RevokeReused(ctx, s.RefreshTokenHash, fixedNow.Add(time.Second), at)
	if err != nil || got == nil || got.ID != s.ID || got.PublicID != s.PublicID || got.UserID != u.ID {
		t.Fatalf("after grace = (%+v, %v), want session %d", got, err, s.ID)
	}
	if _, err := sessions.FindActiveByRefreshHash(ctx, newHash, at); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("current token of the revoked session still found: %v", err)
	}
	if got, err := sessions.RevokeReused(ctx, s.RefreshTokenHash, fixedNow.Add(time.Second), at); err != nil || got != nil {
		t.Fatalf("second call = (%+v, %v), want (nil, nil)", got, err)
	}
}

func TestSessionRepo_Revoke_IsIdempotent(t *testing.T) {
	db, ctx := setup(t)
	sessions := repository.NewSessionRepository(db)
	u := newUser(t, db, "revoke@example.com")
	s := newSession(t, db, u.ID, "revoke", sessionOpts{})

	if err := sessions.Revoke(ctx, s.ID, fixedNow); err != nil {
		t.Fatal(err)
	}
	if err := sessions.Revoke(ctx, s.ID, fixedNow.Add(time.Hour)); err != nil {
		t.Fatalf("second revoke: %v", err)
	}
	var revokedAt time.Time
	if err := db.Conn(ctx).Raw("SELECT revoked_at FROM sessions WHERE id = ?", s.ID).Scan(&revokedAt).Error; err != nil {
		t.Fatal(err)
	}
	if !revokedAt.Equal(fixedNow) {
		t.Fatalf("revoked_at = %v, want first revoke time %v", revokedAt, fixedNow)
	}
	if _, err := sessions.FindAuthContext(ctx, s.PublicID, fixedNow); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("revoked session still found: %v", err)
	}
}

func TestSessionRepo_RevokeAllForUser_LeavesOtherUsers(t *testing.T) {
	db, ctx := setup(t)
	sessions := repository.NewSessionRepository(db)
	alice := newUser(t, db, "alice@example.com")
	bob := newUser(t, db, "bob@example.com")
	a1 := newSession(t, db, alice.ID, "a1", sessionOpts{})
	a2 := newSession(t, db, alice.ID, "a2", sessionOpts{})
	b1 := newSession(t, db, bob.ID, "b1", sessionOpts{})

	if err := sessions.RevokeAllForUser(ctx, alice.ID, fixedNow); err != nil {
		t.Fatal(err)
	}
	for _, s := range []*models.Session{a1, a2} {
		if _, err := sessions.FindAuthContext(ctx, s.PublicID, fixedNow); !errors.Is(err, repository.ErrNotFound) {
			t.Fatalf("alice session %s still active: %v", s.PublicID, err)
		}
	}
	got, err := sessions.FindAuthContext(ctx, b1.PublicID, fixedNow)
	if err != nil {
		t.Fatalf("bob session revoked: %v", err)
	}
	if got.User.Email != "bob@example.com" {
		t.Fatalf("bob session user = %+v", got.User)
	}
}

func TestSessionRepo_RevokeAllForUserExcept_KeepsOne(t *testing.T) {
	db, ctx := setup(t)
	sessions := repository.NewSessionRepository(db)
	alice := newUser(t, db, "alice@example.com")
	bob := newUser(t, db, "bob@example.com")
	s1 := newSession(t, db, alice.ID, "s1", sessionOpts{})
	s2 := newSession(t, db, alice.ID, "s2", sessionOpts{})
	s3 := newSession(t, db, alice.ID, "s3", sessionOpts{})
	b1 := newSession(t, db, bob.ID, "b1", sessionOpts{})

	if err := sessions.RevokeAllForUserExcept(ctx, alice.ID, s2.ID, fixedNow); err != nil {
		t.Fatal(err)
	}
	for _, s := range []*models.Session{s1, s3} {
		var revokedAt *time.Time
		if err := db.Conn(ctx).Raw("SELECT revoked_at FROM sessions WHERE id = ?", s.ID).Scan(&revokedAt).Error; err != nil {
			t.Fatal(err)
		}
		if revokedAt == nil || !revokedAt.Equal(fixedNow) {
			t.Fatalf("session %s revoked_at = %v, want %v", s.PublicID, revokedAt, fixedNow)
		}
	}
	for _, s := range []*models.Session{s2, b1} {
		if _, err := sessions.FindAuthContext(ctx, s.PublicID, fixedNow); err != nil {
			t.Fatalf("session %s should stay active: %v", s.PublicID, err)
		}
	}
}

func TestSessionRepo_JoinsTransaction(t *testing.T) {
	db, ctx := setup(t)
	sessions := repository.NewSessionRepository(db)
	u := newUser(t, db, "stx@example.com")
	s := newSession(t, db, u.ID, "stx", sessionOpts{})
	rollback := errors.New("rollback")

	err := db.InTx(ctx, func(txCtx context.Context) error {
		if err := sessions.Revoke(txCtx, s.ID, fixedNow); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("InTx err = %v", err)
	}
	if _, err := sessions.FindAuthContext(ctx, s.PublicID, fixedNow); err != nil {
		t.Fatalf("revoke survived rollback: %v", err)
	}
}
