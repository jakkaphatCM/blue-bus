package models

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type User struct {
	ID           uint   `gorm:"primaryKey" json:"-"`
	PublicID     string `gorm:"column:public_id"`
	Name         string
	Email        string
	PasswordHash *string `gorm:"column:password_hash" json:"-"`
	GoogleSub    *string `gorm:"column:google_sub" json:"-"`
	Role         enums.Role
	Status       enums.UserStatus
	StaffPreset  *enums.StaffPreset `gorm:"column:staff_preset" json:"-"`
	Phone        *string
	Language     *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (User) TableName() string { return "users" }
