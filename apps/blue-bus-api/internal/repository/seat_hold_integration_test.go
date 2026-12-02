//go:build integration

package repository_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func newHold(t *testing.T, db *repo.DB, userID uint, status enums.HoldStatus) (*models.Hold, error) {
	t.Helper()
	h := &models.Hold{
		PublicID:  id.New(),
		UserID:    userID,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		Status:    status,
	}
	return h, db.Conn(t.Context()).Create(h).Error
}

func TestTripCreate_MaterializesSeats(t *testing.T) {
	db, _ := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, at(8))

	if n := countRows(t, db, "SELECT count(*) FROM trip_seats WHERE trip_id = ?", trip.ID); n != 40 {
		t.Fatalf("trip_seats = %d, want 40", n)
	}
	if n := countRows(t, db, "SELECT count(*) FROM trip_seats WHERE trip_id = ? AND status = 'available' AND version = 0 AND hold_id IS NULL AND held_until IS NULL", trip.ID); n != 40 {
		t.Errorf("available/version 0 seats = %d, want 40", n)
	}
	if n := countRows(t, db, `SELECT count(*) FROM trip_seats ts JOIN bus_seats bs ON bs.id = ts.bus_seat_id
		WHERE ts.trip_id = ? AND bs.bus_id = ? AND bs.seat_no = ts.seat_no AND bs.row_no = ts.row_no AND bs.col_no = ts.col_no`,
		trip.ID, trip.BusID); n != 40 {
		t.Errorf("seats matching bus_seats = %d, want 40", n)
	}
}

func TestTripSeats_BusSeatDeleteRestricted(t *testing.T) {
	db, _ := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, at(8))

	var pgErr *pgconn.PgError
	err := db.Exec("DELETE FROM bus_seats WHERE bus_id = ? AND seat_no = '1A'", trip.BusID).Error
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" || pgErr.ConstraintName != "trip_seats_bus_seat_fk" {
		t.Fatalf("delete one bus seat: err = %v, want 23503 trip_seats_bus_seat_fk", err)
	}

	pgErr = nil
	err = db.Exec("DELETE FROM buses WHERE id = ?", trip.BusID).Error
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
		t.Fatalf("delete bus: err = %v, want 23503", err)
	}
}

func TestTripSeats_VersionBumpsOnEveryUpdate(t *testing.T) {
	db, _ := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, at(8))

	for range 2 {
		if err := db.Exec("UPDATE trip_seats SET updated_at = updated_at WHERE trip_id = ? AND seat_no = '1A'", trip.ID).Error; err != nil {
			t.Fatalf("update: %v", err)
		}
	}
	var v int64
	if err := db.Raw("SELECT version FROM trip_seats WHERE trip_id = ? AND seat_no = '1A'", trip.ID).Scan(&v).Error; err != nil {
		t.Fatal(err)
	}
	if v != 2 {
		t.Errorf("version = %d, want 2", v)
	}
}

func listen(t *testing.T) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect listener: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	if _, err := conn.Exec(t.Context(), "LISTEN trip_seat_changes"); err != nil {
		t.Fatalf("listen: %v", err)
	}
	return conn
}

func waitNotify(conn *pgx.Conn) (*pgconn.Notification, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	return conn.WaitForNotification(ctx)
}

func TestTripSeats_NotifyAfterCommitOnly(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, at(8))
	u := newUser(t, db, "u@example.com")
	hold, err := newHold(t, db, u.ID, enums.HoldStatusActive)
	if err != nil {
		t.Fatalf("create hold: %v", err)
	}
	conn := listen(t)

	holdSeat := func(ctx context.Context) error {
		return db.Conn(ctx).Exec("UPDATE trip_seats SET hold_id = ?, held_until = ? WHERE trip_id = ? AND seat_no = '1A'",
			hold.ID, hold.ExpiresAt, trip.ID).Error
	}
	rollback := errors.New("rollback")
	if err := db.InTx(ctx, func(ctx context.Context) error {
		if err := holdSeat(ctx); err != nil {
			return err
		}
		return rollback
	}); !errors.Is(err, rollback) {
		t.Fatalf("tx: %v", err)
	}
	if n, err := waitNotify(conn); err == nil {
		t.Fatalf("notification after rollback: %+v", n)
	} else if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("wait: %v", err)
	}

	if err := holdSeat(ctx); err != nil {
		t.Fatalf("committed update: %v", err)
	}
	n, err := waitNotify(conn)
	if err != nil {
		t.Fatalf("no notification after commit: %v", err)
	}
	var got struct {
		TripID  string `json:"tripId"`
		SeatNo  string `json:"seatNo"`
		Status  string `json:"status"`
		Version int64  `json:"version"`
	}
	if err := json.Unmarshal([]byte(n.Payload), &got); err != nil {
		t.Fatalf("payload %q: %v", n.Payload, err)
	}
	if got.TripID != trip.PublicID || got.SeatNo != "1A" || got.Status != "held" || got.Version != 1 {
		t.Errorf("payload = %+v, want trip %s 1A held v1", got, trip.PublicID)
	}
}

