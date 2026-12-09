package models

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// Payment is one simulated payment attempt on an order. The callback_*
// columns drive the worker that delivers the simulated gateway callback.
type Payment struct {
	ID       uint   `gorm:"primaryKey" json:"-"`
	PublicID string `gorm:"column:public_id"`
	OrderID  uint   `gorm:"column:order_id"`
	// Deprecated: payments.booking_id is gone (an attempt belongs to the
	// order). Not mapped; kept only so old code compiles until Task 9.
	BookingID           uint   `gorm:"-"`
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

// ShownStatus is ShownStatusOn with the booking standing in for its order.
//
// Deprecated: a thin wrapper until Task 9 removes it; use ShownStatusOn.
func (p Payment) ShownStatus(b Booking, now time.Time) enums.PaymentStatus {
	return p.ShownStatusOn(orderOfBooking(b), now)
}

// PaymentSummary is ShownPaymentStatus with the booking standing in for its
// order and no booking refund.
//
// Deprecated: a thin wrapper until Task 9 removes it; use ShownPaymentStatus.
func PaymentSummary(b Booking, ps []Payment, now time.Time) enums.PaymentStatus {
	return ShownPaymentStatus(orderOfBooking(b), ps, false, now)
}

// orderOfBooking maps a booking's stored status and deadline onto an order,
// for the deprecated wrappers only.
func orderOfBooking(b Booking) Order {
	s := enums.OrderStatusCancelled
	switch b.Status {
	case enums.BookingStatusPendingPayment:
		s = enums.OrderStatusPendingPayment
	case enums.BookingStatusConfirmed, enums.BookingStatusCompleted:
		s = enums.OrderStatusPaid
	case enums.BookingStatusExpired:
		s = enums.OrderStatusExpired
	}
	return Order{Status: s, ExpiresAt: b.ExpiresAt}
}
