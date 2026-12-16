package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func profileEnv(t *testing.T) (*authEnv, *Principal) {
	t.Helper()
	e := newAuthEnv(t)
	u := e.seedUser("Old", "p@example.com", "", enums.RoleCustomer, enums.UserStatusActive, "")
	return e, &Principal{User: *u}
}

func wantProfileFields(t *testing.T, err error, want ...apperror.FieldError) {
	t.Helper()
	var ae *apperror.AppError
	if !errors.As(err, &ae) || ae.Code != "VALIDATION_FAILED" {
		t.Fatalf("want validation error, got %v", err)
	}
	if len(ae.Fields) != len(want) {
		t.Fatalf("fields = %+v, want %+v", ae.Fields, want)
	}
	for i, w := range want {
		if ae.Fields[i].Field != w.Field || ae.Fields[i].Code != w.Code {
			t.Fatalf("fields = %+v, want %+v", ae.Fields, want)
		}
	}
}

func TestUpdateProfile_Saves(t *testing.T) {
	e, p := profileEnv(t)
	u, err := e.uc.UpdateProfile(context.Background(), p, UpdateProfileInput{Name: " New Name ", Phone: "0812345678", Language: "en"})
	if err != nil {
		t.Fatal(err)
	}
	if u.Name != "New Name" || u.Phone == nil || *u.Phone != "0812345678" || u.Language == nil || *u.Language != "en" {
		t.Fatalf("user = %+v", u)
	}
	if e.tx.calls == 0 {
		t.Fatal("expected a transaction")
	}
}

func TestUpdateProfile_NormalizesPhone(t *testing.T) {
	e, p := profileEnv(t)
	u, err := e.uc.UpdateProfile(context.Background(), p, UpdateProfileInput{Name: "A", Phone: "081-234 5678", Language: "th"})
	if err != nil {
		t.Fatal(err)
	}
	if u.Phone == nil || *u.Phone != "0812345678" {
		t.Fatalf("phone = %v", u.Phone)
	}
}

func TestUpdateProfile_EmptyPhoneClears(t *testing.T) {
	e, p := profileEnv(t)
	phone := "0812345678"
	p.User.Phone = &phone
	u, err := e.uc.UpdateProfile(context.Background(), p, UpdateProfileInput{Name: "A", Phone: "  ", Language: "th"})
	if err != nil {
		t.Fatal(err)
	}
	if u.Phone != nil {
		t.Fatalf("phone = %v, want nil", *u.Phone)
	}
}

func TestUpdateProfile_InvalidPhone(t *testing.T) {
	e, p := profileEnv(t)
	_, err := e.uc.UpdateProfile(context.Background(), p, UpdateProfileInput{Name: "A", Phone: "12345", Language: "th"})
	wantProfileFields(t, err, apperror.FieldError{Field: "phone", Code: "INVALID_PHONE"})
}

func TestUpdateProfile_BlankNameRequired(t *testing.T) {
	e, p := profileEnv(t)
	_, err := e.uc.UpdateProfile(context.Background(), p, UpdateProfileInput{Name: "   ", Language: "th"})
	wantProfileFields(t, err, apperror.FieldError{Field: "name", Code: "REQUIRED"})
}

func TestUpdateProfile_TooLongName(t *testing.T) {
	e, p := profileEnv(t)
	_, err := e.uc.UpdateProfile(context.Background(), p, UpdateProfileInput{Name: strings.Repeat("ก", 101), Language: "th"})
	wantProfileFields(t, err, apperror.FieldError{Field: "name", Code: "TOO_LONG"})
}

func TestUpdateProfile_BadLanguage(t *testing.T) {
	for _, lang := range []string{"fr", ""} {
		e, p := profileEnv(t)
		_, err := e.uc.UpdateProfile(context.Background(), p, UpdateProfileInput{Name: "A", Language: lang})
		wantProfileFields(t, err, apperror.FieldError{Field: "language", Code: "INVALID_VALUE"})
	}
}

func TestUpdateProfile_ReportsAllFields(t *testing.T) {
	e, p := profileEnv(t)
	_, err := e.uc.UpdateProfile(context.Background(), p, UpdateProfileInput{Name: " ", Phone: "1", Language: "xx"})
	wantProfileFields(t, err,
		apperror.FieldError{Field: "name", Code: "REQUIRED"},
		apperror.FieldError{Field: "phone", Code: "INVALID_PHONE"},
		apperror.FieldError{Field: "language", Code: "INVALID_VALUE"},
	)
	if e.tx.calls != 0 {
		t.Fatal("validation failure must not open a transaction")
	}
}

func TestUpdateProfile_UnknownUserIsUnauthorized(t *testing.T) {
	e, _ := profileEnv(t)
	_, err := e.uc.UpdateProfile(context.Background(), &Principal{User: models.User{ID: 9999}}, UpdateProfileInput{Name: "A", Language: "th"})
	var ae *apperror.AppError
	if !errors.As(err, &ae) || ae.Code != "UNAUTHORIZED" {
		t.Fatalf("err = %v", err)
	}
}

func TestUpdateProfile_DeactivatedWhileWaitingRefused(t *testing.T) {
	e, p := profileEnv(t)
	e.users.onLockForUpdate = func(stored *models.User) { stored.Status = enums.UserStatusInactive }
	_, err := e.uc.UpdateProfile(context.Background(), p, UpdateProfileInput{Name: "New", Phone: "", Language: "en"})
	if !errors.Is(err, apperror.ErrUnauthorized) {
		t.Fatalf("err = %v, want UNAUTHORIZED", err)
	}
	if got := e.users.get(p.User.ID); got.Name != "Old" {
		t.Fatalf("profile written: %+v", got)
	}
}

func TestSetLanguage_Valid(t *testing.T) {
	e, p := profileEnv(t)
	u, err := e.uc.SetLanguage(context.Background(), p, "en")
	if err != nil {
		t.Fatal(err)
	}
	if u.Language == nil || *u.Language != "en" || u.Name != "Old" {
		t.Fatalf("user = %+v", u)
	}
	if got := e.users.get(p.User.ID); got.Language == nil || *got.Language != "en" {
		t.Fatalf("stored = %+v", got)
	}
}

func TestSetLanguage_Empty(t *testing.T) {
	e, p := profileEnv(t)
	_, err := e.uc.SetLanguage(context.Background(), p, "")
	wantProfileFields(t, err, apperror.FieldError{Field: "language", Code: "REQUIRED"})
}

func TestSetLanguage_Unknown(t *testing.T) {
	e, p := profileEnv(t)
	_, err := e.uc.SetLanguage(context.Background(), p, "fr")
	wantProfileFields(t, err, apperror.FieldError{Field: "language", Code: "INVALID_VALUE"})
	if e.tx.calls != 0 {
		t.Fatal("validation failure must not open a transaction")
	}
}

func TestSetLanguage_Inactive(t *testing.T) {
	e, p := profileEnv(t)
	e.users.onLockForUpdate = func(stored *models.User) { stored.Status = enums.UserStatusInactive }
	_, err := e.uc.SetLanguage(context.Background(), p, "en")
	if !errors.Is(err, apperror.ErrUnauthorized) {
		t.Fatalf("err = %v, want UNAUTHORIZED", err)
	}
	if got := e.users.get(p.User.ID); got.Language != nil && *got.Language == "en" {
		t.Fatalf("language written: %+v", got)
	}
}
