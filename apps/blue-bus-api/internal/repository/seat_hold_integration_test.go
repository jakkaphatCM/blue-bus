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
	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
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

func TestSeatState_SQLMatchesGo(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, at(14))
	u := newUser(t, db, "u@example.com")
	hold, err := newHold(t, db, u.ID, enums.HoldStatusActive)
	if err != nil {
		t.Fatalf("create hold: %v", err)
	}
	now := at(12)

	mustExec(t, db, "UPDATE trip_seats SET status = 'booked' WHERE trip_id = ? AND seat_no = '1A'", trip.ID)
	mustExec(t, db, "UPDATE trip_seats SET status = 'blocked' WHERE trip_id = ? AND seat_no = '1B'", trip.ID)
	for seat, until := range map[string]time.Time{
		"1D": now.Add(time.Second),
		"2A": now,
		"2B": now.Add(-time.Second),
	} {
		mustExec(t, db, "UPDATE trip_seats SET hold_id = ?, held_until = ? WHERE trip_id = ? AND seat_no = ?",
			hold.ID, until, trip.ID, seat)
	}
	want := map[string]enums.SeatState{
		"1A": enums.SeatStateBooked,
		"1B": enums.SeatStateBlocked,
		"1C": enums.SeatStateAvailable,
		"1D": enums.SeatStateHeld,
		"2A": enums.SeatStateAvailable, // deadline == now: expired
		"2B": enums.SeatStateAvailable,
	}

	rows, err := repository.NewTripSeatRepository(db).SeatMap(ctx, trip.ID, now)
	if err != nil {
		t.Fatalf("SeatMap: %v", err)
	}
	if len(rows) != 40 {
		t.Fatalf("seat map has %d seats, want 40", len(rows))
	}
	sqlState := map[string]enums.SeatState{}
	for _, r := range rows {
		sqlState[r.SeatNo] = r.State
	}
	var seats []models.TripSeat
	if err := db.Where("trip_id = ?", trip.ID).Find(&seats).Error; err != nil {
		t.Fatal(err)
	}
	for _, s := range seats {
		w, ok := want[s.SeatNo]
		if !ok {
			continue
		}
		if got := s.StateAt(now); got != w {
			t.Errorf("%s: Go StateAt = %q, want %q", s.SeatNo, got, w)
		}
		if got := sqlState[s.SeatNo]; got != w {
			t.Errorf("%s: SQL state = %q, want %q", s.SeatNo, got, w)
		}
	}
}

func TestSeatMap_OrderedByRowAndCol(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, at(14))

	rows, err := repository.NewTripSeatRepository(db).SeatMap(ctx, trip.ID, at(12))
	if err != nil {
		t.Fatalf("SeatMap: %v", err)
	}
	if len(rows) != 40 || rows[0].SeatNo != "1A" || rows[3].SeatNo != "1D" || rows[4].SeatNo != "2A" || rows[39].SeatNo != "10D" {
		t.Fatalf("seat order = %v..., want 1A 1B 1C 1D 2A ... 10D", rows[:5])
	}
	if rows[3].RowNo != 1 || rows[3].ColNo != 3 || rows[3].Version != 0 {
		t.Errorf("1D = %+v, want row 1 col 3 version 0", rows[3])
	}
}

