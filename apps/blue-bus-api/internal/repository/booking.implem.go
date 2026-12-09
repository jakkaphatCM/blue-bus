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

type bookingRepository struct {
	db *repo.DB
}

// NewBookingRepository returns a transaction-aware BookingRepository.
func NewBookingRepository(db *repo.DB) BookingRepository {
	return &bookingRepository{db: db}
}

func (r *bookingRepository) CreateWithReference(ctx context.Context, b *models.Booking, next func() string, attempts int) error {
	for range attempts {
		b.Reference = next()
		res := r.db.Conn(ctx).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "reference"}},
			DoNothing: true,
		}).Create(b)
		if res.Error != nil {
			return mapErr(res.Error)
		}
		if res.RowsAffected > 0 {
			return nil
		}
	}
	return ErrReferenceExhausted
}

func (r *bookingRepository) AddPassengers(ctx context.Context, ps []*models.BookingPassenger) error {
	if len(ps) == 0 {
		return nil
	}
	return mapErr(r.db.Conn(ctx).Create(&ps).Error)
}

func (r *bookingRepository) AddItems(ctx context.Context, items []models.BookingItem) error {
	if len(items) == 0 {
		return nil
	}
	return mapErr(r.db.Conn(ctx).Create(&items).Error)
}

func (r *bookingRepository) first(ctx context.Context, lock bool, query string, args ...any) (*models.Booking, error) {
	var b models.Booking
	q := r.db.Conn(ctx)
	if lock {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := q.Where(query, args...).First(&b).Error; err != nil {
		return nil, mapErr(err)
	}
	return &b, nil
}

func (r *bookingRepository) FindByHoldID(ctx context.Context, holdID uint) (*models.Booking, error) {
	return r.first(ctx, false, "hold_id = ?", holdID)
}

func (r *bookingRepository) FindOwnedByPublicID(ctx context.Context, publicID string, userID uint) (*models.Booking, error) {
	return r.first(ctx, false, "public_id = ? AND user_id = ?", publicID, userID)
}

func (r *bookingRepository) FindPendingByUser(ctx context.Context, userID uint) (*models.Booking, error) {
	return r.first(ctx, false, "user_id = ? AND status = ?", userID, enums.BookingStatusPendingPayment)
}

func (r *bookingRepository) FindLivePendingByUser(ctx context.Context, userID uint, now time.Time) (*models.Booking, error) {
	return r.first(ctx, false, "user_id = ? AND status = ? AND expires_at > ?", userID, enums.BookingStatusPendingPayment, now)
}

func (r *bookingRepository) FindByPublicID(ctx context.Context, publicID string) (*models.Booking, error) {
	return r.first(ctx, false, "public_id = ?", publicID)
}

func (r *bookingRepository) FindByReferenceOnTrip(ctx context.Context, reference string, tripID uint) (*models.Booking, error) {
	return r.first(ctx, false,
		"reference = ? AND EXISTS (SELECT 1 FROM booking_items bi WHERE bi.booking_id = bookings.id AND bi.trip_id = ?)",
		reference, tripID)
}

func (r *bookingRepository) FindByID(ctx context.Context, id uint) (*models.Booking, error) {
	return r.first(ctx, false, "id = ?", id)
}

func (r *bookingRepository) FindByIDForUpdate(ctx context.Context, id uint) (*models.Booking, error) {
	return r.first(ctx, true, "id = ?", id)
}

func (r *bookingRepository) ListDue(ctx context.Context, now time.Time, limit int) ([]models.Booking, error) {
	var out []models.Booking
	err := r.db.Conn(ctx).
		Where("status = ? AND expires_at <= ?", enums.BookingStatusPendingPayment, now).
		Order("expires_at, id").Limit(limit).Find(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *bookingRepository) SetStatus(ctx context.Context, id uint, s enums.BookingStatus) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Booking{}).Where("id = ?", id).Update("status", s).Error)
}

func (r *bookingRepository) MarkCancelled(ctx context.Context, id uint, reason enums.CancellationReason, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Booking{}).Where("id = ?", id).
		Updates(cancelledColumns(reason, at)).Error)
}

func cancelledColumns(reason enums.CancellationReason, at time.Time) map[string]any {
	return map[string]any{
		"status":              enums.BookingStatusCancelled,
		"cancellation_reason": reason,
		"cancelled_at":        at,
	}
}

