// Package google verifies Google ID tokens.
package google

import "context"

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
