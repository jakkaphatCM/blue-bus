package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// ObjectDeletionRepository is the queue of stored objects to delete. Calls
// join the caller's transaction through ctx.
type ObjectDeletionRepository interface {
	// Enqueue upserts rows, keeping the earlier next_at on conflict. A
	// merged row is reset (attempts 0, no lease), so a worker holding an
	// older claim on it cannot drop it (see Done).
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
	// counts the attempt. There is no attempt cap: a row is never abandoned.
	ClaimDue(ctx context.Context, now time.Time, lease time.Duration, batch int) ([]models.ObjectDeletion, error)
	// Done deletes the row only while it still holds the claim's lease
	// (leased_until = leasedUntil): a row re-enqueued since survives and is
	// claimed again.
	Done(ctx context.Context, id uint, leasedUntil time.Time) error
	// Retry sets next_at = next and clears the lease, only while the row
	// still holds the claim's lease; otherwise it does nothing.
	Retry(ctx context.Context, id uint, leasedUntil, next time.Time) error
}
