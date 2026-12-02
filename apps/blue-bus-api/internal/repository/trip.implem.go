package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

type tripRepository struct {
	db    *repo.DB
	trips *repo.Repository[models.Trip]
}

// NewTripRepository returns a transaction-aware TripRepository.
func NewTripRepository(db *repo.DB) TripRepository {
	return &tripRepository{db: db, trips: repo.New[models.Trip](db)}
}

func (r *tripRepository) Create(ctx context.Context, t *models.Trip) error {
	return mapErr(r.db.InTx(ctx, func(ctx context.Context) error {
		if err := r.trips.Create(ctx, t); err != nil {
			return err
		}
		return r.db.Conn(ctx).Exec(`INSERT INTO trip_seats (trip_id, bus_seat_id, seat_no, row_no, col_no)
			SELECT ?, id, seat_no, row_no, col_no FROM bus_seats WHERE bus_id = ?`, t.ID, t.BusID).Error
	}))
}

func (r *tripRepository) ExistsForBusAt(ctx context.Context, busID uint, departureAt time.Time) (bool, error) {
	n, err := r.trips.Count(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("bus_id = ? AND departure_at = ?", busID, departureAt)
	})
	return n > 0, mapErr(err)
}
