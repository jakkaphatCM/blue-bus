// Package timetable holds the pure maths of recurring trip slots: weekday
// masks, wall-clock minutes, occurrences on Bangkok dates and weekly
// conflicts. It has no database access.
package timetable

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

const (
	minutesPerDay  = 1440
	minutesPerWeek = 7 * minutesPerDay
)

// Weekdays is a bitmask of ISO weekdays: bit 0 = Monday ... bit 6 = Sunday.
// time.Weekday (Sunday = 0) never leaks into it.
type Weekdays uint8

// FromISO builds a mask from ISO weekday numbers (1 = Monday ... 7 = Sunday).
// It rejects an empty list, duplicates and values outside 1..7.
func FromISO(days []int) (Weekdays, error) {
	if len(days) == 0 {
		return 0, errors.New("timetable: no weekdays")
	}
	var w Weekdays
	for _, d := range days {
		if d < 1 || d > 7 {
			return 0, fmt.Errorf("timetable: weekday %d out of range", d)
		}
		bit := Weekdays(1) << (d - 1)
		if w&bit != 0 {
			return 0, fmt.Errorf("timetable: duplicate weekday %d", d)
		}
		w |= bit
	}
	return w, nil
}

// ISO returns the set weekdays in ascending ISO order.
func (w Weekdays) ISO() []int {
	out := make([]int, 0, 7)
	for d := 1; d <= 7; d++ {
		if w&(1<<(d-1)) != 0 {
			out = append(out, d)
		}
	}
	return out
}

// Count returns how many weekdays are set.
func (w Weekdays) Count() int { return len(w.ISO()) }

func (w Weekdays) has(iso int) bool { return w&(1<<(iso-1)) != 0 }

// HasDate reports whether d's weekday is set. d is a Bangkok date.
func (w Weekdays) HasDate(d time.Time) bool { return w.has(isoWeekday(d)) }

func isoWeekday(d time.Time) int {
	wd := int(d.In(clock.Bangkok).Weekday())
	if wd == 0 {
		return 7
	}
	return wd
}

// Slot is a weekly recurring departure: Bangkok wall-clock minute of day,
// duration, and the weekdays it runs.
type Slot struct {
	DepartureMinute int
	DurationMinutes int
	Weekdays        Weekdays
}

// ParseClock reads "HH:MM" or "HH:MM:SS" (seconds must be 00 to 59 and are
// dropped) into a minute of the day.
func ParseClock(s string) (int, error) {
	bad := fmt.Errorf("timetable: invalid time %q", s)
	if len(s) != 5 && len(s) != 8 {
		return 0, bad
	}
	if s[2] != ':' || (len(s) == 8 && s[5] != ':') {
		return 0, bad
	}
	part := func(from int) (int, bool) {
		a, b := s[from], s[from+1]
		if a < '0' || a > '9' || b < '0' || b > '9' {
			return 0, false
		}
		n, err := strconv.Atoi(s[from : from+2])
		return n, err == nil
	}
	h, ok1 := part(0)
	m, ok2 := part(3)
	if !ok1 || !ok2 || h > 23 || m > 59 {
		return 0, bad
	}
	if len(s) == 8 {
		if sec, ok := part(6); !ok || sec > 59 {
			return 0, bad
		}
	}
	return h*60 + m, nil
}

// FormatClock renders a minute of the day as "HH:MM".
func FormatClock(minute int) string {
	return fmt.Sprintf("%02d:%02d", minute/60, minute%60)
}

// Occurrence is one run of a slot. All times are in clock.Bangkok and
// ServiceDate is midnight of the departure date.
type Occurrence struct {
	ServiceDate time.Time
	DepartureAt time.Time
	ArrivalAt   time.Time
}

// OccurrenceOn returns the slot's run on the Bangkok date of date, if its
// weekday is set.
func OccurrenceOn(s Slot, date time.Time) (Occurrence, bool) {
	if !s.Weekdays.HasDate(date) {
		return Occurrence{}, false
	}
	y, m, d := date.In(clock.Bangkok).Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, clock.Bangkok)
	dep := time.Date(y, m, d, 0, s.DepartureMinute, 0, 0, clock.Bangkok)
	return Occurrence{
		ServiceDate: day,
		DepartureAt: dep,
		ArrivalAt:   dep.Add(time.Duration(s.DurationMinutes) * time.Minute),
	}, true
}

// Occurrences returns every run on Bangkok dates today..today+horizonDays
// whose departure is after now, in date order.
func Occurrences(s Slot, now time.Time, horizonDays int) []Occurrence {
	today := clock.StartOfDay(now)
	var out []Occurrence
	for i := 0; i <= horizonDays; i++ {
		o, ok := OccurrenceOn(s, today.AddDate(0, 0, i))
		if ok && o.DepartureAt.After(now) {
			out = append(out, o)
		}
	}
	return out
}

// Conflicts reports whether two slots overlap in a repeating week. Intervals
// are half-open and wrap from Sunday night into Monday.
func Conflicts(a, b Slot) bool {
	for _, da := range a.Weekdays.ISO() {
		as := (da-1)*minutesPerDay + a.DepartureMinute
		ae := as + a.DurationMinutes
		for _, db := range b.Weekdays.ISO() {
			bs := (db-1)*minutesPerDay + b.DepartureMinute
			be := bs + b.DurationMinutes
			for _, shift := range [...]int{-minutesPerWeek, 0, minutesPerWeek} {
				if as < be+shift && bs+shift < ae {
					return true
				}
			}
		}
	}
	return false
}
