package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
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
