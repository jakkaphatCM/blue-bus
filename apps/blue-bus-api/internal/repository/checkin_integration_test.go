//go:build integration

package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// checkInBooking books the named seats of trip for user, one passenger per
// seat. With tickets it also creates one valid ticket per item.
func checkInBooking(t *testing.T, db *repo.DB, trip *models.Trip, userID uint, ref string,
	status enums.BookingStatus, tickets bool, seatNos ...string) (*models.Booking, []models.BookingItem, []models.Ticket) {
	t.Helper()
	ctx := t.Context()
	b := bookingFor(t, db, userID, ref, time.Now().Add(time.Hour))
	setStatus(b, status)
	if err := repository.NewBookingRepository(db).CreateWithReference(ctx, b, fixedRef(ref), 1); err != nil {
		t.Fatalf("create booking: %v", err)
	}
	var ps []*models.BookingPassenger
	for i, seat := range seatNos {
		ps = append(ps, &models.BookingPassenger{BookingID: b.ID, Position: i + 1, FullName: "Pax " + seat, IDType: enums.IDDocNationalID, IDNumber: "1234567890123"})
	}
	if err := repository.NewBookingRepository(db).AddPassengers(ctx, ps); err != nil {
		t.Fatalf("passengers: %v", err)
	}
	var items []models.BookingItem
	for i, seat := range seatNos {
		var ts models.TripSeat
		if err := db.Conn(ctx).Where("trip_id = ? AND seat_no = ?", trip.ID, seat).First(&ts).Error; err != nil {
			t.Fatalf("trip seat %s: %v", seat, err)
		}
		items = append(items, models.BookingItem{
			BookingID: b.ID, PassengerID: ps[i].ID, TripID: trip.ID, TripSeatID: ts.ID,
			SeatNo: seat, LegIndex: 0, Price: decimal.RequireFromString("650.00"),
		})
	}
	if err := repository.NewBookingRepository(db).AddItems(ctx, items); err != nil {
		t.Fatalf("items: %v", err)
	}
	var ts []models.Ticket
	if tickets {
		for _, it := range items {
			ts = append(ts, models.Ticket{PublicID: id.New(), BookingID: b.ID, BookingItemID: it.ID, Status: enums.TicketStatusValid})
		}
		if err := repository.NewTicketRepository(db).CreateMany(ctx, ts); err != nil {
			t.Fatalf("tickets: %v", err)
		}
	}
	return b, items, ts
}

func checkIn(ticketID, tripID, staffID uint, at time.Time) models.TicketCheckIn {
	return models.TicketCheckIn{TicketID: ticketID, TripID: tripID, StaffUserID: staffID, Method: enums.CheckInMethodQR, CheckedInAt: at}
}

func TestCheckInRepo_ManifestSortsBySeatRow(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(time.Hour))
	u := newUser(t, db, "c@example.com")
	checkInBooking(t, db, trip, u.ID, "AAAAAA", enums.BookingStatusConfirmed, true, "10A", "2A", "2B")

	rows, err := repository.NewCheckInRepository(db).Manifest(ctx, trip.ID)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rows {
		got = append(got, r.SeatNo)
	}
	want := []string{"2A", "2B", "10A"}
	if len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("seats = %v, want %v", got, want)
	}
	if rows[0].PassengerName != "Pax 2A" || rows[0].BookingReference != "AAAAAA" || rows[0].BookingStatus != enums.BookingStatusConfirmed ||
		rows[0].TicketStatus != enums.TicketStatusValid || rows[0].CheckedInAt != nil || rows[0].StaffName != nil {
		t.Fatalf("row = %+v", rows[0])
	}
}

