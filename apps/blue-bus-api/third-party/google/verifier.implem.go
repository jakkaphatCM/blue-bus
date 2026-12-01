package google

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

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
		return nil, classifyValidateError(err)
	}
	return identityFromPayload(p)
}

// classifyValidateError wraps an idtoken.Validate error as ErrUnavailable
// when Google's certificates could not be fetched, and as
// ErrGoogleTokenInvalid otherwise (a verdict on the token). Neither message
// contains the token.
func classifyValidateError(err error) error {
	var urlErr *url.Error
	var netErr net.Error
	msg := err.Error()
	if errors.As(err, &urlErr) || errors.As(err, &netErr) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		strings.Contains(msg, "unable to retrieve cert") || strings.Contains(msg, "cert response is nil") {
		return fmt.Errorf("fetch google certs: %v: %w", err, ErrUnavailable)
	}
	return fmt.Errorf("validate google id token: %v: %w", err, apperror.ErrGoogleTokenInvalid)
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
