package apperror_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
)

func TestAppError_IsMatchesWrappedSentinel(t *testing.T) {
	if !errors.Is(fmt.Errorf("x: %w", apperror.ErrEmailTaken), apperror.ErrEmailTaken) {
		t.Fatal("wrapped sentinel should match")
	}
	if errors.Is(apperror.ErrEmailTaken, apperror.ErrForbidden) {
		t.Fatal("different codes must not match")
	}
}

func TestAppError_IsMatchesCopyByCode(t *testing.T) {
	cp := apperror.New(409, "EMAIL_TAKEN")
	if !errors.Is(cp, apperror.ErrEmailTaken) {
		t.Fatal("same code should match")
	}
}

func TestInternal_DoesNotMutateSentinelsAndWraps(t *testing.T) {
	cause := errors.New("db")
	e := apperror.Internal(cause)
	if e.Status != 500 || e.Code != "INTERNAL_SERVER_ERROR" || !errors.Is(e, cause) {
		t.Fatalf("bad internal: %+v", e)
	}
}

func TestFieldHelpers(t *testing.T) {
	f := apperror.TooShort("password", 8)
	if f.Field != "password" || f.Code != "TOO_SHORT" || f.Params["min"] != 8 {
		t.Fatalf("%+v", f)
	}
	v := apperror.Validation(apperror.Required("name"))
	if v.Status != 400 || v.Code != "VALIDATION_FAILED" || len(v.Fields) != 1 {
		t.Fatalf("%+v", v)
	}
	if apperror.TooLong("n", 5).Params["max"] != 5 || apperror.InvalidEmail("e").Code != "INVALID_EMAIL" || apperror.InvalidValue("e").Code != "INVALID_VALUE" {
		t.Fatal("helpers")
	}
}
