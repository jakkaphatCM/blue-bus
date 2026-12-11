package enums

import "testing"

func TestBookingStatusValid(t *testing.T) {
	for _, s := range []BookingStatus{BookingStatusPendingPayment, BookingStatusConfirmed, BookingStatusExpired, BookingStatusCancelled, BookingStatusCompleted} {
		if !s.Valid() {
			t.Fatalf("BookingStatus %q must be valid", s)
		}
	}
	for _, s := range []BookingStatus{"", "other"} {
		if s.Valid() {
			t.Fatalf("BookingStatus %q must be invalid", s)
		}
	}
}

func TestIDDocTypeValid(t *testing.T) {
	for _, s := range []IDDocType{IDDocNationalID, IDDocPassport} {
		if !s.Valid() {
			t.Fatalf("IDDocType %q must be valid", s)
		}
	}
	for _, s := range []IDDocType{"", "other"} {
		if s.Valid() {
			t.Fatalf("IDDocType %q must be invalid", s)
		}
	}
}

func TestBookingTab_Valid(t *testing.T) {
	for _, s := range []BookingTab{BookingTabUpcoming, BookingTabHistory} {
		if !s.Valid() {
			t.Fatalf("BookingTab %q must be valid", s)
		}
	}
	for _, s := range []BookingTab{"", "UPCOMING"} {
		if s.Valid() {
			t.Fatalf("BookingTab %q must be invalid", s)
		}
	}
}

func TestCancellationEnums_Valid(t *testing.T) {
	for _, v := range []CancellationReason{CancellationReasonCustomer, CancellationReasonReplaced, CancellationReasonRequestApproved, CancellationReasonAdmin, CancellationReasonTripCancelled} {
		if !v.Valid() {
			t.Errorf("CancellationReason %q must be valid", v)
		}
	}
	for _, v := range []CancellationRequestReason{CancellationRequestReasonChangeOfPlans, CancellationRequestReasonIllnessEmergency, CancellationRequestReasonWrongBooking, CancellationRequestReasonOther} {
		if !v.Valid() {
			t.Errorf("CancellationRequestReason %q must be valid", v)
		}
	}
	for _, v := range []CancellationRequestStatus{CancellationRequestStatusPending, CancellationRequestStatusApproved, CancellationRequestStatusRejected, CancellationRequestStatusWithdrawn, CancellationRequestStatusLapsed} {
		if !v.Valid() {
			t.Errorf("CancellationRequestStatus %q must be valid", v)
		}
		if got, want := v.ValidStored(), v != CancellationRequestStatusLapsed; got != want {
			t.Errorf("CancellationRequestStatus %q ValidStored = %v, want %v", v, got, want)
		}
	}
	if !CancellationKindRequest.Valid() {
		t.Errorf("CancellationKind %q must be valid", CancellationKindRequest)
	}
	for _, v := range []CancellationBlock{CancellationBlockPaymentInProgress, CancellationBlockCheckedIn, CancellationBlockDeparted, CancellationBlockRequestRejected, CancellationBlockRequestPending, CancellationBlockPastCutoff, CancellationBlockNotCancellable} {
		if !v.Valid() {
			t.Errorf("CancellationBlock %q must be valid", v)
		}
	}
	for _, bad := range []string{"", "other_value", "cancel"} {
		if CancellationReason(bad).Valid() || CancellationRequestReason(bad).Valid() ||
			CancellationRequestStatus(bad).Valid() || CancellationRequestStatus(bad).ValidStored() ||
			CancellationKind(bad).Valid() || CancellationBlock(bad).Valid() {
			t.Errorf("%q must be invalid for every cancellation enum", bad)
		}
	}
}

func TestCancellationQueueTab_Valid(t *testing.T) {
	for _, s := range []CancellationQueueTab{CancellationQueueTabPending, CancellationQueueTabDecided} {
		if !s.Valid() {
			t.Fatalf("CancellationQueueTab %q must be valid", s)
		}
	}
	for _, s := range []CancellationQueueTab{"", "lapsed", "PENDING"} {
		if s.Valid() {
			t.Fatalf("CancellationQueueTab %q must be invalid", s)
		}
	}
}

func TestAdminBookingStatus_Valid(t *testing.T) {
	for _, s := range []AdminBookingStatus{AdminBookingStatusPendingPayment, AdminBookingStatusConfirmed,
		AdminBookingStatusTravelled, AdminBookingStatusCancelled, AdminBookingStatusExpired} {
		if !s.Valid() {
			t.Fatalf("AdminBookingStatus %q must be valid", s)
		}
	}
	for _, s := range []AdminBookingStatus{"", "completed", "CONFIRMED"} {
		if s.Valid() {
			t.Fatalf("AdminBookingStatus %q must be invalid", s)
		}
	}
}
