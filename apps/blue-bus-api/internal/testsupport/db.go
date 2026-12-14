//go:build integration

// Package testsupport holds helpers for integration tests that run against
// the bluebus_test database (see `task test:integration`).
package testsupport

import (
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
)

// OpenDB opens TEST_DATABASE_URL and closes it when the test ends.
// It fails the test if the variable is unset.
func OpenDB(t *testing.T) *repo.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Fatal("TEST_DATABASE_URL is not set; run `task test:integration`")
	}
	db, err := repo.Open(postgres.Open(dsn), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.Ping(t.Context()); err != nil {
		t.Fatalf("ping test db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// Reset empties every table and restarts their id sequences.
func Reset(t *testing.T, db *repo.DB) {
	t.Helper()
	if err := db.Exec("TRUNCATE users, sessions, password_reset_tokens, stations, routes, buses, bus_seats, trips, holds, trip_seats, orders, bookings, booking_refunds, booking_passengers, booking_items, payments, tickets, ticket_check_ins, email_outbox, bus_images, object_deletions RESTART IDENTITY CASCADE").Error; err != nil {
		t.Fatalf("reset test db: %v", err)
	}
}
