package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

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
	// HasRejected reports whether the booking has a rejected request.
	HasRejected(ctx context.Context, bookingID uint) (bool, error)
	// Decide sets status, decided_by, decision_note, decided_at = at and
	// updated_at = at. Call it under the request row lock.
	Decide(ctx context.Context, id uint, status enums.CancellationRequestStatus, decidedBy *uint, note *string, at time.Time) error
	// PendingBookingIDs returns the subset of bookingIDs with a stored pending
	// request whose booking's first departure is still ahead (the list flag;
	// agrees with models.CancellationRequest.ShownStatus). No query for empty input.
	PendingBookingIDs(ctx context.Context, bookingIDs []uint, now time.Time) (map[uint]bool, error)
}
