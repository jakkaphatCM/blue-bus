package repository

import (
	"context"
	"time"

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
