package usecase

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/textproto"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

const newPassword = "brand-new-secret"

func requestReset(t *testing.T, e *authEnv, email string) {
	t.Helper()
	if err := e.uc.RequestPasswordReset(context.Background(), email); err != nil {
		t.Fatalf("RequestPasswordReset(%q) = %v, want nil", email, err)
	}
	e.waitAsync()
}

func resetPassword(e *authEnv, token, plain string) error {
	return e.uc.ResetPassword(context.Background(), token, plain)
}

// tokenFromLink extracts the token query parameter of a reset link.
func tokenFromLink(t *testing.T, link string) string {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatalf("parse link %q: %v", link, err)
	}
	tok := u.Query().Get("token")
	if tok == "" {
		t.Fatalf("link %q has no token", link)
	}
	return tok
}

// lastToken returns the token of the newest mail and checks there are want mails.
func lastToken(t *testing.T, e *authEnv, want int) string {
	t.Helper()
	mails := e.mailer.mails()
	if len(mails) != want {
		t.Fatalf("mails = %d, want %d", len(mails), want)
	}
	return tokenFromLink(t, mails[len(mails)-1].Link)
}

// --- RequestPasswordReset ---------------------------------------------------

func TestRequestReset_UnknownEmailSendsNothingAndReturnsNil(t *testing.T) {
	e := newAuthEnv(t)

	requestReset(t, e, "nobody@example.com")

	if n := len(e.mailer.mails()); n != 0 {
		t.Errorf("mails = %d, want 0", n)
	}
	if n := len(e.resets.all()); n != 0 {
		t.Errorf("tokens = %d, want 0", n)
	}
}

func TestRequestReset_CustomerGetsClientLink(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("Somchai", "cust@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")

	requestReset(t, e, "  Cust@Example.com ")

	mails := e.mailer.mails()
	if len(mails) != 1 {
		t.Fatalf("mails = %d, want 1", len(mails))
	}
	m := mails[0]
	if !strings.HasPrefix(m.Link, "http://localhost:3000/reset-password?token=") {
		t.Errorf("link = %q, want the client reset page", m.Link)
	}
	if m.To != "cust@example.com" || m.Name != "Somchai" {
		t.Errorf("mail to %q name %q", m.To, m.Name)
	}

	tokens := e.resets.all()
	if len(tokens) != 1 {
		t.Fatalf("tokens = %d, want 1", len(tokens))
	}
	tok := tokens[0]
	if tok.UserID != u.ID || tok.UsedAt != nil || len(tok.PublicID) != 26 {
		t.Errorf("token = %+v", tok)
	}
	if !tok.CreatedAt.Equal(testNow) || !tok.ExpiresAt.Equal(testNow.Add(30*time.Minute)) {
		t.Errorf("created %v expires %v, want app clock %v and +30m", tok.CreatedAt, tok.ExpiresAt, testNow)
	}
	if strings.Contains(m.Link, string(tok.TokenHash)) || len(tokenFromLink(t, m.Link)) != 43 {
		t.Errorf("link must carry the 43-char plain token, not the hash: %q", m.Link)
	}
}

func TestRequestReset_StaffGetsBackofficeLink(t *testing.T) {
	for _, role := range []enums.Role{enums.RoleStaff, enums.RoleAdmin} {
		t.Run(string(role), func(t *testing.T) {
			e := newAuthEnv(t)
			e.seedUser("Staff", "s@example.com", goodPassword, role, enums.UserStatusActive, "")

			requestReset(t, e, "s@example.com")

			mails := e.mailer.mails()
			if len(mails) != 1 || !strings.HasPrefix(mails[0].Link, "http://localhost:3001/reset-password?token=") {
				t.Fatalf("mails = %+v, want one backoffice link", mails)
			}
		})
	}
}

func TestRequestReset_WithinCooldownSendsNothing(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")

	requestReset(t, e, "c@example.com")
	first := lastToken(t, e, 1)

	e.now = testNow.Add(30 * time.Second)
	requestReset(t, e, "c@example.com")
	if n := len(e.mailer.mails()); n != 1 {
		t.Fatalf("mails after 30s = %d, want 1 (cooldown)", n)
	}
	if n := len(e.resets.all()); n != 1 {
		t.Fatalf("tokens after 30s = %d, want 1", n)
	}

	e.now = testNow.Add(61 * time.Second)
	requestReset(t, e, "c@example.com")
	second := lastToken(t, e, 2)
	if second == first {
		t.Fatal("second mail reused the first token")
	}

	requireErrIs(t, resetPassword(e, first, newPassword), apperror.ErrResetTokenInvalid)
	if err := resetPassword(e, second, newPassword); err != nil {
		t.Fatalf("newest token: %v", err)
	}
}

