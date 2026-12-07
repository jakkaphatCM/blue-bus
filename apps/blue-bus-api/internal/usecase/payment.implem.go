package usecase

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// CreatePayment locks only the users row: that serializes double submits and
// keeps "one pending attempt per booking" race-free. The callback re-checks
// the booking and seats under its own locks, so the checks here are early
// answers, not the final word.
func (u *paymentUsecase) CreatePayment(ctx context.Context, in CreatePaymentInput) (*PaymentView, bool, error) {
	if fields := ValidatePaymentRequest(in); len(fields) > 0 {
		return nil, false, apperror.Validation(fields...)
	}

	var view *PaymentView
	created := false
	err := u.tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := u.users.FindByIDForUpdate(ctx, in.UserID); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperror.ErrUnauthorized
			}
			return apperror.Internal(err)
		}
		// Read the clock only once the users lock is held.
		now := u.now()
		b, err := u.bookings.FindOwnedByPublicID(ctx, in.BookingPublicID, in.UserID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrBookingNotFound
		case err != nil:
			return apperror.Internal(err)
		}

		// A replay answers before the payable check: the booking may have
		// changed since the first call.
		existing, err := u.payments.FindByIdempotencyKey(ctx, in.UserID, in.IdempotencyKey)
		switch {
		case err == nil:
			// The key belongs to this user; it must also belong to this booking.
			if existing.BookingID != b.ID {
				return apperror.Validation(apperror.InvalidValue(idempotencyKeyField))
			}
			view = paymentView(existing, b, now)
			return nil
		case !errors.Is(err, repository.ErrNotFound):
			return apperror.Internal(err)
		}

		if shown := b.StatusAt(now); shown != enums.BookingStatusPendingPayment {
			e := *apperror.ErrBookingNotPayable
			e.Fields = []apperror.FieldError{{
				Field: "bookingId", Code: e.Code, Params: map[string]any{"status": string(shown)},
			}}
			return &e
		}

		_, items, err := u.bookings.Details(ctx, b.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		checked := map[uint]struct{}{}
		for _, it := range items {
			if _, ok := checked[it.TripID]; ok {
				continue
			}
			checked[it.TripID] = struct{}{}
			open, err := u.trips.IsStillScheduled(ctx, it.TripID)
			if err != nil {
				return apperror.Internal(err)
			}
			if !open {
				return apperror.ErrTripNotBookable
			}
		}

		if _, err := u.payments.FindPendingByBooking(ctx, b.ID); err == nil {
			return apperror.ErrPaymentInProgress
		} else if !errors.Is(err, repository.ErrNotFound) {
			return apperror.Internal(err)
		}

		due := now.Add(u.callbackDelay)
		if in.LateCallback {
			due = b.ExpiresAt.Add(u.callbackDelay)
		}
		p := &models.Payment{
			PublicID:          id.New(),
			BookingID:         b.ID,
			UserID:            in.UserID,
			IdempotencyKey:    in.IdempotencyKey,
			Amount:            b.Total,
			Status:            enums.PaymentStatusPending,
			Outcome:           in.Outcome,
			FailureReason:     in.FailureReason,
			DuplicateCallback: in.DuplicateCallback,
			LateCallback:      in.LateCallback,
			CallbackDueAt:     due,
			CallbackNextAt:    due,
		}
		if err := u.payments.Create(ctx, p); err != nil {
			return apperror.Internal(err)
		}
		view = paymentView(p, b, now)
		created = true
		return nil
	})
	if err != nil {
		var ae *apperror.AppError
		if errors.As(err, &ae) {
			return nil, false, err
		}
		return nil, false, apperror.Internal(err)
	}
	return view, created, nil
}

func paymentView(p *models.Payment, b *models.Booking, now time.Time) *PaymentView {
	return &PaymentView{
		PublicID:      p.PublicID,
		Status:        p.ShownStatus(*b, now),
		Amount:        p.Amount,
		FailureReason: p.FailureReason,
		CreatedAt:     p.CreatedAt,
		ResolvedAt:    p.ResolvedAt,
	}
}

// HandleCallback reads the attempt without a lock to reject unknown and
// mismatched payloads, then settles it in one transaction. A failure locks
// only the payment row. A success takes the seat lock order (users, hold,
// booking, payment, trip_seats) like the sweeper's booking pass, so the two
// serialize and the deadline is judged once, under the locks, against a now
// read after them.
func (u *paymentUsecase) HandleCallback(ctx context.Context, cb PaymentCallback) (string, error) {
	p, err := u.payments.FindByPublicID(ctx, cb.PaymentID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return CallbackIgnored, nil
	case err != nil:
		return "", apperror.Internal(err)
	}
	if p.Outcome != cb.Outcome || !sameReason(p.FailureReason, cb.FailureReason) {
		u.log.Warn("payment callback does not match the stored attempt",
			zap.String("payment", p.PublicID),
			zap.String("storedOutcome", string(p.Outcome)), zap.String("callbackOutcome", string(cb.Outcome)))
		return CallbackIgnored, nil
	}

	settle := u.settleSuccess
	if p.Outcome == enums.PaymentOutcomeFailure {
		settle = u.settleFailure
	}
	var status string
	err = u.tx.InTx(ctx, func(ctx context.Context) error {
		var err error
		status, err = settle(ctx, p)
		return err
	})
	if err != nil {
		return "", apperror.Internal(err)
	}
	return status, nil
}

