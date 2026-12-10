package usecase

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ratelimit"
)

// HoldLegInput is one leg of a hold request: a trip public ID and the seat
// numbers wanted on it.
type HoldLegInput struct {
	TripPublicID string
	SeatNos      []string
}

// CreateHoldInput holds seats on one leg, or two legs of a round trip, for a
// customer. ReplaceOrderID is the customer's consent to cancel their live
// pending order (every booking of it): it must name that order's public ID
// (B6).
type CreateHoldInput struct {
	UserID         uint
	Legs           []HoldLegInput
	ReplaceOrderID string
}

// HoldLegView is one leg of a hold. SeatNos are ordered by row, then column.
// Subtotal is Price times the number of seats.
type HoldLegView struct {
	Trip     TripSummary
	SeatNos  []string
	Price    decimal.Decimal
	Subtotal decimal.Decimal
}

// HoldView is a live seat hold. Legs are ordered by departure. ServerTime is
// the now the hold was judged against.
type HoldView struct {
	PublicID   string
	ExpiresAt  time.Time
	ServerTime time.Time
	Legs       []HoldLegView
	Total      decimal.Decimal
}

// HoldUsecase holds seats for customers.
type HoldUsecase interface {
	// CreateHold atomically holds every requested seat, or none, until
	// now + TTL. It replaces the user's previous hold in the same
	// transaction; if it fails, the previous hold is untouched. With no
	// active hold, the previous reservation is the user's pending order: a
	// live one needs ReplaceOrderID (else ErrPendingBookingExists) and is
	// cancelled with all its bookings, one past its deadline is expired;
	// either way only if the new hold succeeds. A live order whose payment
	// attempt is still pending is never cancelled (P4): ErrPaymentInProgress,
	// even with consent.
	CreateHold(ctx context.Context, in CreateHoldInput) (*HoldView, error)
	// ReleaseHold frees the owner's hold. It is idempotent: a hold that is
	// no longer active returns nil. An unknown hold, or another user's,
	// returns ErrHoldNotFound.
	ReleaseHold(ctx context.Context, userID uint, holdPublicID string) error
	// CurrentHold returns the user's live hold (active and not past its
	// deadline), or nil, nil when there is none. It takes no locks.
	CurrentHold(ctx context.Context, userID uint) (*HoldView, error)
	// ExpireDueHolds marks every active hold whose deadline is at or before
	// now as expired and frees its seats, one transaction per hold, and
	// returns how many it expired. It is status hygiene and the broadcast of
	// the freed seats: availability already reads only the deadline. A hold
	// that fails does not stop the others: the error joins every failure and
	// comes back with the count of holds that did expire.
	ExpireDueHolds(ctx context.Context) (int, error)
}

// HoldDeps are the hold usecase's dependencies. serve.go builds it so TTL
// comes from the config.
type HoldDeps struct {
	Tx       TxRunner
	Users    repository.UserRepository
	Trips    repository.TripRepository
	Seats    repository.TripSeatRepository
	Holds    repository.HoldRepository
	Orders   repository.OrderRepository
	Bookings repository.BookingRepository
	Payments repository.PaymentRepository
	Clock    clock.Clock
	TTL      time.Duration
}

type holdUsecase struct {
	tx       TxRunner
	users    repository.UserRepository
	trips    repository.TripRepository
	seats    repository.TripSeatRepository
	holds    repository.HoldRepository
	orders   repository.OrderRepository
	bookings repository.BookingRepository
	payments repository.PaymentRepository
	now      clock.Clock
	ttl      time.Duration
	// createLimit counts hold requests per user (SEC-08, ratelimits.go).
	createLimit *ratelimit.Limiter
}

// NewHoldUsecase builds the HoldUsecase.
func NewHoldUsecase(d HoldDeps) HoldUsecase {
	return &holdUsecase{
		tx: d.Tx, users: d.Users, trips: d.Trips, seats: d.Seats, holds: d.Holds, orders: d.Orders, bookings: d.Bookings,
		payments: d.Payments, now: d.Clock, ttl: d.TTL,
		createLimit: ratelimit.New(HoldCreateLimit, HoldCreateWindow),
	}
}
