package usecase

import (
	"context"
	"errors"
	"time"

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
			open, err := u.trips.IsOpenForBooking(ctx, it.TripID)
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
