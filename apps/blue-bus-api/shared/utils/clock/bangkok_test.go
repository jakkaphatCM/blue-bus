package clock

import (
	"testing"
	"time"
)

func TestDayNumber_UsesBangkokDate(t *testing.T) {
	utc := time.UTC
	a := DayNumber(time.Date(2026, 12, 2, 18, 30, 0, 0, utc))
	b := DayNumber(time.Date(2026, 12, 3, 0, 0, 0, 0, Bangkok))
	c := DayNumber(time.Date(2026, 12, 2, 17, 0, 0, 0, utc))
	if a != b || b != c {
		t.Fatalf("got %d %d %d, want all equal", a, b, c)
	}
	d := DayNumber(time.Date(2026, 12, 2, 16, 59, 0, 0, utc))
	if d != a-1 {
		t.Fatalf("16:59Z = %d, want %d", d, a-1)
	}
}

func TestDayNumber_Epoch(t *testing.T) {
	if got := DayNumber(time.Date(1970, 1, 1, 0, 0, 0, 0, Bangkok)); got != 0 {
		t.Fatalf("epoch day = %d, want 0", got)
	}
}
