package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type paymentRefundRepository struct {
	db *repo.DB
}

// NewPaymentRefundRepository returns a transaction-aware PaymentRefundRepository.
func NewPaymentRefundRepository(db *repo.DB) PaymentRefundRepository {
	return &paymentRefundRepository{db: db}
}

func (r *paymentRefundRepository) Enqueue(ctx context.Context, pr *models.PaymentRefund) error {
	return mapErr(r.db.Conn(ctx).Create(pr).Error)
}

func (r *paymentRefundRepository) ClaimDue(ctx context.Context, now time.Time, lease time.Duration, limit int) ([]ClaimedRefund, error) {
	var out []ClaimedRefund
	err := r.db.Conn(ctx).Raw(`
WITH claimed AS (
  UPDATE payment_refunds
  SET leased_until = ?, attempts = attempts + 1, updated_at = ?
  WHERE id IN (
    SELECT id FROM payment_refunds
    WHERE status = ? AND next_at <= ? AND (leased_until IS NULL OR leased_until <= ?)
    ORDER BY next_at, id
    LIMIT ?
    FOR UPDATE SKIP LOCKED
  )
  RETURNING *
)
SELECT claimed.*, p.gateway_charge_id AS charge_id
FROM claimed JOIN payments p ON p.id = claimed.payment_id
ORDER BY claimed.next_at, claimed.id`,
		now.Add(lease), now, enums.RefundJobPending, now, now, limit).Scan(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *paymentRefundRepository) MarkSucceeded(ctx context.Context, id uint, leasedUntil time.Time, gatewayRefundID string, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Exec(`
UPDATE payment_refunds
SET status = ?, gateway_refund_id = ?, leased_until = NULL, last_error = NULL, updated_at = ?
WHERE id = ? AND status = ? AND leased_until = ?`,
		enums.RefundJobSucceeded, gatewayRefundID, at, id, enums.RefundJobPending, leasedUntil).Error)
}

func (r *paymentRefundRepository) Retry(ctx context.Context, id uint, leasedUntil, next time.Time, attempts int, lastErr string, failed bool) error {
	status := enums.RefundJobPending
	if failed {
		status = enums.RefundJobFailed
	}
	return mapErr(r.db.Conn(ctx).Exec(`
UPDATE payment_refunds
SET status = ?, next_at = ?, last_error = ?, leased_until = NULL, updated_at = now()
WHERE id = ? AND status = ? AND leased_until = ? AND attempts = ?`,
		status, next, lastErr, id, enums.RefundJobPending, leasedUntil, attempts).Error)
}

func (r *paymentRefundRepository) ListByPayments(ctx context.Context, paymentIDs []uint) ([]models.PaymentRefund, error) {
	var out []models.PaymentRefund
	if len(paymentIDs) == 0 {
		return out, nil
	}
	if err := r.db.Conn(ctx).Where("payment_id IN ?", paymentIDs).Order("id").Find(&out).Error; err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}
