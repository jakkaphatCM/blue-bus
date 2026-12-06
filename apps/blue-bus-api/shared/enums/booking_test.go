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
