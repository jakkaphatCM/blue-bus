package repository

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// CancellationQueueRow is one request of the Admin queue with its booking's
// aggregates, its customer and the name of the Admin who decided it.
type CancellationQueueRow struct {
	models.CancellationRequest
	FirstDepartureAt time.Time       `gorm:"column:first_departure_at"`
	PassengerCount   int             `gorm:"column:passenger_count"`
	BookingPublicID  string          `gorm:"column:booking_public_id"`
	BookingReference string          `gorm:"column:booking_reference"`
	BookingTotal     decimal.Decimal `gorm:"column:booking_total"`
	CustomerName     string          `gorm:"column:customer_name"`
	CustomerEmail    string          `gorm:"column:customer_email"`
	// PreviousRequests counts the customer's requests created before this
	// one (by created_at, then id), any status.
	PreviousRequests int `gorm:"column:previous_requests"`
	// DecidedByName is the deciding Admin's name; nil when no Admin decided
	// (pending, withdrawn, lapsed) or the Admin was deleted.
	DecidedByName *string `gorm:"column:decided_by_name"`
	// BookingCancellationReason is the booking's cancellation_reason, nil
	// while the booking is not cancelled.
	BookingCancellationReason *enums.CancellationReason `gorm:"column:booking_cancellation_reason"`
}

// CancellationCustomerHistory is what an Admin sees about the customer behind
// a request.
type CancellationCustomerHistory struct {
	// PaidBookings counts the customer's bookings with confirmed_at set.
	PaidBookings int
	// Previous counts the customer's requests created before the given one
	// (by created_at, then id) by shown status at now.
	Previous map[enums.CancellationRequestStatus]int
}

// CancellationRequestRepository reads and writes cancellation requests.
// Lookups that match nothing return ErrNotFound. The ForUpdate lookups lock
// the row; call them only with a ctx from InTx, after the users and bookings
// rows and before payments and trip_seats (seat lock order).
type CancellationRequestRepository interface {
	// Create inserts r. A second pending request on the booking violates
	// cancellation_requests_one_pending: ErrCancellationRequestExists, with the
	// driver error still wrapped.
	Create(ctx context.Context, r *models.CancellationRequest) error
	FindPendingByBookingForUpdate(ctx context.Context, bookingID uint) (*models.CancellationRequest, error)
	// FindByPublicID does not lock.
	FindByPublicID(ctx context.Context, publicID string) (*models.CancellationRequest, error)
	FindByIDForUpdate(ctx context.Context, id uint) (*models.CancellationRequest, error)
	// LatestByBooking returns the newest request by created_at, then id.
	LatestByBooking(ctx context.Context, bookingID uint) (*models.CancellationRequest, error)
	// ListByBooking lists every request of the booking, oldest first
	// (created_at, then id). No lock.
	ListByBooking(ctx context.Context, bookingID uint) ([]models.CancellationRequest, error)
	// HasRejected reports whether the booking has a rejected request.
	HasRejected(ctx context.Context, bookingID uint) (bool, error)
	// Decide sets status, decided_by, decision_note, decided_at = at and
	// updated_at = at. Call it under the request row lock.
	Decide(ctx context.Context, id uint, status enums.CancellationRequestStatus, decidedBy *uint, note *string, at time.Time) error
	// PendingBookingIDs returns the subset of bookingIDs with a stored pending
	// request whose booking's first departure is still ahead (the list flag;
	// agrees with models.CancellationRequest.ShownStatus). No query for empty input.
	PendingBookingIDs(ctx context.Context, bookingIDs []uint, now time.Time) (map[uint]bool, error)
	// ListQueue pages one tab of the Admin queue at now. pending: stored
	// pending with the first departure still ahead, ordered by first
	// departure, created_at, id. decided: every other request (approved,
	// rejected, withdrawn, lapsed), ordered by coalesce(decided_at, first
	// departure) descending, then id descending. The tabs agree with
	// models.CancellationRequest.ShownStatus. No locks: run it with
	// CountQueue inside InReadSnapshot.
	ListQueue(ctx context.Context, tab enums.CancellationQueueTab, now time.Time, limit, offset int) ([]CancellationQueueRow, error)
	CountQueue(ctx context.Context, tab enums.CancellationQueueTab, now time.Time) (int64, error)
	// CustomerHistory reads the history of r's customer at now. No locks.
	CustomerHistory(ctx context.Context, r *models.CancellationRequest, now time.Time) (CancellationCustomerHistory, error)
}
