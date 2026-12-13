package repository

import (
	"context"
	"slices"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

type tripScheduleRepository struct {
	db        *repo.DB
	schedules *repo.Repository[models.TripSchedule]
}

// NewTripScheduleRepository returns a transaction-aware TripScheduleRepository.
func NewTripScheduleRepository(db *repo.DB) TripScheduleRepository {
	return &tripScheduleRepository{db: db, schedules: repo.New[models.TripSchedule](db)}
}

func (r *tripScheduleRepository) Create(ctx context.Context, s *models.TripSchedule) error {
	return mapErr(r.schedules.Create(ctx, s))
}

func (r *tripScheduleRepository) Save(ctx context.Context, s *models.TripSchedule) error {
	return mapErr(r.schedules.Save(ctx, s))
}

func (r *tripScheduleRepository) Delete(ctx context.Context, id uint) error {
	return mapErr(r.schedules.DeleteByID(ctx, id))
}

func (r *tripScheduleRepository) FindByPublicID(ctx context.Context, id string) (*models.TripSchedule, error) {
	s, err := r.schedules.First(ctx, func(q *gorm.DB) *gorm.DB { return q.Where("public_id = ?", id) })
	return s, mapErr(err)
}

func (r *tripScheduleRepository) lockByID(ctx context.Context, id uint, strength string) (*models.TripSchedule, error) {
	var s models.TripSchedule
	err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: strength}).Where("id = ?", id).First(&s).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &s, nil
}

func (r *tripScheduleRepository) FindByIDForUpdate(ctx context.Context, id uint) (*models.TripSchedule, error) {
	return r.lockByID(ctx, id, "UPDATE")
}

func (r *tripScheduleRepository) FindByIDForShare(ctx context.Context, id uint) (*models.TripSchedule, error) {
	return r.lockByID(ctx, id, "SHARE")
}

func (r *tripScheduleRepository) ListActive(ctx context.Context) ([]models.TripSchedule, error) {
	out, err := r.schedules.Find(ctx, func(q *gorm.DB) *gorm.DB { return q.Where("active").Order("id") })
	return out, mapErr(err)
}

func (r *tripScheduleRepository) ListActiveByBus(ctx context.Context, busID uint) ([]models.TripSchedule, error) {
	out, err := r.schedules.Find(ctx, func(q *gorm.DB) *gorm.DB { return q.Where("active AND bus_id = ?", busID).Order("id") })
	return out, mapErr(err)
}

func (r *tripScheduleRepository) ListAll(ctx context.Context, routeID *uint) ([]ScheduleRow, error) {
	q := r.db.Conn(ctx).Model(&models.TripSchedule{}).
		Joins("JOIN routes ON routes.id = trip_schedules.route_id").
		Joins("JOIN stations o ON o.id = routes.origin_station_id").
		Joins("JOIN stations d ON d.id = routes.destination_station_id")
	if routeID != nil {
		q = q.Where("trip_schedules.route_id = ?", *routeID)
	}
	var schedules []models.TripSchedule
	err := q.Select("trip_schedules.*").
		Order("o.province " + ThaiCollate + ", o.name_th " + ThaiCollate + ", d.name_th " + ThaiCollate +
			", trip_schedules.departure_time, trip_schedules.id").
		Find(&schedules).Error
	if err != nil {
		return nil, mapErr(err)
	}
	if len(schedules) == 0 {
		return nil, nil
	}
	routeIDs, busIDs := make([]uint, 0, len(schedules)), make([]uint, 0, len(schedules))
	for _, s := range schedules {
		routeIDs = append(routeIDs, s.RouteID)
		busIDs = append(busIDs, s.BusID)
	}
	routes, err := loadRouteRows(r.db.Conn(ctx), "routes.id IN ?", routeIDs)
	if err != nil {
		return nil, mapErr(err)
	}
	routeByID := make(map[uint]RouteRow, len(routes))
	for _, rt := range routes {
		routeByID[rt.Route.ID] = rt
	}
	var buses []models.Bus
	if err := r.db.Conn(ctx).Where("id IN ?", slices.Compact(slices.Sorted(slices.Values(busIDs)))).Find(&buses).Error; err != nil {
		return nil, mapErr(err)
	}
	busByID := make(map[uint]models.Bus, len(buses))
	for _, b := range buses {
		busByID[b.ID] = b
	}
	out := make([]ScheduleRow, len(schedules))
	for i, s := range schedules {
		rt := routeByID[s.RouteID]
		out[i] = ScheduleRow{
			Schedule: s, Origin: rt.Origin, Destination: rt.Destination,
			RouteStatus: rt.Route.Status, Bus: busByID[s.BusID],
		}
	}
	return out, nil
}
