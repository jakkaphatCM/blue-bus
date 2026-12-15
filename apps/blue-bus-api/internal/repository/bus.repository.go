package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// BusListQuery filters the admin bus list.
type BusListQuery struct {
	Q      string                 // trimmed, capped by the caller; "" = no search
	Status *enums.CatalogueStatus // nil = both
	Type   *enums.BusType         // nil = both
}

// BusListRow is a bus with its usage counts.
type BusListRow struct {
	models.Bus
	ActiveScheduleCount, UpcomingTripCount int
}

// RouteEndsRow is a route's origin and destination as station ref columns
// (public ID, names, province, address), the columns routeEndsCols selects.
type RouteEndsRow struct {
	OriginPublicID      string  `gorm:"column:origin_public_id"`
	OriginNameTH        string  `gorm:"column:origin_name_th"`
	OriginNameEN        *string `gorm:"column:origin_name_en"`
	OriginProvince      string  `gorm:"column:origin_province"`
	OriginAddress       string  `gorm:"column:origin_address"`
	DestinationPublicID string  `gorm:"column:destination_public_id"`
	DestinationNameTH   string  `gorm:"column:destination_name_th"`
	DestinationNameEN   *string `gorm:"column:destination_name_en"`
	DestinationProvince string  `gorm:"column:destination_province"`
	DestinationAddress  string  `gorm:"column:destination_address"`
}

// BusScheduleUsageRow is an active timetable slot of a bus.
type BusScheduleUsageRow struct {
	PublicID, DepartureTime string // "HH:MM" Bangkok
	Weekdays                int16
	RouteEndsRow
}

// BusUpcomingTripRow is an upcoming trip of a bus.
type BusUpcomingTripRow struct {
	TripID      uint `gorm:"column:trip_id"`
	PublicID    string
	DepartureAt time.Time
	Status      enums.TripStatus
	RouteEndsRow
	Booked      int // booked trip_seats
	BookingRows int // booking_items rows; any locks the bus in trip edit
}

// BusUsage is what still uses a bus.
type BusUsage struct {
	ActiveSchedules        []BusScheduleUsageRow // ordered departure_time, id
	UpcomingTrips          []BusUpcomingTripRow  // ordered departure_at, id; UpcomingTripPredicate
	AllTrips, AllSchedules int
}

// BusRepository reads and writes buses and their generated seat rows.
type BusRepository interface {
	// CreateWithSeats sets b.Capacity to len(seats), then inserts the bus and
	// all its seats in one transaction (joining an outer one). An empty seats
	// slice returns ErrNoSeats without touching the database; a plate clash
	// returns ErrPlateTaken.
	CreateWithSeats(ctx context.Context, b *models.Bus, seats []seatlayout.Seat) error
	// FindByPlate matches the exact, already normalized plate and returns
	// ErrNotFound when no bus matches.
	FindByPlate(ctx context.Context, plate string) (*models.Bus, error)
	// Rename sets the bus's plate (already normalized) in place, keeping its
	// ID and trips. A plate clash returns ErrPlateTaken.
	Rename(ctx context.Context, b *models.Bus, plate string) error
	// FindByID returns ErrNotFound for an unknown bus.
	FindByID(ctx context.Context, id uint) (*models.Bus, error)
	// FindByPublicID returns ErrNotFound for an unknown bus.
	FindByPublicID(ctx context.Context, id string) (*models.Bus, error)
	// ListAll returns every bus (only those with status, when set) ordered
	// by plate.
	ListAll(ctx context.Context, status *enums.CatalogueStatus) ([]models.Bus, error)
	// LockNoKeyUpdate locks the bus rows FOR NO KEY UPDATE in id order. Call
	// it only with a ctx from InTx.
	LockNoKeyUpdate(ctx context.Context, ids []uint) error
	// LockKeyShare locks one bus row FOR KEY SHARE and returns it, or
	// ErrNotFound. Call it only with a ctx from InTx.
	LockKeyShare(ctx context.Context, id uint) (*models.Bus, error)
	// FindByPublicIDForUpdate locks the bus row FOR UPDATE and returns it, or
	// ErrNotFound. Call it only with a ctx from InTx.
	FindByPublicIDForUpdate(ctx context.Context, publicID string) (*models.Bus, error)
	// ListAdmin lists buses ordered by plate (Thai collation), id. The counts
	// apply Q and Type but not Status. now judges the upcoming trips.
	ListAdmin(ctx context.Context, q BusListQuery, now time.Time) ([]BusListRow, StatusCounts, error)
	// Usage returns the bus's active slots, upcoming trips and totals.
	Usage(ctx context.Context, busID uint, now time.Time) (BusUsage, error)
	// Seats returns the bus's seats ordered by row_no, col_no.
	Seats(ctx context.Context, busID uint) ([]models.BusSeat, error)
	// UpdateInfo writes plate_number, bus_type, show_images and updated_at. A plate clash
	// returns ErrPlateTaken.
	UpdateInfo(ctx context.Context, b *models.Bus) error
	// ReplaceSeats swaps the bus's bus_seats for seats and writes
	// layout_template, row_count (both taken from b, which the caller sets
	// first) and capacity = len(seats); b.Capacity is updated in memory. It
	// joins the caller's transaction. An empty seats slice returns ErrNoSeats;
	// a seat still used by a trip returns ErrReferenced.
	ReplaceSeats(ctx context.Context, b *models.Bus, seats []seatlayout.Seat) error
	// SetStatus writes the bus's status.
	SetStatus(ctx context.Context, id uint, s enums.CatalogueStatus) error
	// Delete removes the bus (its seats cascade). ErrNotFound when no row
	// matches; ErrReferenced when a trip or slot still uses it.
	Delete(ctx context.Context, id uint) error
}
