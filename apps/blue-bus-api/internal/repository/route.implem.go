package repository

import (
	"context"
	"database/sql"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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

// routeRowColumns selects a route with both stations for routeScan; the
// joins are routeRowsQuery's.
const routeRowColumns = `routes.*,
		o.id AS o_id, o.public_id AS o_public_id, o.name_th AS o_name_th, o.name_en AS o_name_en, o.province AS o_province,
		o.address AS o_address, o.status AS o_status, o.created_at AS o_created_at, o.updated_at AS o_updated_at,
		d.id AS d_id, d.public_id AS d_public_id, d.name_th AS d_name_th, d.name_en AS d_name_en, d.province AS d_province,
		d.address AS d_address, d.status AS d_status, d.created_at AS d_created_at, d.updated_at AS d_updated_at`

type routeScan struct {
	models.Route
	O models.Station `gorm:"embedded;embeddedPrefix:o_"`
	D models.Station `gorm:"embedded;embeddedPrefix:d_"`
}

func (f routeScan) row() RouteRow {
	return RouteRow{Route: f.Route, Origin: f.O, Destination: f.D}
}

// routeRowsQuery starts a fresh query on routes joined with its origin (o)
// and destination (d) stations.
func routeRowsQuery(q *gorm.DB) *gorm.DB {
	return q.Session(&gorm.Session{NewDB: true}).Table("routes").
		Joins("JOIN stations o ON o.id = routes.origin_station_id").
		Joins("JOIN stations d ON d.id = routes.destination_station_id")
}

// routeRowsOrder is loadRouteRows' order, in Thai dictionary order
// (ThaiCollate) with the id as the last tie-breaker.
const routeRowsOrder = "o.province " + ThaiCollate + ", o.name_th " + ThaiCollate + ", d.name_th " + ThaiCollate + ", routes.id"

// loadRouteRows reads routes with both stations in one query, ordered by
// origin province, origin name, destination name (Thai dictionary order).
// cond is optional.
func loadRouteRows(q *gorm.DB, cond string, args ...any) ([]RouteRow, error) {
	return loadRouteRowsLocked(q, nil, cond, args...)
}

// loadRouteRowsLocked is loadRouteRows with an optional row lock, which
// should name the routes table only (OF routes).
func loadRouteRowsLocked(q *gorm.DB, lock *clause.Locking, cond string, args ...any) ([]RouteRow, error) {
	q = routeRowsQuery(q)
	if cond != "" {
		q = q.Where(cond, args...)
	}
	if lock != nil {
		q = q.Clauses(*lock)
	}
	var flat []routeScan
	if err := q.Select(routeRowColumns).Order(routeRowsOrder).Scan(&flat).Error; err != nil {
		return nil, err
	}
	out := make([]RouteRow, len(flat))
	for i, f := range flat {
		out[i] = f.row()
	}
	return out, nil
}

var (
	routesForUpdate = &clause.Locking{Strength: "UPDATE", Table: clause.Table{Name: "routes"}}
	routesForShare  = &clause.Locking{Strength: "SHARE", Table: clause.Table{Name: "routes"}}
)

func (r *routeRepository) findOneLocked(ctx context.Context, lock *clause.Locking, cond string, arg any) (*RouteRow, error) {
	rows, err := loadRouteRowsLocked(r.db.Conn(ctx), lock, cond, arg)
	if err != nil {
		return nil, mapErr(err)
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return &rows[0], nil
}

func (r *routeRepository) FindByPublicIDForUpdate(ctx context.Context, id string) (*RouteRow, error) {
	return r.findOneLocked(ctx, routesForUpdate, "routes.public_id = ?", id)
}

func (r *routeRepository) FindByIDForShare(ctx context.Context, id uint) (*RouteRow, error) {
	return r.findOneLocked(ctx, routesForShare, "routes.id = ?", id)
}

func (r *routeRepository) FindByPublicIDForShare(ctx context.Context, id string) (*RouteRow, error) {
	return r.findOneLocked(ctx, routesForShare, "routes.public_id = ?", id)
}

// routeSearch applies q to a routeRowsQuery: either station's name_th,
// name_en or province contains it, case-insensitively and literally.
func routeSearch(db *gorm.DB, q string) *gorm.DB {
	if q == "" {
		return db
	}
	p := containsPattern(q)
	return db.Where(`(o.name_th ILIKE ? ESCAPE '\' OR o.name_en ILIKE ? ESCAPE '\' OR o.province ILIKE ? ESCAPE '\'
		OR d.name_th ILIKE ? ESCAPE '\' OR d.name_en ILIKE ? ESCAPE '\' OR d.province ILIKE ? ESCAPE '\')`, p, p, p, p, p, p)
}

func (r *routeRepository) ListAdmin(ctx context.Context, q CatalogueQuery, now time.Time) ([]RouteListRow, StatusCounts, error) {
	var counts StatusCounts
	err := routeSearch(routeRowsQuery(r.db.Conn(ctx)), q.Q).
		Select(statusCountsSelect("routes.status")).Scan(&counts).Error
	if err != nil {
		return nil, StatusCounts{}, mapErr(err)
	}
	query := routeSearch(routeRowsQuery(r.db.Conn(ctx)), q.Q).Select(routeRowColumns+`,
		EXISTS (SELECT 1 FROM routes rv WHERE rv.origin_station_id = routes.destination_station_id
			AND rv.destination_station_id = routes.origin_station_id) AS has_reverse,
		(SELECT count(*) FROM trip_schedules s WHERE s.route_id = routes.id AND s.active) AS active_schedule_count,
		(SELECT count(*) FROM trips WHERE trips.route_id = routes.id AND `+UpcomingRouteTripPredicate+`) AS upcoming_trip_count`,
		sql.Named("now", now))
	if q.Status != nil {
		query = query.Where("routes.status = ?", *q.Status)
	}
	// GORM does not flatten an unexported embedded struct, so the route
	// columns are repeated here rather than embedding routeScan.
	var scans []struct {
		models.Route
		O                   models.Station `gorm:"embedded;embeddedPrefix:o_"`
		D                   models.Station `gorm:"embedded;embeddedPrefix:d_"`
		HasReverse          bool           `gorm:"column:has_reverse"`
		ActiveScheduleCount int            `gorm:"column:active_schedule_count"`
		UpcomingTripCount   int            `gorm:"column:upcoming_trip_count"`
	}
	if err := query.Order(routeRowsOrder).Scan(&scans).Error; err != nil {
		return nil, StatusCounts{}, mapErr(err)
	}
	out := make([]RouteListRow, len(scans))
	for i, s := range scans {
		out[i] = RouteListRow{RouteRow: RouteRow{Route: s.Route, Origin: s.O, Destination: s.D}, HasReverse: s.HasReverse,
			ActiveScheduleCount: s.ActiveScheduleCount, UpcomingTripCount: s.UpcomingTripCount}
	}
	return out, counts, nil
}

func (r *routeRepository) Usage(ctx context.Context, routeID uint, now time.Time) (RouteUsage, error) {
	u := RouteUsage{ActiveSchedules: []ScheduleUsageRow{}, UpcomingTrips: []UpcomingTripRow{}}
	conn := r.db.Conn(ctx)
	var totals struct{ AllTrips, AllSchedules int }
	err := conn.Raw(`SELECT
		(SELECT count(*) FROM trips WHERE trips.route_id = @route) AS all_trips,
		(SELECT count(*) FROM trip_schedules WHERE trip_schedules.route_id = @route) AS all_schedules`,
		sql.Named("route", routeID)).Scan(&totals).Error
	if err != nil {
		return RouteUsage{}, mapErr(err)
	}
	u.AllTrips, u.AllSchedules = totals.AllTrips, totals.AllSchedules
	err = conn.Raw(`SELECT s.public_id, to_char(s.departure_time, 'HH24:MI') AS departure_time, s.weekdays,
			b.plate_number AS bus_plate
		FROM trip_schedules s JOIN buses b ON b.id = s.bus_id
		WHERE s.route_id = ? AND s.active
		ORDER BY s.departure_time, s.id`, routeID).Scan(&u.ActiveSchedules).Error
	if err != nil {
		return RouteUsage{}, mapErr(err)
	}
	err = conn.Raw(`SELECT trips.public_id, trips.departure_at,
			(SELECT count(*) FROM trip_seats ts WHERE ts.trip_id = trips.id AND ts.status = 'booked') AS booked
		FROM trips
		WHERE trips.route_id = @route AND `+UpcomingRouteTripPredicate+`
		ORDER BY trips.departure_at, trips.id`,
		sql.Named("route", routeID), sql.Named("now", now)).Scan(&u.UpcomingTrips).Error
	if err != nil {
		return RouteUsage{}, mapErr(err)
	}
	return u, nil
}

func (r *routeRepository) Update(ctx context.Context, route *models.Route) error {
	// GORM's autoUpdateTime sets updated_at (and route.UpdatedAt) to now.
	return mapErr(r.db.Conn(ctx).Model(route).
		Select("origin_station_id", "destination_station_id", "status", "updated_at").Updates(route).Error)
}

func (r *routeRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.Conn(ctx).Where("id = ?", id).Delete(&models.Route{})
	if res.Error != nil {
		return mapErr(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