func TestSearchBookable_RouteDateAndSeatsLeft(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trips := repository.NewTripRepository(db)
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, clock.Bangkok)
	now := day.Add(-time.Hour)

	main := cat.Trip(t, cat.RouteAB, day.Add(10*time.Hour))                                           // bus 0
	cat.Trip(t, cat.RouteBA, day.Add(10*time.Hour))                                                   // bus 1: other direction
	cat.Trip(t, cat.RouteAB, day.AddDate(0, 0, 1))                                                    // bus 2: next midnight, outside the window
	cat.Trip(t, cat.RouteAB, day.Add(12*time.Hour), func(tr *models.Trip) { tr.BookingOpen = false }) // bus 3: closed
	early := &models.Trip{
		PublicID: id.New(), RouteID: cat.RouteAB.ID, BusID: cat.Buses[0].ID,
		DepartureAt: day.Add(6 * time.Hour), ArrivalAt: day.Add(8 * time.Hour),
		Price: decimal.RequireFromString("500.00"), Status: enums.TripStatusScheduled, BookingOpen: true,
	}
	if err := trips.Create(ctx, early); err != nil {
		t.Fatalf("create early trip: %v", err)
	}

	u := newUser(t, db, "u@example.com")
	hold, err := newHold(t, db, u.ID, enums.HoldStatusActive)
	if err != nil {
		t.Fatalf("create hold: %v", err)
	}
	for seat, until := range map[string]time.Time{"1A": now.Add(time.Minute), "1B": now.Add(time.Minute), "1C": now} {
		mustExec(t, db, "UPDATE trip_seats SET hold_id = ?, held_until = ? WHERE trip_id = ? AND seat_no = ?", hold.ID, until, main.ID, seat)
	}
	mustExec(t, db, "UPDATE trip_seats SET status = 'booked' WHERE trip_id = ? AND seat_no = '2A'", main.ID)

	got, err := trips.SearchBookable(ctx, repository.TripSearch{
		OriginID: cat.StationA.ID, DestinationID: cat.StationB.ID, From: day, To: day.AddDate(0, 0, 1),
	}, now)
	if err != nil {
		t.Fatalf("SearchBookable: %v", err)
	}
	if len(got) != 2 || got[0].TripID != early.ID || got[1].TripID != main.ID {
		t.Fatalf("results = %+v, want trips [%d %d]", got, early.ID, main.ID)
	}
	m := got[1]
	if m.SeatsLeft != 37 || m.Capacity != 40 || got[0].SeatsLeft != 40 {
		t.Errorf("seats left = %d/%d (early %d), want 37/40 (early 40)", m.SeatsLeft, m.Capacity, got[0].SeatsLeft)
	}
	if m.PublicID != main.PublicID || !m.DepartureAt.Equal(main.DepartureAt) || !m.ArrivalAt.Equal(main.ArrivalAt) ||
		m.Price.StringFixed(2) != "650.00" || m.BusType != enums.BusTypeStandard || m.Layout != enums.Layout22 || m.RowCount != 10 {
		t.Errorf("trip fields = %+v", m)
	}
	if m.OriginPublicID != cat.StationA.PublicID || m.OriginNameTH != "A" || m.OriginNameEN != nil ||
		m.DestinationPublicID != cat.StationB.PublicID || m.DestinationNameTH != "B" ||
		m.RouteOriginID != cat.StationA.ID || m.RouteDestinationID != cat.StationB.ID {
		t.Errorf("station fields = %+v", m)
	}

	sum, err := trips.FindSummaryByPublicID(ctx, main.PublicID, now)
	if err != nil {
		t.Fatalf("FindSummaryByPublicID: %v", err)
	}
	if sum.TripID != main.ID || sum.SeatsLeft != 37 || sum.OriginNameTH != "A" {
		t.Errorf("summary = %+v, want trip %d with 37 seats left", sum, main.ID)
	}
	if _, err := trips.FindSummaryByPublicID(ctx, id.New(), now); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("unknown trip: err = %v, want ErrNotFound", err)
	}

	// RTE-02: trips on an inactive route disappear from search (routes_pair_key
	// allows one A->B route, so deactivate it rather than add a second one).
	mustExec(t, db, "UPDATE routes SET status = 'inactive' WHERE id = ?", cat.RouteAB.ID)
	got, err = trips.SearchBookable(ctx, repository.TripSearch{
		OriginID: cat.StationA.ID, DestinationID: cat.StationB.ID, From: day, To: day.AddDate(0, 0, 1),
	}, now)
	if err != nil {
		t.Fatalf("SearchBookable after deactivating route: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("inactive route: results = %+v, want none", got)
	}
}

