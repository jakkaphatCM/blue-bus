package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// CheckInRecordRow is one ticket's check-in with the staff member's name.
type CheckInRecordRow struct {
	TicketID      uint
	CheckedInAt   time.Time
	Method        enums.CheckInMethod
	StaffPublicID string
	StaffName     string
}

// ManifestRow is one passenger on a trip's manifest.
type ManifestRow struct {
	TicketID         uint
	TicketPublicID   string
	TicketStatus     enums.TicketStatus
	PassengerName    string
	SeatNo           string
	BookingID        uint
	BookingPublicID  string
	BookingReference string
	BookingStatus    enums.BookingStatus
	CheckedInAt      *time.Time
	Method           *enums.CheckInMethod
	StaffPublicID    *string
	StaffName        *string
}

// HistoryRow is one check-in on a trip, with the ticket's passenger.
// BookingCancelled is true when the ticket's booking status is cancelled.
type HistoryRow struct {
	TicketPublicID   string
	PassengerName    string
	SeatNo           string
	BookingReference string
	StaffPublicID    string
	StaffName        string
	Method           enums.CheckInMethod
	CheckedInAt      time.Time
	BookingCancelled bool
}

// CheckInCount is a trip's manifest size and how many of it are checked in.
type CheckInCount struct{ CheckedIn, Total int }

// CheckInRepository reads and writes ticket check-ins.
type CheckInRepository interface {
	// Create inserts the check-ins; a ticket that already has one is
	// ErrTicketCheckedIn.
	Create(ctx context.Context, rows []models.TicketCheckIn) error
	// RecordsByTickets returns the check-in of each listed ticket that has one, keyed by ticket ID, with the staff name.
	RecordsByTickets(ctx context.Context, ticketIDs []uint) (map[uint]CheckInRecordRow, error)
	// TimesByBooking returns checked_in_at keyed by ticket ID for the booking's checked-in tickets.
	TimesByBooking(ctx context.Context, bookingID uint) (map[uint]time.Time, error)
	// Manifest lists the trip's manifest ordered by seat row then column.
	Manifest(ctx context.Context, tripID uint) ([]ManifestRow, error)
	// History lists the trip's check-ins, newest first.
	History(ctx context.Context, tripID uint) ([]HistoryRow, error)
	// CountsByTrips returns the manifest size and checked-in count per trip
	// (a trip with an empty manifest is absent).
	CountsByTrips(ctx context.Context, tripIDs []uint) (map[uint]CheckInCount, error)
}
