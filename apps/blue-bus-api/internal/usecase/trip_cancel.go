package usecase

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

func (u *tripOpsUsecase) CancelPreview(ctx context.Context, tripID string) (*CancelPreview, error) {
	var out *CancelPreview
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.d.Clock()
		t, err := u.d.Trips.FindByPublicID(ctx, tripID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrTripNotFound
		case err != nil:
			return err
		}
		c, err := u.d.Bookings.CancelPreviewCounts(ctx, t.ID, now)
		if err != nil {
			return err
		}
		holds, err := u.d.Holds.LiveByTrip(ctx, t.ID, now)
		if err != nil {
			return err
		}
		out = &CancelPreview{
			Paid: c.Paid, Pending: c.Pending, LiveHolds: len(holds), PendingRequests: c.PendingRequests,
			RoundTrips: c.RoundTrips, Emails: c.Paid + c.Pending, Overdue: Overdue(t.Status, t.DepartureAt, now),
		}
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// tripCancelMail is the part of every cancellation email that comes from
// the trip.
type tripCancelMail struct {
	route, departureTH, departureEN string
}

func (u *tripOpsUsecase) CancelTrip(ctx context.Context, adminID uint, tripID string) (*TripOpsView, error) {
	ref, err := u.d.Trips.FindByPublicID(ctx, tripID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, apperror.ErrTripNotFound
	case err != nil:
		return nil, err
	}

	// Step 1: mark the trip. Seat lock order: the trip's trip_seats first,
	// then the trip row, so a hold or booking that already holds a seat lock
	// commits first (and is seen by the passes below), and every later one
	// finds the trip no longer scheduled under its own seat lock.
	var trip *models.Trip
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		if err := u.d.Seats.LockByTrips(ctx, []uint{ref.ID}); err != nil {
			return err
		}
		t, err := u.d.Trips.FindByIDForUpdate(ctx, ref.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrTripNotFound
		case err != nil:
			return err
		}
		trip = t
		switch {
		case t.Status == enums.TripStatusCancelled:
			return nil // a re-run: finish the passes
		case !Cancellable(t.Status):
			return apperror.ErrTripNotCancellable
		}
		return u.d.Trips.MarkCancelled(ctx, t.ID)
	})
	if err != nil {
		return nil, keepAppError(err)
	}

	// The trip is cancelled now; a client that goes away must not stop the
	// passes halfway.
	ctx = context.WithoutCancel(ctx)
	rr, err := u.d.Routes.FindByID(ctx, trip.RouteID)
	if err != nil {
		return nil, keepAppError(err)
	}
	mail := tripCancelMail{
		route:       emailRoute(rr.Origin, rr.Destination),
		departureTH: mailer.DateTimeTH(trip.DepartureAt), departureEN: mailer.DateTimeEN(trip.DepartureAt),
	}

	// Step 2: each live booking in its own transaction. The set can only
	// shrink now that the trip is cancelled.
	ids, err := u.d.Bookings.LiveIDsByTrip(ctx, trip.ID, u.d.Clock())
	if err != nil {
		return nil, keepAppError(err)
	}
	failed := 0
	for _, id := range ids {
		if err := u.cancelTripBooking(ctx, adminID, id, mail); err != nil {
			failed++
			u.d.Log.Error("trip cancel: booking pass failed; re-run the cancel to finish it",
				zap.String("trip", trip.PublicID), zap.Uint("booking", id), zap.Error(err))
		}
	}

	// Step 3: each live hold in its own transaction.
	holds, err := u.d.Holds.LiveByTrip(ctx, trip.ID, u.d.Clock())
	if err != nil {
		return nil, keepAppError(err)
	}
	for _, h := range holds {
		if err := u.releaseTripHold(ctx, h); err != nil {
			failed++
			u.d.Log.Error("trip cancel: hold release failed",
				zap.String("trip", trip.PublicID), zap.String("hold", h.PublicID), zap.Error(err))
		}
	}
	if failed > 0 {
		u.d.Log.Warn("trip cancel unfinished", zap.String("trip", trip.PublicID), zap.Int("failed", failed))
	}
	return u.Detail(ctx, tripID)
}

