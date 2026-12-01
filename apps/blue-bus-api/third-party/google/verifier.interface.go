// Package google verifies Google ID tokens.
package google

import (
	"context"
	"errors"
)

// ErrUnavailable marks a Verify failure that is not a verdict on the token:
// Google's signing certificates could not be fetched (network, bad status).
var ErrUnavailable = errors.New("google: id token verifier unavailable")

// Identity is the verified subset of a Google ID token.
type Identity struct {
	Sub           string
	Email         string
	Name          string
	EmailVerified bool
}

// Verifier validates a Google ID token.
type Verifier interface {
	Verify(ctx context.Context, idToken string) (*Identity, error)
}
