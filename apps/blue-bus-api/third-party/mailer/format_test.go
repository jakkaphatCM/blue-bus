package mailer

import (
	"testing"
	"time"
)

func TestFormatEmailTimes_Bangkok(t *testing.T) {
	// 17:30 UTC on Sat 12 Dec is 00:30 on Sun 13 Dec in Bangkok.
	at := time.Date(2026, 12, 12, 17, 30, 0, 0, time.UTC)
	if got := DateTimeTH(at); got != "อา. 13 ธ.ค. 2569 00:30 น." {
		t.Errorf("TH = %q", got)
	}
	if got := DateTimeEN(at); got != "Sun, 13 Dec 2026 00:30" {
		t.Errorf("EN = %q", got)
	}
	if got := DateTime(at); got != "2026-12-13 00:30" {
		t.Errorf("neutral = %q", got)
	}
	if got := DateTimeEN(time.Date(2026, 9, 1, 1, 0, 0, 0, time.UTC)); got != "Tue, 1 Sept 2026 08:00" {
		t.Errorf("September = %q", got)
	}
}
