package usecase

import (
	"context"
	"errors"
	"slices"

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
			Emails: c.Paid + c.Pending + c.PendingOrderOthers, Overdue: Overdue(t.Status, t.DepartureAt, now),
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
	route, routeEN, departureTH, departureEN string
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
	route, routeEN := emailRoute(rr.Origin, rr.Destination)
	mail := tripCancelMail{
		route: route, routeEN: routeEN,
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
// transaction, in the seat lock order: the customer's users row, the order's
// hold row, the order row, the order's bookings (LockByOrder, ids ascending),
// this booking's pending cancellation request, then the payments and
// trip_seats rows. It judges at a now read after those locks:
//
//   - a confirmed booking is cancelled alone (cancelConfirmedLocked: the
//     order's succeeded payment, then this booking's seats); it is refunded
//     its own total and its still-pending request is approved. The order's
//     other booking stays as it is.
//   - a booking of a pending order cancels the whole order (before payment
//     it is one unit): every booking of it, and the seats the order's hold
//     holds on every trip. A late success of its attempt ends refunded
//     (settleSuccess).
//   - an order past its deadline that no sweep has written yet is expired
//     here, as the sweeper would, without an email.
//   - anything else (expired or cancelled since the list was read) is
//     skipped, so a re-run never cancels or emails a booking twice.
//
// Every booking this transaction cancels gets one email queued in it.
func (u *tripOpsUsecase) cancelTripBooking(ctx context.Context, adminID, bookingID uint, m tripCancelMail) error {
	return u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		// user_id, order_id and the order's hold_id never change: unlocked
		// reads name the rows.
		ref, err := u.d.Bookings.FindByID(ctx, bookingID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil
		case err != nil:
			return err
		}
		oref, err := u.d.Orders.FindByID(ctx, ref.OrderID)
		if err != nil {
			return err
		}
		if _, err := u.d.Users.FindByIDForUpdate(ctx, ref.UserID); err != nil {
			return err
		}
		if _, err := u.d.Holds.FindByIDForUpdate(ctx, oref.HoldID); err != nil {
			return err
		}
		o, err := u.d.Orders.FindByIDForUpdate(ctx, oref.ID)
		if err != nil {
			return err
		}
		bs, err := u.d.Bookings.LockByOrder(ctx, o.ID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(bs, func(x models.Booking) bool { return x.ID == bookingID })
		if i < 0 {
			return nil
		}
		b := &bs[i]
		req, err := u.d.CancellationRequests.FindPendingByBookingForUpdate(ctx, b.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			req = nil
		case err != nil:
			return err
		}
		now := u.d.Clock()

		mail := func(bk *models.Booking) mailer.TripCancelledData {
			return mailer.TripCancelledData{Reference: bk.Reference, Route: m.route, RouteEN: m.routeEN, DepartureTH: m.departureTH, DepartureEN: m.departureEN}
		}
		switch {
		case b.StatusAt(now) == enums.BookingStatusConfirmed:
			// Decided before the cancel: a request lapsed at the booking's
			// departure (an overdue trip) stays lapsed.
			settle := false
			if req != nil {
				f, err := u.d.Bookings.CancellationFacts(ctx, b.ID)
				if err != nil {
					return err
				}
				settle = req.ShownStatus(f.FirstDeparture, now) == enums.CancellationRequestStatusPending
			}
			if err := u.b.cancelConfirmedLocked(ctx, b, now, enums.CancellationReasonTripCancelled, adminID); err != nil {
				return err
			}
			if settle {
				if err := u.d.CancellationRequests.Decide(ctx, req.ID, enums.CancellationRequestStatusApproved, &adminID, nil, now); err != nil {
					return err
				}
			}
			d := mail(b)
			d.Paid, d.Refund = true, mailer.FormatBaht(b.Total)
			return u.d.Emails.TripCancelled(ctx, b.ID, b.PublicID, b.ContactEmail, d)

		case b.Status == enums.BookingStatusPendingPayment && o.StatusAt(now) == enums.OrderStatusPendingPayment:
			// A pending attempt's late success ends refunded (see
			// settleSuccess); one that already landed between the trip mark
			// and this pass is refunded too. Either way the customer may
			// have been charged and gets it back.
			ps, err := u.d.Payments.ListByOrder(ctx, o.ID)
			if err != nil {
				return err
			}
			pending := false
			for _, p := range ps {
				if p.Status == enums.PaymentStatusPending || p.Status == enums.PaymentStatusRefunded {
					pending = true
				}
			}
			if _, err := u.d.Seats.LockByHold(ctx, o.HoldID); err != nil {
				return err
			}
			if _, err := u.d.Seats.ReleaseByHold(ctx, o.HoldID); err != nil {
				return err
			}
			if err := u.d.Orders.MarkCancelled(ctx, o.ID, enums.CancellationReasonTripCancelled, now); err != nil {
				return err
			}
			if err := u.d.Bookings.MarkCancelledByOrder(ctx, o.ID, enums.CancellationReasonTripCancelled, &adminID, now); err != nil {
				return err
			}
			// One email per cancelled booking: the one on the trip names the
			// others; each other one names the booking whose trip was
			// cancelled.
			var others []string
			for j := range bs {
				if j == i {
					continue
				}
				others = append(others, bs[j].Reference)
				d := mail(&bs[j])
				d.PaymentPending, d.CancelledWith = pending, b.Reference
				if err := u.d.Emails.TripCancelled(ctx, bs[j].ID, bs[j].PublicID, bs[j].ContactEmail, d); err != nil {
					return err
				}
			}
			d := mail(b)
			d.PaymentPending, d.AlsoCancelled = pending, others
			return u.d.Emails.TripCancelled(ctx, b.ID, b.PublicID, b.ContactEmail, d)

		case o.Status == enums.OrderStatusPendingPayment:
			// Past its deadline (StatusAt expired) and not swept yet: expire
			// it exactly as the sweeper would. No email: the trip cancel did
			// not cancel it.
			return expireLockedOrder(ctx, u.d.Seats, u.d.Orders, u.d.Bookings, o.HoldID, o.ID)

		default:
			return nil // expired or cancelled since the list was read
		}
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
