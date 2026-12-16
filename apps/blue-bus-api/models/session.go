package models

import "time"

type Session struct {
	ID               uint   `gorm:"primaryKey" json:"-"`
	PublicID         string `gorm:"column:public_id"`
	UserID           uint   `gorm:"column:user_id"`
	RefreshTokenHash []byte `gorm:"column:refresh_token_hash" json:"-"`
	// PreviousRefreshTokenHash is the token rotated out last, at RotatedAt
	// (refresh-token reuse detection).
	PreviousRefreshTokenHash []byte     `gorm:"column:previous_refresh_token_hash" json:"-"`
	RotatedAt                *time.Time `gorm:"column:rotated_at"`
	ExpiresAt                time.Time  `gorm:"column:expires_at"`
	AbsoluteExpiresAt        time.Time  `gorm:"column:absolute_expires_at"`
	RevokedAt                *time.Time `gorm:"column:revoked_at"`
	LastUsedAt               time.Time  `gorm:"column:last_used_at;default:now()"`
	UserAgent                string     `gorm:"column:user_agent"`
	IP                       string     `gorm:"column:ip"`
	CreatedAt                time.Time  `gorm:"column:created_at;autoCreateTime"`
}

func (Session) TableName() string { return "sessions" }
