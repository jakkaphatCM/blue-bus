//go:build integration

package testsupport

import (
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
)

// Config maps TEST_DATABASE_URL onto the database fields of config.Config,
// for components that open their own connection (the seat listener).
func Config(t *testing.T) *config.Config {
	t.Helper()
	u, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	pw, _ := u.User.Password()
	return &config.Config{
		DBHost:     u.Hostname(),
		DBPort:     u.Port(),
		DBUser:     u.User.Username(),
		DBPassword: pw,
		DBName:     u.Path[1:],
		DBSSLMode:  u.Query().Get("sslmode"),
	}
}

// SeatListenerPID waits up to wait until exactly one seat listener backend
// of the test database has run LISTEN and is idle, and returns its pid.
// pg_stat_activity is cluster-wide, so a dev API listening on another
// database of the same server must not count.
func SeatListenerPID(t *testing.T, db *repo.DB, wait time.Duration) int {
	t.Helper()
	deadline := time.Now().Add(wait)
	for {
		var pids []int
		err := db.Raw(`SELECT pid FROM pg_stat_activity
			WHERE datname = current_database() AND application_name = 'bluebus-seat-listener'
				AND state = 'idle' AND query = 'LISTEN trip_seat_changes'`).
			Scan(&pids).Error
		if err != nil {
			t.Fatalf("query pg_stat_activity: %v", err)
		}
		if len(pids) == 1 {
			return pids[0]
		}
		if time.Now().After(deadline) {
			t.Fatalf("seat listener not LISTENing within %s (backends: %v)", wait, pids)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
