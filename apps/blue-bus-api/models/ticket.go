package models

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// Ticket is one passenger's e-ticket on one leg (one per booking item).
type Ticket struct {
	ID            uint   `gorm:"primaryKey" json:"-"`
	PublicID      string `gorm:"column:public_id"`
	BookingID     uint   `gorm:"column:booking_id"`
	BookingItemID uint   `gorm:"column:booking_item_id"`
	Status        enums.TicketStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (Ticket) TableName() string { return "tickets" }
