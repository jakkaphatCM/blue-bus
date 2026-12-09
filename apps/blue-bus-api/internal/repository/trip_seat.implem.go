package repository

import (
	"context"
	"time"

	"gorm.io/gorm/clause"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type tripSeatRepository struct {
	db *repo.DB
}

// NewTripSeatRepository returns a transaction-aware TripSeatRepository.
func NewTripSeatRepository(db *repo.DB) TripSeatRepository {
	return &tripSeatRepository{db: db}
}

func (r *tripSeatRepository) SeatMap(ctx context.Context, tripID uint, now time.Time) ([]SeatStateRow, error) {
	var rows []SeatStateRow
	err := r.db.Conn(ctx).Table("trip_seats").
		Select("trip_seats.seat_no, trip_seats.row_no, trip_seats.col_no, ? AS state, trip_seats.version", SeatStateSQL(now)).
		Where("trip_seats.trip_id = ?", tripID).
		Order("trip_seats.row_no, trip_seats.col_no").
		Scan(&rows).Error
	return rows, mapErr(err)
}

func (r *tripSeatRepository) AdminSeatMap(ctx context.Context, tripID uint, now time.Time) ([]AdminSeatRow, error) {
	var rows []AdminSeatRow
	err := r.db.Conn(ctx).Table("trip_seats").
		Select(`trip_seats.seat_no, trip_seats.row_no, trip_seats.col_no, ? AS state, trip_seats.version,
			COALESCE(holds.status = 'converted' AND (?) = 'held', false) AS pending_payment,
			CASE WHEN trip_seats.status = 'booked' THEN
				(SELECT b.reference FROM booking_items bi JOIN bookings b ON b.id = bi.booking_id
				 WHERE bi.trip_seat_id = trip_seats.id AND b.status IN ('confirmed','completed') ORDER BY b.id LIMIT 1)
			WHEN (?) = 'held' THEN
				(SELECT b.reference FROM orders o
				 JOIN bookings b ON b.order_id = o.id
				 JOIN booking_items bi ON bi.booking_id = b.id
				 WHERE o.hold_id = trip_seats.hold_id AND bi.trip_seat_id = trip_seats.id
				 ORDER BY b.id LIMIT 1)
			END AS booking_reference`, SeatStateSQL(now), SeatStateSQL(now), SeatStateSQL(now)).
		Joins("LEFT JOIN holds ON holds.id = trip_seats.hold_id").
		Where("trip_seats.trip_id = ?", tripID).
		Order("trip_seats.row_no, trip_seats.col_no").
		Scan(&rows).Error
	return rows, mapErr(err)
}

func (r *tripSeatRepository) SetBlocked(ctx context.Context, seatIDs []uint, blocked bool, now time.Time) (int64, error) {
	if len(seatIDs) == 0 {
		return 0, nil
	}
	from, to := enums.SeatStatusBlocked, enums.SeatStatusAvailable
	if blocked {
		from, to = to, from
	}
	q := r.db.Conn(ctx).Model(&models.TripSeat{}).Where("id IN ? AND status = ?", seatIDs, from)
	if blocked {
		// A live-held seat is stored available; judge it by the one state rule.
		q = q.Where("(?) = 'available'", SeatStateSQL(now))
	}
	res := q.Update("status", to)
	return res.RowsAffected, mapErr(res.Error)
}

func (r *tripSeatRepository) LockForHold(ctx context.Context, keys []SeatKey, alsoHoldID *uint) ([]models.TripSeat, error) {
	if len(keys) == 0 && alsoHoldID == nil {
		return nil, nil
	}
	q := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"})
	pairs := make([][]any, len(keys))
	for i, k := range keys {
		pairs[i] = []any{k.TripID, k.SeatNo}
	}
	switch {
	case len(keys) > 0 && alsoHoldID != nil:
		q = q.Where("(trip_id, seat_no) IN ? OR hold_id = ?", pairs, *alsoHoldID)
	case len(keys) > 0:
		q = q.Where("(trip_id, seat_no) IN ?", pairs)
	default:
		q = q.Where("hold_id = ?", *alsoHoldID)
	}
	var rows []models.TripSeat
	err := q.Order("trip_id, bus_seat_id").Find(&rows).Error
	return rows, mapErr(err)
}

func (r *tripSeatRepository) LockByHold(ctx context.Context, holdID uint) ([]models.TripSeat, error) {
	var rows []models.TripSeat
	err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("hold_id = ?", holdID).Order("trip_id, bus_seat_id").Find(&rows).Error
	return rows, mapErr(err)
}

func (r *tripSeatRepository) Claim(ctx context.Context, seatIDs []uint, holdID uint, until time.Time) error {
	if len(seatIDs) == 0 {
		return nil
	}
	return mapErr(r.db.Conn(ctx).Model(&models.TripSeat{}).Where("id IN ?", seatIDs).
		Updates(map[string]any{"hold_id": holdID, "held_until": until}).Error)
}

func (r *tripSeatRepository) ReleaseByHold(ctx context.Context, holdID uint) (int64, error) {
	res := r.db.Conn(ctx).Model(&models.TripSeat{}).Where("hold_id = ?", holdID).
		Updates(map[string]any{"hold_id": nil, "held_until": nil})
	return res.RowsAffected, mapErr(res.Error)
}

func (r *tripSeatRepository) BookByHold(ctx context.Context, holdID uint) (int64, error) {
	res := r.db.Conn(ctx).Model(&models.TripSeat{}).Where("hold_id = ?", holdID).
		Updates(map[string]any{"status": enums.SeatStatusBooked, "hold_id": nil, "held_until": nil})
	return res.RowsAffected, mapErr(res.Error)
}

func (r *tripSeatRepository) LockByBooking(ctx context.Context, bookingID uint) ([]models.TripSeat, error) {
	var rows []models.TripSeat
	err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id IN (?)", r.db.Conn(ctx).Table("booking_items").Select("trip_seat_id").Where("booking_id = ?", bookingID)).
		Order("trip_id, bus_seat_id").Find(&rows).Error
	return rows, mapErr(err)
}

func (r *tripSeatRepository) ReleaseBooked(ctx context.Context, seatIDs []uint) (int64, error) {
	if len(seatIDs) == 0 {
		return 0, nil
	}
	res := r.db.Conn(ctx).Model(&models.TripSeat{}).
		Where("id IN ? AND status = ?", seatIDs, enums.SeatStatusBooked).
		Update("status", enums.SeatStatusAvailable)
	return res.RowsAffected, mapErr(res.Error)
}

func (r *tripSeatRepository) SeatsOfHold(ctx context.Context, holdID uint) ([]models.TripSeat, error) {
	var rows []models.TripSeat
	err := r.db.Conn(ctx).Where("hold_id = ?", holdID).Order("trip_id, row_no, col_no").Find(&rows).Error
	return rows, mapErr(err)
}

func (r *tripSeatRepository) LockByTrips(ctx context.Context, tripIDs []uint) error {
	if len(tripIDs) == 0 {
		return nil
	}
	var ids []uint
	return mapErr(r.db.Conn(ctx).Model(&models.TripSeat{}).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("trip_id IN ?", tripIDs).Order("trip_id, bus_seat_id").Pluck("id", &ids).Error)
}

func (r *tripSeatRepository) Rebuild(ctx context.Context, tripID, busID uint) error {
	return mapErr(r.db.InTx(ctx, func(ctx context.Context) error {
		conn := r.db.Conn(ctx)
		var next int64
		if err := conn.Raw(`SELECT COALESCE(max(version), 0) + 1 FROM trip_seats WHERE trip_id = ?`, tripID).
			Scan(&next).Error; err != nil {
			return err
		}
		// The DELETE fires trip_seats_layout_notify_trg: open streams resync
		// once this transaction commits.
		if err := conn.Exec(`DELETE FROM trip_seats WHERE trip_id = ?`, tripID).Error; err != nil {
			return err
		}
		return materializeSeats(conn, tripID, busID, next)
	}))
}
