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
// cancellation_requests rows (seat lock order) and before trip_seats. The
// booking-keyed methods (FindPendingByBooking, FindSucceededByBookingForUpdate,
// ListByBooking, ListByBookings) read the dropped payments.booking_id and fail
// at runtime; they stay only to compile until Task 9 deletes them.
type PaymentRepository interface {
	// Create inserts p. A repeated (user_id, idempotency_key) or a second
	// pending attempt on the order is a unique violation (returned as is).
	Create(ctx context.Context, p *models.Payment) error
	FindByIdempotencyKey(ctx context.Context, userID uint, key string) (*models.Payment, error)
	FindPendingByBooking(ctx context.Context, bookingID uint) (*models.Payment, error)
	// FindByPublicID does not lock.
	FindByPublicID(ctx context.Context, publicID string) (*models.Payment, error)
	FindByIDForUpdate(ctx context.Context, id uint) (*models.Payment, error)
	// FindSucceededByBookingForUpdate locks the booking's succeeded attempt.
	// Call it only with a ctx from InTx, after bookings and before trip_seats.
	FindSucceededByBookingForUpdate(ctx context.Context, bookingID uint) (*models.Payment, error)
	// MarkRefunded moves succeeded to refunded and sets updated_at = at;
	// resolved_at stays as it was.
	MarkRefunded(ctx context.Context, id uint, at time.Time) error
	// Resolve sets status and resolved_at.
	Resolve(ctx context.Context, id uint, s enums.PaymentStatus, at time.Time) error
	// ListByBooking lists the booking's attempts, newest first.
	ListByBooking(ctx context.Context, bookingID uint) ([]models.Payment, error)
	// ListByBookings lists the bookings' attempts ordered by booking_id, each
	// booking's newest first (the ListByBooking order).
	ListByBookings(ctx context.Context, bookingIDs []uint) ([]models.Payment, error)
	// ClaimDueCallbacks leases up to limit undelivered rows whose
	// callback_next_at <= now and callback_attempts < maxAttempts: in one
	// statement (FOR UPDATE SKIP LOCKED) it sets callback_next_at = now+lease,
	// bumps callback_attempts and returns the rows as updated. now is passed
	// in, never read from the database.
	ClaimDueCallbacks(ctx context.Context, now time.Time, lease time.Duration, maxAttempts, limit int) ([]models.Payment, error)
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
	// AddBookingRefund inserts a booking's refund. A second refund of the
	// same booking is a unique violation of booking_refunds_booking_id_key
	// (returned as is).
	AddBookingRefund(ctx context.Context, br *models.BookingRefund) error
	// RefundsByBookings returns the refunds of the given bookings keyed by
	// booking id; a booking without a refund has no entry. No lock.
	RefundsByBookings(ctx context.Context, bookingIDs []uint) (map[uint]models.BookingRefund, error)
}
