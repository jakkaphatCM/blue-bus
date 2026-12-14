package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// ObjectDeletionRepository is the queue of stored objects to delete. Calls
// join the caller's transaction through ctx.
type ObjectDeletionRepository interface {
	// Enqueue upserts rows, keeping the earlier next_at on conflict.
	Enqueue(ctx context.Context, keys []string, at time.Time) error
	// Guard inserts a row for key, doing nothing when one exists; inserted
	// reports whether this call wrote the row.
	Guard(ctx context.Context, key string, at time.Time) (inserted bool, err error)
	// Cancel deletes the row for key; no row is fine.
	Cancel(ctx context.Context, key string) error
	// CancelGuard deletes the row for key only while it is still the guard
	// Guard wrote (next_at = at); a row an Enqueue merged into since is kept.
	CancelGuard(ctx context.Context, key string, at time.Time) error
	// DueNow sets next_at = now for key.
	DueNow(ctx context.Context, key string, now time.Time) error
	// ClaimDue leases up to batch due rows (FOR UPDATE SKIP LOCKED) and
	// counts the attempt.
	ClaimDue(ctx context.Context, now time.Time, lease time.Duration, maxAttempts, batch int) ([]models.ObjectDeletion, error)
	Done(ctx context.Context, id uint) error
	// Retry sets next_at = next and clears the lease.
	Retry(ctx context.Context, id uint, next time.Time) error
}
