package repository

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// RouteRepository reads and writes routes (one row per direction). A repeated
// origin/destination pair returns ErrRouteExists.
type RouteRepository interface {
	Create(ctx context.Context, r *models.Route) error
	// FindByStations returns ErrNotFound when that direction has no route.
	FindByStations(ctx context.Context, originID, destinationID uint) (*models.Route, error)
}
