package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// SeatStateRow is one seat of a trip with its public state at a given now.
type SeatStateRow struct {
	SeatNo  string
	RowNo   int
	ColNo   int
	State   enums.SeatState
	Version int64
}

// TripSeatRepository reads and writes the per-trip seat rows.
type TripSeatRepository interface {
	// SeatMap returns every seat of the trip with its state at now (see
	// SeatStateSQL), ordered by row_no, col_no.
	SeatMap(ctx context.Context, tripID uint, now time.Time) ([]SeatStateRow, error)
}
