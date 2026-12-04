package usecase

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// CreatePaymentInput is one request to start a simulated payment attempt.
// Outcome, FailureReason and the two flags script what the simulator will
// report back.
type CreatePaymentInput struct {
	UserID            uint
	BookingPublicID   string
	IdempotencyKey    string
	Outcome           enums.PaymentOutcome
	FailureReason     *enums.PaymentFailureReason
	DuplicateCallback bool
	LateCallback      bool
}

// PaymentView is a payment attempt as its owner sees it. Status is the shown
// status (models.Payment.ShownStatus).
type PaymentView struct {
	PublicID      string
	Status        enums.PaymentStatus
	Amount        decimal.Decimal
	FailureReason *enums.PaymentFailureReason
	CreatedAt     time.Time
	ResolvedAt    *time.Time
}

// PaymentUsecase runs the simulated payment flow.
type PaymentUsecase interface {
	// CreatePayment records a pending attempt on the caller's booking, to be
	// settled by the simulated callback. A repeated Idempotency-Key returns
	// the existing attempt with created=false, whatever the booking's state
	// is now. It does not touch holds or seats.
	CreatePayment(ctx context.Context, in CreatePaymentInput) (view *PaymentView, created bool, err error)
}

// PaymentDeps are the payment usecase's dependencies.
type PaymentDeps struct {
	Tx            TxRunner
	Users         repository.UserRepository
	Trips         repository.TripRepository
	Seats         repository.TripSeatRepository
	Holds         repository.HoldRepository
	Bookings      repository.BookingRepository
	Payments      repository.PaymentRepository
	Tickets       repository.TicketRepository
	Clock         clock.Clock
	CallbackDelay time.Duration
}

type paymentUsecase struct {
	tx            TxRunner
	users         repository.UserRepository
	trips         repository.TripRepository
	seats         repository.TripSeatRepository
	holds         repository.HoldRepository
	bookings      repository.BookingRepository
	payments      repository.PaymentRepository
	tickets       repository.TicketRepository
	now           clock.Clock
	callbackDelay time.Duration
}

// NewPaymentUsecase builds the PaymentUsecase.
func NewPaymentUsecase(d PaymentDeps) PaymentUsecase {
	return &paymentUsecase{
		tx: d.Tx, users: d.Users, trips: d.Trips, seats: d.Seats, holds: d.Holds,
		bookings: d.Bookings, payments: d.Payments, tickets: d.Tickets,
		now: d.Clock, callbackDelay: d.CallbackDelay,
	}
}
