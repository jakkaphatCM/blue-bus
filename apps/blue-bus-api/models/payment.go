package models

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// Payment is one payment attempt on an order. For a simulator attempt Outcome
// is set and the callback_* columns drive the worker that delivers the
// simulated gateway callback; an Omise attempt has no Outcome.
type Payment struct {
	ID                  uint   `gorm:"primaryKey" json:"-"`
	PublicID            string `gorm:"column:public_id"`
	OrderID             uint   `gorm:"column:order_id"`
	UserID              uint   `gorm:"column:user_id"`
	IdempotencyKey      string `gorm:"column:idempotency_key"`
	Amount              decimal.Decimal
	Status              enums.PaymentStatus
	Outcome             *enums.PaymentOutcome
	Gateway             enums.PaymentGateway        `gorm:"column:gateway;default:simulator"`
	GatewayChargeID     *string                     `gorm:"column:gateway_charge_id"`
	AuthorizeURI        *string                     `gorm:"column:authorize_uri"`
	GatewayFailureCode  *string                     `gorm:"column:gateway_failure_code"`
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

// ShownStatusOn is the attempt's shown status, and the only Go definition of
// it: the written status, except a pending attempt whose order is no longer
// payable (deadline passed, expired or cancelled) reads expired.
func (p Payment) ShownStatusOn(o Order, now time.Time) enums.PaymentStatus {
	if p.Status == enums.PaymentStatusPending && o.StatusAt(now) != enums.OrderStatusPendingPayment {
		return enums.PaymentStatusExpired
	}
	return p.Status
}

// ShownPaymentStatus is the payment status of an order or of one of its
// bookings, and the only Go definition of it. ps is the order's attempts,
// newest first. bookingRefunded is true when the booking has a booking_refunds
// row; the order-level summary passes false.
func ShownPaymentStatus(o Order, ps []Payment, bookingRefunded bool, now time.Time) enums.PaymentStatus {
	if bookingRefunded {
		return enums.PaymentStatusRefunded
	}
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
	switch o.StatusAt(now) {
	case enums.OrderStatusExpired, enums.OrderStatusCancelled:
		return enums.PaymentStatusExpired
	}
	if len(ps) > 0 && ps[0].Status == enums.PaymentStatusFailed {
		return enums.PaymentStatusFailed
	}
	return enums.PaymentStatusPending
}
