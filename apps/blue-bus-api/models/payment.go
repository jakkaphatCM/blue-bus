package models

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// Payment is one simulated payment attempt on a booking. The callback_*
// columns drive the worker that delivers the simulated gateway callback.
type Payment struct {
	ID                  uint   `gorm:"primaryKey" json:"-"`
	PublicID            string `gorm:"column:public_id"`
	BookingID           uint   `gorm:"column:booking_id"`
	UserID              uint   `gorm:"column:user_id"`
	IdempotencyKey      string `gorm:"column:idempotency_key"`
	Amount              decimal.Decimal
	Status              enums.PaymentStatus
	Outcome             enums.PaymentOutcome
	FailureReason       *enums.PaymentFailureReason `gorm:"column:failure_reason"`
	DuplicateCallback   bool                        `gorm:"column:duplicate_callback"`
	LateCallback        bool                        `gorm:"column:late_callback"`
	CallbackDueAt       time.Time                   `gorm:"column:callback_due_at"`
	CallbackDeliveredAt *time.Time                  `gorm:"column:callback_delivered_at"`
	CallbackAttempts    int                         `gorm:"column:callback_attempts"`
	CallbackNextAt      time.Time                   `gorm:"column:callback_next_at"`
	ResolvedAt          *time.Time                  `gorm:"column:resolved_at"`
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func (Payment) TableName() string { return "payments" }

// ShownStatus is the attempt's shown status, and the only Go definition of it:
// the written status, except a pending attempt whose booking is no longer
// payable (deadline passed or cancelled) reads expired.
func (p Payment) ShownStatus(b Booking, now time.Time) enums.PaymentStatus {
	if p.Status == enums.PaymentStatusPending && b.StatusAt(now) != enums.BookingStatusPendingPayment {
		return enums.PaymentStatusExpired
	}
	return p.Status
}

// PaymentSummary is the booking-level payment status, and the only Go
// definition of it. ps is the booking's attempts, newest first.
func PaymentSummary(b Booking, ps []Payment, now time.Time) enums.PaymentStatus {
	refund, refunded := false, false
	for _, p := range ps {
		switch p.Status {
		case enums.PaymentStatusSucceeded:
			return enums.PaymentStatusSucceeded
		case enums.PaymentStatusRefunded:
			refunded = true
		case enums.PaymentStatusRefundRequired:
			refund = true
		}
	}
	if refunded {
		return enums.PaymentStatusRefunded
	}
	if refund {
		return enums.PaymentStatusRefundRequired
	}
	switch b.StatusAt(now) {
	case enums.BookingStatusExpired, enums.BookingStatusCancelled:
		return enums.PaymentStatusExpired
	}
	if len(ps) > 0 && ps[0].Status == enums.PaymentStatusFailed {
		return enums.PaymentStatusFailed
	}
	return enums.PaymentStatusPending
}
