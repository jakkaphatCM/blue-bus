//go:build integration

package repository_test

import (
	"bytes"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/securetoken"
)

func newResetToken(t *testing.T, db *repo.DB, userID uint, seed string, expiresAt time.Time) *models.PasswordResetToken {
	t.Helper()
	tok := &models.PasswordResetToken{
		PublicID:  id.New(),
		UserID:    userID,
		TokenHash: securetoken.Hash(seed),
		ExpiresAt: expiresAt,
	}
	if err := repository.NewPasswordResetRepository(db).Create(t.Context(), tok); err != nil {
		t.Fatalf("create reset token: %v", err)
	}
	return tok
}

func TestResetRepo_Create_SetsCreatedAt(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "rc@example.com")
	tok := newResetToken(t, db, u.ID, "rc", fixedNow.Add(time.Hour))
	if tok.ID == 0 || tok.CreatedAt.IsZero() {
		t.Fatalf("token = %+v", tok)
	}
	var createdAt time.Time
	if err := db.Conn(ctx).Raw("SELECT created_at FROM password_reset_tokens WHERE id = ?", tok.ID).Scan(&createdAt).Error; err != nil {
		t.Fatal(err)
	}
	if createdAt.Year() < 2000 {
		t.Fatalf("stored created_at looks zero: %v", createdAt)
	}
}

func TestResetRepo_Consume_IsSingleUse(t *testing.T) {
	db, ctx := setup(t)
	resets := repository.NewPasswordResetRepository(db)
	u := newUser(t, db, "single@example.com")
	tok := newResetToken(t, db, u.ID, "single", fixedNow.Add(time.Hour))

	got, err := resets.Consume(ctx, securetoken.Hash("single"), fixedNow)
	if err != nil {
		t.Fatalf("first consume: %v", err)
	}
	if got.ID != tok.ID || got.UserID != u.ID || got.PublicID != tok.PublicID || !bytes.Equal(got.TokenHash, tok.TokenHash) {
		t.Fatalf("consumed = %+v, want %+v", got, tok)
	}
	if got.UsedAt == nil || !got.UsedAt.Equal(fixedNow) {
		t.Fatalf("used_at = %v, want %v", got.UsedAt, fixedNow)
	}

	again, err := resets.Consume(ctx, securetoken.Hash("single"), fixedNow)
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("second consume err = %v, want ErrNotFound", err)
	}
	if again != nil {
		t.Fatalf("second consume returned %+v", again)
	}
}

func TestResetRepo_Consume_ConcurrentOnlyOneWins(t *testing.T) {
	db, ctx := setup(t)
	resets := repository.NewPasswordResetRepository(db)
	u := newUser(t, db, "race@example.com")
	newResetToken(t, db, u.ID, "race", fixedNow.Add(time.Hour))
	hash := securetoken.Hash("race")

	const n = 10
	var (
		wg    sync.WaitGroup
		start = make(chan struct{})
		errs  = make([]error, n)
	)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = resets.Consume(ctx, hash, fixedNow)
		}()
	}
	close(start)
	wg.Wait()

	wins := 0
	for i, err := range errs {
		switch {
		case err == nil:
			wins++
		case errors.Is(err, repository.ErrNotFound):
		default:
			t.Fatalf("goroutine %d: unexpected error %v", i, err)
		}
	}
	if wins != 1 {
		t.Fatalf("wins = %d, want exactly 1", wins)
	}
}

func TestResetRepo_Consume_RejectsExpired(t *testing.T) {
	db, ctx := setup(t)
	resets := repository.NewPasswordResetRepository(db)
	u := newUser(t, db, "expired@example.com")
	newResetToken(t, db, u.ID, "expired", fixedNow)
	newResetToken(t, db, u.ID, "past", fixedNow.Add(-time.Minute))

	for _, seed := range []string{"expired", "past"} {
		if _, err := resets.Consume(ctx, securetoken.Hash(seed), fixedNow); !errors.Is(err, repository.ErrNotFound) {
			t.Fatalf("%s: err = %v, want ErrNotFound", seed, err)
		}
	}
	if _, err := resets.Consume(ctx, securetoken.Hash("unknown"), fixedNow); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("unknown: err = %v, want ErrNotFound", err)
	}
}

