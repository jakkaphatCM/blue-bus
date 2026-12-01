//go:build integration

package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

var fixedNow = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func ptr[T any](v T) *T { return &v }

func setup(t *testing.T) (*repo.DB, context.Context) {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)
	return db, t.Context()
}

func newUser(t *testing.T, db *repo.DB, email string) *models.User {
	t.Helper()
	u := &models.User{
		PublicID:     id.New(),
		Name:         "Test User",
		Email:        email,
		PasswordHash: ptr("$argon2id$v=19$m=65536,t=3,p=2$c2FsdA$aGFzaA"),
		Role:         enums.RoleCustomer,
		Status:       enums.UserStatusActive,
	}
	if err := repository.NewUserRepository(db).Create(t.Context(), u); err != nil {
		t.Fatalf("create user %s: %v", email, err)
	}
	return u
}

func TestUserRepo_CreateDuplicateEmail_ReturnsErrEmailTaken(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)
	first := newUser(t, db, "dup@example.com")
	if first.ID == 0 {
		t.Fatal("Create did not set ID")
	}

	err := users.Create(ctx, &models.User{
		PublicID: id.New(),
		Name:     "Other",
		Email:    "dup@example.com",
		Role:     enums.RoleCustomer,
		Status:   enums.UserStatusActive,
	})
	if !errors.Is(err, repository.ErrEmailTaken) {
		t.Fatalf("err = %v, want ErrEmailTaken", err)
	}
}

func TestUserRepo_CreateDuplicateGoogleSub_ReturnsErrGoogleSubTaken(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)
	mk := func(email string) *models.User {
		return &models.User{
			PublicID:  id.New(),
			Name:      "G",
			Email:     email,
			GoogleSub: ptr("google-sub-1"),
			Role:      enums.RoleCustomer,
			Status:    enums.UserStatusActive,
		}
	}
	if err := users.Create(ctx, mk("a@example.com")); err != nil {
		t.Fatal(err)
	}
	if err := users.Create(ctx, mk("b@example.com")); !errors.Is(err, repository.ErrGoogleSubTaken) {
		t.Fatalf("err = %v, want ErrGoogleSubTaken", err)
	}
}

func TestUserRepo_FindByEmail_NotFound(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)

	u, err := users.FindByEmail(ctx, "missing@example.com")
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if u != nil {
		t.Fatalf("user = %+v, want nil", u)
	}

	if _, err := users.FindByID(ctx, 999); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("FindByID err = %v, want ErrNotFound", err)
	}
	if _, err := users.FindByGoogleSub(ctx, "nope"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("FindByGoogleSub err = %v, want ErrNotFound", err)
	}
}

func TestUserRepo_FindByEmail_Found(t *testing.T) {
	db, ctx := setup(t)
	want := newUser(t, db, "found@example.com")

	got, err := repository.NewUserRepository(db).FindByEmail(ctx, "found@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != want.ID || got.PublicID != want.PublicID || got.Role != enums.RoleCustomer {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Fatalf("timestamps not set: %+v", got)
	}
}

func TestUserRepo_SetPasswordHash(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)
	u := newUser(t, db, "pw@example.com")

	if err := users.SetPasswordHash(ctx, u.ID, ptr("new-hash")); err != nil {
		t.Fatal(err)
	}
	got, err := users.FindByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.PasswordHash == nil || *got.PasswordHash != "new-hash" {
		t.Fatalf("password hash = %v, want new-hash", got.PasswordHash)
	}

	if err := users.SetPasswordHash(ctx, 999, ptr("x")); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("missing user err = %v, want ErrNotFound", err)
	}
}

func TestUserRepo_LinkGoogle_ClearsPasswordHash(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)
	u := newUser(t, db, "link@example.com")

	if err := users.LinkGoogle(ctx, u.ID, "google-sub-42"); err != nil {
		t.Fatal(err)
	}

	got, err := users.FindByGoogleSub(ctx, "google-sub-42")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != u.ID {
		t.Fatalf("found user %d, want %d", got.ID, u.ID)
	}
	if got.PasswordHash != nil {
		t.Fatalf("password hash = %q, want NULL", *got.PasswordHash)
	}
	if got.GoogleSub == nil || *got.GoogleSub != "google-sub-42" {
		t.Fatalf("google sub = %v", got.GoogleSub)
	}

	other := newUser(t, db, "other@example.com")
	if err := users.LinkGoogle(ctx, other.ID, "google-sub-42"); !errors.Is(err, repository.ErrGoogleSubTaken) {
		t.Fatalf("relink err = %v, want ErrGoogleSubTaken", err)
	}
	if err := users.LinkGoogle(ctx, 999, "google-sub-99"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("missing user err = %v, want ErrNotFound", err)
	}
}

func TestUserRepo_JoinsTransaction(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)
	rollback := errors.New("rollback")

	err := db.InTx(ctx, func(txCtx context.Context) error {
		if err := users.Create(txCtx, &models.User{
			PublicID: id.New(), Name: "Tx", Email: "tx@example.com",
			Role: enums.RoleCustomer, Status: enums.UserStatusActive,
		}); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("InTx err = %v", err)
	}
	if _, err := users.FindByEmail(ctx, "tx@example.com"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("user survived rollback: err = %v", err)
	}
}
