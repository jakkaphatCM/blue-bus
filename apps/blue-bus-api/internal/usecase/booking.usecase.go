package usecase

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// BookingPassengerView is one passenger as the customer sees it. The identity
// number is never returned whole: IDLast4 is its last 4 characters.
type BookingPassengerView struct {
	Position int
	FullName string
	IDType   enums.IDDocType
	IDLast4  string
}

// BookingSeatView is one booked seat on a leg, with the passenger (by
// position) who sits in it and the price stored at booking time.
type BookingSeatView struct {
	SeatNo            string
	PassengerPosition int
	Price             decimal.Decimal
}

// BookingLegView is one leg of a booking. Seats are in bus order (row, then
// column). Trip.Price is the price stored at booking time, not the trip's
// current price; Subtotal is the sum of the seat prices.
type BookingLegView struct {
	Trip     TripSummary
	Seats    []BookingSeatView
	Subtotal decimal.Decimal
}

// TicketView is one e-ticket. PassengerPosition, LegIndex and SeatNo come from
// the booking item the ticket was issued for.
type TicketView struct {
	PublicID          string
	Status            enums.TicketStatus
	PassengerPosition int
	LegIndex          int
	SeatNo            string
	// QRToken is signed on every read, never stored; nil for cancelled and
	// expired tickets, which must not be shown as admissible.
	QRToken *string
	// CheckedInAt is when Staff checked the ticket in, whatever the ticket's
	// status is now; nil when it was never checked in.
	CheckedInAt *time.Time
}

// PendingOrderBookingView is another booking of the same order: its reference
// and its own total.
type PendingOrderBookingView struct {
	Reference string
	Total     decimal.Decimal
}

// PendingOrderView is what one payment of the booking's order covers, set
// only while the order awaits payment (models.Order.StatusAt is
// pending_payment): the order's total and its other bookings (never the
// booking itself) by id, which is departure order. Others is empty for a
// one-way order.
type PendingOrderView struct {
	Total  decimal.Decimal
	Others []PendingOrderBookingView
}

// BookingView is a booking as its owner sees it. Status is the shown status
// at ServerTime (models.Booking.StatusAt). Legs are ordered by departure.
// The payment part comes from the booking's order (bookingPayment): OrderID
// is its public ID; PaymentStatus is models.ShownPaymentStatus with this
// booking's own refund; LatestPaymentStatus is the shown status of the
// order's newest attempt, nil when none; Refund is this booking's refund, nil
// when none. Tickets follow the items' order (leg, then bus order) and are
// empty until the booking is confirmed.
type BookingView struct {
	PublicID   string
	Reference  string
	Status     enums.BookingStatus
	ExpiresAt  time.Time
	ServerTime time.Time
	Phone      string
	Email      string
	Passengers []BookingPassengerView
	Legs       []BookingLegView
	Total      decimal.Decimal

	OrderID             string
	PaymentStatus       enums.PaymentStatus
	LatestPaymentStatus *enums.PaymentStatus
	Refund              *BookingRefundView
	PendingOrder        *PendingOrderView
	ConfirmedAt         *time.Time
	Tickets             []TicketView

	CancelledAt        *time.Time
	CancellationReason *enums.CancellationReason
	Cancellation       CancellationView
	// TripCancelled is true when the booking's own trip is cancelled. A
	// booking cancelled with its pending order because the other booking's
	// trip was cancelled reads trip_cancelled with TripCancelled false.
	TripCancelled bool
	// CancelledWith names that other booking (cancelledWithView); nil
	// unless this booking was cancelled with its order.
	CancelledWith *CancelledWithView
}

// CancelledWithView is the other booking of a booking's order whose own trip
// the operator cancelled, so the order (and this booking with it) was
// cancelled whole. Leg is that booking's leg.
type CancelledWithView struct {
	PublicID, Reference string
	Leg                 BookingListLegView
}

// CancellationRequestView is a booking's newest cancellation request; Status
// is the shown status (models.CancellationRequest.ShownStatus).
type CancellationRequestView struct {
	PublicID     string
	Status       enums.CancellationRequestStatus
	Reason       enums.CancellationRequestReason
	Note         *string
	CreatedAt    time.Time
	DecidedAt    *time.Time
	DecisionNote *string
}

// CancellationView is what a booking's owner may do about cancelling it now
// (CancellationEligibility) plus its newest request, nil when none.
type CancellationView struct {
	Kind            enums.CancellationKind // "" when not cancellable
	Allowed         bool
	Reason          enums.CancellationBlock // "" when allowed
	Deadline        *time.Time
	RequestDeadline time.Time
	Request         *CancellationRequestView
}

// BookingListLegView is one leg of a listed booking.
type BookingListLegView struct {
	LegIndex               int
	TripPublicID           string
	DepartureAt, ArrivalAt time.Time
	Origin, Destination    StationRef
	TripCancelled          bool
}

