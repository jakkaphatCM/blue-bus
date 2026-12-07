package models

import (
	"encoding/json"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// EmailOutbox is a queued email: a row is written in the transaction that
// causes it and a worker delivers it later.
type EmailOutbox struct {
	ID          uint            `gorm:"primaryKey" json:"-"`
	PublicID    string          `gorm:"column:public_id"`
	Kind        enums.EmailKind `gorm:"column:kind"`
	ToEmail     string          `gorm:"column:to_email"`
	BookingID   *uint           `gorm:"column:booking_id"`
	Payload     json.RawMessage `gorm:"type:jsonb"`
	NextAt      time.Time       `gorm:"column:next_at"`
	Attempts    int
	DeliveredAt *time.Time `gorm:"column:delivered_at"`
	LastError   *string    `gorm:"column:last_error"`
	CreatedAt   time.Time
}

func (EmailOutbox) TableName() string { return "email_outbox" }
