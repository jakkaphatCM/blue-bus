package models

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// TicketCheckIn records that staff checked a ticket in. A ticket has at most
// one (unique ticket_id).
type TicketCheckIn struct {
	ID          uint `gorm:"primaryKey"`
	TicketID    uint `gorm:"column:ticket_id"`
	TripID      uint `gorm:"column:trip_id"`
	StaffUserID uint `gorm:"column:staff_user_id"`
	Method      enums.CheckInMethod
	CheckedInAt time.Time `gorm:"column:checked_in_at"`
}

func (TicketCheckIn) TableName() string { return "ticket_check_ins" }
