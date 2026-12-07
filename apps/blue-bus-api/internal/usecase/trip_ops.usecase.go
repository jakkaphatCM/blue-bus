package usecase

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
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
}

// TripOpsDeps are the trip operations usecase's collaborators. Later tasks add
// the write-side repositories (Users, Seats, Payments, CancellationRequests)
// and the email enqueuer here.
type TripOpsDeps struct {
	Tx       TxRunner
	Trips    repository.TripRepository
	Routes   repository.RouteRepository
	Holds    repository.HoldRepository
	Bookings repository.BookingRepository
	Access   repository.StaffAccessRepository
	Clock    clock.Clock
}

func NewTripOpsUsecase(d TripOpsDeps) TripOpsUsecase {
	return &tripOpsUsecase{d: d}
}
