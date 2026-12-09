package usecase

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// expireLockedOrder releases an order's held seats and marks the order and
// every one of its bookings expired, in the caller's transaction.
//
// The caller must already hold, inside one transaction, the locks on the
// users row, the hold row, the order row and the order's bookings
// (LockByOrder), and for payment the payment row, in that order, and must
// already have judged the deadline against a now read after those locks
// (expires_at <= now). It takes no now itself. This step then locks the
// trip_seats rows (LockByHold), releases them and sets the statuses, so the
// sweeper and the payment callback expire an order identically.
func expireLockedOrder(ctx context.Context, seats repository.TripSeatRepository, orders repository.OrderRepository,
	bookings repository.BookingRepository, holdID, orderID uint) error {
	if _, err := seats.LockByHold(ctx, holdID); err != nil {
		return err
	}
	if _, err := seats.ReleaseByHold(ctx, holdID); err != nil {
		return err
	}
	if err := orders.SetStatus(ctx, orderID, enums.OrderStatusExpired); err != nil {
		return err
	}
	return bookings.SetStatusByOrder(ctx, orderID, enums.BookingStatusExpired)
}

// expireLockedBooking is the booking-keyed predecessor of expireLockedOrder.
//
// Deprecated: kept only for the old BookingUsecase.ExpireDueBookings until
// Task 9 deletes it; payment calls expireLockedOrder.
func expireLockedBooking(ctx context.Context, seats repository.TripSeatRepository, bookings repository.BookingRepository, holdID, bookingID uint) error {
	if _, err := seats.LockByHold(ctx, holdID); err != nil {
		return err
	}
	if _, err := seats.ReleaseByHold(ctx, holdID); err != nil {
		return err
	}
	return bookings.SetStatus(ctx, bookingID, enums.BookingStatusExpired)
}
