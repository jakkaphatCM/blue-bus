package usecase

import (
	"context"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

const staffEmail = "staff@example.com"

func seedStaff(e *authEnv, status enums.UserStatus) *models.User {
	return e.seedUser("Staff", staffEmail, goodPassword, enums.RoleStaff, status, "")
}

func TestSetPasswordByAdmin(t *testing.T) {
	e := newAuthEnv(t)
	u := seedStaff(e, enums.UserStatusActive)
	ctx := context.Background()

	// An open session, an unused reset token and a login block (5 failures).
	if _, err := login(e, staffEmail, goodPassword, enums.AppBackoffice); err != nil {
		t.Fatalf("Login: %v", err)
	}
	requestReset(t, e, staffEmail)
	oldToken := lastToken(t, e, 1)
	for i := 0; i < 5; i++ {
		_, err := login(e, staffEmail, "wrong-password", enums.AppBackoffice)
		requireErrIs(t, err, apperror.ErrInvalidCredentials)
	}

	// A short password is refused on field password and changes nothing.
	err := e.uc.SetPasswordByAdmin(ctx, u.ID, "short")
	ae := asAppError(t, err)
	if len(ae.Fields) != 1 || ae.Fields[0].Field != "password" {
		t.Fatalf("fields = %+v, want one on password", ae.Fields)
	}
	for _, s := range e.sessions.forUser(u.ID) {
		if s.RevokedAt != nil {
			t.Fatal("a refused password must not revoke sessions")
		}
	}

	if err := e.uc.SetPasswordByAdmin(ctx, u.ID, "brand-new-secret"); err != nil {
		t.Fatalf("SetPasswordByAdmin: %v", err)
	}
	for _, s := range e.sessions.forUser(u.ID) {
		if s.RevokedAt == nil {
			t.Error("session must be revoked")
		}
	}
	requireErrIs(t, e.uc.ResetPassword(ctx, oldToken, "another-secret-1"), apperror.ErrResetTokenInvalid)

	// The new password logs in (so the block was cleared); then the old one fails.
	if _, err := login(e, staffEmail, "brand-new-secret", enums.AppBackoffice); err != nil {
		t.Fatalf("login with new password: %v", err)
	}
	_, err = login(e, staffEmail, goodPassword, enums.AppBackoffice)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
}

func TestSetPasswordByAdmin_UnknownUser(t *testing.T) {
	e := newAuthEnv(t)
	requireErrIs(t, e.uc.SetPasswordByAdmin(context.Background(), 999, "brand-new-secret"), apperror.ErrStaffNotFound)
}

func TestSetActive_DeactivateRevokesAndRefuses(t *testing.T) {
	e := newAuthEnv(t)
	u := seedStaff(e, enums.UserStatusActive)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if _, err := login(e, staffEmail, goodPassword, enums.AppBackoffice); err != nil {
			t.Fatalf("Login: %v", err)
		}
	}
	if n := len(e.sessions.forUser(u.ID)); n != 2 {
		t.Fatalf("sessions = %d, want 2", n)
	}

	if err := e.uc.SetActive(ctx, u.ID, false); err != nil {
		t.Fatalf("SetActive(false): %v", err)
	}
	for _, s := range e.sessions.forUser(u.ID) {
		if s.RevokedAt == nil {
			t.Error("every session must be revoked")
		}
	}
	_, err := login(e, staffEmail, goodPassword, enums.AppBackoffice)
	requireErrIs(t, err, apperror.ErrAccountDisabled)

	if err := e.uc.SetActive(ctx, u.ID, false); err != nil {
		t.Fatalf("second SetActive(false): %v", err)
	}
	if got := e.users.get(u.ID).Status; got != enums.UserStatusInactive {
		t.Errorf("status = %q, want inactive", got)
	}
}

func TestSetActive_ActivateRestoresPassword(t *testing.T) {
	e := newAuthEnv(t)
	u := seedStaff(e, enums.UserStatusInactive)

	if err := e.uc.SetActive(context.Background(), u.ID, true); err != nil {
		t.Fatalf("SetActive(true): %v", err)
	}
	if _, err := login(e, staffEmail, goodPassword, enums.AppBackoffice); err != nil {
		t.Fatalf("Login after activation: %v", err)
	}
}

func TestSetActive_UnknownUser(t *testing.T) {
	e := newAuthEnv(t)
	requireErrIs(t, e.uc.SetActive(context.Background(), 999, false), apperror.ErrStaffNotFound)
}

func TestSetActive_LocksUserFirst(t *testing.T) {
	e := newAuthEnv(t)
	u := seedStaff(e, enums.UserStatusActive)
	var order []string
	e.users.onLockForUpdate = func(*models.User) { order = append(order, "lock") }
	e.sessions.onRevokeAll = func() {
		order = append(order, "revoke")
		if !e.tx.inTx() {
			t.Error("revoke must run inside the transaction")
		}
	}

	if err := e.uc.SetActive(context.Background(), u.ID, false); err != nil {
		t.Fatalf("SetActive: %v", err)
	}
	if len(order) != 2 || order[0] != "lock" || order[1] != "revoke" {
		t.Errorf("order = %v, want [lock revoke]", order)
	}
}
