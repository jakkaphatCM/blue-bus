package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

type routeRepository struct {
	routes *repo.Repository[models.Route]
}

// NewRouteRepository returns a transaction-aware RouteRepository.
func NewRouteRepository(db *repo.DB) RouteRepository {
	return &routeRepository{routes: repo.New[models.Route](db)}
}

func (r *routeRepository) Create(ctx context.Context, route *models.Route) error {
	return mapErr(r.routes.Create(ctx, route))
}

func (r *routeRepository) FindByStations(ctx context.Context, originID, destinationID uint) (*models.Route, error) {
	route, err := r.routes.First(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("origin_station_id = ? AND destination_station_id = ?", originID, destinationID)
	})
	return route, mapErr(err)
}