func (r *bookingRepository) listByOrder(ctx context.Context, orderID uint, lock bool) ([]models.Booking, error) {
	q := r.db.Conn(ctx)
	if lock {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var out []models.Booking
	if err := q.Where("order_id = ?", orderID).Order("id").Find(&out).Error; err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *bookingRepository) ListByOrder(ctx context.Context, orderID uint) ([]models.Booking, error) {
	return r.listByOrder(ctx, orderID, false)
}

func (r *bookingRepository) ListByOrders(ctx context.Context, orderIDs []uint) ([]models.Booking, error) {
	if len(orderIDs) == 0 {
		return nil, nil
	}
	var out []models.Booking
	if err := r.db.Conn(ctx).Where("order_id IN ?", orderIDs).Order("order_id, id").Find(&out).Error; err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *bookingRepository) LockByOrder(ctx context.Context, orderID uint) ([]models.Booking, error) {
	return r.listByOrder(ctx, orderID, true)
}

func (r *bookingRepository) SetStatusByOrder(ctx context.Context, orderID uint, s enums.BookingStatus) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Booking{}).Where("order_id = ?", orderID).Update("status", s).Error)
}

func (r *bookingRepository) MarkCancelledByOrder(ctx context.Context, orderID uint, reason enums.CancellationReason, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Booking{}).Where("order_id = ?", orderID).
		Updates(cancelledColumns(reason, at)).Error)
}

func (r *bookingRepository) ConfirmByOrder(ctx context.Context, orderID uint, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Booking{}).Where("order_id = ?", orderID).
		Updates(map[string]any{"status": enums.BookingStatusConfirmed, "confirmed_at": at}).Error)
}

func (r *bookingRepository) CancellationFacts(ctx context.Context, bookingID uint) (BookingCancellationFacts, error) {
	var row struct {
		FirstDeparture  *time.Time `gorm:"column:first_departure"`
		AnyTripDeparted bool       `gorm:"column:any_trip_departed"`
		AnyTicketUsed   bool       `gorm:"column:any_ticket_used"`
	}
	err := r.db.Conn(ctx).Raw(`
SELECT min(t.departure_at) AS first_departure,
       COALESCE(bool_or(t.status = ?), false) AS any_trip_departed,
       EXISTS (SELECT 1 FROM tickets WHERE booking_id = ? AND status = ?) AS any_ticket_used
FROM booking_items bi
JOIN trips t ON t.id = bi.trip_id
WHERE bi.booking_id = ?`, enums.TripStatusDeparted, bookingID, enums.TicketStatusUsed, bookingID).Scan(&row).Error
	if err != nil {
		return BookingCancellationFacts{}, mapErr(err)
	}
	if row.FirstDeparture == nil {
		return BookingCancellationFacts{}, ErrNotFound
	}
	return BookingCancellationFacts{FirstDeparture: *row.FirstDeparture, AnyTripDeparted: row.AnyTripDeparted, AnyTicketUsed: row.AnyTicketUsed}, nil
}

func (r *bookingRepository) Confirm(ctx context.Context, id uint, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Booking{}).Where("id = ?", id).
		Updates(map[string]any{"status": enums.BookingStatusConfirmed, "confirmed_at": at}).Error)
}

func (r *bookingRepository) Details(ctx context.Context, bookingID uint) ([]models.BookingPassenger, []models.BookingItem, error) {
	var ps []models.BookingPassenger
	if err := r.db.Conn(ctx).Where("booking_id = ?", bookingID).Order("position").Find(&ps).Error; err != nil {
		return nil, nil, mapErr(err)
	}
	var items []models.BookingItem
	err := r.db.Conn(ctx).Select("booking_items.*").
		Joins("JOIN trip_seats ON trip_seats.id = booking_items.trip_seat_id").
		Where("booking_items.booking_id = ?", bookingID).
		Order("booking_items.leg_index, trip_seats.row_no, trip_seats.col_no").
		Find(&items).Error
	if err != nil {
		return nil, nil, mapErr(err)
	}
	return ps, items, nil
}

// bookingAggregateJoin adds each booking's trip aggregates as agg. It never
// yields a null row: a booking always has items.
const bookingAggregateJoin = `JOIN LATERAL (
	SELECT min(t.departure_at) AS first_departure_at,
	       max(t.arrival_at) AS last_arrival_at,
	       count(DISTINCT bi.passenger_id) AS passenger_count
	FROM booking_items bi JOIN trips t ON t.id = bi.trip_id
	WHERE bi.booking_id = bookings.id) agg ON true`

