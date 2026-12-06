package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

type routeRepository struct {
	db     *repo.DB
	routes *repo.Repository[models.Route]
}

// NewRouteRepository returns a transaction-aware RouteRepository.
func NewRouteRepository(db *repo.DB) RouteRepository {
	return &routeRepository{db: db, routes: repo.New[models.Route](db)}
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

func (r *routeRepository) FindByID(ctx context.Context, id uint) (*RouteRow, error) {
	return r.findOne(ctx, "routes.id = ?", id)
}

func (r *routeRepository) FindByPublicID(ctx context.Context, id string) (*RouteRow, error) {
	return r.findOne(ctx, "routes.public_id = ?", id)
}

func (r *routeRepository) findOne(ctx context.Context, cond string, arg any) (*RouteRow, error) {
	rows, err := loadRouteRows(r.db.Conn(ctx), cond, arg)
	if err != nil {
		return nil, mapErr(err)
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return &rows[0], nil
}

func (r *routeRepository) ListAll(ctx context.Context) ([]RouteRow, error) {
	rows, err := loadRouteRows(r.db.Conn(ctx), "")
	return rows, mapErr(err)
}

// loadRouteRows reads routes with both stations in one query, ordered by
// origin province, origin name, destination name. cond is optional.
func loadRouteRows(q *gorm.DB, cond string, args ...any) ([]RouteRow, error) {
	q = q.Session(&gorm.Session{NewDB: true}).Table("routes").
		Joins("JOIN stations o ON o.id = routes.origin_station_id").
		Joins("JOIN stations d ON d.id = routes.destination_station_id")
	if cond != "" {
		q = q.Where(cond, args...)
	}
	var flat []struct {
		models.Route
		O models.Station `gorm:"embedded;embeddedPrefix:o_"`
		D models.Station `gorm:"embedded;embeddedPrefix:d_"`
	}
	err := q.Select(`routes.*,
		o.id AS o_id, o.public_id AS o_public_id, o.name_th AS o_name_th, o.name_en AS o_name_en, o.province AS o_province,
		o.address AS o_address, o.status AS o_status, o.created_at AS o_created_at, o.updated_at AS o_updated_at,
		d.id AS d_id, d.public_id AS d_public_id, d.name_th AS d_name_th, d.name_en AS d_name_en, d.province AS d_province,
		d.address AS d_address, d.status AS d_status, d.created_at AS d_created_at, d.updated_at AS d_updated_at`).
		Order("o.province, o.name_th, d.name_th, routes.id").Scan(&flat).Error
	if err != nil {
		return nil, err
	}
	out := make([]RouteRow, len(flat))
	for i, f := range flat {
		out[i] = RouteRow{Route: f.Route, Origin: f.O, Destination: f.D}
	}
	return out, nil
}
