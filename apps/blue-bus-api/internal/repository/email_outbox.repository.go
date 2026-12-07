package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// EmailOutboxRepository stores emails to deliver later. Enqueue joins the
// transaction in ctx, so a row exists only if the change that caused it
// committed.
type EmailOutboxRepository interface {
	// Enqueue inserts rows, filling PublicID and NextAt (now) when empty.
	Enqueue(ctx context.Context, rows []models.EmailOutbox) error
	// ClaimDue leases up to limit undelivered rows with next_at <= now and
	// attempts < maxAttempts: it bumps attempts and moves next_at to
	// now+lease, skipping rows another claimer holds. The returned rows carry
	// the bumped attempts.
	ClaimDue(ctx context.Context, now time.Time, lease time.Duration, maxAttempts, limit int) ([]models.EmailOutbox, error)
	MarkDelivered(ctx context.Context, id uint, at time.Time) error
	// MarkFailed records the error and schedules the next try at nextAt.
	MarkFailed(ctx context.Context, id uint, errText string, nextAt time.Time) error
}
