package repository

import (
	"context"
	"database/sql"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type busRepository struct {
	db    *repo.DB
	buses *repo.Repository[models.Bus]
	seats *repo.Repository[models.BusSeat]
}

// NewBusRepository returns a transaction-aware BusRepository.
func NewBusRepository(db *repo.DB) BusRepository {
	return &busRepository{
		db:    db,
		buses: repo.New[models.Bus](db),
		seats: repo.New[models.BusSeat](db),
	}
}

func (r *busRepository) CreateWithSeats(ctx context.Context, b *models.Bus, seats []seatlayout.Seat) error {
	if len(seats) == 0 {
		return ErrNoSeats
	}
	b.Capacity = len(seats)
	return r.db.InTx(ctx, func(ctx context.Context) error {
		if err := r.buses.Create(ctx, b); err != nil {
			return mapErr(err)
		}
		rows := make([]*models.BusSeat, len(seats))
		for i, s := range seats {
			rows[i] = &models.BusSeat{BusID: b.ID, SeatNo: s.SeatNo, RowNo: s.Row, ColNo: s.Col}
		}
		return mapErr(r.seats.CreateMany(ctx, rows))
	})
}

func (r *busRepository) FindByPlate(ctx context.Context, plate string) (*models.Bus, error) {
	b, err := r.buses.First(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("plate_number = ?", plate)
	})
	return b, mapErr(err)
}

func (r *busRepository) Rename(ctx context.Context, b *models.Bus, plate string) error {
	if err := r.buses.Updates(ctx, b, map[string]any{"plate_number": plate}); err != nil {
		return mapErr(err)
	}
	b.PlateNumber = plate
	return nil
}

func (r *busRepository) FindByID(ctx context.Context, id uint) (*models.Bus, error) {
	b, err := r.buses.First(ctx, func(q *gorm.DB) *gorm.DB { return q.Where("id = ?", id) })
	return b, mapErr(err)
}

func (r *busRepository) FindByPublicID(ctx context.Context, id string) (*models.Bus, error) {
	b, err := r.buses.First(ctx, func(q *gorm.DB) *gorm.DB { return q.Where("public_id = ?", id) })
	return b, mapErr(err)
}

func (r *busRepository) ListAll(ctx context.Context, status *enums.CatalogueStatus) ([]models.Bus, error) {
	out, err := r.buses.Find(ctx, func(q *gorm.DB) *gorm.DB {
		if status != nil {
			q = q.Where("status = ?", *status)
		}
		return q.Order("plate_number, id")
	})
	return out, mapErr(err)
}

func (r *busRepository) LockNoKeyUpdate(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	var locked []uint
	return mapErr(r.db.Conn(ctx).Model(&models.Bus{}).Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).
		Where("id IN ?", ids).Order("id").Pluck("id", &locked).Error)
}

func (r *busRepository) LockKeyShare(ctx context.Context, id uint) (*models.Bus, error) {
	b, err := r.buses.First(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Clauses(clause.Locking{Strength: "KEY SHARE"}).Where("id = ?", id)
	})
	return b, mapErr(err)
}

func (r *busRepository) FindByPublicIDForUpdate(ctx context.Context, publicID string) (*models.Bus, error) {
	b, err := r.buses.First(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Clauses(clause.Locking{Strength: "UPDATE"}).Where("public_id = ?", publicID)
	})
	return b, mapErr(err)
}

func busSearch(db *gorm.DB, q BusListQuery) *gorm.DB {
	if q.Q != "" {
		db = db.Where(`buses.plate_number ILIKE ? ESCAPE '\'`, containsPattern(q.Q))
	}
	if q.Type != nil {
		db = db.Where("buses.bus_type = ?", *q.Type)
	}
	return db
}

func (r *busRepository) ListAdmin(ctx context.Context, q BusListQuery, now time.Time) ([]BusListRow, StatusCounts, error) {
	var counts StatusCounts
	err := busSearch(r.db.Conn(ctx).Model(&models.Bus{}), q).Select(statusCountsSelect("buses.status")).Scan(&counts).Error
	if err != nil {
		return nil, StatusCounts{}, mapErr(err)
	}
	query := busSearch(r.db.Conn(ctx).Model(&models.Bus{}), q).Select(`buses.*,
		(SELECT count(*) FROM trip_schedules s WHERE s.bus_id = buses.id AND s.active) AS active_schedule_count,
		(SELECT count(*) FROM trips WHERE trips.bus_id = buses.id AND `+UpcomingTripPredicate+`) AS upcoming_trip_count`,
		sql.Named("now", now))
	if q.Status != nil {
		query = query.Where("buses.status = ?", *q.Status)
	}
	var out []BusListRow
	if err := query.Order("buses.plate_number " + ThaiCollate + ", buses.id").Scan(&out).Error; err != nil {
		return nil, StatusCounts{}, mapErr(err)
	}
	return out, counts, nil
}

