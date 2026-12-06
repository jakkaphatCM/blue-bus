package repository

import (
	"context"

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
}
