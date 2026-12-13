package repository

import (
	"context"
	"database/sql"
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type staffAccessRepository struct {
	db *repo.DB
}

// NewStaffAccessRepository returns a transaction-aware StaffAccessRepository.
func NewStaffAccessRepository(db *repo.DB) StaffAccessRepository {
	return &staffAccessRepository{db: db}
}

type staffScan struct {
	models.User
	UpcomingTrips int `gorm:"column:upcoming_trips"`
}

func (r *staffAccessRepository) staffQuery(ctx context.Context, from time.Time) *gorm.DB {
	return r.db.Conn(ctx).Table("users").
		Select(`users.*, (SELECT count(*) FROM trip_staff_assignments a JOIN trips t ON t.id = a.trip_id
			WHERE a.user_id = users.id AND t.departure_at >= ? AND t.status <> ?) AS upcoming_trips`,
			from, enums.TripStatusCancelled).
		Where("users.role = ?", enums.RoleStaff)
}

func (r *staffAccessRepository) ListStaff(ctx context.Context, status enums.UserStatus, from time.Time, offset, limit int) ([]StaffRow, int64, error) {
	var total int64
	if err := r.db.Conn(ctx).Model(&models.User{}).
		Where("role = ? AND status = ?", enums.RoleStaff, status).Count(&total).Error; err != nil {
		return nil, 0, mapErr(err)
	}
	var scans []staffScan
	err := r.staffQuery(ctx, from).Where("users.status = ?", status).
		Order("users.name, users.id").Offset(offset).Limit(limit).Scan(&scans).Error
	if err != nil {
		return nil, 0, mapErr(err)
	}
	rows := make([]StaffRow, len(scans))
	for i, s := range scans {
		rows[i] = StaffRow{User: s.User, UpcomingTrips: s.UpcomingTrips}
	}
	return rows, total, nil
}

func (r *staffAccessRepository) FindStaffByPublicID(ctx context.Context, publicID string, from time.Time) (*StaffRow, error) {
	var scans []staffScan
	if err := r.staffQuery(ctx, from).Where("users.public_id = ?", publicID).Limit(1).Scan(&scans).Error; err != nil {
		return nil, mapErr(err)
	}
	if len(scans) == 0 {
		return nil, ErrNotFound
	}
	return &StaffRow{User: scans[0].User, UpcomingTrips: scans[0].UpcomingTrips}, nil
}

func (r *staffAccessRepository) SetPreset(ctx context.Context, userID uint, preset enums.StaffPreset) error {
	return mapErr(r.db.Conn(ctx).Model(&models.User{}).Where("id = ?", userID).
		Update("staff_preset", preset).Error)
}

func (r *staffAccessRepository) HomeStations(ctx context.Context, userIDs []uint) (map[uint][]HomeStationRow, error) {
	out := map[uint][]HomeStationRow{}
	if len(userIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		models.Station
		UserID         uint      `gorm:"column:user_id"`
		AssignedAt     time.Time `gorm:"column:assigned_at"`
		AssignedByName *string   `gorm:"column:assigned_by_name"`
	}
	err := r.db.Conn(ctx).Table("staff_home_stations h").
		Select("stations.*, h.user_id, h.created_at AS assigned_at, u.name AS assigned_by_name").
		Joins("JOIN stations ON stations.id = h.station_id").
		Joins("LEFT JOIN users u ON u.id = h.assigned_by").
		Where("h.user_id IN ?", userIDs).
		Order("stations.province " + ThaiCollate + ", stations.name_th " + ThaiCollate + ", stations.id").Scan(&rows).Error
	if err != nil {
		return nil, mapErr(err)
	}
	for _, row := range rows {
		out[row.UserID] = append(out[row.UserID], HomeStationRow{
			UserID: row.UserID, Station: row.Station, AssignedAt: row.AssignedAt, AssignedByName: row.AssignedByName,
		})
	}
	return out, nil
}

func (r *staffAccessRepository) AddHomeStation(ctx context.Context, userID, stationID, by uint, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.StaffHomeStation{UserID: userID, StationID: stationID, AssignedBy: &by, CreatedAt: at}).Error)
}

func (r *staffAccessRepository) RemoveHomeStation(ctx context.Context, userID, stationID uint) error {
	return mapErr(r.db.Conn(ctx).
		Where("user_id = ? AND station_id = ?", userID, stationID).Delete(&models.StaffHomeStation{}).Error)
}

