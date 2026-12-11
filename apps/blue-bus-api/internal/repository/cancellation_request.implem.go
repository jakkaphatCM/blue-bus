package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type cancellationRequestRepository struct {
	db *repo.DB
}

// NewCancellationRequestRepository returns a transaction-aware CancellationRequestRepository.
func NewCancellationRequestRepository(db *repo.DB) CancellationRequestRepository {
	return &cancellationRequestRepository{db: db}
}

func (r *cancellationRequestRepository) Create(ctx context.Context, cr *models.CancellationRequest) error {
	err := r.db.Conn(ctx).Create(cr).Error
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation && pgErr.ConstraintName == "cancellation_requests_one_pending" {
		return fmt.Errorf("%w: %w", ErrCancellationRequestExists, err)
	}
	return mapErr(err)
}

func (r *cancellationRequestRepository) first(ctx context.Context, lock bool, query string, args ...any) (*models.CancellationRequest, error) {
	var cr models.CancellationRequest
	q := r.db.Conn(ctx)
	if lock {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := q.Where(query, args...).First(&cr).Error; err != nil {
		return nil, mapErr(err)
	}
	return &cr, nil
}

func (r *cancellationRequestRepository) FindPendingByBookingForUpdate(ctx context.Context, bookingID uint) (*models.CancellationRequest, error) {
	return r.first(ctx, true, "booking_id = ? AND status = ?", bookingID, enums.CancellationRequestStatusPending)
}

func (r *cancellationRequestRepository) FindByPublicID(ctx context.Context, publicID string) (*models.CancellationRequest, error) {
	return r.first(ctx, false, "public_id = ?", publicID)
}

func (r *cancellationRequestRepository) FindByIDForUpdate(ctx context.Context, id uint) (*models.CancellationRequest, error) {
	return r.first(ctx, true, "id = ?", id)
}

func (r *cancellationRequestRepository) LatestByBooking(ctx context.Context, bookingID uint) (*models.CancellationRequest, error) {
	var cr models.CancellationRequest
	err := r.db.Conn(ctx).Where("booking_id = ?", bookingID).Order("created_at DESC, id DESC").First(&cr).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &cr, nil
}

func (r *cancellationRequestRepository) ListByBooking(ctx context.Context, bookingID uint) ([]models.CancellationRequest, error) {
	var out []models.CancellationRequest
	err := r.db.Conn(ctx).Where("booking_id = ?", bookingID).Order("created_at, id").Find(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *cancellationRequestRepository) HasRejected(ctx context.Context, bookingID uint) (bool, error) {
	var n int64
	err := r.db.Conn(ctx).Model(&models.CancellationRequest{}).
		Where("booking_id = ? AND status = ?", bookingID, enums.CancellationRequestStatusRejected).
		Limit(1).Count(&n).Error
	return n > 0, mapErr(err)
}

func (r *cancellationRequestRepository) Decide(ctx context.Context, id uint, status enums.CancellationRequestStatus, decidedBy *uint, note *string, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.CancellationRequest{}).Where("id = ?", id).
		Updates(map[string]any{
			"status":        status,
			"decided_by":    decidedBy,
			"decision_note": note,
			"decided_at":    at,
			"updated_at":    at,
		}).Error)
}

