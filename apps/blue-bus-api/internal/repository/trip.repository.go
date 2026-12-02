package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// TripRepository reads and writes trips.
type TripRepository interface {
	// Create inserts the trip. A bus double-booked over the same time range
	// returns ErrTripBusOverlap.
	Create(ctx context.Context, t *models.Trip) error
	// ExistsForBusAt reports whether the bus has a trip departing at exactly
	// departureAt, whatever its status.
	ExistsForBusAt(ctx context.Context, busID uint, departureAt time.Time) (bool, error)
}

// BookableTrips is the only definition of a bookable trip: scheduled, open
// for booking and departing strictly after now. Features that list or book
// trips must reuse it. Columns are qualified with "trips.", so the scope is
// safe to use in queries joined with routes, stations or buses, but callers
// must not alias the trips table.
func BookableTrips(now time.Time) repo.Scope {
	return func(q *gorm.DB) *gorm.DB {
		return q.Where("trips.status = ? AND trips.booking_open AND trips.departure_at > ?", enums.TripStatusScheduled, now)
	}
}
