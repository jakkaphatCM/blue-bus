package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// BookingRefund is the refund of one booking of a paid order, taken from the
// order's succeeded payment. A booking is refunded at most once
// (booking_refunds.booking_id is unique), by exactly its total.
type BookingRefund struct {
	ID        uint `gorm:"primaryKey"`
	BookingID uint `gorm:"column:booking_id"`
	PaymentID uint `gorm:"column:payment_id"`
	Amount    decimal.Decimal
	CreatedAt time.Time
}

func (BookingRefund) TableName() string { return "booking_refunds" }
