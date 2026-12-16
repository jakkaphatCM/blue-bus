//go:build integration

package repository_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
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
	if err := users.LinkGoogle(ctx, 999, "google-sub-99"); !errors.Is(err, repository.ErrLinkRefused) {
		t.Fatalf("missing user err = %v, want ErrLinkRefused", err)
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

func TestUserRepo_FindByIDForUpdate_NotFound(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)

	err := db.InTx(ctx, func(txCtx context.Context) error {
		_, err := users.FindByIDForUpdate(txCtx, 999)
		return err
	})
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

// TestUserRepo_FindByIDForUpdate_BlocksUntilHolderCommits pins the row lock
// that serializes password login with Google linking and password reset: a
// second locker waits for the first transaction and then reads its write.
func TestUserRepo_FindByIDForUpdate_BlocksUntilHolderCommits(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)
	u := newUser(t, db, "lock@example.com")

	locked := make(chan struct{})
	release := make(chan struct{})
	holderDone := make(chan error, 1)
	go func() {
		holderDone <- db.InTx(ctx, func(txCtx context.Context) error {
			if _, err := users.FindByIDForUpdate(txCtx, u.ID); err != nil {
				close(locked)
				return err
			}
			if err := users.SetPasswordHash(txCtx, u.ID, ptr("changed-by-holder")); err != nil {
				close(locked)
				return err
			}
			close(locked)
			<-release
			return nil
		})
	}()
	<-locked

	type result struct {
		user *models.User
		err  error
	}
	waiterDone := make(chan result, 1)
	go func() {
		var got *models.User
		err := db.InTx(ctx, func(txCtx context.Context) error {
			var err error
			got, err = users.FindByIDForUpdate(txCtx, u.ID)
			return err
		})
		waiterDone <- result{got, err}
	}()

	select {
	case r := <-waiterDone:
		close(release)
		t.Fatalf("second FindByIDForUpdate returned while the row was locked: %+v", r)
	case <-time.After(200 * time.Millisecond):
	}

	close(release)
	if err := <-holderDone; err != nil {
		t.Fatalf("holder tx: %v", err)
	}
	select {
	case r := <-waiterDone:
		if r.err != nil {
			t.Fatalf("waiter: %v", r.err)
		}
		if r.user.PasswordHash == nil || *r.user.PasswordHash != "changed-by-holder" {
			t.Fatalf("waiter read hash %v, want the holder's committed write", r.user.PasswordHash)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("second FindByIDForUpdate did not return after the holder committed")
	}
}

func TestUserRepo_LinkGoogle_RefusesWhenGuardFails(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)

	tests := []struct {
		name string
		prep func(t *testing.T, u *models.User)
	}{
		{"already linked", func(t *testing.T, u *models.User) {
			if err := users.LinkGoogle(ctx, u.ID, "first-sub-"+u.Email); err != nil {
				t.Fatal(err)
			}
		}},
		{"staff", func(t *testing.T, u *models.User) {
			mustExec(t, db, "UPDATE users SET role = 'staff', staff_preset = 'checker' WHERE id = ?", u.ID)
		}},
		{"admin", func(t *testing.T, u *models.User) {
			mustExec(t, db, "UPDATE users SET role = 'admin' WHERE id = ?", u.ID)
		}},
		{"inactive", func(t *testing.T, u *models.User) {
			mustExec(t, db, "UPDATE users SET status = 'inactive' WHERE id = ?", u.ID)
		}},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := newUser(t, db, fmt.Sprintf("guard%d@example.com", i))
			tt.prep(t, u)
			before, err := users.FindByID(ctx, u.ID)
			if err != nil {
				t.Fatal(err)
			}

			err = users.LinkGoogle(ctx, u.ID, fmt.Sprintf("new-sub-%d", i))
			if !errors.Is(err, repository.ErrLinkRefused) {
				t.Fatalf("err = %v, want ErrLinkRefused", err)
			}
			after, err := users.FindByID(ctx, u.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(after.GoogleSub, before.GoogleSub) || !reflect.DeepEqual(after.PasswordHash, before.PasswordHash) {
				t.Fatalf("refused link changed the row: before sub=%v hash=%v, after sub=%v hash=%v",
					before.GoogleSub, before.PasswordHash, after.GoogleSub, after.PasswordHash)
			}
		})
	}
}

