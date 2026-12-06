package repository

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestMapErr_ScheduleDayTaken(t *testing.T) {
	err := mapErr(&pgconn.PgError{Code: pgUniqueViolation, ConstraintName: "trips_schedule_day_key"})
	if !errors.Is(err, ErrScheduleDayTaken) {
		t.Fatalf("got %v", err)
	}
}