func TestRequestReset_InactiveUserSendsNothing(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusInactive, "")

	requestReset(t, e, "c@example.com")

	if n := len(e.mailer.mails()); n != 0 {
		t.Errorf("mails = %d, want 0", n)
	}
	if n := len(e.resets.all()); n != 0 {
		t.Errorf("tokens = %d, want 0", n)
	}
}

func TestRequestReset_MailFailureStillReturnsNil(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	e.mailer.err = errors.New("smtp down")

	requestReset(t, e, "c@example.com")

	if n := len(e.resets.all()); n != 1 {
		t.Fatalf("tokens = %d, want 1 (committed before the mail)", n)
	}
	entries := e.logs.All()
	if len(entries) != 1 {
		t.Fatalf("log entries = %d, want 1: %+v", len(entries), entries)
	}
	fields := entries[0].ContextMap()
	if fields["user"] != u.PublicID {
		t.Errorf("log user = %v, want public ID %s", fields["user"], u.PublicID)
	}
	for k, v := range fields {
		s, _ := v.(string)
		if strings.Contains(s, "token=") || strings.Contains(s, "reset-password") {
			t.Errorf("log field %s leaks the link: %q", k, s)
		}
	}
	if _, ok := fields["email"]; ok {
		t.Error("log must identify the user by public ID only")
	}
}

// SMTP servers echo the recipient in their replies ("550 <a@b.c>: user
// unknown"), so the raw error text must not reach the log.
func TestRequestReset_MailFailureLogDoesNotEchoRecipient(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	e.mailer.err = errors.New("550 5.1.1 <c@example.com>: Recipient address rejected")

	requestReset(t, e, "c@example.com")

	entries := e.logs.All()
	if len(entries) != 1 {
		t.Fatalf("log entries = %d, want 1: %+v", len(entries), entries)
	}
	if strings.Contains(entries[0].Message, "c@example.com") {
		t.Errorf("log message echoes the recipient: %q", entries[0].Message)
	}
	fields := entries[0].ContextMap()
	if fields["user"] != u.PublicID {
		t.Errorf("log user = %v, want public ID %s", fields["user"], u.PublicID)
	}
	for k, v := range fields {
		if strings.Contains(fmt.Sprint(v), "c@example.com") {
			t.Errorf("log field %s echoes the recipient: %v", k, v)
		}
	}
}

func TestRequestReset_MailIsSentAfterCommit(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	sends := 0
	e.mailer.onSend = func(context.Context) {
		sends++
		if e.tx.inTx() {
			t.Error("mail sent while the transaction was open")
		}
	}

	requestReset(t, e, "c@example.com")

	if sends != 1 {
		t.Fatalf("sends = %d, want 1", sends)
	}
	if e.tx.calls != 1 {
		t.Errorf("InTx calls = %d, want 1 (invalidate and create together)", e.tx.calls)
	}
}

