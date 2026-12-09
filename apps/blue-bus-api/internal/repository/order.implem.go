package repository

import (
	"context"
	"time"

	"gorm.io/gorm/clause"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type orderRepository struct {
	db *repo.DB
}

// NewOrderRepository returns a transaction-aware OrderRepository.
func NewOrderRepository(db *repo.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, o *models.Order) error {
	return mapErr(r.db.Conn(ctx).Create(o).Error)
}

func (r *orderRepository) first(ctx context.Context, lock bool, query string, args ...any) (*models.Order, error) {
	var o models.Order
	q := r.db.Conn(ctx)
	if lock {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := q.Where(query, args...).First(&o).Error; err != nil {
		return nil, mapErr(err)
	}
	return &o, nil
}

func (r *orderRepository) FindByID(ctx context.Context, id uint) (*models.Order, error) {
	return r.first(ctx, false, "id = ?", id)
}

func (r *orderRepository) ListByIDs(ctx context.Context, ids []uint) ([]models.Order, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var out []models.Order
	if err := r.db.Conn(ctx).Where("id IN ?", ids).Order("id").Find(&out).Error; err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *orderRepository) FindByIDForUpdate(ctx context.Context, id uint) (*models.Order, error) {
	return r.first(ctx, true, "id = ?", id)
}

func (r *orderRepository) FindByHoldID(ctx context.Context, holdID uint) (*models.Order, error) {
	return r.first(ctx, false, "hold_id = ?", holdID)
}

func (r *orderRepository) FindOwnedByPublicID(ctx context.Context, publicID string, userID uint) (*models.Order, error) {
	return r.first(ctx, false, "public_id = ? AND user_id = ?", publicID, userID)
}

func (r *orderRepository) FindPendingByUser(ctx context.Context, userID uint) (*models.Order, error) {
	return r.first(ctx, false, "user_id = ? AND status = ?", userID, enums.OrderStatusPendingPayment)
}

func (r *orderRepository) FindLivePendingByUser(ctx context.Context, userID uint, now time.Time) (*models.Order, error) {
	return r.first(ctx, false, "user_id = ? AND status = ? AND expires_at > ?", userID, enums.OrderStatusPendingPayment, now)
}

func (r *orderRepository) ListDue(ctx context.Context, now time.Time, limit int) ([]models.Order, error) {
	var out []models.Order
	err := r.db.Conn(ctx).
		Where("status = ? AND expires_at <= ?", enums.OrderStatusPendingPayment, now).
		Order("expires_at, id").Limit(limit).Find(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *orderRepository) SetStatus(ctx context.Context, id uint, s enums.OrderStatus) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Order{}).Where("id = ?", id).Update("status", s).Error)
}

func (r *orderRepository) MarkPaid(ctx context.Context, id uint, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Order{}).Where("id = ?", id).
		Updates(map[string]any{"status": enums.OrderStatusPaid, "paid_at": at}).Error)
}

func (r *orderRepository) MarkCancelled(ctx context.Context, id uint, reason enums.CancellationReason, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Order{}).Where("id = ?", id).
		Updates(map[string]any{
			"status":              enums.OrderStatusCancelled,
			"cancellation_reason": reason,
			"cancelled_at":        at,
		}).Error)
}