func TestCheckInRepo_ManifestPredicate(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(time.Hour))
	staff := newStaff(t, db, "s@example.com", "Checker", enums.StaffPresetChecker)
	u1, u2, u3 := newUser(t, db, "c1@example.com"), newUser(t, db, "c2@example.com"), newUser(t, db, "c3@example.com")

	_, _, ok := checkInBooking(t, db, trip, u1.ID, "AAAAAA", enums.BookingStatusConfirmed, true, "1A")
	_, _, cancelledPlain := checkInBooking(t, db, trip, u2.ID, "BBBBBB", enums.BookingStatusConfirmed, true, "1B")
	_, _, cancelledChecked := checkInBooking(t, db, trip, u3.ID, "CCCCCC", enums.BookingStatusConfirmed, true, "1C")
	// A pending booking has items but no tickets.
	u4 := newUser(t, db, "c4@example.com")
	checkInBooking(t, db, trip, u4.ID, "DDDDDD", enums.BookingStatusPendingPayment, false, "1D")

	mustExec(t, db, "UPDATE tickets SET status = 'cancelled' WHERE id IN (?, ?)", cancelledPlain[0].ID, cancelledChecked[0].ID)
	at := time.Now().UTC().Truncate(time.Microsecond)
	cir := repository.NewCheckInRepository(db)
	if err := cir.Create(ctx, []models.TicketCheckIn{checkIn(cancelledChecked[0].ID, trip.ID, staff.ID, at)}); err != nil {
		t.Fatal(err)
	}

	rows, err := cir.Manifest(ctx, trip.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].TicketID != ok[0].ID || rows[1].TicketID != cancelledChecked[0].ID {
		t.Fatalf("manifest = %+v, want the valid ticket and the checked-in cancelled one", rows)
	}
	r := rows[1]
	if r.CheckedInAt == nil || !r.CheckedInAt.Equal(at) || r.StaffName == nil || *r.StaffName != staff.Name ||
		r.StaffPublicID == nil || *r.StaffPublicID != staff.PublicID || r.Method == nil || *r.Method != enums.CheckInMethodQR ||
		r.TicketStatus != enums.TicketStatusCancelled {
		t.Fatalf("checked-in row = %+v", r)
	}
}

func TestCheckInRepo_CountsMatchManifest(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	dep := time.Now().Add(time.Hour)
	tripA := cat.Trip(t, cat.RouteAB, dep)
	tripB := cat.Trip(t, cat.RouteBA, dep)
	staff := newStaff(t, db, "s@example.com", "Checker", enums.StaffPresetChecker)
	u := newUser(t, db, "c@example.com")
	_, _, tsA := checkInBooking(t, db, tripA, u.ID, "AAAAAA", enums.BookingStatusConfirmed, true, "1A", "1B", "1C")
	_, _, tsB := checkInBooking(t, db, tripB, u.ID, "BBBBBB", enums.BookingStatusConfirmed, true, "1A", "1B")
	cir := repository.NewCheckInRepository(db)
	now := time.Now().UTC()
	if err := cir.Create(ctx, []models.TicketCheckIn{checkIn(tsA[0].ID, tripA.ID, staff.ID, now), checkIn(tsA[1].ID, tripA.ID, staff.ID, now), checkIn(tsB[0].ID, tripB.ID, staff.ID, now)}); err != nil {
		t.Fatal(err)
	}

	counts, err := cir.CountsByTrips(ctx, []uint{tripA.ID, tripB.ID})
	if err != nil {
		t.Fatal(err)
	}
	for _, trip := range []*models.Trip{tripA, tripB} {
		rows, err := cir.Manifest(ctx, trip.ID)
		if err != nil {
			t.Fatal(err)
		}
		done := 0
		for _, r := range rows {
			if r.CheckedInAt != nil {
				done++
			}
		}
		if c := counts[trip.ID]; c.Total != len(rows) || c.CheckedIn != done {
			t.Fatalf("trip %d: counts %+v, manifest %d/%d", trip.ID, c, done, len(rows))
		}
	}
	if counts[tripA.ID] != (repository.CheckInCount{CheckedIn: 2, Total: 3}) || counts[tripB.ID] != (repository.CheckInCount{CheckedIn: 1, Total: 2}) {
		t.Fatalf("counts = %+v", counts)
	}
}

func TestCheckInRepo_UniquePerTicket(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(time.Hour))
	staff := newStaff(t, db, "s@example.com", "Checker", enums.StaffPresetChecker)
	u := newUser(t, db, "c@example.com")
	_, _, ts := checkInBooking(t, db, trip, u.ID, "AAAAAA", enums.BookingStatusConfirmed, true, "1A")
	cir := repository.NewCheckInRepository(db)
	row := checkIn(ts[0].ID, trip.ID, staff.ID, time.Now().UTC())
	if err := cir.Create(ctx, []models.TicketCheckIn{row}); err != nil {
		t.Fatal(err)
	}
	row.ID = 0
	if err := cir.Create(ctx, []models.TicketCheckIn{row}); !errors.Is(err, repository.ErrTicketCheckedIn) {
		t.Fatalf("err = %v, want ErrTicketCheckedIn", err)
	}
}

