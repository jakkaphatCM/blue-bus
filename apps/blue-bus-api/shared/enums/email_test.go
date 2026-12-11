package enums

import "testing"

func TestEmailKind_Valid(t *testing.T) {
	for _, k := range []EmailKind{EmailKindTripCancelled, EmailKindTripTimeChanged, EmailKindBookingCancelledByAdmin} {
		if !k.Valid() {
			t.Errorf("EmailKind %q must be valid", k)
		}
	}
	for _, k := range []EmailKind{"", "x"} {
		if k.Valid() {
			t.Errorf("EmailKind %q must be invalid", k)
		}
	}
}
