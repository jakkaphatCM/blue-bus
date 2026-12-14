package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

type busImageRepository struct {
	db *repo.DB
}

// NewBusImageRepository returns a transaction-aware BusImageRepository.
func NewBusImageRepository(db *repo.DB) BusImageRepository {
	return &busImageRepository{db: db}
}

func (r *busImageRepository) ListByBus(ctx context.Context, busID uint) ([]models.BusImage, error) {
	var out []models.BusImage
	err := r.db.Conn(ctx).Where("bus_id = ?", busID).Order("position, id").Find(&out).Error
	return out, mapErr(err)
}

func (r *busImageRepository) Count(ctx context.Context, busID uint) (int, error) {
	var n int64
	err := r.db.Conn(ctx).Model(&models.BusImage{}).Where("bus_id = ?", busID).Count(&n).Error
	return int(n), mapErr(err)
}

func (r *busImageRepository) ExistsByKey(ctx context.Context, key string) (bool, error) {
	var n int64
	err := r.db.Conn(ctx).Model(&models.BusImage{}).Where("object_key = ?", key).Count(&n).Error
	return n > 0, mapErr(err)
}

func (r *busImageRepository) Insert(ctx context.Context, img *models.BusImage) error {
	if img.PublicID == "" {
		img.PublicID = id.New()
	}
	return mapErr(r.db.Conn(ctx).Create(img).Error)
}

func (r *busImageRepository) FindForBus(ctx context.Context, busID uint, publicID string) (*models.BusImage, error) {
	var img models.BusImage
	err := r.db.Conn(ctx).Where("bus_id = ? AND public_id = ?", busID, publicID).Take(&img).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &img, nil
}

func (r *busImageRepository) ReplaceObject(ctx context.Context, img *models.BusImage) error {
	now := time.Now()
	res := r.db.Conn(ctx).Model(&models.BusImage{}).Where("id = ?", img.ID).Updates(map[string]any{
		"object_key":   img.ObjectKey,
		"content_type": img.ContentType,
		"size_bytes":   img.SizeBytes,
		"updated_at":   now,
	})
	if res.Error != nil {
		return mapErr(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	img.UpdatedAt = now
	return nil
}

// DeleteAndCompact removes the image and moves the bus's later images up one
// position. The (bus_id, position) constraint is deferred, so the shift is
// checked once at commit (or at the end of the statement outside a
// transaction).
func (r *busImageRepository) DeleteAndCompact(ctx context.Context, img *models.BusImage) error {
	conn := r.db.Conn(ctx)
	res := conn.Where("id = ?", img.ID).Delete(&models.BusImage{})
	if res.Error != nil {
		return mapErr(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return mapErr(conn.Model(&models.BusImage{}).
		Where("bus_id = ? AND position > ?", img.BusID, img.Position).
		Updates(map[string]any{"position": gormExpr("position - 1"), "updated_at": time.Now()}).Error)
}

func (r *busImageRepository) KeysByBus(ctx context.Context, busID uint) ([]string, error) {
	var keys []string
	err := r.db.Conn(ctx).Model(&models.BusImage{}).Where("bus_id = ?", busID).
		Order("position").Pluck("object_key", &keys).Error
	return keys, mapErr(err)
}
