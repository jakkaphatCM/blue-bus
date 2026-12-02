package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

type tripRepository struct {
	trips *repo.Repository[models.Trip]
}

// NewTripRepository returns a transaction-aware TripRepository.
func NewTripRepository(db *repo.DB) TripRepository {
	return &tripRepository{trips: repo.New[models.Trip](db)}
}

func (r *tripRepository) Create(ctx context.Context, t *models.Trip) error {
	return mapErr(r.trips.Create(ctx, t))
}

func (r *tripRepository) ExistsForBusAt(ctx context.Context, busID uint, departureAt time.Time) (bool, error) {
	n, err := r.trips.Count(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("bus_id = ? AND departure_at = ?", busID, departureAt)
	})
	return n > 0, mapErr(err)
}