func TestResetRepo_InvalidateUnused_KillsOlderTokens(t *testing.T) {
	db, ctx := setup(t)
	resets := repository.NewPasswordResetRepository(db)
	u := newUser(t, db, "inv@example.com")
	other := newUser(t, db, "inv-other@example.com")
	newResetToken(t, db, u.ID, "old-1", fixedNow.Add(time.Hour))
	newResetToken(t, db, u.ID, "old-2", fixedNow.Add(time.Hour))
	newResetToken(t, db, other.ID, "other", fixedNow.Add(time.Hour))

	if err := resets.InvalidateUnused(ctx, u.ID, fixedNow); err != nil {
		t.Fatal(err)
	}
	newResetToken(t, db, u.ID, "fresh", fixedNow.Add(time.Hour))

	for _, seed := range []string{"old-1", "old-2"} {
		if _, err := resets.Consume(ctx, securetoken.Hash(seed), fixedNow); !errors.Is(err, repository.ErrNotFound) {
			t.Fatalf("%s: err = %v, want ErrNotFound", seed, err)
		}
	}
	if _, err := resets.Consume(ctx, securetoken.Hash("fresh"), fixedNow); err != nil {
		t.Fatalf("fresh token: %v", err)
	}
	if _, err := resets.Consume(ctx, securetoken.Hash("other"), fixedNow); err != nil {
		t.Fatalf("other user's token was invalidated: %v", err)
	}
}

func TestResetRepo_LatestUnusedCreatedAt(t *testing.T) {
	db, ctx := setup(t)
	resets := repository.NewPasswordResetRepository(db)
	u := newUser(t, db, "latest@example.com")

	got, err := resets.LatestUnusedCreatedAt(ctx, u.ID, fixedNow)
	if err != nil || got != nil {
		t.Fatalf("no tokens: (%v, %v), want (nil, nil)", got, err)
	}

	insert := func(seed string, createdAt, expiresAt time.Time, usedAt *time.Time) {
		t.Helper()
		tok := &models.PasswordResetToken{
			PublicID: id.New(), UserID: u.ID, TokenHash: securetoken.Hash(seed),
			ExpiresAt: expiresAt, UsedAt: usedAt, CreatedAt: createdAt,
		}
		if err := resets.Create(ctx, tok); err != nil {
			t.Fatal(err)
		}
	}
	older := fixedNow.Add(-50 * time.Second)
	newest := fixedNow.Add(-10 * time.Second)
	insert("older", older, fixedNow.Add(time.Hour), nil)
	insert("used-newer", fixedNow.Add(-5*time.Second), fixedNow.Add(time.Hour), ptr(fixedNow))
	insert("expired-newer", fixedNow.Add(-time.Second), fixedNow, nil)
	insert("newest", newest, fixedNow.Add(time.Hour), nil)

	got, err = resets.LatestUnusedCreatedAt(ctx, u.ID, fixedNow)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || !got.Equal(newest) {
		t.Fatalf("latest = %v, want %v", got, newest)
	}

	if err := resets.InvalidateUnused(ctx, u.ID, fixedNow); err != nil {
		t.Fatal(err)
	}
	got, err = resets.LatestUnusedCreatedAt(ctx, u.ID, fixedNow)
	if err != nil || got != nil {
		t.Fatalf("after invalidate: (%v, %v), want (nil, nil)", got, err)
	}
}

func TestResetRepo_FindUsable_ReadsWithoutConsuming(t *testing.T) {
	db, ctx := setup(t)
	resets := repository.NewPasswordResetRepository(db)
	u := newUser(t, db, "usable@example.com")
	tok := newResetToken(t, db, u.ID, "usable", fixedNow.Add(time.Hour))
	newResetToken(t, db, u.ID, "expired", fixedNow.Add(-time.Second))

	got, err := resets.FindUsable(ctx, securetoken.Hash("usable"), fixedNow)
	if err != nil {
		t.Fatalf("FindUsable: %v", err)
	}
	if got.ID != tok.ID || got.UserID != u.ID || got.UsedAt != nil {
		t.Fatalf("found %+v, want unused %+v", got, tok)
	}
	if _, err := resets.Consume(ctx, securetoken.Hash("usable"), fixedNow); err != nil {
		t.Fatalf("FindUsable must not consume: %v", err)
	}

	for _, seed := range []string{"usable", "expired", "unknown"} {
		if _, err := resets.FindUsable(ctx, securetoken.Hash(seed), fixedNow); !errors.Is(err, repository.ErrNotFound) {
			t.Errorf("FindUsable(%s) err = %v, want ErrNotFound", seed, err)
		}
	}
}
