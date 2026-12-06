package repository

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// TripRepository reads and writes trips.
type TripRepository interface {
	// Create inserts the trip and one trip_seats row per seat of its bus, in
	// one transaction (joining an outer one). A bus double-booked over the
	// same time range returns ErrTripBusOverlap.
	Create(ctx context.Context, t *models.Trip) error
	// ExistsForBusAt reports whether the bus has a trip departing at exactly
	// departureAt, whatever its status.
	ExistsForBusAt(ctx context.Context, busID uint, departureAt time.Time) (bool, error)
	// FindByPublicID returns the trip row whatever its status, or ErrNotFound.
	FindByPublicID(ctx context.Context, publicID string) (*models.Trip, error)
	// FindSummaryByPublicID returns the trip's summary whatever its status,
	// or ErrNotFound for an unknown trip.
	FindSummaryByPublicID(ctx context.Context, publicID string, now time.Time) (*TripSummaryRow, error)
	// FindSummaryByID is FindSummaryByPublicID for an internal trip ID.
	FindSummaryByID(ctx context.Context, tripID uint, now time.Time) (*TripSummaryRow, error)
	// IsBookable reports whether the trip passes BookableTrips(now).
	IsBookable(ctx context.Context, tripID uint, now time.Time) (bool, error)
	// IsOpenForBooking reports whether the trip passes OpenForBooking.
	IsOpenForBooking(ctx context.Context, tripID uint) (bool, error)
	// SearchBookable returns the bookable trips of the active route from
	// q.OriginID to q.DestinationID departing in [q.From, q.To), ordered by
	// departure.
	SearchBookable(ctx context.Context, q TripSearch, now time.Time) ([]TripSummaryRow, error)
	// ListDepartingBetween returns every trip, whatever its status, with
	// from <= departure_at < to, ordered by departure_at, id.
	ListDepartingBetween(ctx context.Context, from, to time.Time) ([]TripDetailRow, error)
}

// TripDetailRow is a trip with its origin and destination stations and bus plate.
type TripDetailRow struct {
	Trip        models.Trip
	Origin      models.Station
	Destination models.Station
	BusPlate    string
}

// TripSearch selects trips by route stations and a departure window
// [From, To).
type TripSearch struct {
	OriginID, DestinationID uint
	From, To                time.Time
}

// TripSummaryRow is a trip joined with its route stations and bus, plus the
// number of seats available at now.
type TripSummaryRow struct {
	TripID              uint `gorm:"column:trip_id"`
	PublicID            string
	DepartureAt         time.Time
	ArrivalAt           time.Time
	Price               decimal.Decimal
	BusType             enums.BusType
	Layout              enums.LayoutTemplate `gorm:"column:layout"`
	RowCount            int
	Capacity            int
	OriginPublicID      string  `gorm:"column:origin_public_id"`
	OriginNameTH        string  `gorm:"column:origin_name_th"`
	OriginNameEN        *string `gorm:"column:origin_name_en"`
	OriginProvince      string  `gorm:"column:origin_province"`
	DestinationPublicID string  `gorm:"column:destination_public_id"`
	DestinationNameTH   string  `gorm:"column:destination_name_th"`
	DestinationNameEN   *string `gorm:"column:destination_name_en"`
	DestinationProvince string  `gorm:"column:destination_province"`
	RouteOriginID       uint    `gorm:"column:route_origin_id"`
	RouteDestinationID  uint    `gorm:"column:route_destination_id"`
	SeatsLeft           int     `gorm:"column:seats_left"`
}

// SeatStateSQL is the only SQL definition of a seat's public state at now
// (available/held/booked/blocked). It must agree with
// models.TripSeat.StateAt: a hold whose deadline equals now has expired.
// It reads the unaliased trip_seats table.
func SeatStateSQL(now time.Time) clause.Expr {
	return gorm.Expr(`CASE WHEN trip_seats.status <> 'available' THEN trip_seats.status `+
		`WHEN trip_seats.hold_id IS NOT NULL AND trip_seats.held_until > ? THEN 'held' `+
		`ELSE 'available' END`, now)
}

// BookingCutoff is how long before departure online booking closes. It is at
// least the maximum seat hold TTL, so a hold can never outlive departure.
const BookingCutoff = 15 * time.Minute

// ScheduleHorizonDays is how many days ahead (Bangkok dates, today included
// plus this many) trips are generated from the timetable.
const ScheduleHorizonDays = 14

// CancellationRequestCutoff is how long before the first departure a customer
// may no longer ask to cancel a confirmed booking.
const CancellationRequestCutoff = 24 * time.Hour

// BookableTrips is the only definition of a bookable trip: scheduled, open
// for booking and departing strictly after now + BookingCutoff (a departure
// exactly at the cutoff is closed). Features that list or book
// trips must reuse it. Columns are qualified with "trips.", so the scope is
// safe to use in queries joined with routes, stations or buses, but callers
// must not alias the trips table.
func BookableTrips(now time.Time) repo.Scope {
	cutoff := now.Add(BookingCutoff)
	return func(q *gorm.DB) *gorm.DB {
		return q.Where("trips.status = ? AND trips.booking_open AND trips.departure_at > ?", enums.TripStatusScheduled, cutoff)
	}
}

// OpenForBooking is the predicate for finishing a booking that a hold already
// started: scheduled and open for booking, with no departure cutoff. Confirm
// and payment use it; holds and search use BookableTrips. Columns are
// qualified with "trips.", under the same rules as BookableTrips.
func OpenForBooking() repo.Scope {
	return func(q *gorm.DB) *gorm.DB {
		return q.Where("trips.status = ? AND trips.booking_open", enums.TripStatusScheduled)
	}
}