// upcomingPredicate is the upcoming tab; history is its negation. It agrees
// with models.Booking.StatusAt: expires_at == now is expired.
const upcomingPredicate = `((bookings.status = 'pending_payment' AND bookings.expires_at > @now)
	OR (bookings.status = 'confirmed' AND agg.last_arrival_at > @now))`

func (r *bookingRepository) listScope(ctx context.Context, userID uint, tab enums.BookingTab, now time.Time) *gorm.DB {
	q := r.db.Conn(ctx).Table("bookings").Joins(bookingAggregateJoin).Where("bookings.user_id = ?", userID)
	if tab == enums.BookingTabUpcoming {
		return q.Where(upcomingPredicate, sql.Named("now", now))
	}
	return q.Where("NOT "+upcomingPredicate, sql.Named("now", now))
}

func (r *bookingRepository) ListByUser(ctx context.Context, userID uint, tab enums.BookingTab, now time.Time, limit, offset int) ([]BookingListRow, error) {
	q := r.listScope(ctx, userID, tab, now).
		Select("bookings.*, agg.first_departure_at, agg.last_arrival_at, agg.passenger_count")
	if tab == enums.BookingTabUpcoming {
		q = q.Order("(bookings.status = 'pending_payment') DESC, agg.first_departure_at, bookings.id")
	} else {
		q = q.Order("bookings.created_at DESC, bookings.id DESC")
	}
	var out []BookingListRow
	if err := q.Limit(limit).Offset(offset).Scan(&out).Error; err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *bookingRepository) CountByUser(ctx context.Context, userID uint, tab enums.BookingTab, now time.Time) (int64, error) {
	var n int64
	if err := r.listScope(ctx, userID, tab, now).Count(&n).Error; err != nil {
		return 0, mapErr(err)
	}
	return n, nil
}