func (r *cancellationRequestRepository) PendingBookingIDs(ctx context.Context, bookingIDs []uint, now time.Time) (map[uint]bool, error) {
	out := make(map[uint]bool, len(bookingIDs))
	if len(bookingIDs) == 0 {
		return out, nil
	}
	var ids []uint
	err := r.db.Conn(ctx).Raw(`
SELECT cr.booking_id
FROM cancellation_requests cr
WHERE cr.status = ? AND cr.booking_id IN ?
  AND (SELECT min(t.departure_at) FROM booking_items bi JOIN trips t ON t.id = bi.trip_id WHERE bi.booking_id = cr.booking_id) > ?`,
		enums.CancellationRequestStatusPending, bookingIDs, now).Scan(&ids).Error
	if err != nil {
		return nil, mapErr(err)
	}
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

// queuePendingPredicate is the pending tab; decided is its negation. It
// agrees with models.CancellationRequest.ShownStatus: a pending request at or
// past the first departure reads lapsed and belongs to decided.
const queuePendingPredicate = `(cr.status = 'pending' AND agg.first_departure_at > @now)`

// previousRequestsOf counts cr's customer's requests created before cr.
const previousRequestsOf = `(SELECT count(*) FROM cancellation_requests p
	WHERE p.user_id = cr.user_id AND (p.created_at, p.id) < (cr.created_at, cr.id))`

func (r *cancellationRequestRepository) queueScope(ctx context.Context, tab enums.CancellationQueueTab, now time.Time) *gorm.DB {
	q := r.db.Conn(ctx).Table("cancellation_requests cr").
		Joins("JOIN bookings ON bookings.id = cr.booking_id").
		Joins(bookingAggregateJoin)
	if tab == enums.CancellationQueueTabPending {
		return q.Where(queuePendingPredicate, sql.Named("now", now))
	}
	return q.Where("NOT "+queuePendingPredicate, sql.Named("now", now))
}

func (r *cancellationRequestRepository) ListQueue(ctx context.Context, tab enums.CancellationQueueTab, now time.Time, limit, offset int) ([]CancellationQueueRow, error) {
	q := r.queueScope(ctx, tab, now).
		Joins("JOIN users cu ON cu.id = cr.user_id").
		Joins("LEFT JOIN users du ON du.id = cr.decided_by").
		Select(`cr.*, agg.first_departure_at, agg.passenger_count,
			bookings.public_id AS booking_public_id, bookings.reference AS booking_reference, bookings.total AS booking_total,
			bookings.cancellation_reason AS booking_cancellation_reason,
			cu.name AS customer_name, cu.email AS customer_email,
			du.name AS decided_by_name, ` + previousRequestsOf + ` AS previous_requests`)
	if tab == enums.CancellationQueueTabPending {
		q = q.Order("agg.first_departure_at, cr.created_at, cr.id")
	} else {
		q = q.Order("coalesce(cr.decided_at, agg.first_departure_at) DESC, cr.id DESC")
	}
	var out []CancellationQueueRow
	if err := q.Limit(limit).Offset(offset).Scan(&out).Error; err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *cancellationRequestRepository) CountQueue(ctx context.Context, tab enums.CancellationQueueTab, now time.Time) (int64, error) {
	var n int64
	if err := r.queueScope(ctx, tab, now).Count(&n).Error; err != nil {
		return 0, mapErr(err)
	}
	return n, nil
}

func (r *cancellationRequestRepository) CustomerHistory(ctx context.Context, cr *models.CancellationRequest, now time.Time) (CancellationCustomerHistory, error) {
	h := CancellationCustomerHistory{Previous: map[enums.CancellationRequestStatus]int{}}
	var paid int64
	err := r.db.Conn(ctx).Model(&models.Booking{}).
		Where("user_id = ? AND confirmed_at IS NOT NULL", cr.UserID).Count(&paid).Error
	if err != nil {
		return h, mapErr(err)
	}
	h.PaidBookings = int(paid)

	var rows []struct {
		Status enums.CancellationRequestStatus `gorm:"column:status"`
		N      int                             `gorm:"column:n"`
	}
	// The CASE is ShownStatus in SQL: pending at or past the first
	// departure reads lapsed.
	err = r.db.Conn(ctx).Raw(`
SELECT CASE WHEN p.status = 'pending' AND fd.first_departure_at <= @now THEN 'lapsed' ELSE p.status END AS status,
       count(*) AS n
FROM cancellation_requests p
JOIN LATERAL (
	SELECT min(t.departure_at) AS first_departure_at
	FROM booking_items bi JOIN trips t ON t.id = bi.trip_id
	WHERE bi.booking_id = p.booking_id) fd ON true
WHERE p.user_id = @user AND (p.created_at, p.id) < (@createdAt, @id)
GROUP BY 1`,
		sql.Named("now", now), sql.Named("user", cr.UserID),
		sql.Named("createdAt", cr.CreatedAt), sql.Named("id", cr.ID)).Scan(&rows).Error
	if err != nil {
		return h, mapErr(err)
	}
	for _, row := range rows {
		h.Previous[row.Status] = row.N
	}
	return h, nil
}
