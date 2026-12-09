package usecase

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// BookingRefundView is a booking's own refund: its total, returned from the
// order's succeeded payment.
type BookingRefundView struct {
	Amount     decimal.Decimal
	RefundedAt time.Time
}

// OrderBookingView is one booking of an order: one trip with its seats (bus
// order) and its own passengers. Status is models.Booking.StatusAt(now).
// Trip.Price is the price stored at booking time. RequestDeadline is 24h
// before this booking's departure (CancellationRequestCutoff). Refund is nil
// until the booking is refunded.
type OrderBookingView struct {
	PublicID        string
	Reference       string
	Status          enums.BookingStatus
	Trip            TripSummary
	Seats           []BookingSeatView
	Passengers      []BookingPassengerView
	Total           decimal.Decimal
	RequestDeadline time.Time
	Refund          *BookingRefundView
	// CancellationReason is set once the booking is cancelled, nil otherwise.
	CancellationReason *enums.CancellationReason
	// TripCancelled is true when this booking's own trip is cancelled (as on
	// BookingView).
	TripCancelled bool
}

// OrderCancellationView says whether the owner may cancel the unpaid order now
// (unpaidCancellation). Reason is "" when allowed, not_cancellable once the
// order is no longer pending.
type OrderCancellationView struct {
	Allowed bool
	Reason  enums.CancellationBlock
}

// OrderView is an order as its owner sees it at ServerTime. Status is
// models.Order.StatusAt. Bookings are ordered by departure. Payments are the
// order's attempts, newest first, with their shown status; PaymentStatus is
// the order-level summary (models.ShownPaymentStatus with no booking refund).
type OrderView struct {
	PublicID           string
	Status             enums.OrderStatus
	CreatedAt          time.Time
	ExpiresAt          time.Time
	ServerTime         time.Time
	Phone              string
	Email              string
	Total              decimal.Decimal
	Bookings           []OrderBookingView
	Payments           []PaymentView
	PaymentStatus      enums.PaymentStatus
	PaidAt             *time.Time
	CancelledAt        *time.Time
	CancellationReason *enums.CancellationReason
	Cancellation       OrderCancellationView
}

// OrderUsecase turns live holds into orders of one booking per trip and runs
// every rule that applies before payment: reading, unpaid cancel and expiry.
type OrderUsecase interface {
	// CreateOrder converts the caller's live hold into a pending_payment
	// order with one booking per trip of the hold, in one transaction, with
	// a price snapshot per seat. Calling it again with a hold that is
	// already converted returns that order with created=false. Any failure
	// leaves the hold active and usable, with no order and no booking.
	CreateOrder(ctx context.Context, in CreateBookingInput) (view *OrderView, created bool, err error)
	// GetOrder returns the owner's order. An unknown order, or another
	// user's, is ErrOrderNotFound.
	GetOrder(ctx context.Context, userID uint, publicID string) (*OrderView, error)
	// CurrentOrder returns the user's pending order inside its deadline, or
	// nil, nil when there is none. It takes no locks.
	CurrentOrder(ctx context.Context, userID uint) (*OrderView, error)
	// CancelOrder cancels the owner's unpaid order with every booking of it
	// and frees its seats. Already cancelled by the customer answers the view
	// again. A paid order is ErrCancellationRequiresRequest; any other block
	// is ErrCancellationNotAllowed naming the reason on field "order".
	CancelOrder(ctx context.Context, userID uint, publicID string) (*OrderView, error)
	// ExpireDueOrders marks pending orders at or past their deadline, and
	// every booking of each, as expired and frees their seats, returning how
	// many orders it expired.
	ExpireDueOrders(ctx context.Context) (int, error)
}

type orderUsecase struct{ b *bookingUsecase }

// NewOrderUsecase builds the OrderUsecase over the booking usecase's
// dependencies: it shares the passenger/seat matching and the booking reads.
func NewOrderUsecase(d BookingDeps) OrderUsecase {
	return &orderUsecase{b: newBookingUsecase(d)}
}