func TestTripRepo_IsBookable(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trips := repository.NewTripRepository(db)
	now := at(12)
	open := cat.Trip(t, cat.RouteAB, at(14))
	closed := cat.Trip(t, cat.RouteAB, at(14), func(tr *models.Trip) { tr.BookingOpen = false })
	atCutoff := cat.Trip(t, cat.RouteAB, now.Add(repository.BookingCutoff))

	for _, c := range []struct {
		name string
		trip *models.Trip
		want bool
	}{{"open", open, true}, {"booking closed", closed, false}, {"at cutoff", atCutoff, false}} {
		got, err := trips.IsBookable(ctx, c.trip.ID, now)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("%s: IsBookable = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestStationRepo_ListActiveAndFindActive(t *testing.T) {
	db, ctx := setup(t)
	stations := repository.NewStationRepository(db)
	kho := newStation(t, db, "ข", nil)
	ko := newStation(t, db, "ก", ptr("Ko"))
	inactive := &models.Station{PublicID: id.New(), NameTH: "ค", Province: "p", Address: "a", Status: enums.CatalogueStatusInactive}
	if err := stations.Create(ctx, inactive); err != nil {
		t.Fatalf("create inactive: %v", err)
	}

	list, err := stations.ListActive(ctx)
	if err != nil {
		t.Fatalf("ListActive: %v", err)
	}
	if len(list) != 2 || list[0].ID != ko.ID || list[1].ID != kho.ID {
		t.Fatalf("ListActive = %+v, want [ก ข]", list)
	}

	got, err := stations.FindActiveByPublicID(ctx, ko.PublicID)
	if err != nil || got.ID != ko.ID {
		t.Fatalf("FindActiveByPublicID(active) = %+v, %v", got, err)
	}
	for name, pid := range map[string]string{"inactive": inactive.PublicID, "unknown": id.New()} {
		if _, err := stations.FindActiveByPublicID(ctx, pid); !errors.Is(err, repository.ErrNotFound) {
			t.Errorf("%s: err = %v, want ErrNotFound", name, err)
		}
	}
}

func seatNos(rows []models.TripSeat) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.SeatNo)
	}
	return out
}

