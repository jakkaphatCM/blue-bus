package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// OrderRepository reads and writes orders. Lookups that match nothing return
// ErrNotFound. FindByIDForUpdate locks the row; call it only with a ctx from
// InTx, after the users and holds rows and before the order's bookings (lock
// order users → holds → orders → bookings → cancellation_requests → payments
// → trip_seats).
type OrderRepository interface {
	// Create inserts o. A second pending_payment order of the user is a
	// unique violation of orders_one_pending_per_user (returned as is).
	Create(ctx context.Context, o *models.Order) error
	// FindByID does not lock: use it only for columns that never change
	// (user_id, hold_id) before taking the lock order.
	FindByID(ctx context.Context, id uint) (*models.Order, error)
	// ListByIDs reads the orders with the given ids, ordered by id, in one
	// query (unknown ids are skipped). No lock.
	ListByIDs(ctx context.Context, ids []uint) ([]models.Order, error)
	FindByIDForUpdate(ctx context.Context, id uint) (*models.Order, error)
	// FindByHoldID does not lock.
	FindByHoldID(ctx context.Context, holdID uint) (*models.Order, error)
	// FindOwnedByPublicID does not lock. Another user's order is ErrNotFound.
	FindOwnedByPublicID(ctx context.Context, publicID string, userID uint) (*models.Order, error)
	// FindPendingByUser finds the user's pending_payment order whatever its
	// deadline. No lock: callers hold the user row lock.
	FindPendingByUser(ctx context.Context, userID uint) (*models.Order, error)
	// FindLivePendingByUser is FindPendingByUser limited to expires_at > now
	// (the Order.StatusAt rule).
	FindLivePendingByUser(ctx context.Context, userID uint, now time.Time) (*models.Order, error)
	// ListDue lists pending_payment orders with expires_at <= now, ordered by
	// expires_at then id, at most limit. No lock.
	ListDue(ctx context.Context, now time.Time, limit int) ([]models.Order, error)
	// SetStatus cannot set cancelled: a database CHECK requires the reason
	// (use MarkCancelled).
	SetStatus(ctx context.Context, id uint, s enums.OrderStatus) error
	// MarkPaid sets status paid and paid_at. Call it under the order row lock.
	MarkPaid(ctx context.Context, id uint, at time.Time) error
	// MarkCancelled sets status cancelled with its reason and time. Call it
	// under the order row lock.
	MarkCancelled(ctx context.Context, id uint, reason enums.CancellationReason, at time.Time) error
}
