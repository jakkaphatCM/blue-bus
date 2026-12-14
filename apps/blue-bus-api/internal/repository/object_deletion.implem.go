package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// gormExpr is a raw SQL expression for an Updates map value.
func gormExpr(sql string) any { return gorm.Expr(sql) }

type objectDeletionRepository struct {
	db *repo.DB
}

// NewObjectDeletionRepository returns a transaction-aware ObjectDeletionRepository.
func NewObjectDeletionRepository(db *repo.DB) ObjectDeletionRepository {
	return &objectDeletionRepository{db: db}
}

func (r *objectDeletionRepository) Enqueue(ctx context.Context, keys []string, at time.Time) error {
	for _, k := range keys {
		err := r.db.Conn(ctx).Exec(`
INSERT INTO object_deletions (object_key, next_at) VALUES (?, ?)
ON CONFLICT (object_key) DO UPDATE
SET next_at = LEAST(object_deletions.next_at, EXCLUDED.next_at), attempts = 0, leased_until = NULL`, k, at).Error
		if err != nil {
			return mapErr(err)
		}
	}
	return nil
}

func (r *objectDeletionRepository) Guard(ctx context.Context, key string, at time.Time) (bool, error) {
	res := r.db.Conn(ctx).Exec(
		`INSERT INTO object_deletions (object_key, next_at) VALUES (?, ?) ON CONFLICT (object_key) DO NOTHING`,
		key, at)
	if res.Error != nil {
		return false, mapErr(res.Error)
	}
	return res.RowsAffected == 1, nil
}

func (r *objectDeletionRepository) Cancel(ctx context.Context, key string) error {
	return mapErr(r.db.Conn(ctx).Exec(`DELETE FROM object_deletions WHERE object_key = ?`, key).Error)
}

func (r *objectDeletionRepository) CancelGuard(ctx context.Context, key string, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Exec(
		`DELETE FROM object_deletions WHERE object_key = ? AND next_at = ?`, key, at).Error)
}

func (r *objectDeletionRepository) DueNow(ctx context.Context, key string, now time.Time) error {
	return mapErr(r.db.Conn(ctx).Exec(`UPDATE object_deletions SET next_at = ? WHERE object_key = ?`, now, key).Error)
}

func (r *objectDeletionRepository) ClaimDue(ctx context.Context, now time.Time, lease time.Duration, batch int) ([]models.ObjectDeletion, error) {
	var out []models.ObjectDeletion
	err := r.db.Conn(ctx).Raw(`
UPDATE object_deletions
SET leased_until = ?, attempts = attempts + 1
WHERE id IN (
  SELECT id FROM object_deletions
  WHERE next_at <= ? AND (leased_until IS NULL OR leased_until <= ?)
  ORDER BY next_at, id
  LIMIT ?
  FOR UPDATE SKIP LOCKED
)
RETURNING *`, now.Add(lease), now, now, batch).Scan(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *objectDeletionRepository) Done(ctx context.Context, id uint, leasedUntil time.Time) error {
	return mapErr(r.db.Conn(ctx).Exec(
		`DELETE FROM object_deletions WHERE id = ? AND leased_until = ?`, id, leasedUntil).Error)
}

func (r *objectDeletionRepository) Retry(ctx context.Context, id uint, leasedUntil, next time.Time) error {
	return mapErr(r.db.Conn(ctx).Exec(
		`UPDATE object_deletions SET next_at = ?, leased_until = NULL WHERE id = ? AND leased_until = ?`,
		next, id, leasedUntil).Error)
}
