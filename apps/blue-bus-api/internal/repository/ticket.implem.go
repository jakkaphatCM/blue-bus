package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type ticketRepository struct {
	db *repo.DB
}

// NewTicketRepository returns a transaction-aware TicketRepository.
func NewTicketRepository(db *repo.DB) TicketRepository {
	return &ticketRepository{db: db}
}

func (r *ticketRepository) CreateMany(ctx context.Context, ts []models.Ticket) error {
	if len(ts) == 0 {
		return nil
	}
	return mapErr(r.db.Conn(ctx).Create(&ts).Error)
}

func (r *ticketRepository) ListByBooking(ctx context.Context, bookingID uint) ([]models.Ticket, error) {
	var out []models.Ticket
	err := r.db.Conn(ctx).Where("booking_id = ?", bookingID).Order("booking_item_id").Find(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *ticketRepository) CancelByBooking(ctx context.Context, bookingID uint) (int64, error) {
	res := r.db.Conn(ctx).Model(&models.Ticket{}).
		Where("booking_id = ? AND status <> ?", bookingID, enums.TicketStatusCancelled).
		Update("status", enums.TicketStatusCancelled)
	return res.RowsAffected, mapErr(res.Error)
}

func (r *ticketRepository) ListByPublicIDs(ctx context.Context, publicIDs []string) ([]models.Ticket, error) {
	if len(publicIDs) == 0 {
		return nil, nil
	}
	var out []models.Ticket
	if err := r.db.Conn(ctx).Where("public_id IN ?", publicIDs).Find(&out).Error; err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (r *ticketRepository) MarkUsed(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	return mapErr(r.db.Conn(ctx).Model(&models.Ticket{}).
		Where("id IN ? AND status = ?", ids, enums.TicketStatusValid).
		Updates(map[string]any{"status": enums.TicketStatusUsed, "updated_at": gorm.Expr("now()")}).Error)
}
