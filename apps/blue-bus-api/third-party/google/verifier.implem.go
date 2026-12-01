package google

import (
	"context"
	"fmt"

	"google.golang.org/api/idtoken"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
)

type idTokenVerifier struct {
	clientID string
}

// NewIDTokenVerifier validates tokens with audience GOOGLE_CLIENT_ID.
func NewIDTokenVerifier(cfg *config.Config) Verifier {
	return &idTokenVerifier{clientID: cfg.GoogleClientID}
}

func (v *idTokenVerifier) Verify(ctx context.Context, token string) (*Identity, error) {
	p, err := idtoken.Validate(ctx, token, v.clientID)
	if err != nil {
		return nil, fmt.Errorf("validate google id token: %v: %w", err, apperror.ErrGoogleTokenInvalid)
	}
	return identityFromPayload(p)
}

func invalid(reason string) error {
	return fmt.Errorf("google id token: %s: %w", reason, apperror.ErrGoogleTokenInvalid)
}

func identityFromPayload(p *idtoken.Payload) (*Identity, error) {
	if p.Issuer != "accounts.google.com" && p.Issuer != "https://accounts.google.com" {
		return nil, invalid("unexpected issuer")
	}
	email, _ := p.Claims["email"].(string)
	if p.Subject == "" || email == "" {
		return nil, invalid("missing sub or email")
	}
	name, _ := p.Claims["name"].(string)
	verified := false
	switch ev := p.Claims["email_verified"].(type) {
	case bool:
		verified = ev
	case string:
		verified = ev == "true"
	}
	return &Identity{Sub: p.Subject, Email: email, Name: name, EmailVerified: verified}, nil
}
