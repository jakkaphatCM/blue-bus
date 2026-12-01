package google

import (
	"errors"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"google.golang.org/api/idtoken"
)

func TestIdentityFromPayload_RejectsWrongIssuer(t *testing.T) {
	p := &idtoken.Payload{Issuer: "https://evil.example", Subject: "1", Claims: map[string]any{"email": "a@b.com"}}
	_, err := identityFromPayload(p)
	if !errors.Is(err, apperror.ErrGoogleTokenInvalid) {
		t.Fatalf("want ErrGoogleTokenInvalid, got %v", err)
	}
}

func TestIdentityFromPayload_ReadsClaims(t *testing.T) {
	for _, iss := range []string{"accounts.google.com", "https://accounts.google.com"} {
		for _, ev := range []any{true, "true"} {
			p := &idtoken.Payload{Issuer: iss, Subject: "sub1", Claims: map[string]any{"email": "a@b.com", "email_verified": ev, "name": "Som"}}
			id, err := identityFromPayload(p)
			if err != nil {
				t.Fatal(err)
			}
			if id.Sub != "sub1" || id.Email != "a@b.com" || id.Name != "Som" || !id.EmailVerified {
				t.Errorf("bad identity %+v", id)
			}
		}
	}
	p := &idtoken.Payload{Issuer: "accounts.google.com", Subject: "s", Claims: map[string]any{"email": "a@b.com"}}
	id, err := identityFromPayload(p)
	if err != nil || id.EmailVerified || id.Name != "" {
		t.Errorf("optional claims: %+v %v", id, err)
	}
}

func TestIdentityFromPayload_RejectsMissingSubOrEmail(t *testing.T) {
	for _, p := range []*idtoken.Payload{
		{Issuer: "accounts.google.com", Claims: map[string]any{"email": "a@b.com"}},
		{Issuer: "accounts.google.com", Subject: "s", Claims: map[string]any{}},
	} {
		if _, err := identityFromPayload(p); !errors.Is(err, apperror.ErrGoogleTokenInvalid) {
			t.Errorf("want invalid, got %v", err)
		}
	}
}