func TestTripSeats_NoNotifyWhenStateUnchanged(t *testing.T) {
	db, _ := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, at(8))
	conn := listen(t)

	if err := db.Exec("UPDATE trip_seats SET updated_at = now() WHERE trip_id = ? AND seat_no = '1A'", trip.ID).Error; err != nil {
		t.Fatal(err)
	}
	if n, err := waitNotify(conn); err == nil {
		t.Fatalf("unexpected notification: %+v", n)
	} else if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("wait: %v", err)
	}
}

func TestHolds_OneActivePerUser(t *testing.T) {
	db, _ := setup(t)
	u := newUser(t, db, "u@example.com")
	if _, err := newHold(t, db, u.ID, enums.HoldStatusReleased); err != nil {
		t.Fatalf("released: %v", err)
	}
	if _, err := newHold(t, db, u.ID, enums.HoldStatusActive); err != nil {
		t.Fatalf("active alongside released: %v", err)
	}
	_, err := newHold(t, db, u.ID, enums.HoldStatusActive)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" || pgErr.ConstraintName != "holds_one_active_per_user" {
		t.Fatalf("second active hold: err = %v, want 23505 holds_one_active_per_user", err)
	}
}

func TestTripSeat_StateAt(t *testing.T) {
	now := time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)
	hold := uint(1)
	future, past := now.Add(time.Minute), now.Add(-time.Minute)
	cases := []struct {
		name string
		seat models.TripSeat
		want enums.SeatState
	}{
		{"plain", models.TripSeat{Status: enums.SeatStatusAvailable}, enums.SeatStateAvailable},
		{"live hold", models.TripSeat{Status: enums.SeatStatusAvailable, HoldID: &hold, HeldUntil: &future}, enums.SeatStateHeld},
		{"expired hold", models.TripSeat{Status: enums.SeatStatusAvailable, HoldID: &hold, HeldUntil: &past}, enums.SeatStateAvailable},
		{"deadline == now", models.TripSeat{Status: enums.SeatStatusAvailable, HoldID: &hold, HeldUntil: &now}, enums.SeatStateAvailable},
		{"booked wins", models.TripSeat{Status: enums.SeatStatusBooked, HoldID: &hold, HeldUntil: &future}, enums.SeatStateBooked},
		{"blocked wins", models.TripSeat{Status: enums.SeatStatusBlocked, HoldID: &hold, HeldUntil: &future}, enums.SeatStateBlocked},
	}
	for _, c := range cases {
		if got := c.seat.StateAt(now); got != c.want {
			t.Errorf("%s: StateAt = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestTripSeats_HoldDeleteClearsSeat(t *testing.T) {
	for _, viaUser := range []bool{false, true} {
		name := "hold delete"
		if viaUser {
			name = "user delete cascades to hold"
		}
		t.Run(name, func(t *testing.T) {
			db, _ := setup(t)
			cat := testsupport.NewCatalogue(t, db)
			trip := cat.Trip(t, cat.RouteAB, at(8))
			u := newUser(t, db, "u@example.com")
			hold, err := newHold(t, db, u.ID, enums.HoldStatusActive)
			if err != nil {
				t.Fatalf("create hold: %v", err)
			}
			if err := db.Exec("UPDATE trip_seats SET hold_id = ?, held_until = ? WHERE trip_id = ? AND seat_no = '1A'",
				hold.ID, hold.ExpiresAt, trip.ID).Error; err != nil {
				t.Fatalf("hold seat: %v", err)
			}
			if viaUser {
				err = db.Exec("DELETE FROM users WHERE id = ?", u.ID).Error
			} else {
				err = db.Exec("DELETE FROM holds WHERE id = ?", hold.ID).Error
			}
			if err != nil {
				t.Fatalf("delete: %v", err)
			}
			if n := countRows(t, db, "SELECT count(*) FROM trip_seats WHERE trip_id = ? AND seat_no = '1A' AND hold_id IS NULL AND held_until IS NULL", trip.ID); n != 1 {
				t.Errorf("seat 1A not cleared (matching rows = %d)", n)
			}
		})
	}
}
