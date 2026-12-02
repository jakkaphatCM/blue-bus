package enums

import "testing"

func TestSeatEnums_Valid(t *testing.T) {
	for _, s := range []HoldStatus{HoldStatusActive, HoldStatusReleased, HoldStatusExpired, HoldStatusConverted} {
		if !s.Valid() {
			t.Fatalf("HoldStatus %q must be valid", s)
		}
	}
	for _, s := range []SeatStatus{SeatStatusAvailable, SeatStatusBlocked, SeatStatusBooked} {
		if !s.Valid() {
			t.Fatalf("SeatStatus %q must be valid", s)
		}
	}
	for _, s := range []SeatState{SeatStateAvailable, SeatStateHeld, SeatStateBooked, SeatStateBlocked} {
		if !s.Valid() {
			t.Fatalf("SeatState %q must be valid", s)
		}
	}
}

func TestSeatEnums_Invalid(t *testing.T) {
	if HoldStatus("").Valid() || HoldStatus("cancelled").Valid() {
		t.Fatal("unknown HoldStatus must be invalid")
	}
	if SeatStatus("").Valid() || SeatStatus("held").Valid() {
		t.Fatal("held is derived, not a stored SeatStatus")
	}
	if SeatState("").Valid() || SeatState("sold").Valid() {
		t.Fatal("unknown SeatState must be invalid")
	}
}
