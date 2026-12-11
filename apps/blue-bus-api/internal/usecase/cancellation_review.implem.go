package usecase

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// cancellationReviewUsecase shares the booking usecase's repositories, its
// booking view and its cancellation steps.
type cancellationReviewUsecase struct {
	b *bookingUsecase
}

// List counts, pages and decorates one tab in one read-only snapshot,
// judging every shown status against a single now.
func (u *cancellationReviewUsecase) List(ctx context.Context, in CancellationQueueInput) (*CancellationQueueResult, error) {
	res := &CancellationQueueResult{Items: []CancellationQueueItem{}, Page: in.Page, PerPage: in.PerPage}
	err := u.b.tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.b.now()
		res.ServerTime = now
		total, err := u.b.cancellationRequests.CountQueue(ctx, in.Tab, now)
		if err != nil {
			return apperror.Internal(err)
		}
		res.Total = total
		if in.Tab == enums.CancellationQueueTabPending {
			res.PendingCount = total
		} else if res.PendingCount, err = u.b.cancellationRequests.CountQueue(ctx, enums.CancellationQueueTabPending, now); err != nil {
			return apperror.Internal(err)
		}
		rows, err := u.b.cancellationRequests.ListQueue(ctx, in.Tab, now, in.PerPage, (in.Page-1)*in.PerPage)
		if err != nil {
			return apperror.Internal(err)
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]uint, len(rows))
		for i := range rows {
			ids[i] = rows[i].BookingID
		}
		legRows, err := u.b.bookings.ListLegs(ctx, ids)
		if err != nil {
			return apperror.Internal(err)
		}
		firstLeg := make(map[uint]BookingListLegView, len(rows))
		for _, l := range legRows {
			if l.LegIndex == 0 {
				firstLeg[l.BookingID] = bookingListLegView(l)
			}
		}
		for i := range rows {
			r := &rows[i]
			res.Items = append(res.Items, CancellationQueueItem{
				Request:         cancellationRequestView(&r.CancellationRequest, r.FirstDepartureAt, now),
				BookingPublicID: r.BookingPublicID, Reference: r.BookingReference,
				CustomerName: r.CustomerName, CustomerEmail: r.CustomerEmail,
				PassengerCount: r.PassengerCount,
				FirstLeg:       firstLeg[r.BookingID], Total: r.BookingTotal,
				PreviousRequests: r.PreviousRequests, DecidedByName: r.DecidedByName,
				CancellationReason: r.BookingCancellationReason,
			})
		}
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return res, nil
}

func (u *cancellationReviewUsecase) Count(ctx context.Context) (int64, error) {
	n, err := u.b.cancellationRequests.CountQueue(ctx, enums.CancellationQueueTabPending, u.b.now())
	if err != nil {
		return 0, apperror.Internal(err)
	}
	return n, nil
}

// Get reads the request, its booking and the customer in one snapshot.
func (u *cancellationReviewUsecase) Get(ctx context.Context, requestPublicID string) (*CancellationReviewView, error) {
	var view *CancellationReviewView
	err := u.b.tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.b.now()
		r, err := u.request(ctx, requestPublicID)
		if err != nil {
			return err
		}
		b, err := u.b.bookings.FindByID(ctx, r.BookingID)
		if err != nil {
			return apperror.Internal(err)
		}
		view, err = u.review(ctx, r, b, now)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return view, nil
}

