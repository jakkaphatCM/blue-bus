package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// cancellationNoteMaxRunes caps a cancellation note, counted in runes like the
// database's char_length.
const cancellationNoteMaxRunes = 500

// RequestCancellationInput asks to cancel a confirmed booking. Note is free
// text: trimmed, empty means none, and never logged.
type RequestCancellationInput struct {
	UserID          uint
	BookingPublicID string
	Reason          enums.CancellationRequestReason
	Note            string
}

// ValidateCancellationRequest normalizes the reason and note and reports every
// field problem at once. The note comes back nil when blank.
func ValidateCancellationRequest(in RequestCancellationInput) (RequestCancellationInput, *string, []apperror.FieldError) {
	var fields []apperror.FieldError
	out := in
	out.Reason = enums.CancellationRequestReason(strings.TrimSpace(string(in.Reason)))
	out.Note = strings.TrimSpace(in.Note)

	switch {
	case out.Reason == "":
		fields = append(fields, apperror.Required("reason"))
	case !out.Reason.Valid():
		fields = append(fields, apperror.InvalidValue("reason"))
	}
	switch {
	case out.Note == "" && out.Reason == enums.CancellationRequestReasonOther:
		fields = append(fields, apperror.Required("note"))
	case utf8.RuneCountInString(out.Note) > cancellationNoteMaxRunes:
		fields = append(fields, apperror.TooLong("note", cancellationNoteMaxRunes))
	}
	if out.Note == "" {
		return out, nil, fields
	}
	return out, &out.Note, fields
}

// cancellationNotAllowed is CANCELLATION_NOT_ALLOWED naming the block.
func cancellationNotAllowed(reason enums.CancellationBlock) *apperror.AppError {
	e := *apperror.ErrCancellationNotAllowed
	e.Fields = []apperror.FieldError{apperror.CancellationBlocked(string(reason))}
	return &e
}

// ownedBooking resolves the caller's booking without a lock; only its
// immutable columns (id, user_id, hold_id) may be trusted before the locks.
// Another user's booking is ErrBookingNotFound.
func (u *bookingUsecase) ownedBooking(ctx context.Context, userID uint, publicID string) (*models.Booking, error) {
	b, err := u.bookings.FindOwnedByPublicID(ctx, publicID, userID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, apperror.ErrBookingNotFound
	case err != nil:
		return nil, apperror.Internal(err)
	}
	return b, nil
}

// lockUserAndBooking takes the users row lock then the booking row lock.
// holdToo also locks the booking's hold in between (seat lock order).
func (u *bookingUsecase) lockUserAndBooking(ctx context.Context, b *models.Booking, holdToo bool) (*models.Booking, error) {
	if _, err := u.users.FindByIDForUpdate(ctx, b.UserID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.ErrUnauthorized
		}
		return nil, apperror.Internal(err)
	}
	if holdToo {
		if _, err := u.holds.FindByIDForUpdate(ctx, b.HoldID); err != nil {
			return nil, apperror.Internal(err)
		}
	}
	locked, err := u.bookings.FindByIDForUpdate(ctx, b.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return locked, nil
}

// lockedEligibility rebuilds the facts under the caller's locks and judges
// them at now.
func (u *bookingUsecase) lockedEligibility(ctx context.Context, b *models.Booking, now time.Time) (CancellationEligibility, error) {
	payments, err := u.payments.ListByOrder(ctx, b.OrderID)
	if err != nil {
		return CancellationEligibility{}, apperror.Internal(err)
	}
	facts, _, err := u.cancellationFacts(ctx, b, payments, now)
	if err != nil {
		return CancellationEligibility{}, err
	}
	return cancellationEligibility(facts, now), nil
}

// writeTx runs fn in one transaction and keeps AppErrors as they are.
func (u *bookingUsecase) writeTx(ctx context.Context, fn func(ctx context.Context) error) error {
	err := u.tx.InTx(ctx, fn)
	if err != nil {
		var ae *apperror.AppError
		if errors.As(err, &ae) {
			return err
		}
		return apperror.Internal(err)
	}
	return nil
}