func (r *bookingRepository) ListLegs(ctx context.Context, bookingIDs []uint) ([]BookingListLegRow, error) {
	if len(bookingIDs) == 0 {
		return nil, nil
	}
	var out []BookingListLegRow
	err := r.db.Conn(ctx).Raw(`
		SELECT DISTINCT ON (bi.booking_id, bi.leg_index)
			bi.booking_id, bi.leg_index,
			t.public_id AS trip_public_id, t.departure_at, t.arrival_at,
			o.public_id AS origin_public_id, o.name_th AS origin_name_th, o.name_en AS origin_name_en, o.province AS origin_province,
			d.public_id AS destination_public_id, d.name_th AS destination_name_th, d.name_en AS destination_name_en, d.province AS destination_province
		FROM booking_items bi
		JOIN trips t ON t.id = bi.trip_id
		JOIN routes r ON r.id = t.route_id
		JOIN stations o ON o.id = r.origin_station_id
		JOIN stations d ON d.id = r.destination_station_id
		WHERE bi.booking_id IN ?
		ORDER BY bi.booking_id, bi.leg_index`, bookingIDs).Scan(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *bookingRepository) CountLiveByTrip(ctx context.Context, tripID uint, now time.Time) (paid, pending int, err error) {
	var row struct{ Paid, Pending int }
	err = r.db.Conn(ctx).Raw(`
WITH live AS (SELECT bookings.status FROM bookings WHERE `+liveOnTripPredicate+`)
SELECT count(*) FILTER (WHERE live.status = 'confirmed') AS paid,
       count(*) FILTER (WHERE live.status = 'pending_payment') AS pending
FROM live`, sql.Named("now", now), sql.Named("trip", tripID)).Scan(&row).Error
	if err != nil {
		return 0, 0, mapErr(err)
	}
	return row.Paid, row.Pending, nil
}

func (r *bookingRepository) HasAnyByTrip(ctx context.Context, tripID uint) (bool, error) {
	var n int64
	err := r.db.Conn(ctx).Table("booking_items").Where("trip_id = ?", tripID).Limit(1).Count(&n).Error
	return n > 0, mapErr(err)
}

// liveOnTripPredicate is a booking live at @now with a leg on trip @trip:
// confirmed, or pending_payment with expires_at > @now (it agrees with
// models.Booking.StatusAt). It reads the unaliased bookings table.
const liveOnTripPredicate = `(bookings.status = 'confirmed' OR (bookings.status = 'pending_payment' AND bookings.expires_at > @now))
	AND EXISTS (SELECT 1 FROM booking_items bi WHERE bi.booking_id = bookings.id AND bi.trip_id = @trip)`

func (r *bookingRepository) LiveByTrip(ctx context.Context, tripID uint, now time.Time) ([]LiveTripBooking, error) {
	conn := r.db.Conn(ctx)
	var bs []models.Booking
	err := conn.Where(liveOnTripPredicate, sql.Named("now", now), sql.Named("trip", tripID)).
		Order("bookings.id").Find(&bs).Error
	if err != nil {
		return nil, mapErr(err)
	}
	if len(bs) == 0 {
		return nil, nil
	}
	ids := make([]uint, len(bs))
	for i, b := range bs {
		ids[i] = b.ID
	}
	// The trips of the other bookings of each booking's order, while that
	// order is pending at now (expires_at > now, the Order.StatusAt rule).
	var legs []struct {
		BookingID uint
		TripID    uint
	}
	err = conn.Raw(`
SELECT DISTINCT b.id AS booking_id, bi.trip_id
FROM bookings b
JOIN orders o ON o.id = b.order_id
JOIN bookings ob ON ob.order_id = b.order_id AND ob.id <> b.id
JOIN booking_items bi ON bi.booking_id = ob.id
WHERE b.id IN ? AND o.status = ? AND o.expires_at > ?`,
		ids, enums.OrderStatusPendingPayment, now).Scan(&legs).Error
	if err != nil {
		return nil, mapErr(err)
	}
	byTrip := map[uint]models.Trip{}
	if len(legs) > 0 {
		tripIDs := make([]uint, len(legs))
		for i, l := range legs {
			tripIDs[i] = l.TripID
		}
		var trips []models.Trip
		if err := conn.Where("id IN ?", tripIDs).Find(&trips).Error; err != nil {
			return nil, mapErr(err)
		}
		for _, t := range trips {
			byTrip[t.ID] = t
		}
	}
	others := map[uint][]models.Trip{}
	for _, l := range legs {
		others[l.BookingID] = append(others[l.BookingID], byTrip[l.TripID])
	}
	out := make([]LiveTripBooking, len(bs))
	for i, b := range bs {
		o := others[b.ID]
		slices.SortFunc(o, func(a, b models.Trip) int { return a.DepartureAt.Compare(b.DepartureAt) })
		out[i] = LiveTripBooking{Booking: b, PendingOrderTrips: o}
	}
	return out, nil
}

func (r *bookingRepository) LiveIDsByTrip(ctx context.Context, tripID uint, now time.Time) ([]uint, error) {
	var ids []uint
	err := r.db.Conn(ctx).Model(&models.Booking{}).
		Where(liveOnTripPredicate, sql.Named("now", now), sql.Named("trip", tripID)).
		Order("bookings.id").Pluck("bookings.id", &ids).Error
	return ids, mapErr(err)
}

func (r *bookingRepository) CancelPreviewCounts(ctx context.Context, tripID uint, now time.Time) (TripCancelCounts, error) {
	var c TripCancelCounts
	err := r.db.Conn(ctx).Raw(`
WITH live AS (SELECT bookings.id, bookings.order_id, bookings.status FROM bookings WHERE `+liveOnTripPredicate+`)
SELECT
  count(*) FILTER (WHERE live.status = 'confirmed') AS paid,
  count(*) FILTER (WHERE live.status = 'pending_payment') AS pending,
  (SELECT count(*) FROM bookings ob JOIN live l ON l.order_id = ob.order_id AND ob.id <> l.id
    WHERE l.status = 'pending_payment'
  ) AS pending_order_others,
  (SELECT count(*) FROM cancellation_requests cr JOIN live l ON l.id = cr.booking_id
    WHERE cr.status = 'pending'
      AND (SELECT min(t.departure_at) FROM booking_items bi JOIN trips t ON t.id = bi.trip_id WHERE bi.booking_id = cr.booking_id) > @now
  ) AS pending_requests
FROM live`, sql.Named("now", now), sql.Named("trip", tripID)).Scan(&c).Error
	return c, mapErr(err)
}
