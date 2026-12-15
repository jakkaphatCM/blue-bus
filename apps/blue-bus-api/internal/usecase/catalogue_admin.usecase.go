package usecase

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// CatalogueListInput is the raw query of an admin catalogue list: Q is
// trimmed and capped at 100 code points (TOO_LONG on q); Status is "",
// "active" or "inactive" (INVALID_VALUE on status).
type CatalogueListInput struct {
	Q      string
	Status string
}

// StationInput creates a station. Every field is trimmed; NameEN nil means
// no English name.
type StationInput struct {
	NameTH, Province, Address string
	NameEN                    *string
}

// StationPatch edits a station: a nil field is unchanged. NameEN pointing at
// a nil pointer clears the English name. Province is checked against the
// province list only when it differs from the stored value.
type StationPatch struct {
	NameTH, Province, Address *string
	NameEN                    **string
}

// AdminStationView is a station in the Admin list. ActiveRouteCount counts
// the active routes using it as origin or destination.
type AdminStationView struct {
	PublicID, NameTH string
	NameEN           *string
	Province         string
	Address          string
	Status           enums.CatalogueStatus
	ActiveRouteCount int
}

// Verdict says whether a retirement action is allowed now. Reason is the
// first matching refusal (catalogue_rules.go) and Count the number of rows
// behind it (0 when allowed).
type Verdict struct {
	Allowed bool
	Reason  *enums.CatalogueBlockReason
	Count   int
}

// StationDeleteVerdict adds what blocks a station delete: every route using
// the station (any status) and the staff with it as a home station.
type StationDeleteVerdict struct {
	Verdict
	RouteCount int
	HomeStaff  []repository.StaffRef
}

// AdminStationDetail is a station with the routes using it and the verdicts
// for deactivate and delete.
type AdminStationDetail struct {
	AdminStationView
	Routes     []AdminRouteView
	Deactivate Verdict
	Delete     StationDeleteVerdict
}

// RouteInput creates a route; CreateReverse also creates the opposite
// direction when it does not exist yet.
type RouteInput struct {
	OriginID, DestinationID string
	CreateReverse           bool
}

// RouteStationsInput changes a route's stations.
type RouteStationsInput struct {
	OriginID, DestinationID string
}

// AdminRouteListItem is a route in the Admin list.
type AdminRouteListItem struct {
	AdminRouteView
	HasReverse                             bool
	ActiveScheduleCount, UpcomingTripCount int
}

// RouteReverseRef is the route in the opposite direction.
type RouteReverseRef struct {
	PublicID string
	Status   enums.CatalogueStatus
}

// RouteDeactivateVerdict lists every active slot and upcoming trip that
// blocks a route deactivation.
type RouteDeactivateVerdict struct {
	Allowed         bool
	Reason          *enums.CatalogueBlockReason
	ActiveSchedules []repository.ScheduleUsageRow
	UpcomingTrips   []repository.UpcomingTripRow
}

// RouteDeleteVerdict counts the trips and slots (any status) that block a
// route delete or station change.
type RouteDeleteVerdict struct {
	Allowed                  bool
	Reason                   *enums.CatalogueBlockReason
	TripCount, ScheduleCount int
}

// AdminRouteDetail is a route with its reverse and the verdicts for station
// change, deactivate and delete.
type AdminRouteDetail struct {
	AdminRouteView
	Reverse          *RouteReverseRef
	StationsEditable bool
	Deactivate       RouteDeactivateVerdict
	Delete           RouteDeleteVerdict
}

// RouteCreatedReverse names the reverse route and whether this call created it.
type RouteCreatedReverse struct {
	PublicID string
	Created  bool
}

// RouteCreated is a created route; Reverse is nil when CreateReverse was not
// asked for.
type RouteCreated struct {
	Route   AdminRouteDetail
	Reverse *RouteCreatedReverse
}

// BusInput creates a bus. Plate is normalized (NormalizePlate); Type is
// standard|vip, Layout 2-2|2-1, RowCount 1..15.
type BusInput struct {
	Plate, Type, Layout string
	RowCount            int
}

// BusPatch edits a bus: a nil field is unchanged. Layout or RowCount
// differing from the stored value is a layout change, refused once any trip
// used the bus.
type BusPatch struct {
	Plate, Type, Layout *string
	RowCount            *int
	// ShowImages is the customer-facing images switch (nil: unchanged).
	ShowImages *bool
}

// BusSeatView is one seat of a bus's layout.
type BusSeatView struct {
	SeatNo   string
	Row, Col int
}

// BusDetailSchedule is an active timetable slot of the bus. DepartureTime is
// "HH:MM" Bangkok.
type BusDetailSchedule struct {
	PublicID, DepartureTime string
	Weekdays                int16
	Origin, Destination     StationRef
}

// BusDetailTrip is an upcoming trip of the bus. Movable means trip edit would
// accept a bus change now: the trip is scheduled and EditLocksFor leaves the
// bus unlocked (no booking row and no live hold).
type BusDetailTrip struct {
	PublicID            string
	DepartureAt         time.Time
	Origin, Destination StationRef
	Booked              int
	Movable             bool
}

// BusLayoutVerdict says whether the seat layout may change; TripCount counts
// every trip (any status) of the bus.
type BusLayoutVerdict struct {
	Allowed   bool
	Reason    *enums.CatalogueBlockReason
	TripCount int
}