// routeEndsCols selects RouteEndsRow from the stations aliased o (origin)
// and d (destination).
const routeEndsCols = `o.public_id AS origin_public_id, o.name_th AS origin_name_th, o.name_en AS origin_name_en,
			o.province AS origin_province, o.address AS origin_address,
			d.public_id AS destination_public_id, d.name_th AS destination_name_th, d.name_en AS destination_name_en,
			d.province AS destination_province, d.address AS destination_address`

func (r *busRepository) Usage(ctx context.Context, busID uint, now time.Time) (BusUsage, error) {
	u := BusUsage{ActiveSchedules: []BusScheduleUsageRow{}, UpcomingTrips: []BusUpcomingTripRow{}}
	conn := r.db.Conn(ctx)
	var totals struct{ AllTrips, AllSchedules int }
	err := conn.Raw(`SELECT
		(SELECT count(*) FROM trips WHERE trips.bus_id = @bus) AS all_trips,
		(SELECT count(*) FROM trip_schedules WHERE trip_schedules.bus_id = @bus) AS all_schedules`,
		sql.Named("bus", busID)).Scan(&totals).Error
	if err != nil {
		return BusUsage{}, mapErr(err)
	}
	u.AllTrips, u.AllSchedules = totals.AllTrips, totals.AllSchedules
	err = conn.Raw(`SELECT s.public_id, to_char(s.departure_time, 'HH24:MI') AS departure_time, s.weekdays,
			`+routeEndsCols+`
		FROM trip_schedules s
		JOIN routes ro ON ro.id = s.route_id
		JOIN stations o ON o.id = ro.origin_station_id
		JOIN stations d ON d.id = ro.destination_station_id
		WHERE s.bus_id = ? AND s.active
		ORDER BY s.departure_time, s.id`, busID).Scan(&u.ActiveSchedules).Error
	if err != nil {
		return BusUsage{}, mapErr(err)
	}
	err = conn.Raw(`SELECT trips.id AS trip_id, trips.public_id, trips.departure_at, trips.status,
			`+routeEndsCols+`,
			(SELECT count(*) FROM trip_seats ts WHERE ts.trip_id = trips.id AND ts.status = 'booked') AS booked,
			(SELECT count(*) FROM booking_items bi WHERE bi.trip_id = trips.id) AS booking_rows
		FROM trips
		JOIN routes ro ON ro.id = trips.route_id
		JOIN stations o ON o.id = ro.origin_station_id
		JOIN stations d ON d.id = ro.destination_station_id
		WHERE trips.bus_id = @bus AND `+UpcomingTripPredicate+`
		ORDER BY trips.departure_at, trips.id`,
		sql.Named("bus", busID), sql.Named("now", now)).Scan(&u.UpcomingTrips).Error
	if err != nil {
		return BusUsage{}, mapErr(err)
	}
	return u, nil
}

func (r *busRepository) Seats(ctx context.Context, busID uint) ([]models.BusSeat, error) {
	out, err := r.seats.Find(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("bus_id = ?", busID).Order("row_no, col_no")
	})
	return out, mapErr(err)
}

func (r *busRepository) UpdateInfo(ctx context.Context, b *models.Bus) error {
	// GORM's autoUpdateTime sets updated_at (and b.UpdatedAt) to now.
	return mapErr(r.db.Conn(ctx).Model(b).Select("plate_number", "bus_type", "show_images", "updated_at").Updates(b).Error)
}

func (r *busRepository) ReplaceSeats(ctx context.Context, b *models.Bus, seats []seatlayout.Seat) error {
	if len(seats) == 0 {
		return ErrNoSeats
	}
	return r.db.InTx(ctx, func(ctx context.Context) error {
		if err := mapErr(r.db.Conn(ctx).Where("bus_id = ?", b.ID).Delete(&models.BusSeat{}).Error); err != nil {
			return err
		}
		rows := make([]*models.BusSeat, len(seats))
		for i, s := range seats {
			rows[i] = &models.BusSeat{BusID: b.ID, SeatNo: s.SeatNo, RowNo: s.Row, ColNo: s.Col}
		}
		if err := mapErr(r.seats.CreateMany(ctx, rows)); err != nil {
			return err
		}
		err := r.db.Conn(ctx).Model(b).Select("layout_template", "row_count", "capacity", "updated_at").
			Updates(map[string]any{"layout_template": b.LayoutTemplate, "row_count": b.RowCount, "capacity": len(seats), "updated_at": time.Now()}).Error
		if err != nil {
			return mapErr(err)
		}
		b.Capacity = len(seats)
		return nil
	})
}

func (r *busRepository) SetStatus(ctx context.Context, id uint, s enums.CatalogueStatus) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Bus{}).Where("id = ?", id).
		Updates(map[string]any{"status": s, "updated_at": time.Now()}).Error)
}

func (r *busRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.Conn(ctx).Where("id = ?", id).Delete(&models.Bus{})
	if res.Error != nil {
		return mapErr(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
