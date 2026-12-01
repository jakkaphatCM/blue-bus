package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

type passwordResetRepository struct {
	db     *repo.DB
	tokens *repo.Repository[models.PasswordResetToken]
}

// NewPasswordResetRepository returns a transaction-aware PasswordResetRepository.
func NewPasswordResetRepository(db *repo.DB) PasswordResetRepository {
	return &passwordResetRepository{db: db, tokens: repo.New[models.PasswordResetToken](db)}
}

func (r *passwordResetRepository) Create(ctx context.Context, t *models.PasswordResetToken) error {
	return mapErr(r.tokens.Create(ctx, t))
}

func (r *passwordResetRepository) LatestUnusedCreatedAt(ctx context.Context, userID uint, now time.Time) (*time.Time, error) {
	var createdAt []time.Time
	err := r.db.Conn(ctx).Raw(
		`SELECT created_at FROM password_reset_tokens
		 WHERE user_id = ? AND used_at IS NULL AND expires_at > ?
		 ORDER BY created_at DESC LIMIT 1`,
		userID, now,
	).Scan(&createdAt).Error
	if err != nil {
		return nil, mapErr(err)
	}
	if len(createdAt) == 0 {
		return nil, nil
	}
	return &createdAt[0], nil
}

func (r *passwordResetRepository) InvalidateUnused(ctx context.Context, userID uint, now time.Time) error {
	return mapErr(r.db.Conn(ctx).Exec(
		`UPDATE password_reset_tokens SET used_at = ? WHERE user_id = ? AND used_at IS NULL`, now, userID,
	).Error)
}

func (r *passwordResetRepository) FindUsable(ctx context.Context, hash []byte, now time.Time) (*models.PasswordResetToken, error) {
	t, err := r.tokens.First(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("token_hash = ? AND used_at IS NULL AND expires_at > ?", hash, now)
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return t, nil
}

func (r *passwordResetRepository) Consume(ctx context.Context, hash []byte, now time.Time) (*models.PasswordResetToken, error) {
	var tokens []models.PasswordResetToken
	err := r.db.Conn(ctx).Raw(
		`UPDATE password_reset_tokens SET used_at = ?
		 WHERE token_hash = ? AND used_at IS NULL AND expires_at > ?
		 RETURNING *`,
		now, hash, now,
	).Scan(&tokens).Error
	if err != nil {
		return nil, mapErr(err)
	}
	if len(tokens) == 0 {
		return nil, ErrNotFound
	}
	return &tokens[0], nil
}
