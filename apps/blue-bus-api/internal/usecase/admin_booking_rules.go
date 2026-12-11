package usecase

import (
	"sort"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// AdminCancelFacts are the facts AdminCancelEligibility judges.
type AdminCancelFacts struct {
	Status       enums.BookingStatus // booking.StatusAt(now)
	TripStatus   enums.TripStatus
	DepartureAt  time.Time
	AnyCheckedIn bool
}

// AdminCancelEligibility is the only definition of when an Admin may cancel a
// booking. Checks run in the order of enums.AdminCancelBlock's values; the
// first that fails is the reason. A departure at or before now has departed.
func AdminCancelEligibility(f AdminCancelFacts, now time.Time) (bool, *enums.AdminCancelBlock) {
	block := func(b enums.AdminCancelBlock) (bool, *enums.AdminCancelBlock) { return false, &b }
	switch {
	case f.Status != enums.BookingStatusConfirmed:
		return block(enums.AdminCancelBlockNotConfirmed)
	case f.TripStatus == enums.TripStatusCancelled:
		return block(enums.AdminCancelBlockTripCancelled)
	case f.TripStatus != enums.TripStatusScheduled || !f.DepartureAt.After(now):
		return block(enums.AdminCancelBlockDeparted)
	case f.AnyCheckedIn:
		return block(enums.AdminCancelBlockCheckedIn)
	}
	return true, nil
}

// TimelineActor is who is behind a timeline event.
type TimelineActor struct {
	Kind enums.TimelineActorKind
	Name string
	Role enums.Role
}

// TimelineEvent is one entry of a booking's timeline. Data keys are camelCase
// and go to JSON as they are.
type TimelineEvent struct {
	Kind  enums.TimelineEventKind
	At    time.Time
	Actor TimelineActor
	Data  map[string]any
}

// TimelineCheckIn is one ticket's check-in with the names the timeline shows.
type TimelineCheckIn struct {
	At            time.Time
	Method        enums.CheckInMethod
	StaffName     string
	PassengerName string
	SeatNo        string
}

// TimelineInput is everything bookingTimeline reads.
type TimelineInput struct {
	Booking     models.Booking
	Order       models.Order
	Customer    models.User
	Attempts    []models.Payment
	Requests    []models.CancellationRequest
	Deciders    map[uint]models.User // by user ID: request deciders and cancelled_by
	CheckIns    []TimelineCheckIn
	TicketCount int
	Refund      *models.BookingRefund
	Departure   time.Time
	Others      []string // other bookings' references in the order
	Now         time.Time
}

var timelineKindOrder = map[enums.TimelineEventKind]int{
	enums.TimelineEventCreated: 0, enums.TimelineEventPaymentSubmitted: 1, enums.TimelineEventPaymentResult: 2,
	enums.TimelineEventConfirmed: 3, enums.TimelineEventRequestCreated: 4, enums.TimelineEventRequestWithdrawn: 5,
	enums.TimelineEventRequestApproved: 6, enums.TimelineEventRequestRejected: 7, enums.TimelineEventRequestLapsed: 8,
	enums.TimelineEventCheckedIn: 9, enums.TimelineEventCancelled: 10, enums.TimelineEventRefunded: 11,
	enums.TimelineEventExpired: 12,
}

// bookingTimeline is the only definition of a booking's timeline: sorted by
// time, equal times by the fixed kind order.
func bookingTimeline(in TimelineInput) []TimelineEvent {
	system := TimelineActor{Kind: enums.TimelineActorSystem}
	person := func(u models.User) TimelineActor {
		return TimelineActor{Kind: enums.TimelineActorPerson, Name: u.Name, Role: u.Role}
	}
	customer := person(in.Customer)
	byID := func(id *uint) TimelineActor {
		if id != nil {
			if u, ok := in.Deciders[*id]; ok {
				return person(u)
			}
		}
		return TimelineActor{Kind: enums.TimelineActorUnknown}
	}
	var evs []TimelineEvent
	add := func(k enums.TimelineEventKind, at time.Time, a TimelineActor, data map[string]any) {
		evs = append(evs, TimelineEvent{Kind: k, At: at, Actor: a, Data: data})
	}

	add(enums.TimelineEventCreated, in.Order.CreatedAt, customer, nil)

	for _, p := range in.Attempts {
		add(enums.TimelineEventPaymentSubmitted, p.CreatedAt, customer, nil)
		if p.Status == enums.PaymentStatusPending {
			continue
		}
		at := p.UpdatedAt
		if p.ResolvedAt != nil {
			at = *p.ResolvedAt
		}
		d := map[string]any{"status": p.Status, "late": p.LateCallback}
		if p.FailureReason != nil {
			d["failureReason"] = *p.FailureReason
		}
		if len(in.Others) > 0 {
			d["orderTotal"] = in.Order.Total.StringFixed(2)
			d["others"] = in.Others
		}
		add(enums.TimelineEventPaymentResult, at, system, d)
	}

	if in.Booking.ConfirmedAt != nil {
		add(enums.TimelineEventConfirmed, *in.Booking.ConfirmedAt, system, map[string]any{"tickets": in.TicketCount})
	}

	for _, r := range in.Requests {
		d := map[string]any{"reason": r.Reason}
		if r.Note != nil {
			d["note"] = *r.Note
		}
		add(enums.TimelineEventRequestCreated, r.CreatedAt, customer, d)
		if r.DecidedAt != nil {
			switch r.Status {
			case enums.CancellationRequestStatusWithdrawn:
				add(enums.TimelineEventRequestWithdrawn, *r.DecidedAt, customer, nil)
			case enums.CancellationRequestStatusApproved:
				add(enums.TimelineEventRequestApproved, *r.DecidedAt, byID(r.DecidedBy), decisionData(r))
			case enums.CancellationRequestStatusRejected:
				add(enums.TimelineEventRequestRejected, *r.DecidedAt, byID(r.DecidedBy), decisionData(r))
			}
		}
		if r.ShownStatus(in.Departure, in.Now) == enums.CancellationRequestStatusLapsed {
			add(enums.TimelineEventRequestLapsed, in.Departure, system, nil)
		}
	}

	for _, c := range in.CheckIns {
		add(enums.TimelineEventCheckedIn, c.At, TimelineActor{Kind: enums.TimelineActorPerson, Name: c.StaffName, Role: enums.RoleStaff},
			map[string]any{"seatNo": c.SeatNo, "passengerName": c.PassengerName, "method": c.Method})
	}

	if in.Booking.CancelledAt != nil {
		d := map[string]any{}
		if in.Booking.CancellationReason != nil {
			d["reason"] = *in.Booking.CancellationReason
			if *in.Booking.CancellationReason == enums.CancellationReasonAdmin && in.Booking.CancellationNote != nil {
				d["note"] = *in.Booking.CancellationNote
			}
		}
		add(enums.TimelineEventCancelled, *in.Booking.CancelledAt, byID(in.Booking.CancelledBy), d)
	}

	if in.Refund != nil {
		add(enums.TimelineEventRefunded, in.Refund.CreatedAt, system, map[string]any{"amount": in.Refund.Amount.StringFixed(2)})
	}

	if in.Booking.StatusAt(in.Now) == enums.BookingStatusExpired {
		add(enums.TimelineEventExpired, in.Booking.ExpiresAt, system, nil)
	}

	sort.SliceStable(evs, func(i, j int) bool {
		if !evs[i].At.Equal(evs[j].At) {
			return evs[i].At.Before(evs[j].At)
		}
		return timelineKindOrder[evs[i].Kind] < timelineKindOrder[evs[j].Kind]
	})
	return evs
}

// decisionData is the data of an approved or rejected request event.
func decisionData(r models.CancellationRequest) map[string]any {
	if r.DecisionNote == nil {
		return nil
	}
	return map[string]any{"decisionNote": *r.DecisionNote}
}
