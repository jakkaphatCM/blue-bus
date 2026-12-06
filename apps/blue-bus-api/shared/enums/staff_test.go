package enums

import "testing"

func TestStaffPreset_Valid(t *testing.T) {
	for _, p := range []StaffPreset{StaffPresetChecker, StaffPresetSupervisor} {
		if !p.Valid() {
			t.Errorf("%q should be valid", p)
		}
	}
	for _, p := range []StaffPreset{"", "admin"} {
		if p.Valid() {
			t.Errorf("%q should be invalid", p)
		}
	}
}

func TestStaffTripScope_Valid(t *testing.T) {
	for _, s := range []StaffTripScope{StaffTripScopeUpcoming, StaffTripScopePast} {
		if !s.Valid() {
			t.Errorf("%q should be valid", s)
		}
	}
	for _, s := range []StaffTripScope{"", "admin"} {
		if s.Valid() {
			t.Errorf("%q should be invalid", s)
		}
	}
}