// BookingListItemView is one row of "my bookings": a summary with no
// passengers, contact, seats or tickets. The payment fields come from the
// booking's order, as on BookingView.
type BookingListItemView struct {
	PublicID, Reference                                   string
	OrderID                                               string
	Status                                                enums.BookingStatus // models.Booking.StatusAt(now)
	ExpiresAt, CreatedAt, FirstDepartureAt, LastArrivalAt time.Time
	PassengerCount                                        int
	Total                                                 decimal.Decimal
	PaymentStatus                                         enums.PaymentStatus  // models.ShownPaymentStatus with this booking's refund
	LatestPaymentStatus                                   *enums.PaymentStatus // shown status of the order's newest attempt, nil when none
	PendingOrder                                          *PendingOrderView    // nil unless the order awaits payment
	Legs                                                  []BookingListLegView
	// CancellationRequestPending is true while a cancellation request is
	// pending and the first departure is still ahead.
	CancellationRequestPending bool
	// CancellationReason is set once the booking is cancelled, nil otherwise.
	CancellationReason *enums.CancellationReason
	// TripCancelled is true when the booking's own trip is cancelled (as on
	// BookingView).
	TripCancelled bool
	// CancelledWith is as on BookingView.
	CancelledWith *CancelledWithView
}

// BookingListInput is one page of one tab. Tab must be valid.
type BookingListInput struct {
	UserID        uint
	Tab           enums.BookingTab
	Page, PerPage int
}

// BookingListResult is a page of items; Total counts the whole tab.
type BookingListResult struct {
	Items         []BookingListItemView
	Total         int64
	Page, PerPage int
	ServerTime    time.Time
}

// BookingUsecase reads a customer's bookings and runs the paid-booking
// cancellation request. Orders (OrderUsecase) create, pay for and cancel
// unpaid bookings.
type BookingUsecase interface {
	// GetBooking returns the owner's booking. An unknown booking, or another
	// user's, is ErrBookingNotFound.
	GetBooking(ctx context.Context, userID uint, publicID string) (*BookingView, error)
	// GetBookingAny is GetBooking without the owner filter, for callers that
	// already checked the role. An unknown booking is ErrBookingNotFound.
	GetBookingAny(ctx context.Context, publicID string) (*BookingView, error)
	// ListBookings returns one page of the user's bookings in a tab (upcoming:
	// pending first, then nearest first departure; history: newest created
	// first), read in one snapshot at one now. It takes no locks.
	ListBookings(ctx context.Context, in BookingListInput) (*BookingListResult, error)
	// RequestCancellation files a pending cancellation request on the owner's
	// confirmed booking. A pending one is ErrCancellationRequestExists; any
	// other block is ErrCancellationNotAllowed naming the reason.
	RequestCancellation(ctx context.Context, in RequestCancellationInput) (*BookingView, error)
	// WithdrawCancellationRequest withdraws the owner's pending request, or
	// answers ErrCancellationRequestNotPending.
	WithdrawCancellationRequest(ctx context.Context, userID uint, publicID string) (*BookingView, error)
}

// BookingDeps are the booking usecase's dependencies.
type BookingDeps struct {
	Tx                   TxRunner
	Users                repository.UserRepository
	Trips                repository.TripRepository
	Seats                repository.TripSeatRepository
	Holds                repository.HoldRepository
	Orders               repository.OrderRepository
	Bookings             repository.BookingRepository
	Payments             repository.PaymentRepository
	Tickets              repository.TicketRepository
	CancellationRequests repository.CancellationRequestRepository
	// CheckIns supplies TicketView.CheckedInAt; nil means no check-in data.
	CheckIns repository.CheckInRepository
	// PaymentRefunds is the gateway refund outbox, written when a booking of
	// an Omise payment is refunded.
	PaymentRefunds repository.PaymentRefundRepository
	Clock          clock.Clock
	// QRSecret signs ticket QR tokens (TICKET_QR_SECRET).
	QRSecret []byte
}

type bookingUsecase struct {
	tx                   TxRunner
	users                repository.UserRepository
	trips                repository.TripRepository
	seats                repository.TripSeatRepository
	holds                repository.HoldRepository
	orders               repository.OrderRepository
	bookings             repository.BookingRepository
	payments             repository.PaymentRepository
	tickets              repository.TicketRepository
	cancellationRequests repository.CancellationRequestRepository
	checkIns             repository.CheckInRepository
	paymentRefunds       repository.PaymentRefundRepository
	now                  clock.Clock
	qrSecret             []byte
}

// NewBookingUsecase builds the BookingUsecase.
func NewBookingUsecase(d BookingDeps) BookingUsecase { return newBookingUsecase(d) }

func newBookingUsecase(d BookingDeps) *bookingUsecase {
	return &bookingUsecase{
		tx: d.Tx, users: d.Users, trips: d.Trips, seats: d.Seats, holds: d.Holds, orders: d.Orders,
		bookings: d.Bookings, payments: d.Payments, tickets: d.Tickets, cancellationRequests: d.CancellationRequests, checkIns: d.CheckIns, paymentRefunds: d.PaymentRefunds, now: d.Clock, qrSecret: d.QRSecret,
	}
}
