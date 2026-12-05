package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// BookingRepository reads and writes bookings. Lookups that match nothing
// return ErrNotFound. The ForUpdate lookups lock the row; call them only with
// a ctx from InTx, after the users and holds rows (seat lock order).
type BookingRepository interface {
	// CreateWithReference sets b.Reference from next() and inserts it with
	// ON CONFLICT (reference) DO NOTHING, so a collision does not abort the
	// surrounding transaction. A collision calls next again; after attempts
	// tries it returns ErrReferenceExhausted. Any other constraint violation
	// is returned as an error.
	CreateWithReference(ctx context.Context, b *models.Booking, next func() string, attempts int) error
	// AddPassengers inserts the passengers and fills in their IDs.
	AddPassengers(ctx context.Context, ps []*models.BookingPassenger) error
	AddItems(ctx context.Context, items []models.BookingItem) error
	FindByHoldID(ctx context.Context, holdID uint) (*models.Booking, error)
	// FindOwnedByPublicID does not lock. Another user's booking is ErrNotFound.
	FindOwnedByPublicID(ctx context.Context, publicID string, userID uint) (*models.Booking, error)
	// FindPendingByUser finds the user's pending_payment booking whatever its
	// deadline. No lock: callers hold the user row lock.
	FindPendingByUser(ctx context.Context, userID uint) (*models.Booking, error)
	// FindLivePendingByUser is FindPendingByUser limited to expires_at > now.
	FindLivePendingByUser(ctx context.Context, userID uint, now time.Time) (*models.Booking, error)
	// FindByPublicID does not lock and does not filter by owner: callers
	// decide who may read it (admin).
	FindByPublicID(ctx context.Context, publicID string) (*models.Booking, error)
	// FindByID does not lock: use it only for columns that never change
	// (user_id, hold_id) before taking the seat lock order.
	FindByID(ctx context.Context, id uint) (*models.Booking, error)
	FindByIDForUpdate(ctx context.Context, id uint) (*models.Booking, error)
	// ListDue lists pending_payment bookings with expires_at <= now, ordered by
	// expires_at then id, at most limit. No lock.
	ListDue(ctx context.Context, now time.Time, limit int) ([]models.Booking, error)
	SetStatus(ctx context.Context, id uint, s enums.BookingStatus) error
	// Confirm sets status confirmed and confirmed_at. Call it under the
	// booking row lock.
	Confirm(ctx context.Context, id uint, at time.Time) error
	// Details returns the booking's passengers by position and its items by
	// leg, then bus order (row, then column, like a hold's seats), so 2A comes
	// before 10A.
	Details(ctx context.Context, bookingID uint) ([]models.BookingPassenger, []models.BookingItem, error)
}
