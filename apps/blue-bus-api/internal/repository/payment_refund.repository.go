package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// ClaimedRefund is a claimed refund job with its payment's gateway charge.
type ClaimedRefund struct {
	models.PaymentRefund
	ChargeID string `gorm:"column:charge_id"`
}

// PaymentRefundRepository is the outbox of gateway refunds (payment_refunds).
// Calls join the caller's transaction through ctx.
type PaymentRefundRepository interface {
	// Enqueue inserts a pending job.
	Enqueue(ctx context.Context, r *models.PaymentRefund) error
	// ClaimDue leases up to limit due pending jobs (FOR UPDATE SKIP LOCKED),
	// counts the attempt and returns them with their payments' charge IDs.
	ClaimDue(ctx context.Context, now time.Time, lease time.Duration, limit int) ([]ClaimedRefund, error)
	// MarkSucceeded ends the job succeeded with the gateway's refund ID, only
	// while it still holds the claim's lease (leased_until = leasedUntil);
	// otherwise it does nothing.
	MarkSucceeded(ctx context.Context, id uint, leasedUntil time.Time, gatewayRefundID string, at time.Time) error
	// Retry records lastErr and clears the lease, then either reschedules the
	// job at next or (failed) ends it failed. It acts only while the job still
	// holds the claim (leased_until = leasedUntil and the claim's attempts);
	// otherwise it does nothing.
	Retry(ctx context.Context, id uint, leasedUntil, next time.Time, attempts int, lastErr string, failed bool) error
	// ListByPayments returns the jobs of the payments, oldest first.
	ListByPayments(ctx context.Context, paymentIDs []uint) ([]models.PaymentRefund, error)
}
