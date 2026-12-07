package repository

import (
	"context"
	"time"

	"gorm.io/gorm/clause"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type holdRepository struct {
	db *repo.DB
}

// NewHoldRepository returns a transaction-aware HoldRepository.
func NewHoldRepository(db *repo.DB) HoldRepository {
	return &holdRepository{db: db}
}

func (r *holdRepository) Create(ctx context.Context, h *models.Hold) error {
	return mapErr(r.db.Conn(ctx).Create(h).Error)
}

func (r *holdRepository) FindActiveByUserForUpdate(ctx context.Context, userID uint) (*models.Hold, error) {
	var h models.Hold
	err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ? AND status = ?", userID, enums.HoldStatusActive).First(&h).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &h, nil
}

func (r *holdRepository) FindOwnedByPublicIDForUpdate(ctx context.Context, publicID string, userID uint) (*models.Hold, error) {
	var h models.Hold
	err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("public_id = ? AND user_id = ?", publicID, userID).First(&h).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &h, nil
}

func (r *holdRepository) FindLiveByUser(ctx context.Context, userID uint, now time.Time) (*models.Hold, error) {
	var h models.Hold
	err := r.db.Conn(ctx).
		Where("user_id = ? AND status = ? AND expires_at > ?", userID, enums.HoldStatusActive, now).First(&h).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &h, nil
}

func (r *holdRepository) ListDue(ctx context.Context, now time.Time, limit int) ([]models.Hold, error) {
	var out []models.Hold
	err := r.db.Conn(ctx).
		Where("status = ? AND expires_at <= ?", enums.HoldStatusActive, now).
		Order("expires_at, id").Limit(limit).Find(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *holdRepository) FindByIDForUpdate(ctx context.Context, id uint) (*models.Hold, error) {
	var h models.Hold
	err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&h).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &h, nil
}

func (r *holdRepository) SetStatus(ctx context.Context, holdID uint, s enums.HoldStatus) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Hold{}).Where("id = ?", holdID).Update("status", s).Error)
}

func (r *holdRepository) LiveByTrip(ctx context.Context, tripID uint, now time.Time) ([]models.Hold, error) {
	var out []models.Hold
	err := r.db.Conn(ctx).
		Where(`holds.status = ? AND holds.id IN (SELECT hold_id FROM trip_seats
			WHERE trip_id = ? AND hold_id IS NOT NULL AND held_until > ?)`, enums.HoldStatusActive, tripID, now).
		Order("holds.id").Find(&out).Error
	return out, mapErr(err)
}
