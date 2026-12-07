package usecase

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// Trip sources shown in TripOpsView.Source.
const (
	TripSourceSchedule = "schedule"
	TripSourceManual   = "manual"
	TripSourceOverride = "override"
)

// TripOpsView is one trip as the Admin trip page shows it: the list item plus
// what the rules in trip_ops_rules.go allow at the moment of the read.
type TripOpsView struct {
	AdminTripListItem
	Status           enums.TripStatus
	BookingOpen      bool
	ScheduleOverride bool
	// Source is "schedule" (generated, untouched), "override" (hand-edited) or
	// "manual" (one-off or detached from its slot).
	Source       string
	Seats        repository.SeatCounts
	Overdue      bool
	AllowedSteps []enums.TripStatus
	Locks        EditLocks
	Cancellable  bool
	// DeleteBlock is why the trip cannot be deleted (generated, has_bookings,
	// held), nil when it can.
	DeleteBlock *string
	// Coverage lists the Checkers who cover the trip; Supervisors cover every
	// trip and are left out.
	Coverage []repository.CoverageRow
	// UnfinishedCancel counts live bookings still on a cancelled trip.
	UnfinishedCancel int
}

// TripOpsUsecase serves the Admin trip page: reading a trip and (in later
// tasks) the operations on it. Callers check the Admin role; IDs are public IDs.
type TripOpsUsecase interface {
	// Detail reads the trip with its rules at one moment (InReadSnapshot).
	// An unknown trip is TRIP_NOT_FOUND.
	Detail(ctx context.Context, tripID string) (*TripOpsView, error)
	// SetStatus moves the trip one step (departed, completed, or back to
	// scheduled) when AllowedSteps says so at a time read after the trip lock;
	// otherwise TRIP_STATUS_INVALID with the allowed steps. A Staff actor must
	// cover the trip (CanAccessTrip), else TRIP_NOT_FOUND. It takes no seat
	// lock. Returns the trip as Detail shows it.
	SetStatus(ctx context.Context, actor models.User, tripID string, to enums.TripStatus) (*TripOpsView, error)
	// SetBookingOpen opens or closes online booking on a scheduled trip (else
	// TRIP_NOT_EDITABLE) and marks it hand-edited. It locks the trip's seats,
	// then the trip row, so a hold that already holds the seat lock finishes
	// first; closing stops new holds only, existing holds and pending bookings
	// still confirm and pay (ATR-05). Admin only.
	SetBookingOpen(ctx context.Context, tripID string, open bool) (*TripOpsView, error)
	// EditTrip changes a scheduled trip's route, bus, times and price
	// (ATR-03; otherwise TRIP_NOT_EDITABLE) and marks it hand-edited. It
	// locks the trip's seats, then the trip row, and judges live business at
	// a time read after the locks: live business locks route, bus, price and
	// the service day, and the departure must clear every live deadline by
	// HoldDeadlineMargin and keep round trips in order. Refusals are field
	// errors (VALIDATION_FAILED). ROUTE_INACTIVE and BUS_INACTIVE apply only
	// to a route or bus that changes. A bus change rebuilds the seats. When a
	// time changes, every live booking on the trip gets a time-change email
	// queued in the same transaction. Returns the trip as Detail shows it.
	EditTrip(ctx context.Context, tripID string, in EditTripInput) (*TripOpsView, error)
}

// EditTripInput is the raw body of a trip edit, like CreateTripInput: every
// field is required and the times are RFC 3339.
type EditTripInput struct{ RouteID, BusID, DepartureAt, ArrivalAt, Price string }

// TripOpsDeps are the trip operations usecase's collaborators. Later tasks add
// the write-side repositories (Users, Payments, CancellationRequests) here.
type TripOpsDeps struct {
	Tx       TxRunner
	Trips    repository.TripRepository
	Routes   repository.RouteRepository
	Buses    repository.BusRepository
	Holds    repository.HoldRepository
	Seats    repository.TripSeatRepository
	Bookings repository.BookingRepository
	Access   repository.StaffAccessRepository
	Emails   EmailEnqueuer
	Clock    clock.Clock
}

func NewTripOpsUsecase(d TripOpsDeps) TripOpsUsecase {
	return &tripOpsUsecase{d: d}
}
