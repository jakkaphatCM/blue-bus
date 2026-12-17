package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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
		return materializeSeats(r.db.Conn(ctx), t.ID, t.BusID, 0)
	}))
}

// materializeSeats copies the bus's seat layout into the trip's trip_seats
// rows, each starting at version. Trip creation (version 0) and a bus change
// on edit (versions carried forward) both use it.
func materializeSeats(conn *gorm.DB, tripID, busID uint, version int64) error {
	return conn.Exec(`INSERT INTO trip_seats (trip_id, bus_seat_id, seat_no, row_no, col_no, version)
		SELECT ?, id, seat_no, row_no, col_no, ? FROM bus_seats WHERE bus_id = ?`, tripID, version, busID).Error
}

func (r *tripRepository) Update(ctx context.Context, t *models.Trip) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Trip{}).Where("id = ?", t.ID).Updates(map[string]any{
		"route_id": t.RouteID, "bus_id": t.BusID, "departure_at": t.DepartureAt, "arrival_at": t.ArrivalAt,
		"price": t.Price, "schedule_override": t.ScheduleOverride,
	}).Error)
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
		Select(`trips.id AS trip_id, trips.bus_id, trips.public_id, trips.departure_at, trips.arrival_at, trips.price, trips.status AS trip_status,
			buses.bus_type, buses.layout_template AS layout, buses.row_count, buses.capacity, buses.show_images,
			o.public_id AS origin_public_id, o.name_th AS origin_name_th, o.name_en AS origin_name_en, o.province AS origin_province, o.address AS origin_address,
			d.public_id AS destination_public_id, d.name_th AS destination_name_th, d.name_en AS destination_name_en, d.province AS destination_province, d.address AS destination_address,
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

func (r *tripRepository) IsStillScheduled(ctx context.Context, tripID uint) (bool, error) {
	n, err := r.trips.Count(ctx, StillScheduled(), func(q *gorm.DB) *gorm.DB {
		return q.Where("trips.id = ?", tripID)
	})
	return n > 0, mapErr(err)
}

func (r *tripRepository) IsCancelled(ctx context.Context, tripID uint) (bool, error) {
	var n int64
	err := r.db.Conn(ctx).Model(&models.Trip{}).
		Where("id = ? AND status = ?", tripID, enums.TripStatusCancelled).Count(&n).Error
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

func (r *tripRepository) ScheduleTripsAfter(ctx context.Context, scheduleID uint, now time.Time) ([]models.Trip, error) {
	out, err := r.trips.Find(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("schedule_id = ? AND status = ? AND departure_at > ?", scheduleID, enums.TripStatusScheduled, now).
			Order("departure_at, id")
	})
	return out, mapErr(err)
}

func (r *tripRepository) LockByIDs(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	var locked []uint
	return mapErr(r.db.Conn(ctx).Model(&models.Trip{}).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id IN ?", ids).Order("id").Pluck("id", &locked).Error)
}

func (r *tripRepository) Activity(ctx context.Context, tripIDs []uint, now time.Time) (map[uint]TripActivity, error) {
	out := make(map[uint]TripActivity, len(tripIDs))
	for _, id := range tripIDs {
		out[id] = TripActivity{}
	}
	if len(tripIDs) == 0 {
		return out, nil
	}
	conn := r.db.Conn(ctx)

	var items []struct {
		TripID uint
		Live   bool
	}
	err := conn.Table("booking_items").
		Select(`booking_items.trip_id,
			bool_or(bookings.status = 'confirmed' OR (bookings.status = 'pending_payment' AND bookings.expires_at > ?)) AS live`, now).
		Joins("JOIN bookings ON bookings.id = booking_items.booking_id").
		Where("booking_items.trip_id IN ?", tripIDs).Group("booking_items.trip_id").Scan(&items).Error
	if err != nil {
		return nil, mapErr(err)
	}
	for _, it := range items {
		a := out[it.TripID]
		a.History, a.Live = true, a.Live || it.Live
		out[it.TripID] = a
	}

	var held []uint
	err = conn.Table("trip_seats").Where("trip_id IN ? AND hold_id IS NOT NULL AND held_until > ?", tripIDs, now).
		Distinct().Pluck("trip_id", &held).Error
	if err != nil {
		return nil, mapErr(err)
	}
	for _, id := range held {
		a := out[id]
		a.Live = true
		out[id] = a
	}

	var blocked []uint
	err = conn.Table("trip_seats").Where("trip_id IN ? AND status = ?", tripIDs, enums.SeatStatusBlocked).
		Distinct().Pluck("trip_id", &blocked).Error
	if err != nil {
		return nil, mapErr(err)
	}
	for _, id := range blocked {
		a := out[id]
		a.Blocked = true
		out[id] = a
	}

	var sold []struct {
		TripID uint
		N      int
	}
	err = conn.Table("trip_seats").Select("trip_id, count(*) AS n").
		Where("trip_id IN ? AND status = ?", tripIDs, enums.SeatStatusBooked).Group("trip_id").Scan(&sold).Error
	if err != nil {
		return nil, mapErr(err)
	}
	for _, s := range sold {
		a := out[s.TripID]
		a.SeatsSold = s.N
		out[s.TripID] = a
	}

	var staff []struct {
		TripID uint
		Name   string
	}
	err = conn.Table("trip_staff_assignments").Select("trip_staff_assignments.trip_id, users.name").
		Joins("JOIN users ON users.id = trip_staff_assignments.user_id").
		Where("trip_staff_assignments.trip_id IN ?", tripIDs).Order("users.name, users.id").Scan(&staff).Error
	if err != nil {
		return nil, mapErr(err)
	}
	for _, s := range staff {
		a := out[s.TripID]
		a.History = true
		a.Staff = append(a.Staff, s.Name)
		out[s.TripID] = a
	}
	return out, nil
}

func (r *tripRepository) Delete(ctx context.Context, id uint) error {
	return mapErr(r.trips.DeleteByID(ctx, id))
}

func (r *tripRepository) CancelAndDetach(ctx context.Context, id uint) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Trip{}).Where("id = ?", id).
		Updates(map[string]any{"status": enums.TripStatusCancelled, "schedule_id": nil, "service_date": nil}).Error)
}

func (r *tripRepository) DetachSchedule(ctx context.Context, scheduleID uint) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Trip{}).Where("schedule_id = ?", scheduleID).
		Updates(map[string]any{"schedule_id": nil, "service_date": nil}).Error)
}

func (r *tripRepository) AdoptForSchedule(ctx context.Context, scheduleID uint, serviceDate time.Time,
	routeID, busID uint, departureAt time.Time) (bool, error) {
	res := r.db.Conn(ctx).Exec(`UPDATE trips SET schedule_id = ?, service_date = ?, updated_at = now()
WHERE schedule_id IS NULL AND status = ? AND route_id = ? AND bus_id = ? AND departure_at = ?
AND NOT EXISTS (SELECT 1 FROM trips t WHERE t.schedule_id = ? AND t.service_date = ?)`,
		scheduleID, serviceDate.Format("2006-01-02"), enums.TripStatusScheduled, routeID, busID, departureAt,
		scheduleID, serviceDate.Format("2006-01-02"))
	if res.Error != nil {
		return false, mapErr(res.Error)
	}
	return res.RowsAffected > 0, nil
}

func (r *tripRepository) SetBookingOpen(ctx context.Context, id uint, open bool) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Trip{}).Where("id = ?", id).
		Updates(map[string]any{"booking_open": open, "schedule_override": true}).Error)
}

func (r *tripRepository) FindByIDForUpdate(ctx context.Context, id uint) (*models.Trip, error) {
	var t models.Trip
	err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&t).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &t, nil
}

func (r *tripRepository) LockForShare(ctx context.Context, id uint) (*models.Trip, error) {
	var t models.Trip
	err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "SHARE"}).Where("id = ?", id).Take(&t).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &t, nil
}

func (r *tripRepository) SetStatus(ctx context.Context, id uint, s enums.TripStatus) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Trip{}).Where("id = ?", id).Update("status", s).Error)
}

func (r *tripRepository) MarkCancelled(ctx context.Context, id uint) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Trip{}).Where("id = ?", id).
		Updates(map[string]any{"status": enums.TripStatusCancelled, "schedule_override": true}).Error)
}

func (r *tripRepository) UpdatePrice(ctx context.Context, id uint, price decimal.Decimal) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Trip{}).Where("id = ?", id).Update("price", price).Error)
}

func (r *tripRepository) ScheduleDays(ctx context.Context, scheduleIDs []uint, from, to time.Time) (map[uint]map[string]models.Trip, error) {
	out := make(map[uint]map[string]models.Trip)
	if len(scheduleIDs) == 0 {
		return out, nil
	}
	var trips []models.Trip
	err := r.db.Conn(ctx).Where("schedule_id IN ? AND service_date >= ? AND service_date <= ?",
		scheduleIDs, from.Format("2006-01-02"), to.Format("2006-01-02")).Find(&trips).Error
	if err != nil {
		return nil, mapErr(err)
	}
	for _, t := range trips {
		if t.ScheduleID == nil || t.ServiceDate == nil {
			continue
		}
		days := out[*t.ScheduleID]
		if days == nil {
			days = make(map[string]models.Trip)
			out[*t.ScheduleID] = days
		}
		days[t.ServiceDate.Format("2006-01-02")] = t
	}
	return out, nil
}

func (r *tripRepository) ExistsScheduleDay(ctx context.Context, scheduleID uint, serviceDate time.Time) (bool, error) {
	n, err := r.trips.Count(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("schedule_id = ? AND service_date = ?", scheduleID, serviceDate.Format("2006-01-02"))
	})
	return n > 0, mapErr(err)
}

func (r *tripRepository) OverlappingTrips(ctx context.Context, busIDs []uint, from, to time.Time) ([]TripDetailRow, error) {
	if len(busIDs) == 0 {
		return nil, nil
	}
	var trips []models.Trip
	err := r.db.Conn(ctx).
		Where("bus_id IN ? AND status <> ? AND tstzrange(departure_at, arrival_at) && tstzrange(?::timestamptz, ?::timestamptz)",
			busIDs, enums.TripStatusCancelled, from, to).
		Order("departure_at, id").Find(&trips).Error
	if err != nil {
		return nil, mapErr(err)
	}
	rows, err := hydrateTrips(r.db.Conn(ctx), trips)
	return rows, mapErr(err)
}

// dayScope applies the filters of the admin trip list (not paging).
func (r *tripRepository) dayScope(ctx context.Context, q AdminTripQuery) *gorm.DB {
	db := r.db.Conn(ctx).Model(&models.Trip{}).
		Where("trips.departure_at >= ? AND trips.departure_at < ?", q.From, q.To)
	if q.OriginProvince != nil {
		db = db.Where(`trips.route_id IN (SELECT routes.id FROM routes JOIN stations o ON o.id = routes.origin_station_id
			WHERE o.province = ?)`, *q.OriginProvince)
	}
	if q.RouteID != nil {
		db = db.Where("trips.route_id = ?", *q.RouteID)
	}
	if q.Status != nil {
		db = db.Where("trips.status = ?", *q.Status)
	}
	return db
}

func (r *tripRepository) CountDay(ctx context.Context, q AdminTripQuery) (int64, error) {
	var n int64
	if err := r.dayScope(ctx, q).Count(&n).Error; err != nil {
		return 0, mapErr(err)
	}
	return n, nil
}

func (r *tripRepository) ListDay(ctx context.Context, q AdminTripQuery) ([]AdminTripRow, error) {
	db := r.dayScope(ctx, q).Order("trips.departure_at, trips.id")
	if q.Limit > 0 {
		db = db.Limit(q.Limit).Offset(q.Offset)
	}
	var trips []models.Trip
	if err := db.Find(&trips).Error; err != nil {
		return nil, mapErr(err)
	}
	if len(trips) == 0 {
		return nil, nil
	}
	return r.adminRows(ctx, trips)
}

// ListForStaff orders by departure_at, id, which already puts the carried-over
// departed trips (they left before from) first.
func (r *tripRepository) ListForStaff(ctx context.Context, user models.User, from, to time.Time) ([]AdminTripRow, error) {
	var trips []models.Trip
	err := r.db.Conn(ctx).Model(&models.Trip{}).Scopes(StaffTripScope(user)).
		Where(`((trips.departure_at >= @from AND trips.departure_at < @to)
			OR (trips.status = 'departed' AND trips.departure_at < @from))`, sql.Named("from", from), sql.Named("to", to)).
		Order("trips.departure_at, trips.id").
		Find(&trips).Error
	if err != nil {
		return nil, mapErr(err)
	}
	if len(trips) == 0 {
		return nil, nil
	}
	return r.adminRows(ctx, trips)
}

// ListUpcomingForStaff is ListForStaff's window without the carried-over clause.
func (r *tripRepository) ListUpcomingForStaff(ctx context.Context, user models.User, from, to time.Time) ([]AdminTripRow, error) {
	var trips []models.Trip
	err := r.db.Conn(ctx).Model(&models.Trip{}).Scopes(StaffTripScope(user)).
		Where("trips.departure_at >= ? AND trips.departure_at < ?", from, to).
		Order("trips.departure_at, trips.id").
		Find(&trips).Error
	if err != nil {
		return nil, mapErr(err)
	}
	if len(trips) == 0 {
		return nil, nil
	}
	return r.adminRows(ctx, trips)
}

func (r *tripRepository) NextScheduled(ctx context.Context, now time.Time, limit int) ([]AdminTripRow, error) {
	var trips []models.Trip
	err := r.db.Conn(ctx).Model(&models.Trip{}).
		Where("trips.status = ? AND trips.departure_at > ?", enums.TripStatusScheduled, now).
		Order("trips.departure_at, trips.id").Limit(limit).Find(&trips).Error
	if err != nil {
		return nil, mapErr(err)
	}
	if len(trips) == 0 {
		return nil, nil
	}
	return r.adminRows(ctx, trips)
}

func (r *tripRepository) IDsDepartingBetween(ctx context.Context, from, to time.Time) ([]uint, error) {
	var ids []uint
	err := r.db.Conn(ctx).Model(&models.Trip{}).
		Where("trips.departure_at >= ? AND trips.departure_at < ? AND trips.status <> ?", from, to, enums.TripStatusCancelled).
		Order("trips.departure_at, trips.id").Pluck("trips.id", &ids).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return ids, nil
}

// adminRows decorates trips with their stations, bus, seat counts and slot
// public ID, keeping their order.
func (r *tripRepository) adminRows(ctx context.Context, trips []models.Trip) ([]AdminTripRow, error) {
	details, err := hydrateTrips(r.db.Conn(ctx), trips)
	if err != nil {
		return nil, mapErr(err)
	}
	ids := make([]uint, len(trips))
	var scheduleIDs []uint
	for i, t := range trips {
		ids[i] = t.ID
		if t.ScheduleID != nil {
			scheduleIDs = append(scheduleIDs, *t.ScheduleID)
		}
	}
	var counts []struct {
		TripID   uint
		Capacity int
		Sold     int
	}
	err = r.db.Conn(ctx).Table("trip_seats").
		Select("trip_id, count(*) AS capacity, count(*) FILTER (WHERE status = 'booked') AS sold").
		Where("trip_id IN ?", ids).Group("trip_id").Scan(&counts).Error
	if err != nil {
		return nil, mapErr(err)
	}
	countByTrip := make(map[uint]struct{ capacity, sold int }, len(counts))
	for _, c := range counts {
		countByTrip[c.TripID] = struct{ capacity, sold int }{c.Capacity, c.Sold}
	}
	publicByID := map[uint]string{}
	if len(scheduleIDs) > 0 {
		var ss []models.TripSchedule
		if err := r.db.Conn(ctx).Select("id, public_id").Where("id IN ?", scheduleIDs).Find(&ss).Error; err != nil {
			return nil, mapErr(err)
		}
		for _, s := range ss {
			publicByID[s.ID] = s.PublicID
		}
	}
	out := make([]AdminTripRow, len(details))
	for i, d := range details {
		row := AdminTripRow{TripDetailRow: d, RouteID: d.Trip.RouteID, ScheduleOverride: d.Trip.ScheduleOverride}
		c := countByTrip[d.Trip.ID]
		row.SeatsSold, row.Capacity = c.sold, c.capacity
		if d.Trip.ScheduleID != nil {
			if pid, ok := publicByID[*d.Trip.ScheduleID]; ok {
				row.SchedulePublicID = &pid
			}
		}
		out[i] = row
	}
	return out, nil
}

func (r *tripRepository) FindAdminRow(ctx context.Context, publicID string) (*AdminTripRow, error) {
	var t models.Trip
	if err := r.db.Conn(ctx).Where("public_id = ?", publicID).First(&t).Error; err != nil {
		return nil, mapErr(err)
	}
	rows, err := r.adminRows(ctx, []models.Trip{t})
	if err != nil {
		return nil, err
	}
	return &rows[0], nil
}

func (r *tripRepository) SeatCounts(ctx context.Context, tripID uint, now time.Time) (SeatCounts, error) {
	conn := r.db.Conn(ctx)
	inner := conn.Table("trip_seats").
		Select("? AS state, holds.status AS hold_status", SeatStateSQL(now)).
		Joins("LEFT JOIN holds ON holds.id = trip_seats.hold_id").
		Where("trip_seats.trip_id = ?", tripID)
	var rows []struct {
		State      string
		HoldStatus *string
		N          int
	}
	if err := conn.Table("(?) s", inner).Select("state, hold_status, count(*) AS n").
		Group("state, hold_status").Scan(&rows).Error; err != nil {
		return SeatCounts{}, mapErr(err)
	}
	var c SeatCounts
	for _, row := range rows {
		c.Capacity += row.N
		switch enums.SeatState(row.State) {
		case enums.SeatStateBooked:
			c.Sold += row.N
		case enums.SeatStateAvailable:
			c.Free += row.N
		case enums.SeatStateBlocked:
			c.Blocked += row.N
		case enums.SeatStateHeld:
			if row.HoldStatus != nil && *row.HoldStatus == string(enums.HoldStatusConverted) {
				c.PendingPayment += row.N
			} else {
				c.Held += row.N
			}
		}
	}
	return c, nil
}

func (r *tripRepository) SeatPositions(ctx context.Context, tripID uint) ([]SeatPositionRow, error) {
	var out []SeatPositionRow
	err := r.db.Conn(ctx).Table("trip_seats").
		Select("seat_no, row_no, col_no").
		Where("trip_id = ?", tripID).
		Order("row_no, col_no").
		Scan(&out).Error
	return out, mapErr(err)
}
