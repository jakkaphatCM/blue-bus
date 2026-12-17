package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// PaymentRepository reads and writes payment attempts. Lookups that match
// nothing return ErrNotFound. FindByIDForUpdate locks the row; call it only
// with a ctx from InTx, after the users, holds, orders, bookings and
// cancellation_requests rows (seat lock order) and before trip_seats.
type PaymentRepository interface {
	// Create inserts p. A repeated (user_id, idempotency_key) or a second
	// pending attempt on the order is a unique violation (returned as is).
	Create(ctx context.Context, p *models.Payment) error
	FindByIdempotencyKey(ctx context.Context, userID uint, key string) (*models.Payment, error)
	// FindByPublicID does not lock.
	FindByPublicID(ctx context.Context, publicID string) (*models.Payment, error)
	FindByIDForUpdate(ctx context.Context, id uint) (*models.Payment, error)
	// FindByID does not lock.
	FindByID(ctx context.Context, id uint) (*models.Payment, error)
	// ResolveFailed sets status failed and resolved_at, and writes the given
	// failure reason and gateway code (nil leaves a column as it is).
	ResolveFailed(ctx context.Context, id uint, reason *enums.PaymentFailureReason, code *string, at time.Time) error
	// SetCharge records a gateway attempt's charge id and 3-D Secure
	// authorize URI ("" stores NULL) and when to check the charge next.
	SetCharge(ctx context.Context, id uint, chargeID, authorizeURI string, nextAt time.Time) error
	// AdoptCharge records a charge id found for an attempt that has none,
	// and when to check it next. It writes only while gateway_charge_id is
	// NULL and never touches authorize_uri, so a charge the create request
	// stored meanwhile (with its 3-D Secure URI) wins; it reports whether it
	// wrote.
	AdoptCharge(ctx context.Context, id uint, chargeID string, nextAt time.Time) (bool, error)
	// Resolve sets status and resolved_at.
	Resolve(ctx context.Context, id uint, s enums.PaymentStatus, at time.Time) error
	// ClaimDueCallbacks leases up to limit pending, undelivered rows of the
	// gateway whose callback_next_at <= now and callback_attempts <
	// maxAttempts (0 means no limit): in one statement (FOR UPDATE SKIP
	// LOCKED) it sets callback_next_at = now+lease, bumps callback_attempts
	// and returns the rows as updated. now is passed in, never read from the
	// database.
	ClaimDueCallbacks(ctx context.Context, gateway enums.PaymentGateway, now time.Time, lease time.Duration, maxAttempts, limit int) ([]models.Payment, error)
	// Reschedule sets when a claimed row is due again.
	Reschedule(ctx context.Context, id uint, next time.Time) error
	MarkCallbackDelivered(ctx context.Context, id uint, at time.Time) error

	// FindPendingByOrder finds the order's pending attempt. No lock.
	FindPendingByOrder(ctx context.Context, orderID uint) (*models.Payment, error)
	// FindSucceededByOrderForUpdate locks the order's succeeded attempt. Call
	// it only with a ctx from InTx, after the orders, bookings and
	// cancellation_requests rows and before trip_seats.
	FindSucceededByOrderForUpdate(ctx context.Context, orderID uint) (*models.Payment, error)
	// ListByOrder lists the order's attempts, newest first.
	ListByOrder(ctx context.Context, orderID uint) ([]models.Payment, error)
	// ListByOrders lists the orders' attempts ordered by order_id, each
	// order's newest first (the ListByOrder order).
	ListByOrders(ctx context.Context, orderIDs []uint) ([]models.Payment, error)
	// AddBookingRefund inserts a booking's refund and sets br.ID (the refund
	// outbox links to it). A second refund of the same booking is a unique violation of booking_refunds_booking_id_key
	// (returned as is).
	AddBookingRefund(ctx context.Context, br *models.BookingRefund) error
	// RefundsByBookings returns the refunds of the given bookings keyed by
	// booking id; a booking without a refund has no entry. No lock.
	RefundsByBookings(ctx context.Context, bookingIDs []uint) (map[uint]models.BookingRefund, error)
}
