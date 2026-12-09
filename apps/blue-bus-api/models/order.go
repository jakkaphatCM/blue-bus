package models

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// Order is one checkout: it owns the hold, the payment deadline, the total and
// the payment attempts, and has one booking per trip. Its bookings keep their
// own status, written in the same transaction as the order's.
type Order struct {
	ID           uint   `gorm:"primaryKey" json:"-"`
	PublicID     string `gorm:"column:public_id"`
	UserID       uint   `gorm:"column:user_id"`
	HoldID       uint   `gorm:"column:hold_id"`
	Status       enums.OrderStatus
	ContactPhone string
	ContactEmail string
	ExpiresAt    time.Time
	Total        decimal.Decimal
	PaidAt       *time.Time `gorm:"column:paid_at"`
	// CancelledAt and CancellationReason are set together, and only while
	// Status is cancelled (a database CHECK enforces it).
	CancelledAt        *time.Time                `gorm:"column:cancelled_at"`
	CancellationReason *enums.CancellationReason `gorm:"column:cancellation_reason"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (Order) TableName() string { return "orders" }

// StatusAt is the order's shown status at now, and the only Go definition of
// it: an unpaid order at or past its deadline reads expired even before a
// sweep has written it (the deadlinePassed rule, shared with Booking.StatusAt).
// SQL that filters on it must agree (expires_at <= now is expired).
func (o Order) StatusAt(now time.Time) enums.OrderStatus {
	if o.Status == enums.OrderStatusPendingPayment && deadlinePassed(o.ExpiresAt, now) {
		return enums.OrderStatusExpired
	}
	return o.Status
}
