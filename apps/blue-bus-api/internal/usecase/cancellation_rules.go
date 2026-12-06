package usecase

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// CancellationFacts is what the eligibility rules need to know about a
// booking, read under one `now`.
type CancellationFacts struct {
	Status             enums.BookingStatus // shown: StatusAt(now)
	FirstDeparture     time.Time
	AnyTripDeparted    bool
	AnyTicketUsed      bool
	HasPendingPayment  bool
	HasRejectedRequest bool
	PendingRequest     bool // stored pending and not lapsed at now
}

// CancellationEligibility is the verdict for a booking at one moment.
type CancellationEligibility struct {
	Kind            enums.CancellationKind // "" when not_cancellable
	Allowed         bool
	Reason          enums.CancellationBlock // "" when allowed
	Deadline        *time.Time              // requestDeadline while a request can still be sent
	RequestDeadline time.Time               // always FirstDeparture - CancellationRequestCutoff
}

// cancellationEligibility is the only definition of who may cancel or ask to
// cancel a booking. The write paths re-run it under lock.
func cancellationEligibility(f CancellationFacts, now time.Time) CancellationEligibility {
	e := CancellationEligibility{RequestDeadline: f.FirstDeparture.Add(-repository.CancellationRequestCutoff)}
	block := func(kind enums.CancellationKind, r enums.CancellationBlock) CancellationEligibility {
		e.Kind, e.Reason = kind, r
		return e
	}
	switch f.Status {
	case enums.BookingStatusPendingPayment:
		if f.HasPendingPayment {
			return block(enums.CancellationKindCancel, enums.CancellationBlockPaymentInProgress)
		}
		e.Kind, e.Allowed = enums.CancellationKindCancel, true
		return e
	case enums.BookingStatusConfirmed:
		switch {
		case f.AnyTicketUsed:
			return block(enums.CancellationKindRequest, enums.CancellationBlockCheckedIn)
		case f.AnyTripDeparted || !now.Before(f.FirstDeparture):
			return block(enums.CancellationKindRequest, enums.CancellationBlockDeparted)
		case f.HasRejectedRequest:
			return block(enums.CancellationKindRequest, enums.CancellationBlockRequestRejected)
		case f.PendingRequest:
			return block(enums.CancellationKindRequest, enums.CancellationBlockRequestPending)
		case !now.Before(e.RequestDeadline):
			return block(enums.CancellationKindRequest, enums.CancellationBlockPastCutoff)
		}
		d := e.RequestDeadline
		e.Kind, e.Allowed, e.Deadline = enums.CancellationKindRequest, true, &d
		return e
	}
	return block("", enums.CancellationBlockNotCancellable)
}
