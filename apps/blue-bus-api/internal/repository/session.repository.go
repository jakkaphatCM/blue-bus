package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models/composeModel"
)

// SessionRepository reads and writes login sessions. A session is active when
// revoked_at IS NULL, expires_at > now and absolute_expires_at > now.
type SessionRepository interface {
	Create(ctx context.Context, s *models.Session) error
	// FindAuthContext loads an active session and its user by the session's
	// public ID in one query. Missing or inactive returns ErrNotFound.
	FindAuthContext(ctx context.Context, sessionPublicID string, now time.Time) (*composeModel.AuthContext, error)
	// FindActiveByRefreshHash is FindAuthContext matched on refresh_token_hash.
	FindActiveByRefreshHash(ctx context.Context, hash []byte, now time.Time) (*composeModel.AuthContext, error)
	// Rotate swaps oldHash for newHash only if oldHash is still current and the
	// session is not revoked (compare-and-swap). It reports whether it won. A
	// win keeps oldHash as the previous token, rotated at now.
	Rotate(ctx context.Context, sessionID uint, oldHash, newHash []byte, newExpiresAt, now time.Time) (bool, error)
	// RevokeReused revokes the unrevoked session whose previous token is
	// previousHash, if it was rotated out before rotatedBefore, in one
	// statement. It returns that session, or nil when none matched.
	RevokeReused(ctx context.Context, previousHash []byte, rotatedBefore, now time.Time) (*models.Session, error)
	// Revoke is idempotent: an already revoked session keeps its revoked_at.
	Revoke(ctx context.Context, sessionID uint, now time.Time) error
	RevokeAllForUser(ctx context.Context, userID uint, now time.Time) error
	// RevokeAllForUserExcept revokes every active session of the user except
	// keepSessionID (the caller's own, kept signed in after a password change).
	RevokeAllForUserExcept(ctx context.Context, userID, keepSessionID uint, now time.Time) error
}