func TestLockForHold_OrderAndUnion(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	t1 := cat.Trip(t, cat.RouteAB, at(8))
	t2 := cat.Trip(t, cat.RouteBA, at(18))
	u := newUser(t, db, "u@example.com")
	hold, err := newHold(t, db, u.ID, enums.HoldStatusActive)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, "UPDATE trip_seats SET hold_id = ?, held_until = ? WHERE trip_id = ? AND seat_no = '9D'", hold.ID, hold.ExpiresAt, t1.ID)

	seats := repository.NewTripSeatRepository(db)
	keys := []repository.SeatKey{
		{TripID: t2.ID, SeatNo: "3B"}, {TripID: t1.ID, SeatNo: "5A"}, {TripID: t2.ID, SeatNo: "1A"}, {TripID: t1.ID, SeatNo: "2C"},
	}
	var got []models.TripSeat
	if err := db.InTx(ctx, func(ctx context.Context) error {
		var err error
		got, err = seats.LockForHold(ctx, keys, &hold.ID)
		return err
	}); err != nil {
		t.Fatalf("LockForHold: %v", err)
	}
	if len(got) != 5 {
		t.Fatalf("rows = %v, want 5", seatNos(got))
	}
	for i := 1; i < len(got); i++ {
		a, b := got[i-1], got[i]
		if a.TripID > b.TripID || (a.TripID == b.TripID && a.BusSeatID >= b.BusSeatID) {
			t.Errorf("rows not ordered by (trip_id, bus_seat_id) at %d: %+v then %+v", i, a, b)
		}
	}
	found := map[string]bool{}
	for _, r := range got {
		found[r.SeatNo+"@"+map[uint]string{t1.ID: "t1", t2.ID: "t2"}[r.TripID]] = true
	}
	for _, w := range []string{"3B@t2", "5A@t1", "1A@t2", "2C@t1", "9D@t1"} {
		if !found[w] {
			t.Errorf("missing %s in %v", w, found)
		}
	}

	// only alsoHoldID, and neither
	if err := db.InTx(ctx, func(ctx context.Context) error {
		rows, err := seats.LockForHold(ctx, nil, &hold.ID)
		if err != nil || len(rows) != 1 || rows[0].SeatNo != "9D" {
			t.Errorf("hold only: rows = %v, err = %v", seatNos(rows), err)
		}
		rows, err = seats.LockForHold(ctx, nil, nil)
		if err != nil || len(rows) != 0 {
			t.Errorf("empty: rows = %v, err = %v", seatNos(rows), err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestLockForHold_UnknownSeatAbsent(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, at(8))
	trip21 := cat.Trip(t, cat.RouteBA, at(8), func(tr *models.Trip) { tr.BusID = cat.Buses[3].ID })

	var got []models.TripSeat
	if err := db.InTx(ctx, func(ctx context.Context) error {
		var err error
		got, err = repository.NewTripSeatRepository(db).LockForHold(ctx, []repository.SeatKey{
			{TripID: trip21.ID, SeatNo: "15D"}, {TripID: trip.ID, SeatNo: "1A"},
		}, nil)
		return err
	}); err != nil {
		t.Fatalf("LockForHold: %v", err)
	}
	if len(got) != 1 || got[0].SeatNo != "1A" {
		t.Errorf("rows = %v, want only 1A", seatNos(got))
	}
}

func TestReleaseByHold_OnlyThatHold(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, at(8))
	u1, u2 := newUser(t, db, "u1@example.com"), newUser(t, db, "u2@example.com")
	h1, _ := newHold(t, db, u1.ID, enums.HoldStatusActive)
	h2, _ := newHold(t, db, u2.ID, enums.HoldStatusActive)
	for seat, h := range map[string]*models.Hold{"1A": h1, "1B": h1, "2A": h2} {
		mustExec(t, db, "UPDATE trip_seats SET hold_id = ?, held_until = ? WHERE trip_id = ? AND seat_no = ?", h.ID, h.ExpiresAt, trip.ID, seat)
	}
	seats := repository.NewTripSeatRepository(db)

	n, err := seats.ReleaseByHold(ctx, h1.ID)
	if err != nil || n != 2 {
		t.Fatalf("ReleaseByHold = %d, %v, want 2", n, err)
	}
	if c := countRows(t, db, "SELECT count(*) FROM trip_seats WHERE hold_id = ? AND seat_no = '2A' AND held_until IS NOT NULL", h2.ID); c != 1 {
		t.Errorf("other hold's seat touched")
	}
	if c := countRows(t, db, "SELECT count(*) FROM trip_seats WHERE hold_id = ?", h1.ID); c != 0 {
		t.Errorf("released hold still owns %d seats", c)
	}
	if rows, err := seats.SeatsOfHold(ctx, h2.ID); err != nil || len(rows) != 1 || rows[0].SeatNo != "2A" {
		t.Errorf("SeatsOfHold = %v, %v", seatNos(rows), err)
	}
}

func TestClaimAndLockByHold(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, at(8))
	u := newUser(t, db, "u@example.com")
	h, _ := newHold(t, db, u.ID, enums.HoldStatusActive)
	seats := repository.NewTripSeatRepository(db)

	var ids []uint
	if err := db.Raw("SELECT id FROM trip_seats WHERE trip_id = ? AND seat_no IN ('1A','3C')", trip.ID).Scan(&ids).Error; err != nil {
		t.Fatal(err)
	}
	if err := seats.Claim(ctx, ids, h.ID, h.ExpiresAt); err != nil {
		t.Fatalf("Claim: %v", err)
	}
	if c := countRows(t, db, "SELECT count(*) FROM trip_seats WHERE hold_id = ?", h.ID); c != 2 {
		t.Errorf("claimed = %d, want 2", c)
	}
	var locked []models.TripSeat
	if err := db.InTx(ctx, func(ctx context.Context) error {
		var err error
		locked, err = seats.LockByHold(ctx, h.ID)
		return err
	}); err != nil || len(locked) != 2 || locked[0].SeatNo != "1A" {
		t.Errorf("LockByHold = %v, %v", seatNos(locked), err)
	}
	if err := seats.Claim(ctx, nil, h.ID, h.ExpiresAt); err != nil {
		t.Errorf("Claim(empty): %v", err)
	}
}

func TestHoldRepo_FindLiveByUser(t *testing.T) {
	db, ctx := setup(t)
	holds := repository.NewHoldRepository(db)
	now := at(12)
	u := newUser(t, db, "u@example.com")

	if _, err := holds.FindLiveByUser(ctx, u.ID, now); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("no hold: err = %v", err)
	}
	h := &models.Hold{PublicID: id.New(), UserID: u.ID, ExpiresAt: now.Add(time.Minute), Status: enums.HoldStatusActive}
	if err := holds.Create(ctx, h); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got, err := holds.FindLiveByUser(ctx, u.ID, now); err != nil || got.ID != h.ID {
		t.Fatalf("active+future: %+v, %v", got, err)
	}
	if _, err := holds.FindLiveByUser(ctx, u.ID, now.Add(time.Minute)); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("deadline == now: err = %v, want ErrNotFound", err)
	}
	// expired but still active: found by the locking lookups
	if got, err := holds.FindActiveByUserForUpdate(ctx, u.ID); err != nil || got.ID != h.ID {
		t.Errorf("FindActiveByUserForUpdate: %+v, %v", got, err)
	}
	if got, err := holds.FindOwnedByPublicIDForUpdate(ctx, h.PublicID, u.ID); err != nil || got.ID != h.ID {
		t.Errorf("FindOwnedByPublicIDForUpdate: %+v, %v", got, err)
	}
	if err := holds.SetStatus(ctx, h.ID, enums.HoldStatusReleased); err != nil {
		t.Fatalf("SetStatus: %v", err)
	}
	if _, err := holds.FindLiveByUser(ctx, u.ID, now); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("released: err = %v, want ErrNotFound", err)
	}
	if _, err := holds.FindActiveByUserForUpdate(ctx, u.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("released active lookup: err = %v", err)
	}
	if _, err := holds.FindOwnedByPublicIDForUpdate(ctx, h.PublicID, u.ID+1); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("other user's hold: err = %v, want ErrNotFound", err)
	}
	if _, err := holds.FindOwnedByPublicIDForUpdate(ctx, id.New(), u.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("unknown public id: err = %v", err)
	}
}

