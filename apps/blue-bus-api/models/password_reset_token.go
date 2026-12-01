package models

import "time"

type PasswordResetToken struct {
	ID        uint       `gorm:"primaryKey" json:"-"`
	PublicID  string     `gorm:"column:public_id"`
	UserID    uint       `gorm:"column:user_id"`
	TokenHash []byte     `gorm:"column:token_hash" json:"-"`
	ExpiresAt time.Time  `gorm:"column:expires_at"`
	UsedAt    *time.Time `gorm:"column:used_at"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime"`
}

func (PasswordResetToken) TableName() string { return "password_reset_tokens" }