func TestCheckInRepo_HistoryNewestFirst(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(time.Hour))
	staff := newStaff(t, db, "s@example.com", "Checker", enums.StaffPresetChecker)
	u := newUser(t, db, "c@example.com")
	b, _, ts := checkInBooking(t, db, trip, u.ID, "AAAAAA", enums.BookingStatusConfirmed, true, "1A", "1B")
	cir := repository.NewCheckInRepository(db)
	t0 := time.Now().UTC().Truncate(time.Microsecond)
	manual := checkIn(ts[1].ID, trip.ID, staff.ID, t0.Add(time.Minute))
	manual.Method = enums.CheckInMethodManual
	if err := cir.Create(ctx, []models.TicketCheckIn{checkIn(ts[0].ID, trip.ID, staff.ID, t0), manual}); err != nil {
		t.Fatal(err)
	}

	rows, err := cir.History(ctx, trip.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].SeatNo != "1B" || rows[1].SeatNo != "1A" {
		t.Fatalf("history = %+v", rows)
	}
	if rows[0].StaffName != staff.Name || rows[0].StaffPublicID != staff.PublicID || rows[0].Method != enums.CheckInMethodManual ||
		rows[0].PassengerName != "Pax 1B" || rows[0].BookingReference != "AAAAAA" || rows[0].BookingCancelled || !rows[0].CheckedInAt.Equal(t0.Add(time.Minute)) {
		t.Fatalf("row 0 = %+v", rows[0])
	}

	mustExec(t, db, "UPDATE bookings SET status = 'cancelled', cancellation_reason = 'admin', cancelled_at = now() WHERE id = ?", b.ID)
	rows, _ = cir.History(ctx, trip.ID)
	if len(rows) != 2 || !rows[0].BookingCancelled {
		t.Fatalf("after cancel = %+v", rows)
	}

	recs, err := cir.RecordsByTickets(ctx, []uint{ts[0].ID, ts[1].ID})
	if err != nil || len(recs) != 2 || recs[ts[1].ID].Method != enums.CheckInMethodManual || recs[ts[0].ID].StaffName != staff.Name {
		t.Fatalf("records = %+v, %v", recs, err)
	}
	times, err := cir.TimesByBooking(ctx, b.ID)
	if err != nil || len(times) != 2 || !times[ts[0].ID].Equal(t0) {
		t.Fatalf("times = %+v, %v", times, err)
	}
}

func TestCheckInRepo_DeleteAllUsersWithCheckIns(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(time.Hour))
	staff := newStaff(t, db, "s@example.com", "Checker", enums.StaffPresetChecker)
	u := newUser(t, db, "c@example.com")
	_, _, ts := checkInBooking(t, db, trip, u.ID, "AAAAAA", enums.BookingStatusConfirmed, true, "1A")
	if err := repository.NewCheckInRepository(db).Create(ctx, []models.TicketCheckIn{checkIn(ts[0].ID, trip.ID, staff.ID, time.Now().UTC())}); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("DELETE FROM users").Error; err != nil {
		t.Fatalf("DELETE FROM users: %v", err)
	}
	if n := countRows(t, db, "SELECT count(*) FROM ticket_check_ins"); n != 0 {
		t.Fatalf("check-ins left = %d", n)
	}
}

func TestTicketRepo_MarkUsedOnlyValid(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(time.Hour))
	u := newUser(t, db, "c@example.com")
	_, _, ts := checkInBooking(t, db, trip, u.ID, "AAAAAA", enums.BookingStatusConfirmed, true, "1A", "1B")
	mustExec(t, db, "UPDATE tickets SET status = 'cancelled' WHERE id = ?", ts[1].ID)

	r := repository.NewTicketRepository(db)
	if err := r.MarkUsed(ctx, []uint{ts[0].ID, ts[1].ID}); err != nil {
		t.Fatal(err)
	}
	got, err := r.ListByPublicIDs(ctx, []string{ts[0].PublicID, ts[1].PublicID, "missing"})
	if err != nil || len(got) != 2 {
		t.Fatalf("ListByPublicIDs = %+v, %v", got, err)
	}
	for _, tk := range got {
		want := enums.TicketStatusUsed
		if tk.ID == ts[1].ID {
			want = enums.TicketStatusCancelled
		}
		if tk.Status != want {
			t.Fatalf("ticket %d = %s, want %s", tk.ID, tk.Status, want)
		}
	}
}

func TestTripRepo_LockForShareBlocksUpdate(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().Add(time.Hour))
	r := repository.NewTripRepository(db)

	if _, err := r.LockForShare(ctx, 999999); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("missing = %v, want ErrNotFound", err)
	}

	locked, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		done <- db.InTx(ctx, func(ctx context.Context) error {
			if _, err := r.LockForShare(ctx, trip.ID); err != nil {
				return err
			}
			close(locked)
			<-release
			return nil
		})
	}()
	<-locked

	blocked := make(chan error, 1)
	go func() {
		blocked <- db.InTx(ctx, func(ctx context.Context) error {
			_, err := r.FindByIDForUpdate(ctx, trip.ID)
			return err
		})
	}()
	select {
	case err := <-blocked:
		t.Fatalf("FOR UPDATE returned while FOR SHARE was held: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-blocked:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("FOR UPDATE still blocked after the share lock was released")
	}
}