func (r *staffAccessRepository) AssignTrip(ctx context.Context, userID, tripID, by uint, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.TripStaffAssignment{TripID: tripID, UserID: userID, AssignedBy: &by, CreatedAt: at}).Error)
}

func (r *staffAccessRepository) UnassignTrip(ctx context.Context, userID, tripID uint) error {
	return mapErr(r.db.Conn(ctx).
		Where("user_id = ? AND trip_id = ?", userID, tripID).Delete(&models.TripStaffAssignment{}).Error)
}

func (r *staffAccessRepository) DeleteTripAssignments(ctx context.Context, tripID uint) error {
	return mapErr(r.db.Conn(ctx).Where("trip_id = ?", tripID).Delete(&models.TripStaffAssignment{}).Error)
}

type assignmentScan struct {
	TripID         uint      `gorm:"column:trip_id"`
	AssignedAt     time.Time `gorm:"column:assigned_at"`
	AssignedByName *string   `gorm:"column:assigned_by_name"`
}

func (r *staffAccessRepository) assignmentQuery(ctx context.Context, userID uint) *gorm.DB {
	return r.db.Conn(ctx).Table("trip_staff_assignments a").
		Select("a.trip_id, a.created_at AS assigned_at, u.name AS assigned_by_name").
		Joins("JOIN trips ON trips.id = a.trip_id").
		Joins("LEFT JOIN users u ON u.id = a.assigned_by").
		Where("a.user_id = ?", userID)
}

// assignmentRows attaches trip details to scans, keeping their order.
func (r *staffAccessRepository) assignmentRows(ctx context.Context, scans []assignmentScan) ([]TripAssignmentRow, error) {
	ids := make([]uint, len(scans))
	for i, s := range scans {
		ids[i] = s.TripID
	}
	var trips []models.Trip
	if len(ids) > 0 {
		if err := r.db.Conn(ctx).Where("id IN ?", ids).Find(&trips).Error; err != nil {
			return nil, mapErr(err)
		}
	}
	details, err := hydrateTrips(r.db.Conn(ctx), trips)
	if err != nil {
		return nil, mapErr(err)
	}
	byID := make(map[uint]TripDetailRow, len(details))
	for _, d := range details {
		byID[d.Trip.ID] = d
	}
	out := make([]TripAssignmentRow, len(scans))
	for i, s := range scans {
		out[i] = TripAssignmentRow{Trip: byID[s.TripID], AssignedAt: s.AssignedAt, AssignedByName: s.AssignedByName}
	}
	return out, nil
}

func (r *staffAccessRepository) FindTripAssignment(ctx context.Context, userID, tripID uint) (*TripAssignmentRow, error) {
	var scans []assignmentScan
	if err := r.assignmentQuery(ctx, userID).Where("a.trip_id = ?", tripID).Limit(1).Scan(&scans).Error; err != nil {
		return nil, mapErr(err)
	}
	if len(scans) == 0 {
		return nil, ErrNotFound
	}
	rows, err := r.assignmentRows(ctx, scans)
	if err != nil {
		return nil, err
	}
	return &rows[0], nil
}

func (r *staffAccessRepository) ListTripAssignments(ctx context.Context, userID uint, scope enums.StaffTripScope, from time.Time, offset, limit int) ([]TripAssignmentRow, int64, error) {
	filter, order := "trips.departure_at >= ?", "trips.departure_at ASC, trips.id ASC"
	if scope == enums.StaffTripScopePast {
		filter, order = "trips.departure_at < ?", "trips.departure_at DESC, trips.id DESC"
	}
	var total int64
	if err := r.assignmentQuery(ctx, userID).Where(filter, from).Count(&total).Error; err != nil {
		return nil, 0, mapErr(err)
	}
	var scans []assignmentScan
	if err := r.assignmentQuery(ctx, userID).Where(filter, from).Order(order).
		Offset(offset).Limit(limit).Scan(&scans).Error; err != nil {
		return nil, 0, mapErr(err)
	}
	rows, err := r.assignmentRows(ctx, scans)
	return rows, total, err
}

func (r *staffAccessRepository) AssignedTripIDs(ctx context.Context, userID uint, tripIDs []uint) (map[uint]bool, error) {
	out := map[uint]bool{}
	if len(tripIDs) == 0 {
		return out, nil
	}
	var ids []uint
	err := r.db.Conn(ctx).Model(&models.TripStaffAssignment{}).
		Where("user_id = ? AND trip_id IN ?", userID, tripIDs).Pluck("trip_id", &ids).Error
	for _, id := range ids {
		out[id] = true
	}
	return out, mapErr(err)
}