// cancelTripBooking cancels one booking of a cancelled trip in one
// transaction, in the seat lock order: the customer's users row, the
// booking's hold row, the booking row, its pending cancellation request,
// then (confirmed) the succeeded payment and the booking's trip_seats on
// every leg, or (pending) the hold's trip_seats. It judges the booking at a
// now read after those locks and skips one that is no longer live, so a
// re-run never cancels or emails a booking twice. The email is queued in the
// same transaction, only when this transaction cancels the booking.
func (u *tripOpsUsecase) cancelTripBooking(ctx context.Context, adminID, bookingID uint, m tripCancelMail) error {
	return u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		// user_id and hold_id never change: an unlocked read names the rows.
		ref, err := u.d.Bookings.FindByID(ctx, bookingID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil
		case err != nil:
			return err
		}
		b, err := u.b.lockUserAndBooking(ctx, ref, true)
		if err != nil {
			return err
		}
		req, err := u.d.CancellationRequests.FindPendingByBookingForUpdate(ctx, b.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			req = nil
		case err != nil:
			return err
		}
		now := u.d.Clock()

		d := mailer.TripCancelledData{Reference: b.Reference, Route: m.route, DepartureTH: m.departureTH, DepartureEN: m.departureEN}
		switch b.StatusAt(now) {
		case enums.BookingStatusConfirmed:
			// Decided before the cancel: a request lapsed at the first
			// departure (an overdue trip) stays lapsed.
			settle := false
			if req != nil {
				f, err := u.d.Bookings.CancellationFacts(ctx, b.ID)
				if err != nil {
					return err
				}
				settle = req.ShownStatus(f.FirstDeparture, now) == enums.CancellationRequestStatusPending
			}
			p, err := u.d.Payments.FindSucceededByBookingForUpdate(ctx, b.ID)
			if err != nil {
				return err
			}
			if err := u.b.cancelConfirmedLocked(ctx, b, now, enums.CancellationReasonTripCancelled); err != nil {
				return err
			}
			if settle {
				if err := u.d.CancellationRequests.Decide(ctx, req.ID, enums.CancellationRequestStatusApproved, &adminID, nil, now); err != nil {
					return err
				}
			}
			d.Paid, d.Refund = true, mailer.FormatBaht(p.Amount)
		case enums.BookingStatusPendingPayment:
			// A pending attempt's late success ends refunded (see
			// settleSuccess); one that already landed between the trip mark
			// and this pass is refunded too. Either way the customer may
			// have been charged and gets it back.
			ps, err := u.d.Payments.ListByBooking(ctx, b.ID)
			if err != nil {
				return err
			}
			for _, p := range ps {
				if p.Status == enums.PaymentStatusPending || p.Status == enums.PaymentStatusRefunded {
					d.PaymentPending = true
				}
			}
			if _, err := u.d.Seats.LockByHold(ctx, b.HoldID); err != nil {
				return err
			}
			if _, err := u.d.Seats.ReleaseByHold(ctx, b.HoldID); err != nil {
				return err
			}
			if err := u.d.Bookings.MarkCancelled(ctx, b.ID, enums.CancellationReasonTripCancelled, now); err != nil {
				return err
			}
		default:
			return nil // expired or cancelled since the list was read
		}
		return u.d.Emails.TripCancelled(ctx, b.ID, b.PublicID, b.ContactEmail, d)
	})
}

// releaseTripHold releases one live hold on a cancelled trip in its own
// transaction, in the seat lock order: the users row, the hold row, then the
// hold's trip_seats on every leg. A hold no longer active is skipped.
func (u *tripOpsUsecase) releaseTripHold(ctx context.Context, due models.Hold) error {
	return u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := u.d.Users.FindByIDForUpdate(ctx, due.UserID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil
			}
			return err
		}
		h, err := u.d.Holds.FindByIDForUpdate(ctx, due.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil
		case err != nil:
			return err
		}
		if h.Status != enums.HoldStatusActive {
			return nil
		}
		if _, err := u.d.Seats.LockByHold(ctx, h.ID); err != nil {
			return err
		}
		if _, err := u.d.Seats.ReleaseByHold(ctx, h.ID); err != nil {
			return err
		}
		return u.d.Holds.SetStatus(ctx, h.ID, enums.HoldStatusReleased)
	})
}
