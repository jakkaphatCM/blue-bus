package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

type checkInRepository struct {
	db *repo.DB
}

// NewCheckInRepository returns a transaction-aware CheckInRepository.
func NewCheckInRepository(db *repo.DB) CheckInRepository {
	return &checkInRepository{db: db}
}

// manifestFrom is the join shared by Manifest and CountsByTrips, and
// manifestPredicate the one definition of who is on the manifest: a valid or
// used ticket of a confirmed booking, or any ticket that has a check-in.
const (
	manifestFrom = `booking_items bi
		JOIN tickets t ON t.booking_item_id = bi.id
		JOIN bookings b ON b.id = bi.booking_id
		JOIN booking_passengers bp ON bp.id = bi.passenger_id
		JOIN trip_seats ts ON ts.id = bi.trip_seat_id
		JOIN bus_seats bs ON bs.id = ts.bus_seat_id
		LEFT JOIN ticket_check_ins c ON c.ticket_id = t.id
		LEFT JOIN users u ON u.id = c.staff_user_id`
	manifestPredicate = `((t.status IN ('valid','used') AND b.status = 'confirmed') OR c.id IS NOT NULL)`
)

func (r *checkInRepository) Create(ctx context.Context, rows []models.TicketCheckIn) error {
	if len(rows) == 0 {
		return nil
	}
	return mapErr(r.db.Conn(ctx).Create(&rows).Error)
}

func (r *checkInRepository) RecordsByTickets(ctx context.Context, ticketIDs []uint) (map[uint]CheckInRecordRow, error) {
	out := map[uint]CheckInRecordRow{}
	if len(ticketIDs) == 0 {
		return out, nil
	}
	var rows []CheckInRecordRow
	err := r.db.Conn(ctx).Raw(`
		SELECT c.ticket_id, c.checked_in_at, c.method, u.public_id AS staff_public_id, u.name AS staff_name
		FROM ticket_check_ins c JOIN users u ON u.id = c.staff_user_id
		WHERE c.ticket_id IN ?`, ticketIDs).Scan(&rows).Error
	if err != nil {
		return nil, mapErr(err)
	}
	for _, row := range rows {
		out[row.TicketID] = row
	}
	return out, nil
}

func (r *checkInRepository) TimesByBooking(ctx context.Context, bookingID uint) (map[uint]time.Time, error) {
	var rows []struct {
		TicketID    uint
		CheckedInAt time.Time
	}
	err := r.db.Conn(ctx).Raw(`
		SELECT c.ticket_id, c.checked_in_at
		FROM ticket_check_ins c JOIN tickets t ON t.id = c.ticket_id
		WHERE t.booking_id = ?`, bookingID).Scan(&rows).Error
	if err != nil {
		return nil, mapErr(err)
	}
	out := make(map[uint]time.Time, len(rows))
	for _, row := range rows {
		out[row.TicketID] = row.CheckedInAt
	}
	return out, nil
}

func (r *checkInRepository) Manifest(ctx context.Context, tripID uint) ([]ManifestRow, error) {
	var rows []ManifestRow
	err := r.db.Conn(ctx).Raw(`
		SELECT t.id AS ticket_id, t.public_id AS ticket_public_id, t.status AS ticket_status,
		       bp.full_name AS passenger_name, ts.seat_no AS seat_no,
		       b.id AS booking_id, b.public_id AS booking_public_id, b.reference AS booking_reference,
		       b.status AS booking_status,
		       c.checked_in_at AS checked_in_at, c.method AS method,
		       u.public_id AS staff_public_id, u.name AS staff_name
		FROM `+manifestFrom+`
		WHERE bi.trip_id = ? AND `+manifestPredicate+`
		ORDER BY bs.row_no, bs.col_no, t.id`, tripID).Scan(&rows).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return rows, nil
}

func (r *checkInRepository) History(ctx context.Context, tripID uint) ([]HistoryRow, error) {
	var rows []HistoryRow
	err := r.db.Conn(ctx).Raw(`
		SELECT t.public_id AS ticket_public_id, bp.full_name AS passenger_name, ts.seat_no AS seat_no,
		       b.reference AS booking_reference, u.public_id AS staff_public_id, u.name AS staff_name,
		       c.method AS method, c.checked_in_at AS checked_in_at,
		       (b.status = 'cancelled') AS booking_cancelled
		FROM ticket_check_ins c
		JOIN users u ON u.id = c.staff_user_id
		JOIN tickets t ON t.id = c.ticket_id
		JOIN booking_items bi ON bi.id = t.booking_item_id
		JOIN bookings b ON b.id = bi.booking_id
		JOIN booking_passengers bp ON bp.id = bi.passenger_id
		JOIN trip_seats ts ON ts.id = bi.trip_seat_id
		WHERE c.trip_id = ?
		ORDER BY c.checked_in_at DESC, c.id DESC`, tripID).Scan(&rows).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return rows, nil
}

func (r *checkInRepository) CountsByTrips(ctx context.Context, tripIDs []uint) (map[uint]CheckInCount, error) {
	out := map[uint]CheckInCount{}
	if len(tripIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		TripID    uint
		Total     int
		CheckedIn int
	}
	err := r.db.Conn(ctx).Raw(`
		SELECT bi.trip_id AS trip_id, count(*) AS total, count(c.id) AS checked_in
		FROM `+manifestFrom+`
		WHERE bi.trip_id IN ? AND `+manifestPredicate+`
		GROUP BY bi.trip_id`, tripIDs).Scan(&rows).Error
	if err != nil {
		return nil, mapErr(err)
	}
	for _, row := range rows {
		out[row.TripID] = CheckInCount{CheckedIn: row.CheckedIn, Total: row.Total}
	}
	return out, nil
}
