package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// PasswordResetRepository reads and writes password reset tokens. A token is
// usable when used_at IS NULL and expires_at > now.
type PasswordResetRepository interface {
	Create(ctx context.Context, t *models.PasswordResetToken) error
	// LatestUnusedCreatedAt returns created_at of the user's newest usable
	// token, or nil when there is none.
	LatestUnusedCreatedAt(ctx context.Context, userID uint, now time.Time) (*time.Time, error)
	// InvalidateUnused marks every unused token of the user as used.
	InvalidateUnused(ctx context.Context, userID uint, now time.Time) error
	// FindUsable returns the usable token with this hash without changing it,
	// or ErrNotFound. ResetPassword uses it to learn which user to lock
	// before it consumes the token.
	FindUsable(ctx context.Context, hash []byte, now time.Time) (*models.PasswordResetToken, error)
	// Consume atomically marks a usable token as used and returns it. Only one
	// caller can consume a token; the rest get ErrNotFound.
	Consume(ctx context.Context, hash []byte, now time.Time) (*models.PasswordResetToken, error)
}
