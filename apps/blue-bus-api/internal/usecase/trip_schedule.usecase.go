package usecase

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// ScheduleInput is the raw body of a slot write. RouteID is required on
// create; on update it may be left out or repeat the slot's route. Active is
// required.
type ScheduleInput struct {
	RouteID         string
	DepartureTime   string // "HH:MM", Bangkok wall-clock time
	DurationMinutes int
	Weekdays        []int // ISO, 1 = Monday ... 7 = Sunday
	BusID           string
	Price           string
	Active          *bool
}

// RouteRef names a route with its stations. Active means the route and both
// its stations are active.
type RouteRef struct {
	PublicID    string
	Origin      StationRef
	Destination StationRef
	Active      bool
}

// BusRef names a bus.
type BusRef struct {
	PublicID string
	Plate    string
	Type     enums.BusType
	Capacity int
	Status   enums.CatalogueStatus
}

// Gap is a due day of an active slot that has no trip. Date is YYYY-MM-DD
// (Bangkok).
type Gap struct {
	Date   string
	Reason enums.ScheduleGapReason
}

// OutdatedTrip is a slot's future trip kept although it no longer matches
// the slot (it has live bookings or holds).
type OutdatedTrip struct {
	Date    string
	TripID  string
	Reasons []enums.OutdatedReason
}

// ScheduleView is one timetable slot as an Admin sees it. Gaps and
// OutdatedTrips cover the generation window.
type ScheduleView struct {
	PublicID        string
	Route           RouteRef
	DepartureTime   string
	ArrivalTime     string
	DurationMinutes int
	ArrivesNextDay  bool
	Weekdays        []int
	TripsPerWeek    int
	Bus             BusRef
	Price           decimal.Decimal
	Active          bool
	Gaps            []Gap
	OutdatedTrips   []OutdatedTrip
}

// KeptTrip is a trip a slot write left in place because it has live
// business.
type KeptTrip struct {
	TripID      string
	Date        string
	DepartureAt time.Time
	SeatsSold   int
	Reasons     []enums.OutdatedReason
}

// UnassignedStaff is a staff assignment left on a trip that a slot write
// cancelled; the Admin may re-assign the regenerated trip.
type UnassignedStaff struct {
	Date      string
	TripID    string
	StaffName string
}

// SyncReport is what a slot write did to the slot's trips. Removed counts
// deleted plus cancelled-and-detached trips; Skipped lists the slot's gaps
// after generation.
type SyncReport struct {
	Created    int
	Removed    int
	Repriced   int
	Kept       []KeptTrip
	Skipped    []Gap
	Unassigned []UnassignedStaff
}

// GenerateResult counts one generation run. Failed counts unexpected
// errors, which are logged and skipped.
type GenerateResult struct {
	Created int
	Skipped map[enums.ScheduleGapReason]int
	Failed  int
}

// TripScheduleUsecase manages timetable slots and the trips generated from
// them. Callers check the Admin role; IDs are public IDs except adminID and
// GenerateSchedule's scheduleID.
type TripScheduleUsecase interface {
	// List returns every slot, or only routeID's ("" for all), ordered by
	// route then departure time. An unknown routeID is ErrRouteNotFound.
	List(ctx context.Context, routeID string) ([]ScheduleView, error)
	// Create saves a slot, then generates its trips.
	Create(ctx context.Context, adminID uint, in ScheduleInput) (*ScheduleView, *SyncReport, error)
	// Update replaces everything but the route, reconciles the slot's
	// future trips, then generates.
	Update(ctx context.Context, scheduleID string, in ScheduleInput) (*ScheduleView, *SyncReport, error)
	// Delete reconciles as a disable, detaches the remaining trips and
	// removes the slot.
	Delete(ctx context.Context, scheduleID string) (*SyncReport, error)
	// Generate creates the missing due trips of every active slot for
	// Bangkok dates today..today+horizonDays. It must not run inside a
	// transaction.
	Generate(ctx context.Context, now time.Time, horizonDays int) (GenerateResult, error)
	// GenerateSchedule is Generate for one slot.
	GenerateSchedule(ctx context.Context, scheduleID uint, now time.Time, horizonDays int) (GenerateResult, error)
}

// TripScheduleDeps are the trip schedule usecase's collaborators. Log may be
// nil.
type TripScheduleDeps struct {
	Tx        TxRunner
	Schedules repository.TripScheduleRepository
	Trips     repository.TripRepository
	Seats     repository.TripSeatRepository
	Buses     repository.BusRepository
	Routes    repository.RouteRepository
	Clock     clock.Clock
	Log       *zap.Logger
}

func NewTripScheduleUsecase(d TripScheduleDeps) TripScheduleUsecase {
	if d.Log == nil {
		d.Log = zap.NewNop()
	}
	return &tripScheduleUsecase{d: d}
}
