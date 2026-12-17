package repository

import (
	"context"
	"time"

	"gorm.io/gorm/clause"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type paymentRepository struct {
	db *repo.DB
}

// NewPaymentRepository returns a transaction-aware PaymentRepository.
func NewPaymentRepository(db *repo.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) Create(ctx context.Context, p *models.Payment) error {
	return mapErr(r.db.Conn(ctx).Create(p).Error)
}

func (r *paymentRepository) first(ctx context.Context, lock bool, query string, args ...any) (*models.Payment, error) {
	var p models.Payment
	q := r.db.Conn(ctx)
	if lock {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := q.Where(query, args...).First(&p).Error; err != nil {
		return nil, mapErr(err)
	}
	return &p, nil
}

func (r *paymentRepository) FindByIdempotencyKey(ctx context.Context, userID uint, key string) (*models.Payment, error) {
	return r.first(ctx, false, "user_id = ? AND idempotency_key = ?", userID, key)
}

func (r *paymentRepository) FindByPublicID(ctx context.Context, publicID string) (*models.Payment, error) {
	return r.first(ctx, false, "public_id = ?", publicID)
}

func (r *paymentRepository) FindByIDForUpdate(ctx context.Context, id uint) (*models.Payment, error) {
	return r.first(ctx, true, "id = ?", id)
}

func (r *paymentRepository) FindByID(ctx context.Context, id uint) (*models.Payment, error) {
	return r.first(ctx, false, "id = ?", id)
}

func (r *paymentRepository) ResolveFailed(ctx context.Context, id uint, reason *enums.PaymentFailureReason, code *string, at time.Time) error {
	set := map[string]any{"status": enums.PaymentStatusFailed, "resolved_at": at}
	if reason != nil {
		set["failure_reason"] = *reason
	}
	if code != nil {
		set["gateway_failure_code"] = *code
	}
	return mapErr(r.db.Conn(ctx).Model(&models.Payment{}).Where("id = ?", id).Updates(set).Error)
}

func (r *paymentRepository) SetCharge(ctx context.Context, id uint, chargeID, authorizeURI string, nextAt time.Time) error {
	var uri *string
	if authorizeURI != "" {
		uri = &authorizeURI
	}
	return mapErr(r.db.Conn(ctx).Model(&models.Payment{}).Where("id = ?", id).
		Updates(map[string]any{"gateway_charge_id": chargeID, "authorize_uri": uri, "callback_next_at": nextAt}).Error)
}

func (r *paymentRepository) AdoptCharge(ctx context.Context, id uint, chargeID string, nextAt time.Time) (bool, error) {
	res := r.db.Conn(ctx).Model(&models.Payment{}).Where("id = ? AND gateway_charge_id IS NULL", id).
		Updates(map[string]any{"gateway_charge_id": chargeID, "callback_next_at": nextAt})
	if res.Error != nil {
		return false, mapErr(res.Error)
	}
	return res.RowsAffected == 1, nil
}

func (r *paymentRepository) Resolve(ctx context.Context, id uint, s enums.PaymentStatus, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Payment{}).Where("id = ?", id).
		Updates(map[string]any{"status": s, "resolved_at": at}).Error)
}

func (r *paymentRepository) ClaimDueCallbacks(ctx context.Context, gateway enums.PaymentGateway, now time.Time, lease time.Duration, maxAttempts, limit int) ([]models.Payment, error) {
	var out []models.Payment
	err := r.db.Conn(ctx).Raw(`
UPDATE payments
SET callback_next_at = ?, callback_attempts = callback_attempts + 1
WHERE id IN (
  SELECT id FROM payments
  WHERE gateway = ? AND status = 'pending' AND callback_delivered_at IS NULL AND callback_next_at <= ?
    AND (? = 0 OR callback_attempts < ?)
  ORDER BY callback_next_at, id
  LIMIT ?
  FOR UPDATE SKIP LOCKED
)
RETURNING *`, now.Add(lease), gateway, now, maxAttempts, maxAttempts, limit).Scan(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *paymentRepository) Reschedule(ctx context.Context, id uint, next time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Payment{}).Where("id = ?", id).
		Update("callback_next_at", next).Error)
}

func (r *paymentRepository) FindPendingByOrder(ctx context.Context, orderID uint) (*models.Payment, error) {
	return r.first(ctx, false, "order_id = ? AND status = ?", orderID, enums.PaymentStatusPending)
}

func (r *paymentRepository) FindSucceededByOrderForUpdate(ctx context.Context, orderID uint) (*models.Payment, error) {
	return r.first(ctx, true, "order_id = ? AND status = ?", orderID, enums.PaymentStatusSucceeded)
}

func (r *paymentRepository) ListByOrder(ctx context.Context, orderID uint) ([]models.Payment, error) {
	var out []models.Payment
	err := r.db.Conn(ctx).Where("order_id = ?", orderID).Order("created_at DESC, id DESC").Find(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *paymentRepository) ListByOrders(ctx context.Context, orderIDs []uint) ([]models.Payment, error) {
	if len(orderIDs) == 0 {
		return nil, nil
	}
	var out []models.Payment
	err := r.db.Conn(ctx).Where("order_id IN ?", orderIDs).Order("order_id, created_at DESC, id DESC").Find(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *paymentRepository) AddBookingRefund(ctx context.Context, br *models.BookingRefund) error {
	return mapErr(r.db.Conn(ctx).Create(br).Error)
}

func (r *paymentRepository) RefundsByBookings(ctx context.Context, bookingIDs []uint) (map[uint]models.BookingRefund, error) {
	out := map[uint]models.BookingRefund{}
	if len(bookingIDs) == 0 {
		return out, nil
	}
	var rows []models.BookingRefund
	if err := r.db.Conn(ctx).Where("booking_id IN ?", bookingIDs).Find(&rows).Error; err != nil {
		return nil, mapErr(err)
	}
	for _, br := range rows {
		out[br.BookingID] = br
	}
	return out, nil
}

func (r *paymentRepository) MarkCallbackDelivered(ctx context.Context, id uint, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Payment{}).Where("id = ?", id).
		Update("callback_delivered_at", at).Error)
}
