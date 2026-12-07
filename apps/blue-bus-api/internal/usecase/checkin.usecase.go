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
}

// CheckInHistoryView is one check-in on a trip.
type CheckInHistoryView struct {
	TicketID, PassengerName, SeatNo, BookingReference, StaffID, StaffName string
	Method                                                                enums.CheckInMethod
	At                                                                    time.Time
	BookingCancelled                                                      bool
}

// CheckInUsecase serves staff check-in reads.
type CheckInUsecase interface {
	// Manifest: Admin, or Staff covering the trip (else TRIP_NOT_FOUND). One read snapshot.
	Manifest(ctx context.Context, actor models.User, tripID string) (*ManifestView, error)
	History(ctx context.Context, actor models.User, tripID string) ([]CheckInHistoryView, error)
	// Verify judges one QR token against the selected trip. Staff only. No lock.
	Verify(ctx context.Context, actor models.User, tripID, token string) (*CheckInTicketView, error)
}

// CheckInDeps are the collaborators of the check-in usecase.
type CheckInDeps struct {
	Tx       TxRunner
	Trips    repository.TripRepository
	Bookings repository.BookingRepository
	Tickets  repository.TicketRepository
	Payments repository.PaymentRepository
	CheckIns repository.CheckInRepository
	Access   repository.StaffAccessRepository
	QRSecret []byte
	Clock    clock.Clock
}
