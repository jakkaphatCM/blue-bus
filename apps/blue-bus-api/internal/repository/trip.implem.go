package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type tripRepository struct {
	db    *repo.DB
	trips *repo.Repository[models.Trip]
}

// NewTripRepository returns a transaction-aware TripRepository.
func NewTripRepository(db *repo.DB) TripRepository {
	return &tripRepository{db: db, trips: repo.New[models.Trip](db)}
}

func (r *tripRepository) Create(ctx context.Context, t *models.Trip) error {
	return mapErr(r.db.InTx(ctx, func(ctx context.Context) error {
		if err := r.trips.Create(ctx, t); err != nil {
			return err
		}
		return r.db.Conn(ctx).Exec(`INSERT INTO trip_seats (trip_id, bus_seat_id, seat_no, row_no, col_no)
			SELECT ?, id, seat_no, row_no, col_no FROM bus_seats WHERE bus_id = ?`, t.ID, t.BusID).Error
	}))
}

func (r *tripRepository) ExistsForBusAt(ctx context.Context, busID uint, departureAt time.Time) (bool, error) {
	n, err := r.trips.Count(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("bus_id = ? AND departure_at = ?", busID, departureAt)
	})
	return n > 0, mapErr(err)
}

// tripSummaryQuery selects TripSummaryRow columns. trips stays unaliased so
// BookableTrips can be applied to it.
func (r *tripRepository) tripSummaryQuery(ctx context.Context, now time.Time) *gorm.DB {
	return r.db.Conn(ctx).Table("trips").
		Select(`trips.id AS trip_id, trips.public_id, trips.departure_at, trips.arrival_at, trips.price,
			buses.bus_type, buses.layout_template AS layout, buses.row_count, buses.capacity,
			o.public_id AS origin_public_id, o.name_th AS origin_name_th, o.name_en AS origin_name_en, o.province AS origin_province,
			d.public_id AS destination_public_id, d.name_th AS destination_name_th, d.name_en AS destination_name_en, d.province AS destination_province,
			routes.origin_station_id AS route_origin_id, routes.destination_station_id AS route_destination_id,
			seats.seats_left`).
		Joins("JOIN routes ON routes.id = trips.route_id").
		Joins("JOIN stations o ON o.id = routes.origin_station_id").
		Joins("JOIN stations d ON d.id = routes.destination_station_id").
		Joins("JOIN buses ON buses.id = trips.bus_id").
		Joins(`CROSS JOIN LATERAL (
			SELECT count(*) FILTER (WHERE ? = 'available') AS seats_left
			FROM trip_seats WHERE trip_seats.trip_id = trips.id
		) seats`, SeatStateSQL(now))
}

func (r *tripRepository) FindByPublicID(ctx context.Context, publicID string) (*models.Trip, error) {
	t, err := r.trips.First(ctx, func(q *gorm.DB) *gorm.DB { return q.Where("public_id = ?", publicID) })
	return t, mapErr(err)
}

func (r *tripRepository) FindSummaryByPublicID(ctx context.Context, publicID string, now time.Time) (*TripSummaryRow, error) {
	return r.findSummary(ctx, now, "trips.public_id = ?", publicID)
}

func (r *tripRepository) FindSummaryByID(ctx context.Context, tripID uint, now time.Time) (*TripSummaryRow, error) {
	return r.findSummary(ctx, now, "trips.id = ?", tripID)
}

func (r *tripRepository) findSummary(ctx context.Context, now time.Time, cond string, arg any) (*TripSummaryRow, error) {
	var rows []TripSummaryRow
	if err := r.tripSummaryQuery(ctx, now).Where(cond, arg).Limit(1).Scan(&rows).Error; err != nil {
		return nil, mapErr(err)
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return &rows[0], nil
}

func (r *tripRepository) IsBookable(ctx context.Context, tripID uint, now time.Time) (bool, error) {
	n, err := r.trips.Count(ctx, BookableTrips(now), func(q *gorm.DB) *gorm.DB {
		return q.Where("trips.id = ?", tripID)
	})
	return n > 0, mapErr(err)
}

func (r *tripRepository) IsOpenForBooking(ctx context.Context, tripID uint) (bool, error) {
	n, err := r.trips.Count(ctx, OpenForBooking(), func(q *gorm.DB) *gorm.DB {
		return q.Where("trips.id = ?", tripID)
	})
	return n > 0, mapErr(err)
}

func (r *tripRepository) SearchBookable(ctx context.Context, q TripSearch, now time.Time) ([]TripSummaryRow, error) {
	var rows []TripSummaryRow
	err := r.tripSummaryQuery(ctx, now).
		Where("routes.origin_station_id = ? AND routes.destination_station_id = ?", q.OriginID, q.DestinationID).
		Where("routes.status = ?", enums.CatalogueStatusActive). // RTE-02: inactive routes leave search
		Where("trips.departure_at >= ? AND trips.departure_at < ?", q.From, q.To).
		Scopes(BookableTrips(now)).
		Order("trips.departure_at, trips.id").
		Scan(&rows).Error
	return rows, mapErr(err)
}

func (r *tripRepository) ListDepartingBetween(ctx context.Context, from, to time.Time) ([]TripDetailRow, error) {
	var trips []models.Trip
	err := r.db.Conn(ctx).Where("trips.departure_at >= ? AND trips.departure_at < ?", from, to).
		Order("trips.departure_at, trips.id").Find(&trips).Error
	if err != nil {
		return nil, mapErr(err)
	}
	rows, err := hydrateTrips(r.db.Conn(ctx), trips)
	return rows, mapErr(err)
}
