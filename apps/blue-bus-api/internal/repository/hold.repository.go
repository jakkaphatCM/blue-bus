package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// HoldRepository reads and writes seat holds. Lookups that match nothing
// return ErrNotFound. The ForUpdate lookups lock the row; call them only with
// a ctx from InTx.
type HoldRepository interface {
	Create(ctx context.Context, h *models.Hold) error
	// FindActiveByUserForUpdate finds the user's active hold whatever its
	// deadline (an expired but unswept hold is still found) and locks it.
	FindActiveByUserForUpdate(ctx context.Context, userID uint) (*models.Hold, error)
	FindByPublicIDForUpdate(ctx context.Context, publicID string) (*models.Hold, error)
	// FindLiveByUser finds the user's active hold whose deadline is strictly
	// after now. No lock.
	FindLiveByUser(ctx context.Context, userID uint, now time.Time) (*models.Hold, error)
	SetStatus(ctx context.Context, holdID uint, s enums.HoldStatus) error
}
