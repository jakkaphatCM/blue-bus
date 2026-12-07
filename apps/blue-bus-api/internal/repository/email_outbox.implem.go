package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

type emailOutboxRepository struct {
	db *repo.DB
}

// NewEmailOutboxRepository returns a transaction-aware EmailOutboxRepository.
func NewEmailOutboxRepository(db *repo.DB) EmailOutboxRepository {
	return &emailOutboxRepository{db: db}
}

func (r *emailOutboxRepository) Enqueue(ctx context.Context, rows []models.EmailOutbox) error {
	if len(rows) == 0 {
		return nil
	}
	for i := range rows {
		if rows[i].PublicID == "" {
			rows[i].PublicID = id.New()
		}
	}
	return mapErr(r.db.Conn(ctx).Create(&rows).Error)
}

func (r *emailOutboxRepository) ClaimDue(ctx context.Context, now time.Time, lease time.Duration, maxAttempts, limit int) ([]models.EmailOutbox, error) {
	var out []models.EmailOutbox
	err := r.db.Conn(ctx).Raw(`
UPDATE email_outbox
SET next_at = ?, attempts = attempts + 1
WHERE id IN (
  SELECT id FROM email_outbox
  WHERE delivered_at IS NULL AND next_at <= ? AND attempts < ?
  ORDER BY next_at, id
  LIMIT ?
  FOR UPDATE SKIP LOCKED
)
RETURNING *`, now.Add(lease), now, maxAttempts, limit).Scan(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *emailOutboxRepository) MarkDelivered(ctx context.Context, id uint, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.EmailOutbox{}).Where("id = ?", id).
		Updates(map[string]any{"delivered_at": at, "last_error": nil}).Error)
}

func (r *emailOutboxRepository) MarkFailed(ctx context.Context, id uint, errText string, nextAt time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.EmailOutbox{}).Where("id = ?", id).
		Updates(map[string]any{"last_error": errText, "next_at": nextAt}).Error)
}
