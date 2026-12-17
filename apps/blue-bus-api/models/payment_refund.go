package models

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// PaymentRefund is one refund job: money moving back to the customer through
// the payment's gateway. BookingRefundID is nil for a whole-attempt refund.
type PaymentRefund struct {
	ID              uint   `gorm:"primaryKey" json:"-"`
	PublicID        string `gorm:"column:public_id"`
	PaymentID       uint   `gorm:"column:payment_id"`
	BookingRefundID *uint  `gorm:"column:booking_refund_id"`
	Amount          decimal.Decimal
	Status          enums.RefundJobStatus
	GatewayRefundID *string    `gorm:"column:gateway_refund_id"`
	Attempts        int        `gorm:"column:attempts"`
	NextAt          time.Time  `gorm:"column:next_at"`
	LeasedUntil     *time.Time `gorm:"column:leased_until"`
	LastError       *string    `gorm:"column:last_error"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (PaymentRefund) TableName() string { return "payment_refunds" }
