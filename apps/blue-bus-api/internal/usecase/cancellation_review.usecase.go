package usecase

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// CancellationQueueInput is one page of one tab of the Admin queue. Tab must
// be valid.
type CancellationQueueInput struct {
	Tab           enums.CancellationQueueTab
	Page, PerPage int
}

// CancellationQueueItem is one row of the Admin queue. Request.Status is the
// shown status. FirstLeg is the booking's one trip (leg 0); a booking bought
// in a round-trip order is reviewed on its own. PreviousRequests counts the
// customer's requests created before this one, any status. DecidedByName is
// the deciding Admin's name, nil for pending, withdrawn and lapsed requests.
// CancellationReason is the booking's, nil while the booking is not
// cancelled; a request settled by a trip cancel reads approved with
// trip_cancelled.
type CancellationQueueItem struct {
	Request            CancellationRequestView
	BookingPublicID    string
	Reference          string
	CustomerName       string
	CustomerEmail      string
	PassengerCount     int
	FirstLeg           BookingListLegView
	Total              decimal.Decimal
	PreviousRequests   int
	DecidedByName      *string
	CancellationReason *enums.CancellationReason
}

// CancellationQueueResult is a page of the queue. Total counts the whole tab;
// PendingCount counts the pending tab whatever tab was asked for.
type CancellationQueueResult struct {
	Items         []CancellationQueueItem
	Total         int64
	PendingCount  int64
	Page, PerPage int
	ServerTime    time.Time
}

// CancellationCustomerView is the customer behind a request. Previous counts
// their requests created before this one by shown status; a status with none
// is absent.
type CancellationCustomerView struct {
	Name         string
	Email        string
	MemberSince  time.Time
	PaidBookings int
	Previous     map[enums.CancellationRequestStatus]int
}

// CancellationReviewView is one request as an Admin reviews it: the request
// (shown status), the full booking and the customer, read at one moment.
// DecidedByName is the deciding Admin's name, nil for pending, withdrawn and
// lapsed requests (as on CancellationQueueItem).
type CancellationReviewView struct {
	Request       CancellationRequestView
	DecidedByName *string
	Booking       *BookingView
	Customer      CancellationCustomerView
}

// CancellationReviewUsecase lets an Admin review customers' cancellation
// requests. Callers check the Admin role; adminID is the deciding Admin's
// user ID.
type CancellationReviewUsecase interface {
	// List returns one page of a queue tab, read in one snapshot at one now.
	List(ctx context.Context, in CancellationQueueInput) (*CancellationQueueResult, error)
	// Count returns how many requests are pending and not lapsed.
	Count(ctx context.Context) (int64, error)
	// Get returns one request for review. An unknown request is
	// ErrCancellationRequestNotFound.
	Get(ctx context.Context, requestPublicID string) (*CancellationReviewView, error)
	// Approve cancels the booking, frees its seats, cancels its tickets and
	// refunds its total from its order's payment (one booking refund; the
	// order's other booking is untouched), then marks the request approved. A request no
	// longer pending (decided, withdrawn or lapsed) or a booking no longer
	// confirmed is ErrCancellationRequestNotPending; a used ticket or a
	// departed trip is ErrCancellationNotAllowed naming checked_in or
	// departed. The 24h request cutoff does not apply (C5).
	Approve(ctx context.Context, adminID uint, requestPublicID string) (*CancellationReviewView, error)
	// Reject marks a pending request rejected with the Admin's note
	// (required, trimmed, at most 500 characters, never logged).
	Reject(ctx context.Context, adminID uint, requestPublicID, note string) (*CancellationReviewView, error)
}

// NewCancellationReviewUsecase builds the CancellationReviewUsecase over the
// booking usecase's dependencies: it shares the booking view and the
// cancellation steps.
func NewCancellationReviewUsecase(d BookingDeps) CancellationReviewUsecase {
	return &cancellationReviewUsecase{b: newBookingUsecase(d)}
}