func TestHoldRepo_ListDue(t *testing.T) {
	db, ctx := setup(t)
	holds := repository.NewHoldRepository(db)
	now := at(12)

	// One active hold per user (holds_one_active_per_user).
	mk := func(email string, expiresAt time.Time, s enums.HoldStatus) *models.Hold {
		t.Helper()
		h := &models.Hold{PublicID: id.New(), UserID: newUser(t, db, email).ID, ExpiresAt: expiresAt, Status: s}
		if err := holds.Create(ctx, h); err != nil {
			t.Fatalf("Create: %v", err)
		}
		return h
	}
	atNow := mk("now@example.com", now, enums.HoldStatusActive)
	past := mk("past@example.com", now.Add(-time.Minute), enums.HoldStatusActive)
	mk("future@example.com", now.Add(time.Second), enums.HoldStatusActive)
	mk("released@example.com", now.Add(-time.Hour), enums.HoldStatusReleased)

	got, err := holds.ListDue(ctx, now, 10)
	if err != nil {
		t.Fatalf("ListDue: %v", err)
	}
	if len(got) != 2 || got[0].ID != past.ID || got[1].ID != atNow.ID {
		t.Fatalf("ListDue = %+v, want [past, at now]", got)
	}

	if got, err := holds.ListDue(ctx, now, 1); err != nil || len(got) != 1 || got[0].ID != past.ID {
		t.Errorf("ListDue(limit 1) = %+v, %v, want [past]", got, err)
	}

	if got, err := holds.FindByIDForUpdate(ctx, past.ID); err != nil || got.ID != past.ID || got.Status != enums.HoldStatusActive {
		t.Errorf("FindByIDForUpdate = %+v, %v", got, err)
	}
	if _, err := holds.FindByIDForUpdate(ctx, 9999); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("FindByIDForUpdate(unknown): err = %v, want ErrNotFound", err)
	}
}
