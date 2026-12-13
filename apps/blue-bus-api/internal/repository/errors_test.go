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

func TestMapErr_StationNameByIndex(t *testing.T) {
	cases := map[string]error{"stations_name_th_key": ErrStationNameTHTaken, "stations_name_en_key": ErrStationNameENTaken}
	for name, want := range cases {
		err := mapErr(&pgconn.PgError{Code: pgUniqueViolation, ConstraintName: name})
		if !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", name, err, want)
		}
	}
}