func mustExec(t *testing.T, db *repo.DB, sql string, args ...any) {
	t.Helper()
	if err := db.Exec(sql, args...).Error; err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func TestUserRepo_CreateStaffDefaultsPreset(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)

	staff := &models.User{PublicID: id.New(), Name: "S", Email: "s@example.com", Role: enums.RoleStaff, Status: enums.UserStatusActive}
	if err := users.Create(ctx, staff); err != nil {
		t.Fatalf("create staff: %v", err)
	}
	got, err := users.FindByID(ctx, staff.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.StaffPreset == nil || *got.StaffPreset != enums.StaffPresetChecker {
		t.Errorf("staff preset = %v, want checker", got.StaffPreset)
	}

	customer := &models.User{
		PublicID: id.New(), Name: "C", Email: "c@example.com", Role: enums.RoleCustomer, Status: enums.UserStatusActive,
		StaffPreset: ptr(enums.StaffPresetSupervisor),
	}
	if err := users.Create(ctx, customer); err != nil {
		t.Fatalf("create customer: %v", err)
	}
	got, err = users.FindByID(ctx, customer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.StaffPreset != nil {
		t.Errorf("customer preset = %v, want nil", *got.StaffPreset)
	}

	err = db.Exec("UPDATE users SET staff_preset = NULL WHERE role = 'staff'").Error
	if err == nil || !strings.Contains(err.Error(), "users_staff_preset_matches_role") {
		t.Errorf("clearing a staff preset: err = %v, want users_staff_preset_matches_role violation", err)
	}
}

func TestUserRepo_UpdateProfile_Persists(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)
	u := newUser(t, db, "profile@example.com")

	if err := users.UpdateProfile(ctx, u.ID, "New", ptr("0812345678"), "en"); err != nil {
		t.Fatal(err)
	}
	got, err := users.FindByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "New" || got.Phone == nil || *got.Phone != "0812345678" || got.Language == nil || *got.Language != "en" {
		t.Fatalf("profile = %q %v %v, want New 0812345678 en", got.Name, got.Phone, got.Language)
	}

	if err := users.UpdateProfile(ctx, u.ID, "New", nil, "th"); err != nil {
		t.Fatal(err)
	}
	got, err = users.FindByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Phone != nil || got.Language == nil || *got.Language != "th" {
		t.Fatalf("phone = %v language = %v, want nil th", got.Phone, got.Language)
	}
}

func TestUserRepo_UpdateProfile_UnknownIsNotFound(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)
	if err := users.UpdateProfile(ctx, 999, "X", nil, "th"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestUserRepo_UpdateLanguage_Persists(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)
	u := newUser(t, db, "lang@example.com")
	if err := users.UpdateProfile(ctx, u.ID, "Keep", ptr("0812345678"), "th"); err != nil {
		t.Fatal(err)
	}
	if err := users.UpdateLanguage(ctx, u.ID, "en"); err != nil {
		t.Fatal(err)
	}
	got, err := users.FindByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Language == nil || *got.Language != "en" || got.Name != "Keep" || got.Phone == nil || *got.Phone != "0812345678" {
		t.Fatalf("user = %q %v %v, want Keep 0812345678 en", got.Name, got.Phone, got.Language)
	}
}

func TestUserRepo_UpdateLanguage_UnknownIsNotFound(t *testing.T) {
	db, ctx := setup(t)
	users := repository.NewUserRepository(db)
	if err := users.UpdateLanguage(ctx, 999, "en"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}