// CancelBooking cancels the caller's unpaid booking in the seat lock order:
// the users row, the hold row, the booking row, then the hold's trip_seats
// rows. The hold stays converted, as on expiry. A booking the customer
// already cancelled answers its view again.
func (u *bookingUsecase) CancelBooking(ctx context.Context, userID uint, publicID string) (*BookingView, error) {
	var view *BookingView
	err := u.writeTx(ctx, func(ctx context.Context) error {
		ref, err := u.ownedBooking(ctx, userID, publicID)
		if err != nil {
			return err
		}
		b, err := u.lockUserAndBooking(ctx, ref, true)
		if err != nil {
			return err
		}
		now := u.now()
		if b.Status == enums.BookingStatusCancelled && b.CancellationReason != nil &&
			*b.CancellationReason == enums.CancellationReasonCustomer {
			view, err = u.view(ctx, b, now)
			return err
		}
		if b.StatusAt(now) == enums.BookingStatusConfirmed {
			return apperror.ErrCancellationRequiresRequest
		}
		e, err := u.lockedEligibility(ctx, b, now)
		if err != nil {
			return err
		}
		if e.Kind != enums.CancellationKindCancel || !e.Allowed {
			return cancellationNotAllowed(e.Reason)
		}

		if _, err := u.seats.LockByHold(ctx, b.HoldID); err != nil {
			return apperror.Internal(err)
		}
		if _, err := u.seats.ReleaseByHold(ctx, b.HoldID); err != nil {
			return apperror.Internal(err)
		}
		if err := u.bookings.MarkCancelled(ctx, b.ID, enums.CancellationReasonCustomer, now); err != nil {
			return apperror.Internal(err)
		}
		if b, err = u.bookings.FindByID(ctx, b.ID); err != nil {
			return apperror.Internal(err)
		}
		view, err = u.view(ctx, b, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return view, nil
}

// RequestCancellation files a pending cancellation request for the caller's
// confirmed booking, under the users row then the booking row lock: every
// writer of a booking's requests takes the booking lock first, so two
// submits serialize and the later one finds the first pending.
func (u *bookingUsecase) RequestCancellation(ctx context.Context, in RequestCancellationInput) (*BookingView, error) {
	in, note, fields := ValidateCancellationRequest(in)
	if len(fields) > 0 {
		return nil, apperror.Validation(fields...)
	}

	var view *BookingView
	err := u.writeTx(ctx, func(ctx context.Context) error {
		ref, err := u.ownedBooking(ctx, in.UserID, in.BookingPublicID)
		if err != nil {
			return err
		}
		b, err := u.lockUserAndBooking(ctx, ref, false)
		if err != nil {
			return err
		}
		now := u.now()
		e, err := u.lockedEligibility(ctx, b, now)
		if err != nil {
			return err
		}
		switch {
		case e.Reason == enums.CancellationBlockRequestPending:
			return apperror.ErrCancellationRequestExists
		case e.Kind != enums.CancellationKindRequest:
			return cancellationNotAllowed(enums.CancellationBlockNotCancellable)
		case !e.Allowed:
			return cancellationNotAllowed(e.Reason)
		}

		r := &models.CancellationRequest{
			PublicID: id.New(), BookingID: b.ID, UserID: b.UserID,
			Reason: in.Reason, Note: note, Status: enums.CancellationRequestStatusPending,
			CreatedAt: now, UpdatedAt: now,
		}
		if err := u.cancellationRequests.Create(ctx, r); err != nil {
			if errors.Is(err, repository.ErrCancellationRequestExists) {
				return apperror.ErrCancellationRequestExists
			}
			return apperror.Internal(err)
		}
		view, err = u.view(ctx, b, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return view, nil
}

// WithdrawCancellationRequest withdraws the caller's pending request, locking
// the users row, the booking row, then the request row. It works until the
// first departure, also past the request cutoff (C12); a request that lapsed,
// was decided, or does not exist is CANCELLATION_REQUEST_NOT_PENDING.
func (u *bookingUsecase) WithdrawCancellationRequest(ctx context.Context, userID uint, publicID string) (*BookingView, error) {
	var view *BookingView
	err := u.writeTx(ctx, func(ctx context.Context) error {
		ref, err := u.ownedBooking(ctx, userID, publicID)
		if err != nil {
			return err
		}
		b, err := u.lockUserAndBooking(ctx, ref, false)
		if err != nil {
			return err
		}
		r, err := u.cancellationRequests.FindPendingByBookingForUpdate(ctx, b.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrCancellationRequestNotPending
		case err != nil:
			return apperror.Internal(err)
		}
		now := u.now()
		f, err := u.bookings.CancellationFacts(ctx, b.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		if r.ShownStatus(f.FirstDeparture, now) != enums.CancellationRequestStatusPending {
			return apperror.ErrCancellationRequestNotPending
		}
		if err := u.cancellationRequests.Decide(ctx, r.ID, enums.CancellationRequestStatusWithdrawn, nil, nil, now); err != nil {
			return apperror.Internal(err)
		}
		view, err = u.view(ctx, b, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return view, nil
}

// cancelConfirmedLocked does the seat, ticket, payment and booking part of
// cancelling a confirmed booking (an approved request, a cancelled trip). The
// caller holds, in one transaction, the customer's users row, the booking's
// hold row, the booking row and any request row, in that order, and has
// judged the booking at now. This step locks the succeeded payment (payments
// come before trip_seats), then the booking's trip_seats rows on every leg,
// frees the seats, cancels the tickets, refunds the payment in full and
// cancels the booking with reason.
func (u *bookingUsecase) cancelConfirmedLocked(ctx context.Context, b *models.Booking, now time.Time, reason enums.CancellationReason) error {
	p, err := u.payments.FindSucceededByBookingForUpdate(ctx, b.ID)
	if err != nil {
		return apperror.Internal(fmt.Errorf("succeeded payment of booking %d: %w", b.ID, err))
	}
	rows, err := u.seats.LockByBooking(ctx, b.ID)
	if err != nil {
		return apperror.Internal(err)
	}
	ids := make([]uint, len(rows))
	for i := range rows {
		ids[i] = rows[i].ID
	}
	if _, err := u.seats.ReleaseBooked(ctx, ids); err != nil {
		return apperror.Internal(err)
	}
	if _, err := u.tickets.CancelByBooking(ctx, b.ID); err != nil {
		return apperror.Internal(err)
	}
	if err := u.payments.MarkRefunded(ctx, p.ID, now); err != nil {
		return apperror.Internal(err)
	}
	if err := u.bookings.MarkCancelled(ctx, b.ID, reason, now); err != nil {
		return apperror.Internal(err)
	}
	return nil
}
