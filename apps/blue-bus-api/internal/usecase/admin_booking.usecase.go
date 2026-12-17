package usecase

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// AdminBookingListInput is one page of the Admin booking list. Page counts
// from 1; PerPage is 1..100 (out of range: Page 1, PerPage 20 or 100).
type AdminBookingListInput struct {
	Filter        repository.AdminBookingFilter
	Page, PerPage int
}

// AdminBookingListItem is one booking of the Admin list. Status is
// adminBookingStatus at the list's now; PaymentStatus is
// repository.ShownPaymentStatusSQL (models.ShownPaymentStatus in SQL).
type AdminBookingListItem struct {
	PublicID, Reference         string
	Status                      enums.AdminBookingStatus
	PaymentStatus               enums.PaymentStatus
	Total                       decimal.Decimal
	CreatedAt                   time.Time
	CustomerName, CustomerEmail string
	// Trip is the booking's one trip: origin and destination with their
	// provinces, departure and arrival.
	Trip BookingListLegView
	// MatchedPassenger is the passenger whose name matched the search when
	// it differs from the account name; nil otherwise.
	MatchedPassenger  *string
	HasPendingRequest bool
}

// AdminBookingListResult is one page of the Admin list with the total match
// count, judged at one now.
type AdminBookingListResult struct {
	Items         []AdminBookingListItem
	Total         int64
	Page, PerPage int
}

// AdminAttemptView is one payment attempt of the booking's order; Status is
// models.Payment.ShownStatusOn.
type AdminAttemptView struct {
	PublicID      string
	Status        enums.PaymentStatus
	Amount        decimal.Decimal
	FailureReason *enums.PaymentFailureReason
	CreatedAt     time.Time
	ResolvedAt    *time.Time
	Late          bool
	// Gateway is simulator or omise; the charge ID and failure code are the
	// gateway's, nil when it has none.
	Gateway            enums.PaymentGateway
	GatewayChargeID    *string
	GatewayFailureCode *string
}

// AdminGatewayRefund is one refund job of the booking: its own, or a
// whole-attempt refund of its order.
type AdminGatewayRefund struct {
	PublicID        string
	Amount          decimal.Decimal
	Status          enums.RefundJobStatus
	GatewayRefundID *string
	LastError       *string
	CreatedAt       time.Time
}

// AdminBookingCustomer is the account that made the booking.
type AdminBookingCustomer struct {
	PublicID, Name, Email string
}

// AdminOrderOther is another booking of the same order.
type AdminOrderOther struct {
	PublicID, Reference string
	Total               decimal.Decimal
}

// AdminOrderView is the booking's order: Admin always sees its other
// bookings (in id order, which is departure order), paid or not.
type AdminOrderView struct {
	PublicID string
	Total    decimal.Decimal
	Others   []AdminOrderOther
}

// AdminBookingSummaryView is the booking counts of a filter at ServerTime, the
// now every count was judged at.
type AdminBookingSummaryView struct {
	Summary    repository.AdminBookingSummary
	ServerTime time.Time
}

// AdminCancelView is AdminCancelEligibility at ServerTime.
type AdminCancelView struct {
	Allowed bool
	Reason  *enums.AdminCancelBlock
}

// AdminBookingView is the Admin booking detail, read in one snapshot at
// ServerTime. Booking is exactly the customer's view. CancelledBy is the
// actor of the timeline's cancelled event (nil when the booking was never
// cancelled); CancellationNote is set only for reason admin.
type AdminBookingView struct {
	Booking          BookingView
	Customer         AdminBookingCustomer
	Attempts         []AdminAttemptView   // newest first
	GatewayRefunds   []AdminGatewayRefund // created_at, id; never nil
	Order            AdminOrderView
	TripStatus       enums.TripStatus
	BusPlate         string
	AdminCancel      AdminCancelView
	CancelledBy      *TimelineActor
	CancellationNote *string
	Timeline         []TimelineEvent
	ServerTime       time.Time
}

// AdminBookingUsecase is the Admin's booking list, detail and cancel. The
// caller checks the role.
type AdminBookingUsecase interface {
	// List counts and pages the bookings matching in.Filter in one read
	// snapshot, judging every row at one now.
	List(ctx context.Context, in AdminBookingListInput) (*AdminBookingListResult, error)
	// Summary counts the bookings matching f (its Status ignored) per shown
	// status in one read snapshot at one now: the same scope as List's total.
	Summary(ctx context.Context, f repository.AdminBookingFilter) (*AdminBookingSummaryView, error)
	// Get reads the booking's detail in one read snapshot. An unknown or
	// malformed ID is ErrBookingNotFound.
	Get(ctx context.Context, bookingPublicID string) (*AdminBookingView, error)
	// Cancel cancels a confirmed booking for the Admin with a note and
	// refunds it in full.
	Cancel(ctx context.Context, adminID uint, bookingPublicID, note string) (*AdminBookingView, error)
}

// Admin list page sizes.
const (
	adminBookingDefaultPerPage = 20
	adminBookingMaxPerPage     = 100
)

type adminBookingUsecase struct {
	b      *bookingUsecase
	emails EmailEnqueuer
}

// NewAdminBookingUsecase builds the AdminBookingUsecase over the booking
// usecase's dependencies (CheckIns is required): it shares the booking view
// and the cancellation steps.
func NewAdminBookingUsecase(d BookingDeps, emails EmailEnqueuer) AdminBookingUsecase {
	return &adminBookingUsecase{b: newBookingUsecase(d), emails: emails}
}
