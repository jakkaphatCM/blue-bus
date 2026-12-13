package usecase

import (
	"context"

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

// CatalogueAdminUsecase manages stations and routes (Admin only). Every write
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
}

type CatalogueAdminDeps struct {
	Tx       TxRunner
	Stations repository.StationRepository
	Routes   repository.RouteRepository
	Clock    clock.Clock
}

type catalogueAdminUsecase struct{ d CatalogueAdminDeps }

func NewCatalogueAdminUsecase(d CatalogueAdminDeps) CatalogueAdminUsecase {
	return &catalogueAdminUsecase{d: d}
}
