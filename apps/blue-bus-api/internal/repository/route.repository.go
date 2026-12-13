package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// RouteRow is a route with its origin and destination stations.
type RouteRow struct {
	Route       models.Route
	Origin      models.Station
	Destination models.Station
}

// Usable reports whether the route and both its stations are active.
func (r RouteRow) Usable() bool {
	return r.Route.Status == enums.CatalogueStatusActive &&
		r.Origin.Status == enums.CatalogueStatusActive &&
		r.Destination.Status == enums.CatalogueStatusActive
}

// RouteRepository reads and writes routes (one row per direction). A repeated
// origin/destination pair returns ErrRouteExists.
type RouteRepository interface {
	Create(ctx context.Context, r *models.Route) error
	// FindByStations returns ErrNotFound when that direction has no route.
	FindByStations(ctx context.Context, originID, destinationID uint) (*models.Route, error)
	// FindByID returns the route with its stations, or ErrNotFound.
	FindByID(ctx context.Context, id uint) (*RouteRow, error)
	// FindByPublicID returns the route with its stations, or ErrNotFound.
	FindByPublicID(ctx context.Context, id string) (*RouteRow, error)
	// ListAll returns every route ordered by origin province, origin name,
	// destination name.
	ListAll(ctx context.Context) ([]RouteRow, error)

	// ListAdmin lists routes in ListAll order with their admin counts and the
	// tab counts (q applies to them, the status filter does not).
	ListAdmin(ctx context.Context, q CatalogueQuery, now time.Time) ([]RouteListRow, StatusCounts, error)
	// Usage returns what refers to the route: its active slots, its upcoming
	// trips (UpcomingRouteTripPredicate) and the totals of trips and slots.
	Usage(ctx context.Context, routeID uint, now time.Time) (RouteUsage, error)
	// FindByPublicIDForUpdate locks the route row FOR UPDATE OF routes (the
	// stations are read, not locked), or returns ErrNotFound.
	FindByPublicIDForUpdate(ctx context.Context, id string) (*RouteRow, error)
	// FindByIDForShare locks the route row FOR SHARE OF routes, or returns
	// ErrNotFound.
	FindByIDForShare(ctx context.Context, id uint) (*RouteRow, error)
	// FindByPublicIDForShare locks the route row FOR SHARE OF routes, or
	// returns ErrNotFound.
	FindByPublicIDForShare(ctx context.Context, id string) (*RouteRow, error)
	// Update saves the stations and status of r and sets updated_at; a
	// repeated pair returns ErrRouteExists.
	Update(ctx context.Context, r *models.Route) error
	// Delete removes the route: ErrReferenced when a trip or slot still uses
	// it, ErrNotFound when it is missing.
	Delete(ctx context.Context, id uint) error
}

// RouteListRow is a route in the admin list. HasReverse reports whether the
// opposite direction exists (any status).
type RouteListRow struct {
	RouteRow
	HasReverse          bool
	ActiveScheduleCount int
	UpcomingTripCount   int
}

// RouteUsage is what refers to a route. ActiveSchedules are ordered by
// departure time, UpcomingTrips by departure_at, id; AllTrips and
// AllSchedules count every status.
type RouteUsage struct {
	ActiveSchedules []ScheduleUsageRow
	UpcomingTrips   []UpcomingTripRow
	AllTrips        int
	AllSchedules    int
}

// ScheduleUsageRow is an active slot on a route. DepartureTime is "HH:MM"
// Bangkok wall-clock time.
type ScheduleUsageRow struct {
	PublicID      string
	DepartureTime string
	Weekdays      int16
	BusPlate      string
}

// UpcomingTripRow is an upcoming trip on a route; Booked counts its booked
// seats.
type UpcomingTripRow struct {
	PublicID    string
	DepartureAt time.Time
	Booked      int
}
