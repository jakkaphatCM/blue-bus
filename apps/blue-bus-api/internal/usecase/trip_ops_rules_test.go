package usecase

import (
	"slices"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

func at(h, m int) time.Time { return time.Date(2026, 12, 10, h, m, 0, 0, clock.Bangkok) }

func TestAllowedSteps(t *testing.T) {
	const (
		sch  = enums.TripStatusScheduled
		dep  = enums.TripStatusDeparted
		done = enums.TripStatusCompleted
		canc = enums.TripStatusCancelled
	)
	for _, c := range []struct {
		name   string
		status enums.TripStatus
		now    time.Time
		want   []enums.TripStatus
	}{
		{"scheduled before the window", sch, at(7, 54), nil},
		{"scheduled at the window start", sch, at(7, 55), []enums.TripStatus{dep}},
		{"scheduled after departure", sch, at(9, 0), []enums.TripStatus{dep}},
		{"departed", dep, at(8, 30), []enums.TripStatus{done, sch}},
		{"completed", done, at(12, 0), []enums.TripStatus{dep}},
		{"cancelled", canc, at(8, 0), nil},
	} {
		got := AllowedSteps(c.status, at(8, 0), c.now)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
		if got == nil {
			t.Errorf("%s: want a non-nil empty slice", c.name)
		}
	}
}

func TestOverdue(t *testing.T) {
	for _, c := range []struct {
		name   string
		status enums.TripStatus
		now    time.Time
		want   bool
	}{
		{"exactly at departure", enums.TripStatusScheduled, at(8, 0), true},
		{"a minute before", enums.TripStatusScheduled, at(7, 59), false},
		{"departed trip", enums.TripStatusDeparted, at(9, 0), false},
		{"cancelled trip", enums.TripStatusCancelled, at(9, 0), false},
	} {
		if got := Overdue(c.status, at(8, 0), c.now); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestEditLocksFor(t *testing.T) {
	for _, c := range []struct {
		hasLive, hasBookings bool
		want                 EditLocks
	}{
		{true, true, EditLocks{Route: true, Bus: true, Price: true, DateMove: true}},
		{true, false, EditLocks{Route: true, Bus: true, Price: true, DateMove: true}},
		{false, true, EditLocks{Bus: true}},
		{false, false, EditLocks{}},
	} {
		if got := EditLocksFor(c.hasLive, c.hasBookings); got != c.want {
			t.Errorf("EditLocksFor(%v, %v) = %+v, want %+v", c.hasLive, c.hasBookings, got, c.want)
		}
	}
}

func TestDeleteBlock(t *testing.T) {
	for _, c := range []struct {
		generated, bookings, held bool
		reason                    string
		blocked                   bool
	}{
		{true, true, true, "generated", true},
		{false, true, true, "has_bookings", true},
		{false, false, true, "held", true},
		{false, false, false, "", false},
	} {
		reason, blocked := DeleteBlock(c.generated, c.bookings, c.held)
		if reason != c.reason || blocked != c.blocked {
			t.Errorf("DeleteBlock(%v,%v,%v) = %q,%v", c.generated, c.bookings, c.held, reason, blocked)
		}
	}
}

func TestCancellable(t *testing.T) {
	for st, want := range map[enums.TripStatus]bool{
		enums.TripStatusScheduled: true, enums.TripStatusDeparted: false,
		enums.TripStatusCompleted: false, enums.TripStatusCancelled: false,
	} {
		if got := Cancellable(st); got != want {
			t.Errorf("Cancellable(%s) = %v", st, got)
		}
	}
}

func TestSameServiceDay(t *testing.T) {
	if !SameServiceDay(at(0, 0), at(23, 59)) {
		t.Error("00:00 and 23:59 Bangkok are the same day")
	}
	// 23:30 and 00:30 Bangkok fall on one UTC date but two Bangkok days.
	if SameServiceDay(at(23, 30), at(23, 30).Add(time.Hour)) {
		t.Error("crossing Bangkok midnight changes the day")
	}
}

func TestClearsHoldDeadline(t *testing.T) {
	deadline := at(8, 10)
	for dep, want := range map[time.Time]bool{at(8, 14): false, at(8, 15): true, at(9, 0): true} {
		if got := ClearsHoldDeadline(dep, deadline); got != want {
			t.Errorf("ClearsHoldDeadline(%s) = %v", dep.Format("15:04"), got)
		}
	}
	if !ClearsHoldDeadline(at(8, 0), time.Time{}) {
		t.Error("no deadline means no limit")
	}
}

func TestLegsInOrder(t *testing.T) {
	for _, c := range []struct {
		outDep, outArr, retDep time.Time
		want                   bool
	}{
		{at(8, 0), at(10, 0), at(12, 0), true},
		{at(8, 0), at(10, 0), at(10, 0), true},   // return leaves as the outbound arrives
		{at(8, 0), at(10, 30), at(10, 0), false}, // outbound arrives after the return leaves
		{at(11, 0), at(13, 0), at(10, 0), false}, // outbound leaves after the return
	} {
		if got := LegsInOrder(c.outDep, c.outArr, c.retDep); got != c.want {
			t.Errorf("LegsInOrder(%s, %s, %s) = %v", c.outDep.Format("15:04"), c.outArr.Format("15:04"), c.retDep.Format("15:04"), got)
		}
	}
}
