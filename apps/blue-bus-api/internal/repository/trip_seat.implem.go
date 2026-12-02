package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
)

type tripSeatRepository struct {
	db *repo.DB
}

// NewTripSeatRepository returns a transaction-aware TripSeatRepository.
func NewTripSeatRepository(db *repo.DB) TripSeatRepository {
	return &tripSeatRepository{db: db}
}

func (r *tripSeatRepository) SeatMap(ctx context.Context, tripID uint, now time.Time) ([]SeatStateRow, error) {
	var rows []SeatStateRow
	err := r.db.Conn(ctx).Table("trip_seats").
		Select("trip_seats.seat_no, trip_seats.row_no, trip_seats.col_no, ? AS state, trip_seats.version", SeatStateSQL(now)).
		Where("trip_seats.trip_id = ?", tripID).
		Order("trip_seats.row_no, trip_seats.col_no").
		Scan(&rows).Error
	return rows, mapErr(err)
}
