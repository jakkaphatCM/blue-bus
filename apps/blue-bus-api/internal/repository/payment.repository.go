package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// PaymentRepository reads and writes payment attempts. Lookups that match
// nothing return ErrNotFound. FindByIDForUpdate locks the row; call it only
// with a ctx from InTx, after the users, holds and bookings rows (seat lock
// order) and before trip_seats.
type PaymentRepository interface {
	// Create inserts p. A repeated (user_id, idempotency_key) or a second
	// pending attempt on the booking is a unique violation (returned as is).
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
}