func (r *staffAccessRepository) HomeStationIDs(ctx context.Context, userID uint) (map[uint]bool, error) {
	var ids []uint
	err := r.db.Conn(ctx).Model(&models.StaffHomeStation{}).Where("user_id = ?", userID).Pluck("station_id", &ids).Error
	out := make(map[uint]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, mapErr(err)
}

func (r *staffAccessRepository) CanAccessTrip(ctx context.Context, user models.User, tripID uint) (bool, error) {
	var n int64
	err := r.db.Conn(ctx).Model(&models.Trip{}).Scopes(StaffTripScope(user)).
		Where("trips.id = ?", tripID).Limit(1).Count(&n).Error
	return n > 0, mapErr(err)
}

// hydrateTrips joins trips with their origin and destination stations and bus
// plate, keeping the input order.
func hydrateTrips(q *gorm.DB, trips []models.Trip) ([]TripDetailRow, error) {
	if len(trips) == 0 {
		return nil, nil
	}
	routeIDs, busIDs := make([]uint, 0, len(trips)), make([]uint, 0, len(trips))
	for _, t := range trips {
		routeIDs = append(routeIDs, t.RouteID)
		busIDs = append(busIDs, t.BusID)
	}
	var routes []models.Route
	if err := q.Session(&gorm.Session{NewDB: true}).Where("id IN ?", routeIDs).Find(&routes).Error; err != nil {
		return nil, err
	}
	routeByID := make(map[uint]models.Route, len(routes))
	var stationIDs []uint
	for _, rt := range routes {
		routeByID[rt.ID] = rt
		stationIDs = append(stationIDs, rt.OriginStationID, rt.DestinationStationID)
	}
	slices.Sort(stationIDs)
	var stations []models.Station
	if err := q.Session(&gorm.Session{NewDB: true}).Where("id IN ?", slices.Compact(stationIDs)).Find(&stations).Error; err != nil {
		return nil, err
	}
	stationByID := make(map[uint]models.Station, len(stations))
	for _, s := range stations {
		stationByID[s.ID] = s
	}
	var buses []models.Bus
	if err := q.Session(&gorm.Session{NewDB: true}).Where("id IN ?", busIDs).Find(&buses).Error; err != nil {
		return nil, err
	}
	plateByID := make(map[uint]string, len(buses))
	for _, b := range buses {
		plateByID[b.ID] = b.PlateNumber
	}
	out := make([]TripDetailRow, len(trips))
	for i, t := range trips {
		rt := routeByID[t.RouteID]
		out[i] = TripDetailRow{
			Trip: t, Origin: stationByID[rt.OriginStationID], Destination: stationByID[rt.DestinationStationID],
			BusPlate: plateByID[t.BusID],
		}
	}
	return out, nil
}

func (r *staffAccessRepository) TripCoverage(ctx context.Context, tripID uint) ([]CoverageRow, error) {
	var rows []struct {
		UserPublicID string
		Name         string
		Preset       enums.StaffPreset
		Via          string
		ID           uint
	}
	err := r.db.Conn(ctx).Raw(`
SELECT u.id, u.public_id AS user_public_id, u.name, u.staff_preset AS preset, c.via
FROM (
  SELECT h.user_id, 'home_station' AS via
  FROM trips t
  JOIN routes ro ON ro.id = t.route_id
  JOIN staff_home_stations h ON h.station_id = ro.origin_station_id
  WHERE t.id = @trip
  UNION ALL
  SELECT a.user_id, 'assigned' AS via FROM trip_staff_assignments a WHERE a.trip_id = @trip
) c
JOIN users u ON u.id = c.user_id
WHERE u.role = @role AND u.status = @status AND u.staff_preset = @preset
ORDER BY u.name, u.id, c.via DESC`,
		sql.Named("trip", tripID), sql.Named("role", enums.RoleStaff), sql.Named("status", enums.UserStatusActive),
		sql.Named("preset", enums.StaffPresetChecker)).Scan(&rows).Error
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]CoverageRow, 0, len(rows))
	seen := map[uint]bool{}
	for _, row := range rows {
		if seen[row.ID] {
			continue
		}
		seen[row.ID] = true
		out = append(out, CoverageRow{UserPublicID: row.UserPublicID, Name: row.Name, Preset: row.Preset, Via: row.Via})
	}
	return out, nil
}
