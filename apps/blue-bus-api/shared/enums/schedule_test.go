package enums

import "testing"

func TestScheduleGapReason_Valid(t *testing.T) {
	for _, r := range []ScheduleGapReason{ScheduleGapBusBusy, ScheduleGapBusInactive, ScheduleGapRouteInactive, ScheduleGapPending} {
		if !r.Valid() {
			t.Errorf("%q should be valid", r)
		}
	}
	for _, r := range []ScheduleGapReason{"", "busy"} {
		if r.Valid() {
			t.Errorf("%q should be invalid", r)
		}
	}
}

func TestOutdatedReason_Valid(t *testing.T) {
	for _, r := range []OutdatedReason{OutdatedBus, OutdatedTime, OutdatedPrice, OutdatedWeekday, OutdatedInactive} {
		if !r.Valid() {
			t.Errorf("%q should be valid", r)
		}
	}
	for _, r := range []OutdatedReason{"", "route"} {
		if r.Valid() {
			t.Errorf("%q should be invalid", r)
		}
	}
}