// Approve runs one transaction in the seat lock order: the customer's users
// row, the hold of the booking's order, the order row, the booking row, the
// request row, then (in cancelConfirmedLocked) the order's succeeded payment
// and the booking's trip_seats rows. now is read after the row locks, so an
// approval that waited behind a withdrawal sees it. Only this booking is
// cancelled and refunded (its total); the order's other booking stays as it
// is, and the request and its lapse are judged against this booking's own
// departure.
func (u *cancellationReviewUsecase) Approve(ctx context.Context, adminID uint, requestPublicID string) (*CancellationReviewView, error) {
	var view *CancellationReviewView
	err := u.b.writeTx(ctx, func(ctx context.Context) error {
		r, b, now, err := u.lockRequest(ctx, requestPublicID, true)
		if err != nil {
			return err
		}
		f, err := u.b.bookings.CancellationFacts(ctx, b.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		switch {
		case r.ShownStatus(f.FirstDeparture, now) != enums.CancellationRequestStatusPending,
			b.StatusAt(now) != enums.BookingStatusConfirmed:
			return apperror.ErrCancellationRequestNotPending
		case f.AnyTicketUsed:
			return cancellationNotAllowed("booking", enums.CancellationBlockCheckedIn)
		case f.AnyTripDeparted:
			return cancellationNotAllowed("booking", enums.CancellationBlockDeparted)
		}
		if err := u.b.cancelConfirmedLocked(ctx, b, now, enums.CancellationReasonRequestApproved, adminID); err != nil {
			return err
		}
		if err := u.b.cancellationRequests.Decide(ctx, r.ID, enums.CancellationRequestStatusApproved, &adminID, nil, now); err != nil {
			return apperror.Internal(err)
		}
		view, err = u.reload(ctx, r.ID, b.ID, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return view, nil
}

// Reject validates the note before any lock, then takes the same locks as
// Approve up to the request row, without the hold (it frees no seat).
func (u *cancellationReviewUsecase) Reject(ctx context.Context, adminID uint, requestPublicID, note string) (*CancellationReviewView, error) {
	note = strings.TrimSpace(note)
	switch {
	case note == "":
		return nil, apperror.Validation(apperror.Required("note"))
	case utf8.RuneCountInString(note) > cancellationNoteMaxRunes:
		return nil, apperror.Validation(apperror.TooLong("note", cancellationNoteMaxRunes))
	}

	var view *CancellationReviewView
	err := u.b.writeTx(ctx, func(ctx context.Context) error {
		r, b, now, err := u.lockRequest(ctx, requestPublicID, false)
		if err != nil {
			return err
		}
		f, err := u.b.bookings.CancellationFacts(ctx, b.ID)
		if err != nil {
			return apperror.Internal(err)
		}
		if r.ShownStatus(f.FirstDeparture, now) != enums.CancellationRequestStatusPending {
			return apperror.ErrCancellationRequestNotPending
		}
		if err := u.b.cancellationRequests.Decide(ctx, r.ID, enums.CancellationRequestStatusRejected, &adminID, &note, now); err != nil {
			return apperror.Internal(err)
		}
		view, err = u.reload(ctx, r.ID, b.ID, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return view, nil
}

// request finds a request by public ID without a lock.
func (u *cancellationReviewUsecase) request(ctx context.Context, publicID string) (*models.CancellationRequest, error) {
	r, err := u.b.cancellationRequests.FindByPublicID(ctx, publicID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, apperror.ErrCancellationRequestNotFound
	case err != nil:
		return nil, apperror.Internal(err)
	}
	return r, nil
}

// lockRequest resolves the request and its booking without a lock (only
// their immutable ids are trusted), then locks the customer's users row,
// (holdToo) the hold of the booking's order, the order row, the booking row
// and the request row, and reads now.
func (u *cancellationReviewUsecase) lockRequest(ctx context.Context, publicID string, holdToo bool) (*models.CancellationRequest, *models.Booking, time.Time, error) {
	ref, err := u.request(ctx, publicID)
	if err != nil {
		return nil, nil, time.Time{}, err
	}
	bref, err := u.b.bookings.FindByID(ctx, ref.BookingID)
	if err != nil {
		return nil, nil, time.Time{}, apperror.Internal(err)
	}
	b, err := u.b.lockUserAndBooking(ctx, bref, holdToo)
	if err != nil {
		if errors.Is(err, apperror.ErrUnauthorized) {
			// The users row is the customer's, not the caller's.
			err = apperror.ErrCancellationRequestNotFound
		}
		return nil, nil, time.Time{}, err
	}
	r, err := u.b.cancellationRequests.FindByIDForUpdate(ctx, ref.ID)
	if err != nil {
		return nil, nil, time.Time{}, apperror.Internal(err)
	}
	return r, b, u.b.now(), nil
}

// reload reads the decided request and its booking back inside the write
// transaction (the request row is already locked by it) and builds the
// review at now.
func (u *cancellationReviewUsecase) reload(ctx context.Context, requestID, bookingID uint, now time.Time) (*CancellationReviewView, error) {
	r, err := u.b.cancellationRequests.FindByIDForUpdate(ctx, requestID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	b, err := u.b.bookings.FindByID(ctx, bookingID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return u.review(ctx, r, b, now)
}

// review builds the review of r on its booking b at now.
func (u *cancellationReviewUsecase) review(ctx context.Context, r *models.CancellationRequest, b *models.Booking,
	now time.Time) (*CancellationReviewView, error) {
	bv, err := u.b.view(ctx, b, now)
	if err != nil {
		return nil, err
	}
	f, err := u.b.bookings.CancellationFacts(ctx, b.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	customer, err := u.b.users.FindByID(ctx, b.UserID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	h, err := u.b.cancellationRequests.CustomerHistory(ctx, r, now)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	decidedBy, err := u.decidedByName(ctx, r)
	if err != nil {
		return nil, err
	}
	return &CancellationReviewView{
		Request:       cancellationRequestView(r, f.FirstDeparture, now),
		DecidedByName: decidedBy,
		Booking:       bv,
		Customer: CancellationCustomerView{
			Name: customer.Name, Email: customer.Email, MemberSince: customer.CreatedAt,
			PaidBookings: h.PaidBookings, Previous: h.Previous,
		},
	}, nil
}

// decidedByName is the name of the user in r.decided_by, as ListQueue's
// LEFT JOIN on users reads it: set only by an Admin's approve or reject, nil
// for pending, withdrawn and lapsed requests (and a deleted Admin, whose
// decided_by the foreign key sets to NULL).
func (u *cancellationReviewUsecase) decidedByName(ctx context.Context, r *models.CancellationRequest) (*string, error) {
	if r.DecidedBy == nil {
		return nil, nil
	}
	admin, err := u.b.users.FindByID(ctx, *r.DecidedBy)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, nil
	case err != nil:
		return nil, apperror.Internal(err)
	}
	return &admin.Name, nil
}

// keepAppError keeps AppErrors as they are and wraps anything else.
func keepAppError(err error) error {
	var ae *apperror.AppError
	if errors.As(err, &ae) {
		return err
	}
	return apperror.Internal(err)
}
