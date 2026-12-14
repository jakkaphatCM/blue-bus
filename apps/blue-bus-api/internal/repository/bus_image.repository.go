package repository

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// BusImageRepository stores a bus's photo rows. Calls join the caller's
// transaction through ctx.
type BusImageRepository interface {
	ListByBus(ctx context.Context, busID uint) ([]models.BusImage, error) // ordered by position
	Count(ctx context.Context, busID uint) (int, error)
	ExistsByKey(ctx context.Context, key string) (bool, error)
	Insert(ctx context.Context, img *models.BusImage) error                                // unique object_key -> ErrImageKeyTaken
	FindForBus(ctx context.Context, busID uint, publicID string) (*models.BusImage, error) // ErrNotFound
	ReplaceObject(ctx context.Context, img *models.BusImage) error                         // writes object_key, content_type, size_bytes, updated_at
	DeleteAndCompact(ctx context.Context, img *models.BusImage) error                      // delete, then position-1 for later rows of the bus
	KeysByBus(ctx context.Context, busID uint) ([]string, error)
}
