package timetable_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/timetable"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

func mustWeekdays(t *testing.T, days ...int) timetable.Weekdays {
	t.Helper()
	w, err := timetable.FromISO(days)
	if err != nil {
		t.Fatalf("FromISO(%v): %v", days, err)
	}
	return w
}

func TestWeekdays_FromISO(t *testing.T) {
	w := mustWeekdays(t, 1, 7)
	if got := w.ISO(); !reflect.DeepEqual(got, []int{1, 7}) {
		t.Fatalf("ISO() = %v", got)
	}
	for _, bad := range [][]int{{}, {0}, {8}, {1, 1}} {
		if _, err := timetable.FromISO(bad); err == nil {
			t.Errorf("FromISO(%v) should fail", bad)
		}
	}
	if n := mustWeekdays(t, 1, 2, 3, 4, 5, 6, 7).Count(); n != 7 {
		t.Fatalf("Count = %d", n)
	}
}

func TestWeekdays_HasDate(t *testing.T) {
	sunday := time.Date(2026, 12, 6, 0, 0, 0, 0, clock.Bangkok)
	if !mustWeekdays(t, 7).HasDate(sunday) {
		t.Error("Sunday should be in [7]")
	}
	if mustWeekdays(t, 1).HasDate(sunday) {
		t.Error("Sunday should not be in [1]")
	}
}

func TestParseClock(t *testing.T) {
	for in, want := range map[string]int{"08:00": 480, "23:59:00": 1439, "00:00": 0} {
		got, err := timetable.ParseClock(in)
		if err != nil || got != want {
			t.Errorf("ParseClock(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"24:00", "8:00", "08:60", "", "08:00:60"} {
		if _, err := timetable.ParseClock(bad); err == nil {
			t.Errorf("ParseClock(%q) should fail", bad)
		}
	}
	if got := timetable.FormatClock(480); got != "08:00" {
		t.Errorf("FormatClock = %q", got)
	}
}

func everyDay(t *testing.T) timetable.Weekdays { return mustWeekdays(t, 1, 2, 3, 4, 5, 6, 7) }

func TestOccurrences_BangkokToday(t *testing.T) {
	now := time.Date(2026, 12, 6, 17, 30, 0, 0, time.UTC) // 2026-12-07 00:30 Bangkok
	s := timetable.Slot{DepartureMinute: 30, DurationMinutes: 60, Weekdays: everyDay(t)}
	got := timetable.Occurrences(s, now, 14)
	want := time.Date(2026, 12, 8, 0, 30, 0, 0, clock.Bangkok)
	if len(got) != 14 {
		t.Fatalf("len = %d, want 14", len(got))
	}
	if !got[0].DepartureAt.Equal(want) {
		t.Fatalf("first = %v, want %v", got[0].DepartureAt, want)
	}
}

func TestOccurrences_OvernightLastDay(t *testing.T) {
	now := time.Date(2026, 12, 6, 1, 0, 0, 0, clock.Bangkok)
	s := timetable.Slot{DepartureMinute: 21 * 60, DurationMinutes: 570, Weekdays: everyDay(t)}
	got := timetable.Occurrences(s, now, 14)
	last := got[len(got)-1]
	if want := time.Date(2026, 12, 20, 0, 0, 0, 0, clock.Bangkok); !last.ServiceDate.Equal(want) {
		t.Errorf("ServiceDate = %v, want %v", last.ServiceDate, want)
	}
	if want := time.Date(2026, 12, 21, 6, 30, 0, 0, clock.Bangkok); !last.ArrivalAt.Equal(want) {
		t.Errorf("ArrivalAt = %v, want %v", last.ArrivalAt, want)
	}
}

func TestOccurrences_WeekdaysOnly(t *testing.T) {
	now := time.Date(2026, 12, 6, 0, 0, 0, 0, clock.Bangkok) // Sunday
	s := timetable.Slot{DepartureMinute: 8 * 60, DurationMinutes: 60, Weekdays: mustWeekdays(t, 1, 2, 3, 4, 5)}
	if n := len(timetable.Occurrences(s, now, 13)); n != 10 {
		t.Fatalf("got %d, want 10", n)
	}
}

func TestOccurrenceOn(t *testing.T) {
	s := timetable.Slot{DepartureMinute: 480, DurationMinutes: 90, Weekdays: mustWeekdays(t, 7)}
	if _, ok := timetable.OccurrenceOn(s, time.Date(2026, 12, 7, 0, 0, 0, 0, clock.Bangkok)); ok {
		t.Error("Monday should not match")
	}
	o, ok := timetable.OccurrenceOn(s, time.Date(2026, 12, 6, 15, 0, 0, 0, clock.Bangkok))
	if !ok || !o.DepartureAt.Equal(time.Date(2026, 12, 6, 8, 0, 0, 0, clock.Bangkok)) ||
		!o.ArrivalAt.Equal(time.Date(2026, 12, 6, 9, 30, 0, 0, clock.Bangkok)) {
		t.Errorf("got %+v, %v", o, ok)
	}
}

func TestConflicts(t *testing.T) {
	all := everyDay(t)
	a := timetable.Slot{DepartureMinute: 8 * 60, DurationMinutes: 120, Weekdays: all}
	if !timetable.Conflicts(a, timetable.Slot{DepartureMinute: 9 * 60, DurationMinutes: 60, Weekdays: all}) {
		t.Error("overlap should conflict")
	}
	if timetable.Conflicts(a, timetable.Slot{DepartureMinute: 10 * 60, DurationMinutes: 60, Weekdays: all}) {
		t.Error("back-to-back should not conflict")
	}
	mon := timetable.Slot{DepartureMinute: 8 * 60, DurationMinutes: 120, Weekdays: mustWeekdays(t, 1)}
	tue := timetable.Slot{DepartureMinute: 8 * 60, DurationMinutes: 120, Weekdays: mustWeekdays(t, 2)}
	if timetable.Conflicts(mon, tue) {
		t.Error("different weekdays should not conflict")
	}
}

func TestConflicts_SundayWrap(t *testing.T) {
	sun := timetable.Slot{DepartureMinute: 21 * 60, DurationMinutes: 570, Weekdays: mustWeekdays(t, 7)}
	mon := timetable.Slot{DepartureMinute: 5 * 60, DurationMinutes: 60, Weekdays: mustWeekdays(t, 1)}
	if !timetable.Conflicts(sun, mon) || !timetable.Conflicts(mon, sun) {
		t.Error("Sunday night run should conflict with Monday 05:00")
	}
}
