package enums

import "testing"

func TestCheckInMethod_Valid(t *testing.T) {
	for _, m := range []CheckInMethod{CheckInMethodQR, CheckInMethodManual} {
		if !m.Valid() {
			t.Errorf("%q should be valid", m)
		}
	}
	for _, m := range []CheckInMethod{"", "nfc", "QR"} {
		if m.Valid() {
			t.Errorf("%q should be invalid", m)
		}
	}
}
