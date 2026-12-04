package usecase

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// expireLockedBooking releases a booking's held seats and marks it expired.
//
// The caller must already hold, inside one transaction, the locks on the
// users row, the hold row, the booking row (and, for payment, the payment
// row), in that order, and must already have judged the deadline against a
// now read after those locks (expires_at <= now). It takes no now itself.
// This step then locks the trip_seats rows (LockByHold), releases them and
// sets the status, so the sweeper and the payment callback expire a booking
// identically.
func expireLockedBooking(ctx context.Context, seats repository.TripSeatRepository, bookings repository.BookingRepository, holdID, bookingID uint) error {
	if _, err := seats.LockByHold(ctx, holdID); err != nil {
		return err
	}
	if _, err := seats.ReleaseByHold(ctx, holdID); err != nil {
		return err
	}
	return bookings.SetStatus(ctx, bookingID, enums.BookingStatusExpired)
}
