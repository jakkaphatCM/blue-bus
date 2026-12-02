package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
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
