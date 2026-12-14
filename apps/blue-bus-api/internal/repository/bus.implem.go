package repository

import (
	"context"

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