func TestRequestReset_NameWithLineBreaksStillGetsMail(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("Som\r\nchai\nJ", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")

	requestReset(t, e, "c@example.com")

	mails := e.mailer.mails()
	if len(mails) != 1 {
		t.Fatalf("mails = %d, want 1: a stored name must not block reset mail", len(mails))
	}
	if strings.ContainsAny(mails[0].Name, "\r\n") || !strings.HasPrefix(mails[0].Name, "Som") {
		t.Errorf("name = %q, want line breaks replaced", mails[0].Name)
	}
}

func TestRequestReset_CancelledContextReturnsError(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := e.uc.RequestPasswordReset(ctx, "c@example.com")
	e.waitAsync()
	requireErrIs(t, err, context.Canceled)
	if n := len(e.mailer.mails()); n != 0 {
		t.Errorf("mails = %d, want 0", n)
	}
}

func TestRequestReset_RepositoryFailureStillReturnsNil(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	e.resets.err = errors.New("db down")

	requestReset(t, e, "c@example.com")

	if n := len(e.mailer.mails()); n != 0 {
		t.Errorf("mails = %d, want 0", n)
	}
	if n := e.logs.Len(); n != 1 {
		t.Errorf("log entries = %d, want 1", n)
	}
}

// --- ResetPassword ----------------------------------------------------------

func TestResetPassword_SetsPasswordAndEndsAllSessions(t *testing.T) {
	e := newAuthEnv(t)
	first := signedInCustomer(t, e, "c@example.com")
	second, err := login(e, "c@example.com", goodPassword, enums.AppClient)
	if err != nil {
		t.Fatal(err)
	}
	requestReset(t, e, "c@example.com")
	token := lastToken(t, e, 1)
	txBefore, locksBefore := e.tx.calls, e.users.lockCalls

	if err := resetPassword(e, token, newPassword); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}

	for _, old := range []*AuthResult{first, second} {
		_, err := e.uc.Authenticate(context.Background(), sessionIDOf(t, old))
		requireErrIs(t, err, apperror.ErrUnauthorized)
		_, err = refresh(e, old.RefreshToken)
		requireErrIs(t, err, apperror.ErrRefreshTokenInvalid)
	}
	_, err = login(e, "c@example.com", goodPassword, enums.AppClient)
	requireErrIs(t, err, apperror.ErrInvalidCredentials)
	res, err := login(e, "c@example.com", newPassword, enums.AppClient)
	if err != nil {
		t.Fatalf("login with new password: %v", err)
	}
	requireWorkingSession(t, e, res)

	if e.tx.calls != txBefore+2 { // the reset, then the new login
		t.Errorf("InTx calls = %d, want %d (reset in one tx)", e.tx.calls, txBefore+2)
	}
	if e.users.lockCalls < locksBefore+1 {
		t.Error("ResetPassword must lock the user row")
	}
}

func TestResetPassword_TokenIsSingleUse(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	requestReset(t, e, "c@example.com")
	token := lastToken(t, e, 1)

	if err := resetPassword(e, token, newPassword); err != nil {
		t.Fatalf("first use: %v", err)
	}
	requireErrIs(t, resetPassword(e, token, "another-password"), apperror.ErrResetTokenInvalid)

	if _, err := login(e, "c@example.com", newPassword, enums.AppClient); err != nil {
		t.Errorf("replay must not change the password: %v", err)
	}
}

func TestResetPassword_ExpiredAfter30Minutes(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	requestReset(t, e, "c@example.com")
	token := lastToken(t, e, 1)

	e.now = testNow.Add(30*time.Minute + time.Second)
	requireErrIs(t, resetPassword(e, token, newPassword), apperror.ErrResetTokenInvalid)

	if _, err := login(e, "c@example.com", goodPassword, enums.AppClient); err != nil {
		t.Errorf("old password must still work: %v", err)
	}
}

func TestResetPassword_UnknownTokenIsInvalid(t *testing.T) {
	e := newAuthEnv(t)

	requireErrIs(t, resetPassword(e, "not-a-real-token", newPassword), apperror.ErrResetTokenInvalid)
	requireErrIs(t, resetPassword(e, "", newPassword), apperror.ErrResetTokenInvalid)
}

func TestResetPassword_GoogleOnlyUserCanSetFirstPassword(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("G", "g@example.com", "", enums.RoleCustomer, enums.UserStatusActive, "google-sub-1")
	requestReset(t, e, "g@example.com")
	token := lastToken(t, e, 1)

	if err := resetPassword(e, token, newPassword); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}

	if _, err := login(e, "g@example.com", newPassword, enums.AppClient); err != nil {
		t.Fatalf("login with first password: %v", err)
	}
	stored := e.users.get(u.ID)
	if stored.GoogleSub == nil || *stored.GoogleSub != "google-sub-1" {
		t.Errorf("google sub = %v, reset must keep the Google link", stored.GoogleSub)
	}
}

