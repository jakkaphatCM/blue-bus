package usecase

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// CheckInRecordView is one check-in. StaffID is the staff user's public ID, so
// the UI can say "คุณ" for the caller.
type CheckInRecordView struct {
	At                 time.Time
	StaffID, StaffName string
	Method             enums.CheckInMethod
}

// CheckInTicketView is one ticket judged against the selected trip.
type CheckInTicketView struct {
	Outcome enums.CheckInOutcome
	// Empty for invalid_code; set for every other outcome.
	TicketID, PassengerName, SeatNo, BookingID, BookingReference string
	BookingStatus                                                enums.BookingStatus
	PaymentStatus                                                enums.PaymentStatus
	CheckIn                                                      *CheckInRecordView // when the ticket has a check-in row
	RealTrip                                                     *AdminTripView     // wrong_trip only
	OpensAt                                                      *time.Time         // too_early only
}

// ManifestRowView is one passenger on the manifest.
type ManifestRowView struct {
	TicketID, PassengerName, SeatNo, BookingID, BookingReference string
	CheckIn                                                      *CheckInRecordView
	// BookingCancelled marks a checked-in ticket whose booking was cancelled later.
	BookingCancelled bool
}

// ManifestView is a trip's manifest with its check-in window.
type ManifestView struct {
	Trip       AdminTripView
	OpensAt    time.Time
	CheckedIn  int
	Total      int
	Rows       []ManifestRowView
	ServerTime time.Time
	// AllowedSteps and Overdue are the trip rules at ServerTime, so the Staff
	// trip page needs no second request for its status button.
	AllowedSteps []enums.TripStatus
	Overdue      bool
	// Layout is the trip's seats and where they sit, read with the rows so
	// the Staff seat view (MAN-02) shows the same moment as the list.
	Layout ManifestLayoutView
}

// ManifestLayoutView is a trip's seat layout: Rows front to back, the aisle
// after the 0-based column AisleAfterCol, every seat's position. Positions
// only: who sits where comes from the manifest rows.
type ManifestLayoutView struct {
	Rows, AisleAfterCol int
	Seats               []ManifestSeatView
}

// ManifestSeatView is one seat: Row 1-based, Col 0-based.
type ManifestSeatView struct {
	SeatNo   string
	Row, Col int
}

// CheckInHistoryView is one check-in on a trip.
type CheckInHistoryView struct {
	TicketID, PassengerName, SeatNo, BookingReference, StaffID, StaffName string
	Method                                                                enums.CheckInMethod
	At                                                                    time.Time
	BookingCancelled                                                      bool
}

// LookupView is a booking found by its reference on the selected trip.
type LookupView struct {
	BookingID, BookingReference string
	BookingStatus               enums.BookingStatus // shown status: models.Booking.StatusAt(now)
	PaymentStatus               enums.PaymentStatus
	// Outcome is set when the booking as a whole cannot board (not_paid;
	// ticket_cancelled for a cancelled booking without tickets); Tickets is
	// then empty.
	Outcome *enums.CheckInOutcome
	Tickets []CheckInTicketView // the booking's tickets on this trip, by seat
}

// CheckInInput is one check-in request: 1 to MaxCheckInTickets ticket public
// IDs, all of one booking.
type CheckInInput struct {
	TicketIDs []string
	Method    enums.CheckInMethod
}

// MaxCheckInTickets is the most tickets one check-in request may name (a
// booking has at most maxSeatsPerLeg passengers).
const MaxCheckInTickets = maxSeatsPerLeg

// CheckInUsecase serves staff check-in.
type CheckInUsecase interface {
	// Manifest: Admin, or Staff covering the trip (else TRIP_NOT_FOUND). One read snapshot.
	Manifest(ctx context.Context, actor models.User, tripID string) (*ManifestView, error)
	History(ctx context.Context, actor models.User, tripID string) ([]CheckInHistoryView, error)
	// Verify judges one QR token against the selected trip. Staff only. No lock.
	Verify(ctx context.Context, actor models.User, tripID, token string) (*CheckInTicketView, error)
	// Lookup finds a booking by reference (trimmed, case-insensitive) on the
	// selected trip and judges its tickets there. Staff only. No lock. An
	// unknown reference and a booking without a leg on the trip are both
	// BOOKING_NOT_FOUND.
	Lookup(ctx context.Context, actor models.User, tripID, reference string) (*LookupView, error)
	// CheckIn checks in the named tickets (one booking with a leg on the
	// selected trip; otherwise VALIDATION_FAILED ticketIds, like an unknown
	// ID). Staff only: the router enforces the role, the usecase applies
	// CanAccessTrip. Lock order: booking FOR UPDATE, then trip FOR SHARE; tickets
	// and now are read after the locks. One result per ticket, in seat order:
	// checked_in for each newly checked in, otherwise its verdict.
	CheckIn(ctx context.Context, actor models.User, tripID string, in CheckInInput) ([]CheckInTicketView, error)
}

// CheckInDeps are the collaborators of the check-in usecase.
type CheckInDeps struct {
	Tx       TxRunner
	Trips    repository.TripRepository
	Bookings repository.BookingRepository
	Orders   repository.OrderRepository
	Tickets  repository.TicketRepository
	Payments repository.PaymentRepository
	CheckIns repository.CheckInRepository
	Access   repository.StaffAccessRepository
	QRSecret []byte
	Clock    clock.Clock
}
