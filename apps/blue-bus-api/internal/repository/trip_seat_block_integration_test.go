//go:build integration

package repository_test

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func seatID(t *testing.T, db *repo.DB, tripID uint, seatNo string) uint {
	t.Helper()
	var s models.TripSeat
	if err := db.Where("trip_id = ? AND seat_no = ?", tripID, seatNo).First(&s).Error; err != nil {
		t.Fatal(err)
	}
	return s.ID
}

// bookSeat puts a one-seat booking of the given status on seatNo, on its own
// order. A pending booking keeps the seat claimed by its order's converted
// hold; a confirmed one marks it booked.
func bookSeat(t *testing.T, db *repo.DB, trip *models.Trip, seatNo, ref, email string, status enums.BookingStatus) {
	t.Helper()
	ctx := t.Context()
	u := newUser(t, db, email)
	o := newOrder(t, db, u.ID, orderStatusFor(status), time.Now().Add(time.Hour))
	b := bookingOn(o, ref, status)
	bookings := repository.NewBookingRepository(db)
	if err := bookings.CreateWithReference(ctx, b, fixedRef(ref), 1); err != nil {
		t.Fatal(err)
	}
	p := &models.BookingPassenger{BookingID: b.ID, Position: 1, FullName: "P", IDType: enums.IDDocNationalID, IDNumber: "1234567890123"}
	if err := bookings.AddPassengers(ctx, []*models.BookingPassenger{p}); err != nil {
		t.Fatal(err)
	}
	sid := seatID(t, db, trip.ID, seatNo)
	item := models.BookingItem{BookingID: b.ID, PassengerID: p.ID, TripID: trip.ID, TripSeatID: sid, SeatNo: seatNo, Price: trip.Price}
	if err := bookings.AddItems(ctx, []models.BookingItem{item}); err != nil {
		t.Fatal(err)
	}
	switch status {
	case enums.BookingStatusConfirmed:
		if err := db.Exec("UPDATE trip_seats SET status = 'booked' WHERE id = ?", sid).Error; err != nil {
			t.Fatal(err)
		}
	case enums.BookingStatusPendingPayment:
		if err := repository.NewTripSeatRepository(db).Claim(ctx, []uint{sid}, o.HoldID, o.ExpiresAt); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTripSeatRepo_AdminSeatMap(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(48*time.Hour))
	bookSeat(t, db, trip, "1A", "CONF01", "a@example.com", enums.BookingStatusConfirmed)
	bookSeat(t, db, trip, "2A", "PEND01", "b@example.com", enums.BookingStatusPendingPayment)
	u := newUser(t, db, "c@example.com")
	h, err := newHold(t, db, u.ID, enums.HoldStatusActive)
	if err != nil {
		t.Fatal(err)
	}
	seats := repository.NewTripSeatRepository(db)
	if err := seats.Claim(ctx, []uint{seatID(t, db, trip.ID, "3A")}, h.ID, time.Now().Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("UPDATE trip_seats SET status = 'blocked' WHERE id = ?", seatID(t, db, trip.ID, "4A")).Error; err != nil {
		t.Fatal(err)
	}

	rows, err := seats.AdminSeatMap(ctx, trip.ID, time.Now())
	if err != nil {
		t.Fatalf("AdminSeatMap: %v", err)
	}
	if len(rows) != 40 || rows[0].SeatNo != "1A" || rows[4].SeatNo != "2A" || rows[39].SeatNo != "10D" {
		t.Fatalf("order wrong: %d rows", len(rows))
	}
	by := map[string]repository.AdminSeatRow{}
	for _, r := range rows {
		by[r.SeatNo] = r
	}
	type want struct {
		state   enums.SeatState
		pending bool
		ref     string
	}
	for no, w := range map[string]want{
		"1A": {enums.SeatStateBooked, false, "CONF01"},
		"2A": {enums.SeatStateHeld, true, "PEND01"},
		"3A": {enums.SeatStateHeld, false, ""},
		"4A": {enums.SeatStateBlocked, false, ""},
		"5A": {enums.SeatStateAvailable, false, ""},
	} {
		r := by[no]
		if r.State != w.state || r.PendingPayment != w.pending {
			t.Errorf("%s = %+v, want state %s pending %v", no, r, w.state, w.pending)
		}
		if (w.ref == "") != (r.BookingReference == nil) || (w.ref != "" && *r.BookingReference != w.ref) {
			t.Errorf("%s reference = %v, want %q", no, r.BookingReference, w.ref)
		}
	}
}

func TestTripSeatRepo_SetBlocked(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(48*time.Hour))
	seats := repository.NewTripSeatRepository(db)
	a, b := seatID(t, db, trip.ID, "1A"), seatID(t, db, trip.ID, "1B")

	steps := []struct {
		ids     []uint
		blocked bool
		want    int64
	}{{[]uint{a}, true, 1}, {[]uint{a}, true, 0}, {[]uint{a}, false, 1}, {[]uint{a, b}, true, 2}}
	for i, s := range steps {
		n, err := seats.SetBlocked(ctx, s.ids, s.blocked, time.Now())
		if err != nil || n != s.want {
			t.Fatalf("step %d: n=%d err=%v, want %d", i, n, err, s.want)
		}
	}

	bookSeat(t, db, trip, "2A", "CONF02", "a@example.com", enums.BookingStatusConfirmed)
	n, err := seats.SetBlocked(ctx, []uint{seatID(t, db, trip.ID, "2A")}, true, time.Now())
	if err != nil || n != 0 {
		t.Fatalf("booked: n=%d err=%v, want 0", n, err)
	}
	var st string
	db.Raw("SELECT status FROM trip_seats WHERE trip_id = ? AND seat_no = '2A'", trip.ID).Scan(&st)
	if st != "booked" {
		t.Fatalf("2A status = %s, want booked", st)
	}
}

func TestTripSeatRepo_AdminSeatMapIgnoresExpiredBookingOnReusedSeat(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(48*time.Hour))
	bookSeat(t, db, trip, "1A", "OLD001", "a@example.com", enums.BookingStatusExpired)
	bookSeat(t, db, trip, "1A", "NEW001", "b@example.com", enums.BookingStatusConfirmed)
	rows, err := repository.NewTripSeatRepository(db).AdminSeatMap(ctx, trip.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if r := rows[0]; r.SeatNo != "1A" || r.BookingReference == nil || *r.BookingReference != "NEW001" {
		t.Fatalf("1A = %+v, want reference NEW001", r)
	}
}

func TestTripSeatRepo_SetBlockedSkipsLiveHold(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(48*time.Hour))
	seats := repository.NewTripSeatRepository(db)
	u := newUser(t, db, "c@example.com")
	h, err := newHold(t, db, u.ID, enums.HoldStatusActive)
	if err != nil {
		t.Fatal(err)
	}
	live, lapsed := seatID(t, db, trip.ID, "1A"), seatID(t, db, trip.ID, "1B")
	now := time.Now()
	if err := seats.Claim(ctx, []uint{live}, h.ID, now.Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := seats.Claim(ctx, []uint{lapsed}, h.ID, now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	n, err := seats.SetBlocked(ctx, []uint{live}, true, now)
	if err != nil || n != 0 {
		t.Fatalf("live hold: n=%d err=%v, want 0", n, err)
	}
	var st string
	var holdID *uint
	db.Raw("SELECT status FROM trip_seats WHERE id = ?", live).Scan(&st)
	db.Raw("SELECT hold_id FROM trip_seats WHERE id = ?", live).Scan(&holdID)
	if st != "available" || holdID == nil {
		t.Fatalf("live seat status=%s hold=%v, want available and still held", st, holdID)
	}
	n, err = seats.SetBlocked(ctx, []uint{lapsed}, true, now)
	if err != nil || n != 1 {
		t.Fatalf("lapsed hold: n=%d err=%v, want 1", n, err)
	}
}

func TestTripRepo_SeatCountsBlocked(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(48*time.Hour))
	if _, err := repository.NewTripSeatRepository(db).SetBlocked(ctx,
		[]uint{seatID(t, db, trip.ID, "1A"), seatID(t, db, trip.ID, "1B")}, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	c, err := repository.NewTripRepository(db).SeatCounts(ctx, trip.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if c.Blocked != 2 || c.Capacity != 40 || c.Free != 38 {
		t.Fatalf("counts = %+v, want blocked 2 capacity 40 free 38", c)
	}
}

func TestTripRepo_ActivityBlocked(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(48*time.Hour))
	other := cat.Trip(t, cat.RouteAB, time.Now().Add(72*time.Hour))
	if _, err := repository.NewTripSeatRepository(db).SetBlocked(ctx, []uint{seatID(t, db, trip.ID, "1A")}, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	acts, err := repository.NewTripRepository(db).Activity(ctx, []uint{trip.ID, other.ID}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if a := acts[trip.ID]; !a.Blocked || a.History || a.Live {
		t.Fatalf("blocked trip = %+v", a)
	}
	if a := acts[other.ID]; a.Blocked {
		t.Fatalf("other trip = %+v", a)
	}
}
