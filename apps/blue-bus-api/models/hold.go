package models

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type Hold struct {
	ID        uint   `gorm:"primaryKey" json:"-"`
	PublicID  string `gorm:"column:public_id"`
	UserID    uint   `gorm:"column:user_id"`
	ExpiresAt time.Time
	Status    enums.HoldStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Hold) TableName() string { return "holds" }