// settleFailure marks a pending attempt failed. It touches no seats, so the
// payment row is its only lock.
func (u *paymentUsecase) settleFailure(ctx context.Context, p *models.Payment) (string, error) {
	lp, err := u.payments.FindByIDForUpdate(ctx, p.ID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return CallbackIgnored, nil
	case err != nil:
		return "", err
	}
	if lp.Status != enums.PaymentStatusPending {
		return string(lp.Status), nil
	}
	if err := u.payments.Resolve(ctx, lp.ID, enums.PaymentStatusFailed, u.now()); err != nil {
		return "", err
	}
	return string(enums.PaymentStatusFailed), nil
}

// settleSuccess confirms the booking or ends the attempt refund_required.
// When the operator cancelled a trip of the booking (the booking is
// cancelled with trip_cancelled, or the trip is cancelled and the trip
// cancel's pass has not reached the booking yet) it ends refunded instead.
// A missing user, hold or booking means the booking was deleted, and its
// payment with it (ON DELETE CASCADE), so the callback is ignored.
func (u *paymentUsecase) settleSuccess(ctx context.Context, p *models.Payment) (string, error) {
	// user_id and hold_id never change, so an unlocked read is enough to
	// know which rows to lock.
	ref, err := u.bookings.FindByID(ctx, p.BookingID)
	if err != nil {
		return ignoreNotFound(err)
	}
	if _, err := u.users.FindByIDForUpdate(ctx, ref.UserID); err != nil {
		return ignoreNotFound(err)
	}
	if _, err := u.holds.FindByIDForUpdate(ctx, ref.HoldID); err != nil {
		return ignoreNotFound(err)
	}
	b, err := u.bookings.FindByIDForUpdate(ctx, ref.ID)
	if err != nil {
		return ignoreNotFound(err)
	}
	lp, err := u.payments.FindByIDForUpdate(ctx, p.ID)
	if err != nil {
		return ignoreNotFound(err)
	}
	// Replays and the parallel duplicate land here.
	if lp.Status != enums.PaymentStatusPending {
		return string(lp.Status), nil
	}
	now := u.now()

	// The operator cancelled the trip and this booking with it: the money
	// goes straight back. Checked before any seat or booking write.
	if b.Status == enums.BookingStatusCancelled && b.CancellationReason != nil &&
		*b.CancellationReason == enums.CancellationReasonTripCancelled {
		return u.refundTripCancelled(ctx, lp, b, now)
	}

	if b.StatusAt(now) != enums.BookingStatusPendingPayment {
		// Past the deadline (written or not), cancelled, or already paid.
		if b.Status == enums.BookingStatusPendingPayment {
			// The sweeper has not run yet: expire it here, exactly as it would.
			if err := expireLockedBooking(ctx, u.seats, u.bookings, b.HoldID, b.ID); err != nil {
				return "", err
			}
		}
		u.log.Info("payment arrived for a booking that is no longer payable; refund required",
			zap.String("payment", lp.PublicID), zap.String("booking", b.PublicID),
			zap.String("bookingStatus", string(b.StatusAt(now))))
		return u.refund(ctx, lp, now)
	}

	locked, err := u.seats.LockByHold(ctx, b.HoldID)
	if err != nil {
		return "", err
	}
	_, items, err := u.bookings.Details(ctx, b.ID)
	if err != nil {
		return "", err
	}
	// Checked under the seat lock, like CreateBooking.
	open, err := u.allLegsScheduled(ctx, items)
	if err != nil {
		return "", err
	}
	if !open {
		cancelled, err := u.anyLegCancelled(ctx, items)
		if err != nil {
			return "", err
		}
		if cancelled {
			// The trip cancel marked the trip and has not reached this
			// booking yet; its pass cancels the booking and frees the seats.
			return u.refundTripCancelled(ctx, lp, b, now)
		}
		// The customer is not told why yet (feature 21/23): log it loudly.
		u.log.Warn("payment arrived for a trip not scheduled; refund required",
			zap.String("payment", lp.PublicID), zap.String("booking", b.PublicID))
		return u.refund(ctx, lp, now)
	}
	if !heldForItems(locked, items, now) {
		// The current code cannot reach this; settle safely instead of rolling
		// back a callback the worker would retry forever.
		u.log.Error("booking's seats are no longer held by its hold; refund required",
			zap.String("payment", lp.PublicID), zap.String("booking", b.PublicID),
			zap.Int("lockedSeats", len(locked)), zap.Int("items", len(items)))
		return u.refund(ctx, lp, now)
	}

	if _, err := u.seats.BookByHold(ctx, b.HoldID); err != nil {
		return "", err
	}
	if err := u.bookings.Confirm(ctx, b.ID, now); err != nil {
		return "", err
	}
	if err := u.payments.Resolve(ctx, lp.ID, enums.PaymentStatusSucceeded, now); err != nil {
		return "", err
	}
	tickets := make([]models.Ticket, len(items))
	for i, it := range items {
		tickets[i] = models.Ticket{
			PublicID: id.New(), BookingID: b.ID, BookingItemID: it.ID, Status: enums.TicketStatusValid,
		}
	}
	if err := u.tickets.CreateMany(ctx, tickets); err != nil {
		return "", err
	}
	return string(enums.PaymentStatusSucceeded), nil
}

