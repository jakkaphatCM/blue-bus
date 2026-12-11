package enums

// AdminCancelBlock is why an Admin may not cancel a booking. The values are in
// the order the checks run (see usecase.AdminCancelEligibility).
type AdminCancelBlock string

const (
	AdminCancelBlockNotConfirmed  AdminCancelBlock = "not_confirmed"
	AdminCancelBlockTripCancelled AdminCancelBlock = "trip_cancelled"
	AdminCancelBlockDeparted      AdminCancelBlock = "departed"
	AdminCancelBlockCheckedIn     AdminCancelBlock = "checked_in"
)

func (b AdminCancelBlock) Valid() bool {
	switch b {
	case AdminCancelBlockNotConfirmed, AdminCancelBlockTripCancelled,
		AdminCancelBlockDeparted, AdminCancelBlockCheckedIn:
		return true
	}
	return false
}

// TimelineEventKind is one kind of event on a booking's admin timeline. The
// declaration order is the tie-break order for equal timestamps
// (usecase timelineKindOrder, pinned by TestTimelineKindOrder_Complete, which
// reads the constants below as string literals of this type).
type TimelineEventKind string

const (
	TimelineEventCreated          TimelineEventKind = "created"
	TimelineEventPaymentSubmitted TimelineEventKind = "payment_submitted"
	TimelineEventPaymentResult    TimelineEventKind = "payment_result"
	TimelineEventConfirmed        TimelineEventKind = "confirmed"
	TimelineEventRequestCreated   TimelineEventKind = "request_created"
	TimelineEventRequestWithdrawn TimelineEventKind = "request_withdrawn"
	TimelineEventRequestApproved  TimelineEventKind = "request_approved"
	TimelineEventRequestRejected  TimelineEventKind = "request_rejected"
	TimelineEventRequestLapsed    TimelineEventKind = "request_lapsed"
	TimelineEventCheckedIn        TimelineEventKind = "checked_in"
	TimelineEventCancelled        TimelineEventKind = "cancelled"
	TimelineEventRefunded         TimelineEventKind = "refunded"
	TimelineEventExpired          TimelineEventKind = "expired"
)

func (k TimelineEventKind) Valid() bool {
	switch k {
	case TimelineEventCreated, TimelineEventPaymentSubmitted, TimelineEventPaymentResult,
		TimelineEventConfirmed, TimelineEventRequestCreated, TimelineEventRequestWithdrawn,
		TimelineEventRequestApproved, TimelineEventRequestRejected, TimelineEventRequestLapsed,
		TimelineEventCheckedIn, TimelineEventCancelled, TimelineEventRefunded, TimelineEventExpired:
		return true
	}
	return false
}

// TimelineActorKind says who is behind a timeline event: a named person, the
// system, or a person the rows cannot name (a legacy cancel, a deleted user).
type TimelineActorKind string

const (
	TimelineActorPerson  TimelineActorKind = "person"
	TimelineActorSystem  TimelineActorKind = "system"
	TimelineActorUnknown TimelineActorKind = "unknown"
)

func (k TimelineActorKind) Valid() bool {
	return k == TimelineActorPerson || k == TimelineActorSystem || k == TimelineActorUnknown
}
