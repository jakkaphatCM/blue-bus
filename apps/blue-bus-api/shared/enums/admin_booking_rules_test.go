package enums

import "testing"

func TestAdminBookingRuleEnums_Valid(t *testing.T) {
	for _, b := range []AdminCancelBlock{AdminCancelBlockNotConfirmed, AdminCancelBlockTripCancelled, AdminCancelBlockDeparted, AdminCancelBlockCheckedIn} {
		if !b.Valid() {
			t.Fatalf("%q must be valid", b)
		}
	}
	for _, k := range []TimelineEventKind{TimelineEventCreated, TimelineEventPaymentSubmitted, TimelineEventPaymentResult, TimelineEventConfirmed,
		TimelineEventRequestCreated, TimelineEventRequestWithdrawn, TimelineEventRequestApproved, TimelineEventRequestRejected,
		TimelineEventRequestLapsed, TimelineEventCheckedIn, TimelineEventCancelled, TimelineEventRefunded, TimelineEventExpired} {
		if !k.Valid() {
			t.Fatalf("%q must be valid", k)
		}
	}
	for _, k := range []TimelineActorKind{TimelineActorPerson, TimelineActorSystem, TimelineActorUnknown} {
		if !k.Valid() {
			t.Fatalf("%q must be valid", k)
		}
	}
	if AdminCancelBlock("").Valid() || TimelineEventKind("x").Valid() || TimelineActorKind("").Valid() {
		t.Fatal("unknown values must be invalid")
	}
}