func TestResetPassword_InactiveUserIsInvalid(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	requestReset(t, e, "c@example.com")
	token := lastToken(t, e, 1)
	e.users.onLockForUpdate = func(stored *models.User) { stored.Status = enums.UserStatusInactive }

	requireErrIs(t, resetPassword(e, token, newPassword), apperror.ErrResetTokenInvalid)

	stored := e.users.get(u.ID)
	if stored.PasswordHash == nil {
		t.Fatal("password hash cleared")
	}
	e.users.onLockForUpdate = nil
	_ = e.users.update(u.ID, func(s *models.User) error { s.Status = enums.UserStatusActive; return nil })
	if _, err := login(e, "c@example.com", goodPassword, enums.AppClient); err != nil {
		t.Errorf("password must be unchanged: %v", err)
	}
}

func TestResetPassword_ShortPasswordIsValidationError(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	requestReset(t, e, "c@example.com")
	token := lastToken(t, e, 1)
	txBefore := e.tx.calls

	err := resetPassword(e, token, "short")
	ae := asAppError(t, err)
	if ae.Code != "VALIDATION_FAILED" {
		t.Fatalf("code = %q, want VALIDATION_FAILED", ae.Code)
	}
	if want := []apperror.FieldError{apperror.TooShort("password", 8)}; !reflect.DeepEqual(ae.Fields, want) {
		t.Errorf("fields = %+v, want %+v", ae.Fields, want)
	}
	if e.tx.calls != txBefore {
		t.Error("validation must run before the transaction")
	}
	if tokens := e.resets.all(); len(tokens) != 1 || tokens[0].UsedAt != nil {
		t.Fatalf("token must stay unused: %+v", tokens)
	}
	if err := resetPassword(e, token, newPassword); err != nil {
		t.Errorf("token must still work after a validation error: %v", err)
	}
}

// Every flow that touches a user's tokens or sessions locks the user row
// first (Login, RequestPasswordReset, ResetPassword). ResetPassword must not
// consume the token before it holds the user lock, or it can deadlock with a
// RequestPasswordReset that holds the user and invalidates the same token.
func TestResetPassword_LocksUserBeforeConsumingToken(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	requestReset(t, e, "c@example.com")
	token := lastToken(t, e, 1)
	var usedAtLock *time.Time
	locks := 0
	e.users.onLockForUpdate = func(*models.User) {
		locks++
		usedAtLock = e.resets.all()[0].UsedAt
	}

	if err := resetPassword(e, token, newPassword); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}
	if locks != 1 {
		t.Fatalf("user locks = %d, want 1", locks)
	}
	if usedAtLock != nil {
		t.Error("token was consumed before the user row was locked")
	}
	if e.resets.all()[0].UsedAt == nil {
		t.Error("token not consumed")
	}
}

// A concurrent reset with the same token that wins while this one waits for
// the user lock leaves nothing to consume.
func TestResetPassword_TokenConsumedWhileWaitingForLockIsInvalid(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	requestReset(t, e, "c@example.com")
	token := lastToken(t, e, 1)
	before := *e.users.get(u.ID).PasswordHash
	e.users.onLockForUpdate = func(*models.User) {
		if _, err := e.resets.Consume(context.Background(), e.resets.all()[0].TokenHash, e.now); err != nil {
			t.Errorf("concurrent consume: %v", err)
		}
	}

	requireErrIs(t, resetPassword(e, token, newPassword), apperror.ErrResetTokenInvalid)
	if got := e.users.get(u.ID).PasswordHash; got == nil || *got != before {
		t.Error("password changed by a reset whose token was already used")
	}
}

// --- Asynchronous reset mail (AUTH-05 timing) -------------------------------

// The mail is sent in the background so an existing account does not answer
// slower than an unknown email, and a hanging SMTP server cannot hold the
// request.
func TestRequestReset_ReturnsBeforeMailIsSent(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	release := make(chan struct{})
	e.mailer.onSend = func(context.Context) { <-release }

	returned := make(chan error, 1)
	go func() { returned <- e.uc.RequestPasswordReset(context.Background(), "c@example.com") }()
	select {
	case err := <-returned:
		if err != nil {
			t.Fatalf("RequestPasswordReset = %v", err)
		}
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("RequestPasswordReset waited for the mail to be sent")
	}
	if n := len(e.mailer.mails()); n != 0 {
		t.Fatalf("mails before release = %d, want 0", n)
	}

	close(release)
	e.waitAsync()
	if n := len(e.mailer.mails()); n != 1 {
		t.Fatalf("mails = %d, want 1", n)
	}
}

