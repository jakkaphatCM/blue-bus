package usecase

import (
	"testing"
	"time"
)

func TestDashboardPeriods(t *testing.T) {
	tests := []struct {
		name  string
		now   time.Time
		today time.Time
	}{
		{"last second of the Bangkok day", time.Date(2026, 12, 11, 16, 59, 59, 0, time.UTC), time.Date(2026, 12, 10, 17, 0, 0, 0, time.UTC)},
		{"Bangkok midnight", time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC), time.Date(2026, 12, 11, 17, 0, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			today, tomorrow, week := dashboardPeriods(tt.now)
			if !today.Equal(tt.today) {
				t.Errorf("todayStart = %s, want %s", today.UTC(), tt.today)
			}
			if want := tt.today.Add(24 * time.Hour); !tomorrow.Equal(want) {
				t.Errorf("tomorrowStart = %s, want %s", tomorrow.UTC(), want)
			}
			if want := tt.today.Add(-6 * 24 * time.Hour); !week.Equal(want) {
				t.Errorf("weekStart = %s, want %s", week.UTC(), want)
			}
		})
	}
}