func (u *paymentUsecase) refund(ctx context.Context, p *models.Payment, now time.Time) (string, error) {
	if err := u.payments.Resolve(ctx, p.ID, enums.PaymentStatusRefundRequired, now); err != nil {
		return "", err
	}
	return string(enums.PaymentStatusRefundRequired), nil
}

// refundTripCancelled ends a success on a booking whose trip the operator
// cancelled: refunded at once (simulated), not refund_required.
func (u *paymentUsecase) refundTripCancelled(ctx context.Context, p *models.Payment, b *models.Booking, now time.Time) (string, error) {
	u.log.Info("payment arrived for a booking whose trip was cancelled; refunded",
		zap.String("payment", p.PublicID), zap.String("booking", b.PublicID))
	if err := u.payments.Resolve(ctx, p.ID, enums.PaymentStatusRefunded, now); err != nil {
		return "", err
	}
	return string(enums.PaymentStatusRefunded), nil
}

// anyLegCancelled reports whether any trip of the items is cancelled.
func (u *paymentUsecase) anyLegCancelled(ctx context.Context, items []models.BookingItem) (bool, error) {
	checked := map[uint]struct{}{}
	for _, it := range items {
		if _, ok := checked[it.TripID]; ok {
			continue
		}
		checked[it.TripID] = struct{}{}
		cancelled, err := u.trips.IsCancelled(ctx, it.TripID)
		if err != nil || cancelled {
			return cancelled, err
		}
	}
	return false, nil
}

// allLegsScheduled reports whether every trip of the items is still scheduled.
func (u *paymentUsecase) allLegsScheduled(ctx context.Context, items []models.BookingItem) (bool, error) {
	checked := map[uint]struct{}{}
	for _, it := range items {
		if _, ok := checked[it.TripID]; ok {
			continue
		}
		checked[it.TripID] = struct{}{}
		open, err := u.trips.IsStillScheduled(ctx, it.TripID)
		if err != nil || !open {
			return false, err
		}
	}
	return true, nil
}

// heldForItems reports whether the hold's locked seats are exactly the
// items' seats and every one is still held at now (held_until > now).
func heldForItems(locked []models.TripSeat, items []models.BookingItem, now time.Time) bool {
	if len(locked) != len(items) {
		return false
	}
	want := make(map[uint]struct{}, len(items))
	for _, it := range items {
		want[it.TripSeatID] = struct{}{}
	}
	for _, s := range locked {
		if _, ok := want[s.ID]; !ok || s.StateAt(now) != enums.SeatStateHeld {
			return false
		}
	}
	return true
}

func sameReason(a, b *enums.PaymentFailureReason) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// ignoreNotFound maps a deleted row to CallbackIgnored.
func ignoreNotFound(err error) (string, error) {
	if errors.Is(err, repository.ErrNotFound) {
		return CallbackIgnored, nil
	}
	return "", err
}

func (u *paymentUsecase) ClaimDueCallbacks(ctx context.Context) ([]CallbackJob, error) {
	rows, err := u.payments.ClaimDueCallbacks(ctx, u.now(), CallbackLease, CallbackMaxAttempts, CallbackBatch)
	if err != nil {
		return nil, err
	}
	jobs := make([]CallbackJob, 0, len(rows))
	for _, p := range rows {
		jobs = append(jobs, CallbackJob{
			PaymentID: p.ID, Attempt: p.CallbackAttempts, Duplicate: p.DuplicateCallback,
			Body: PaymentCallback{PaymentID: p.PublicID, Outcome: p.Outcome, FailureReason: p.FailureReason},
		})
	}
	return jobs, nil
}

func (u *paymentUsecase) MarkCallbackDelivered(ctx context.Context, paymentID uint) error {
	return u.payments.MarkCallbackDelivered(ctx, paymentID, u.now())
}