// A client that disconnects after the commit must still get its mail: the
// token exists and the cooldown would block a retry for a minute.
func TestRequestReset_MailIgnoresRequestCancellation(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e.mailer.onSend = func(context.Context) { cancel() } // the request ends before the send

	if err := e.uc.RequestPasswordReset(ctx, "c@example.com"); err != nil {
		t.Fatalf("RequestPasswordReset = %v", err)
	}
	e.waitAsync()

	if n := len(e.mailer.mails()); n != 1 {
		t.Fatalf("mails = %d, want 1 after the request context was cancelled", n)
	}
}

func TestRequestReset_MailHasTimeout(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	var deadline time.Time
	var hasDeadline bool
	e.mailer.onSend = func(ctx context.Context) { deadline, hasDeadline = ctx.Deadline() }

	before := time.Now()
	requestReset(t, e, "c@example.com")

	if !hasDeadline {
		t.Fatal("mail context has no deadline")
	}
	if deadline.Before(before) || deadline.After(time.Now().Add(resetMailTimeout)) {
		t.Errorf("deadline %v not within %v of the send", deadline, resetMailTimeout)
	}
}

// --- Clock read after waiting for the user lock -----------------------------

func TestRequestReset_UsesTimeAfterLockWait(t *testing.T) {
	e := newAuthEnv(t)
	e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	waited := testNow.Add(5 * time.Second)
	e.users.onLockForUpdate = func(*models.User) { e.now = waited }

	requestReset(t, e, "c@example.com")

	tokens := e.resets.all()
	if len(tokens) != 1 {
		t.Fatalf("tokens = %d, want 1", len(tokens))
	}
	if !tokens[0].CreatedAt.Equal(waited) || !tokens[0].ExpiresAt.Equal(waited.Add(30*time.Minute)) {
		t.Errorf("created %v expires %v, want times after the lock wait (%v)", tokens[0].CreatedAt, tokens[0].ExpiresAt, waited)
	}
}

func TestResetPassword_UsesTimeAfterLockWait(t *testing.T) {
	e := newAuthEnv(t)
	old := signedInCustomer(t, e, "c@example.com")
	requestReset(t, e, "c@example.com")
	token := lastToken(t, e, 1)
	waited := testNow.Add(10 * time.Minute)
	e.users.onLockForUpdate = func(*models.User) { e.now = waited }

	if err := resetPassword(e, token, newPassword); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}

	if used := e.resets.all()[0].UsedAt; used == nil || !used.Equal(waited) {
		t.Errorf("used_at = %v, want %v", used, waited)
	}
	for _, s := range e.sessions.forUser(old.User.ID) {
		if s.RevokedAt == nil || !s.RevokedAt.Equal(waited) {
			t.Errorf("session %s revoked_at = %v, want %v", s.PublicID, s.RevokedAt, waited)
		}
	}
}

func TestResetPassword_TokenExpiredWhileWaitingForLockIsInvalid(t *testing.T) {
	e := newAuthEnv(t)
	u := e.seedUser("C", "c@example.com", goodPassword, enums.RoleCustomer, enums.UserStatusActive, "")
	requestReset(t, e, "c@example.com")
	token := lastToken(t, e, 1)
	before := *e.users.get(u.ID).PasswordHash
	e.users.onLockForUpdate = func(*models.User) { e.now = testNow.Add(30*time.Minute + time.Second) }

	requireErrIs(t, resetPassword(e, token, newPassword), apperror.ErrResetTokenInvalid)
	if got := e.users.get(u.ID).PasswordHash; got == nil || *got != before {
		t.Error("password changed with a token that expired during the lock wait")
	}
}

func TestMailFailureReason(t *testing.T) {
	cases := map[string]error{
		"timeout":        fmt.Errorf("send reset mail: %w", context.DeadlineExceeded),
		"canceled":       context.Canceled,
		"smtp reply 550": fmt.Errorf("send reset mail: %w", &textproto.Error{Code: 550, Msg: "<c@example.com> unknown"}),
		"network":        &net.OpError{Op: "dial", Err: errors.New("connection refused")},
		"other":          errors.New("mailer: invalid recipient c@example.com"),
	}
	for want, err := range cases {
		if got := mailFailureReason(err); got != want {
			t.Errorf("mailFailureReason(%v) = %q, want %q", err, got, want)
		}
	}
}