// BusDeleteVerdict says whether the bus may be deleted; the counts cover
// trips and slots of any status.
type BusDeleteVerdict struct {
	Allowed                  bool
	Reason                   *enums.CatalogueBlockReason
	TripCount, ScheduleCount int
}

// AdminBusDetail is a bus with its seats, what uses it and the verdicts for
// a layout change and delete. Deactivation is never refused, so it has no
// verdict.
type AdminBusDetail struct {
	PublicID, Plate string
	Type            enums.BusType
	Layout          enums.LayoutTemplate
	RowCount        int
	Capacity        int
	Status          enums.CatalogueStatus
	ShowImages      bool
	Seats           []BusSeatView
	ActiveSchedules []BusDetailSchedule
	UpcomingTrips   []BusDetailTrip
	LayoutVerdict   BusLayoutVerdict
	Delete          BusDeleteVerdict
	// Images are the bus's photos by position; empty, never nil.
	Images []BusImageView
}

// BusImageView is one bus photo: its anonymous URL and slot (1..3).
type BusImageView struct {
	PublicID string
	URL      string
	Position int
}

// BusSlotGenerator generates one slot's trips (TripScheduleUsecase). It must
// not run inside a transaction.
type BusSlotGenerator interface {
	GenerateSchedule(ctx context.Context, scheduleID uint, now time.Time, horizonDays int) (GenerateResult, error)
}

// CatalogueAdminUsecase manages stations, routes and buses (Admin only). Every write
// re-checks its rule under the lock order in CLAUDE.md and returns the detail
// read inside its transaction.
type CatalogueAdminUsecase interface {
	ListStations(ctx context.Context, q CatalogueListInput) ([]AdminStationView, repository.StatusCounts, error)
	GetStation(ctx context.Context, id string) (*AdminStationDetail, error)
	CreateStation(ctx context.Context, in StationInput) (*AdminStationDetail, error)
	UpdateStation(ctx context.Context, id string, p StationPatch) (*AdminStationDetail, error)
	// SetStationActive on a station already in that status is a no-op.
	SetStationActive(ctx context.Context, id string, active bool) (*AdminStationDetail, error)
	DeleteStation(ctx context.Context, id string) error

	// ListRoutes with an empty Status lists both statuses.
	ListRoutes(ctx context.Context, q CatalogueListInput) ([]AdminRouteListItem, repository.StatusCounts, error)
	GetRoute(ctx context.Context, id string) (*AdminRouteDetail, error)
	CreateRoute(ctx context.Context, in RouteInput) (*RouteCreated, error)
	UpdateRouteStations(ctx context.Context, id string, in RouteStationsInput) (*AdminRouteDetail, error)
	// SetRouteActive on a route already in that status is a no-op.
	SetRouteActive(ctx context.Context, id string, active bool) (*AdminRouteDetail, error)
	DeleteRoute(ctx context.Context, id string) error

	// The bus list is TripAdminUsecase.Buses (shared with the pickers).
	GetBus(ctx context.Context, id string) (*AdminBusDetail, error)
	CreateBus(ctx context.Context, in BusInput) (*AdminBusDetail, error)
	UpdateBus(ctx context.Context, id string, p BusPatch) (*AdminBusDetail, error)
	// SetBusActive on a bus already in that status is a no-op; deactivation
	// is never refused. Activation generates the bus's active slots after
	// its commit.
	SetBusActive(ctx context.Context, id string, active bool) (*AdminBusDetail, error)
	DeleteBus(ctx context.Context, id string) error

	// PresignBusImage validates the declared type and size and signs a
	// short-lived upload to a staging key. It takes no lock and touches no
	// table; an unused upload leaves nothing behind.
	PresignBusImage(ctx context.Context, busPublicID string, in BusImageUploadInput) (*BusImageUpload, error)
	// AttachBusImage verifies an upload, copies it to its public key and
	// links it to the bus (a new slot, or in place of ReplaceImageID).
	AttachBusImage(ctx context.Context, busPublicID string, in BusImageAttachInput) (*AdminBusDetail, error)
	// DeleteBusImage removes the image, moves the later ones up a slot and
	// queues its object for deletion.
	DeleteBusImage(ctx context.Context, busPublicID, imagePublicID string) (*AdminBusDetail, error)
}

// CatalogueAdminDeps are the catalogue admin usecase's collaborators. Log
// may be nil.
type CatalogueAdminDeps struct {
	Tx        TxRunner
	Stations  repository.StationRepository
	Routes    repository.RouteRepository
	Buses     repository.BusRepository
	Schedules repository.TripScheduleRepository
	// Trips judges the bus detail's movable trips (Activity).
	Trips     repository.TripRepository
	Generator BusSlotGenerator
	// Images, Deletions and Store serve the bus image operations.
	Images    repository.BusImageRepository
	Deletions repository.ObjectDeletionRepository
	Store     objectstore.Store
	Clock     clock.Clock
	Log       *zap.Logger
}

type catalogueAdminUsecase struct{ d CatalogueAdminDeps }

func NewCatalogueAdminUsecase(d CatalogueAdminDeps) CatalogueAdminUsecase {
	if d.Log == nil {
		d.Log = zap.NewNop()
	}
	return &catalogueAdminUsecase{d: d}
}
