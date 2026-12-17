//go:build integration

package usecase

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ticketqr"
)

var checkInQRSecret = []byte("0123456789abcdef0123456789abcdef")

func (e *holdEnv) checkInUC() CheckInUsecase {
	return NewCheckInUsecase(CheckInDeps{
		Tx: e.db, Trips: repository.NewTripRepository(e.db), Bookings: repository.NewBookingRepository(e.db),
		Orders:  repository.NewOrderRepository(e.db),
		Tickets: repository.NewTicketRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
		CheckIns: repository.NewCheckInRepository(e.db), Access: repository.NewStaffAccessRepository(e.db),
		QRSecret: checkInQRSecret, Clock: e.clk.Now,
	})
}

// checkInDirect records a check-in by direct insert and marks the ticket used.
func (e *holdEnv) checkInDirect(t *testing.T, tk models.Ticket, tripID, staffID uint) {
	t.Helper()
	if err := repository.NewCheckInRepository(e.db).Create(t.Context(), []models.TicketCheckIn{{
		TicketID: tk.ID, TripID: tripID, StaffUserID: staffID, Method: enums.CheckInMethodQR, CheckedInAt: e.clk.Now(),
	}}); err != nil {
		t.Fatal(err)
	}
	if err := repository.NewTicketRepository(e.db).MarkUsed(t.Context(), []uint{tk.ID}); err != nil {
		t.Fatal(err)
	}
}

func TestCheckInVerify_Valid(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A")).Bookings[0]
	tk := e.ticketsOf(t, b.PublicID)[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	v, err := e.checkInUC().Verify(t.Context(), staff, trip.PublicID, ticketqr.Sign(checkInQRSecret, tk.PublicID))
	if err != nil {
		t.Fatal(err)
	}
	if v.Outcome != enums.CheckInValid || v.TicketID != tk.PublicID || v.SeatNo != "1A" || v.BookingID != b.PublicID ||
		v.BookingReference != b.Reference || v.PassengerName == "" || v.PaymentStatus != enums.PaymentStatusSucceeded ||
		v.BookingStatus != enums.BookingStatusConfirmed || v.CheckIn != nil || v.RealTrip != nil || v.OpensAt != nil {
		t.Fatalf("view = %+v", v)
	}
}

func TestCheckInVerify_TamperedAndUnknown(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A")).Bookings[0]
	tk := e.ticketsOf(t, b.PublicID)[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	uc := e.checkInUC()

	tok := []byte(ticketqr.Sign(checkInQRSecret, tk.PublicID))
	if tok[len(tok)-2] == 'A' {
		tok[len(tok)-2] = 'B'
	} else {
		tok[len(tok)-2] = 'A'
	}
	unknown := ticketqr.Sign(checkInQRSecret, "01ARZ3NDEKTSV4RRFFQ69G5FAV")
	for name, token := range map[string]string{"tampered": string(tok), "unknown": unknown, "garbage": "nope"} {
		v, err := uc.Verify(t.Context(), staff, trip.PublicID, token)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if want := (CheckInTicketView{Outcome: enums.CheckInInvalidCode}); *v != want {
			t.Fatalf("%s: view = %+v", name, v)
		}
	}
}

func TestCheckInVerify_WrongTripNamesRealTrip(t *testing.T) {
	e := newHoldEnv(t)
	a := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(5*time.Hour))
	bk := e.paidOn(t, e.customer(t, "c@example.com"), leg(a, "1A")).Bookings[0]
	tk := e.ticketsOf(t, bk.PublicID)[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	v, err := e.checkInUC().Verify(t.Context(), staff, b.PublicID, ticketqr.Sign(checkInQRSecret, tk.PublicID))
	if err != nil {
		t.Fatal(err)
	}
	if v.Outcome != enums.CheckInWrongTrip || v.RealTrip == nil || v.RealTrip.PublicID != a.PublicID || v.TicketID != tk.PublicID {
		t.Fatalf("view = %+v", v)
	}
}

// A Checker who scans a ticket of a trip they do not cover learns only that
// it is the wrong trip: no passenger, booking or trip (SEC-03, SEC-05), as
// Lookup answers a reference on another trip with BOOKING_NOT_FOUND. Once
// they cover that trip too, the full view comes back.
func TestCheckInVerify_WrongTripOutsideScopeRevealsNothing(t *testing.T) {
	e := newHoldEnv(t)
	a := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(5*time.Hour))
	bk := e.paidOn(t, e.customer(t, "c@example.com"), leg(a, "1A")).Bookings[0]
	tk := e.ticketsOf(t, bk.PublicID)[0]
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	chk := e.statusActor(t, "ck@example.com", enums.StaffPresetChecker)
	access := repository.NewStaffAccessRepository(e.db)
	if err := access.AddHomeStation(t.Context(), chk.ID, e.cat.StationB.ID, admin.ID, holdNow); err != nil {
		t.Fatal(err)
	}
	uc := e.checkInUC()
	tok := ticketqr.Sign(checkInQRSecret, tk.PublicID)
	v, err := uc.Verify(t.Context(), chk, b.PublicID, tok)
	if err != nil {
		t.Fatal(err)
	}
	if want := (CheckInTicketView{Outcome: enums.CheckInWrongTrip}); *v != want {
		t.Fatalf("out of scope view = %+v", v)
	}
	if err := access.AddHomeStation(t.Context(), chk.ID, e.cat.StationA.ID, admin.ID, holdNow); err != nil {
		t.Fatal(err)
	}
	v, err = uc.Verify(t.Context(), chk, b.PublicID, tok)
	if err != nil {
		t.Fatal(err)
	}
	if v.Outcome != enums.CheckInWrongTrip || v.RealTrip == nil || v.RealTrip.PublicID != a.PublicID || v.PassengerName == "" {
		t.Fatalf("in scope view = %+v", v)
	}
}

func TestCheckInVerify_TooEarlyGivesOpensAt(t *testing.T) {
	e := newHoldEnv(t)
	dep := holdNow.Add(3 * time.Hour)
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A")).Bookings[0]
	tk := e.ticketsOf(t, b.PublicID)[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	v, err := e.checkInUC().Verify(t.Context(), staff, trip.PublicID, ticketqr.Sign(checkInQRSecret, tk.PublicID))
	if err != nil {
		t.Fatal(err)
	}
	if v.Outcome != enums.CheckInTooEarly || v.OpensAt == nil || !v.OpensAt.Equal(dep.Add(-2*time.Hour)) {
		t.Fatalf("view = %+v", v)
	}
}

func TestCheckInVerify_AlreadyCheckedInCarriesRecord(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A")).Bookings[0]
	tk := e.ticketsOf(t, b.PublicID)[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	e.checkInDirect(t, tk, trip.ID, staff.ID)
	v, err := e.checkInUC().Verify(t.Context(), staff, trip.PublicID, ticketqr.Sign(checkInQRSecret, tk.PublicID))
	if err != nil {
		t.Fatal(err)
	}
	if v.Outcome != enums.CheckInAlreadyCheckedIn || v.CheckIn == nil || v.CheckIn.StaffID != staff.PublicID || v.CheckIn.StaffName != staff.Name {
		t.Fatalf("view = %+v", v)
	}
}

func TestCheckInManifest_AdminAndCounts(t *testing.T) {
	e := newHoldEnv(t)
	dep := holdNow.Add(3 * time.Hour)
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	b1 := e.paidOn(t, e.customer(t, "c1@example.com"), leg(trip, "2B", "1A")).Bookings[0]
	e.paidOn(t, e.customer(t, "c2@example.com"), leg(trip, "1C"))
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	e.checkInDirect(t, e.ticketsOf(t, b1.PublicID)[0], trip.ID, staff.ID)
	admin := e.admin(t, "Admin", "a@example.com")

	m, err := e.checkInUC().Manifest(t.Context(), *admin, trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if m.Total != 3 || m.CheckedIn != 1 || len(m.Rows) != 3 || !m.OpensAt.Equal(dep.Add(-2*time.Hour)) ||
		!m.ServerTime.Equal(holdNow) || m.Trip.PublicID != trip.PublicID {
		t.Fatalf("manifest = %+v", m)
	}
	if len(m.AllowedSteps) != 0 || m.Overdue {
		t.Fatalf("allowedSteps = %v overdue = %v, want none/false 3h before departure", m.AllowedSteps, m.Overdue)
	}
	var seats []string
	checked := 0
	for _, r := range m.Rows {
		seats = append(seats, r.SeatNo)
		if r.CheckIn != nil {
			checked++
			if r.CheckIn.StaffID != staff.PublicID {
				t.Fatalf("staff id = %q", r.CheckIn.StaffID)
			}
		}
	}
	if seats[0] != "1A" || seats[1] != "1C" || seats[2] != "2B" || checked != 1 {
		t.Fatalf("seats = %v checked = %d", seats, checked)
	}

	h, err := e.checkInUC().History(t.Context(), *admin, trip.PublicID)
	if err != nil || len(h) != 1 || h[0].StaffID != staff.PublicID || h[0].BookingCancelled {
		t.Fatalf("history = %+v, %v", h, err)
	}
}

// The manifest carries the bus layout (positions only) read with its rows,
// so the Staff seat view needs no second request (MAN-02).
func TestCheckInManifest_Layout(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour)) // 2-2, 10 rows
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	v, err := e.checkInUC().Manifest(t.Context(), staff, trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if v.Layout.Rows != 10 || v.Layout.AisleAfterCol != 1 || len(v.Layout.Seats) != 40 {
		t.Fatalf("layout = rows %d aisle %d seats %d, want 10, 1, 40", v.Layout.Rows, v.Layout.AisleAfterCol, len(v.Layout.Seats))
	}
	if v.Layout.Seats[0] != (ManifestSeatView{SeatNo: "1A", Row: 1, Col: 0}) {
		t.Errorf("first seat = %+v", v.Layout.Seats[0])
	}
}

func TestCheckInManifest_CheckerOutOfScope404(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	checker := e.statusActor(t, "ck@example.com", enums.StaffPresetChecker)
	uc := e.checkInUC()
	tok := ticketqr.Sign(checkInQRSecret, "01ARZ3NDEKTSV4RRFFQ69G5FAV")
	if _, err := uc.Manifest(t.Context(), checker, trip.PublicID); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Fatalf("Manifest err = %v", err)
	}
	if _, err := uc.History(t.Context(), checker, trip.PublicID); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Fatalf("History err = %v", err)
	}
	if _, err := uc.Verify(t.Context(), checker, trip.PublicID, tok); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Fatalf("Verify err = %v", err)
	}
	if _, err := uc.Manifest(t.Context(), checker, "01ARZ3NDEKTSV4RRFFQ69G5FAV"); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Fatalf("unknown trip err = %v", err)
	}
}

func checkInIn(method enums.CheckInMethod, ts ...models.Ticket) CheckInInput {
	in := CheckInInput{Method: method}
	for _, tk := range ts {
		in.TicketIDs = append(in.TicketIDs, tk.PublicID)
	}
	return in
}

func (e *holdEnv) checkInRowCount(t *testing.T) int64 {
	t.Helper()
	var n int64
	if err := e.db.Raw(`SELECT count(*) FROM ticket_check_ins`).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCheckInLookup_FindsAndNormalizes(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "2B", "1A")).Bookings[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	uc := e.checkInUC()

	v, err := uc.Lookup(t.Context(), staff, trip.PublicID, " "+strings.ToLower(b.Reference)+" ")
	if err != nil {
		t.Fatal(err)
	}
	if v.BookingID != b.PublicID || v.BookingReference != b.Reference || v.BookingStatus != enums.BookingStatusConfirmed ||
		v.PaymentStatus != enums.PaymentStatusSucceeded || v.Outcome != nil || len(v.Tickets) != 2 {
		t.Fatalf("lookup = %+v", v)
	}
	for i, want := range []string{"1A", "2B"} {
		tk := v.Tickets[i]
		if tk.Outcome != enums.CheckInValid || tk.SeatNo != want || tk.TicketID == "" || tk.PassengerName == "" ||
			tk.BookingReference != b.Reference || tk.CheckIn != nil {
			t.Fatalf("ticket %d = %+v", i, tk)
		}
	}

	_, err = uc.Lookup(t.Context(), staff, trip.PublicID, "   ")
	requireField(t, asAppError(t, err), "reference", "REQUIRED")
}

func TestCheckInLookup_OtherTripAndUnknownSame(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	other := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(5*time.Hour))
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(other, "1A")).Bookings[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	uc := e.checkInUC()
	for _, ref := range []string{b.Reference, "ZZZZZZ"} {
		if _, err := uc.Lookup(t.Context(), staff, trip.PublicID, ref); !errors.Is(err, apperror.ErrBookingNotFound) {
			t.Fatalf("%s: err = %v, want BOOKING_NOT_FOUND", ref, err)
		}
	}
}

func TestCheckInManifest_StatusStepAndOverdue(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	e.paidOn(t, e.customer(t, "c1@example.com"), leg(trip, "1A"))
	dep := holdNow.Add(-time.Minute)
	if err := e.db.Exec(`UPDATE trips SET departure_at = ?, arrival_at = ? WHERE id = ?`, dep, dep.Add(2*time.Hour), trip.ID).Error; err != nil {
		t.Fatal(err)
	}
	admin := e.admin(t, "Admin", "a@example.com")
	m, err := e.checkInUC().Manifest(t.Context(), *admin, trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.AllowedSteps) != 1 || m.AllowedSteps[0] != enums.TripStatusDeparted || !m.Overdue {
		t.Fatalf("allowedSteps = %v overdue = %v, want [departed]/true", m.AllowedSteps, m.Overdue)
	}
}

func TestCheckInLookup_CancelledTripBeatsNotPaid(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	u := e.customer(t, "c@example.com")
	b := e.mustOrder(t, u, e.mustHold(t, u, leg(trip, "1A"))).Bookings[0]
	if err := e.db.Exec(`UPDATE trips SET status = 'cancelled' WHERE id = ?`, trip.ID).Error; err != nil {
		t.Fatal(err)
	}
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	v, err := e.checkInUC().Lookup(t.Context(), staff, trip.PublicID, b.Reference)
	if err != nil {
		t.Fatal(err)
	}
	if v.Outcome == nil || *v.Outcome != enums.CheckInTripCancelled || len(v.Tickets) != 0 {
		t.Fatalf("lookup = %+v, want trip_cancelled", v)
	}
}

func TestCheckInLookup_PendingIsNotPaid(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	u := e.customer(t, "c@example.com")
	b := e.mustOrder(t, u, e.mustHold(t, u, leg(trip, "1A"))).Bookings[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	v, err := e.checkInUC().Lookup(t.Context(), staff, trip.PublicID, b.Reference)
	if err != nil {
		t.Fatal(err)
	}
	if v.Outcome == nil || *v.Outcome != enums.CheckInNotPaid || len(v.Tickets) != 0 ||
		v.BookingStatus != enums.BookingStatusPendingPayment || v.BookingID != b.PublicID {
		t.Fatalf("lookup = %+v", v)
	}
}

func TestCheckIn_SingleThenAlready(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A", "1B")).Bookings[0]
	tk := e.ticketsOf(t, b.PublicID)[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	uc := e.checkInUC()

	got, err := uc.CheckIn(t.Context(), staff, trip.PublicID, checkInIn(enums.CheckInMethodManual, tk))
	if err != nil {
		t.Fatal(err)
	}
	first := CheckInRecordView{At: holdNow, StaffID: staff.PublicID, StaffName: staff.Name, Method: enums.CheckInMethodManual}
	if len(got) != 1 || got[0].Outcome != enums.CheckInCheckedIn || got[0].TicketID != tk.PublicID ||
		got[0].CheckIn == nil || !got[0].CheckIn.At.Equal(first.At) || got[0].CheckIn.StaffID != first.StaffID ||
		got[0].CheckIn.StaffName != first.StaffName || got[0].CheckIn.Method != first.Method {
		t.Fatalf("first = %+v", got)
	}
	var status enums.TicketStatus
	if err := e.db.Raw(`SELECT status FROM tickets WHERE id = ?`, tk.ID).Scan(&status).Error; err != nil || status != enums.TicketStatusUsed {
		t.Fatalf("ticket status = %s, %v", status, err)
	}
	var rows []models.TicketCheckIn
	if err := e.db.Where("ticket_id = ?", tk.ID).Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Method != enums.CheckInMethodManual || rows[0].StaffUserID != staff.ID || rows[0].TripID != trip.ID {
		t.Fatalf("check-in rows = %+v", rows)
	}

	e.clk.Advance(time.Minute)
	again, err := uc.CheckIn(t.Context(), staff, trip.PublicID, checkInIn(enums.CheckInMethodQR, tk))
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 1 || again[0].Outcome != enums.CheckInAlreadyCheckedIn || again[0].CheckIn == nil ||
		!again[0].CheckIn.At.Equal(holdNow) || again[0].CheckIn.StaffID != staff.PublicID ||
		again[0].CheckIn.Method != enums.CheckInMethodManual {
		t.Fatalf("second = %+v", again)
	}
	if n := e.checkInRowCount(t); n != 1 {
		t.Fatalf("check-in rows = %d", n)
	}
}

func TestCheckIn_WholeBookingSkipsChecked(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1C", "1A", "1B")).Bookings[0]
	ts := e.ticketsOf(t, b.PublicID)
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	other := e.statusActor(t, "o@example.com", enums.StaffPresetSupervisor)
	e.checkInDirect(t, ts[1], trip.ID, other.ID)

	got, err := e.checkInUC().CheckIn(t.Context(), staff, trip.PublicID, checkInIn(enums.CheckInMethodManual, ts[2], ts[0], ts[1]))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("results = %+v", got)
	}
	bySeat := map[string]CheckInTicketView{}
	for i, want := range []string{"1A", "1B", "1C"} {
		if got[i].SeatNo != want {
			t.Fatalf("result %d seat = %s, want %s (seat order)", i, got[i].SeatNo, want)
		}
		bySeat[got[i].SeatNo] = got[i]
	}
	skipped := 0
	for _, r := range got {
		switch {
		case r.TicketID == ts[1].PublicID:
			skipped++
			if r.Outcome != enums.CheckInAlreadyCheckedIn || r.CheckIn == nil || r.CheckIn.StaffID != other.PublicID {
				t.Fatalf("skipped = %+v", r)
			}
		case r.Outcome != enums.CheckInCheckedIn || r.CheckIn == nil || r.CheckIn.StaffID != staff.PublicID:
			t.Fatalf("checked = %+v", r)
		}
	}
	if skipped != 1 || e.checkInRowCount(t) != 3 {
		t.Fatalf("skipped = %d rows = %d", skipped, e.checkInRowCount(t))
	}
}

// gatedCheckIns holds the first RecordsByTickets caller inside its
// transaction until release is closed, so a second check-in surely overlaps it.
type gatedCheckIns struct {
	repository.CheckInRepository
	first        atomic.Bool
	in, released chan struct{}
}

func (g *gatedCheckIns) RecordsByTickets(ctx context.Context, ids []uint) (map[uint]repository.CheckInRecordRow, error) {
	out, err := g.CheckInRepository.RecordsByTickets(ctx, ids)
	if g.first.CompareAndSwap(false, true) {
		close(g.in)
		<-g.released
	}
	return out, err
}

// waitForLockWait polls until some backend of the test database waits on a
// lock, or fails after 10s. It counts every backend of the database, so it
// relies on integration tests running with -p 1 (no other package's tests
// sharing bluebus_test at the same time).
func (e *holdEnv) waitForLockWait(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var n int64
		if err := e.db.Raw(`SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&n).Error; err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("no backend waited on a lock")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestCheckIn_Concurrent(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A")).Bookings[0]
	tk := e.ticketsOf(t, b.PublicID)[0]
	actors := []models.User{
		e.statusActor(t, "s1@example.com", enums.StaffPresetSupervisor),
		e.statusActor(t, "s2@example.com", enums.StaffPresetSupervisor),
	}
	gate := &gatedCheckIns{
		CheckInRepository: repository.NewCheckInRepository(e.db),
		in:                make(chan struct{}), released: make(chan struct{}),
	}
	uc := NewCheckInUsecase(CheckInDeps{
		Tx: e.db, Trips: repository.NewTripRepository(e.db), Bookings: repository.NewBookingRepository(e.db),
		Orders:  repository.NewOrderRepository(e.db),
		Tickets: repository.NewTicketRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
		CheckIns: gate, Access: repository.NewStaffAccessRepository(e.db), QRSecret: checkInQRSecret, Clock: e.clk.Now,
	})

	// Both goroutines end before the test returns, also on failure.
	results := make([][]CheckInTicketView, 2)
	errs := make([]error, 2)
	done := make(chan struct{})
	defer func() { <-done }()
	var once sync.Once
	release := func() { once.Do(func() { close(gate.released) }) }
	defer release()
	go func() {
		defer close(done)
		startTogether(2, func(i int) {
			results[i], errs[i] = uc.CheckIn(t.Context(), actors[i], trip.PublicID, checkInIn(enums.CheckInMethodQR, tk))
		})
	}()
	// The first check-in has read "no check-in yet" inside its transaction;
	// the other must now be blocked on a lock (the booking row) before it
	// reads anything. Then let the first commit.
	select {
	case <-gate.in:
	case <-done:
		t.Fatalf("no check-in reached the read: %v", errs)
	}
	e.waitForLockWait(t)
	release()
	<-done

	for i, err := range errs {
		if err != nil {
			t.Fatalf("actor %d: %v", i, err)
		}
		if len(results[i]) != 1 {
			t.Fatalf("actor %d: results = %+v", i, results[i])
		}
	}
	winner, loser := 0, 1
	if results[1][0].Outcome == enums.CheckInCheckedIn {
		winner, loser = 1, 0
	}
	w, l := results[winner][0], results[loser][0]
	if w.Outcome != enums.CheckInCheckedIn || l.Outcome != enums.CheckInAlreadyCheckedIn ||
		l.CheckIn == nil || l.CheckIn.StaffID != actors[winner].PublicID {
		t.Fatalf("winner = %+v loser = %+v", w, l)
	}
	if n := e.checkInRowCount(t); n != 1 {
		t.Fatalf("check-in rows = %d", n)
	}
}

func TestCheckIn_RacesDeparted(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A")).Bookings[0]
	tk := e.ticketsOf(t, b.PublicID)[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	uc := e.checkInUC()
	trips := repository.NewTripRepository(e.db)

	// Every goroutine finishes before the test returns, also on failure:
	// release lets tx A commit, then wg waits for the check-in.
	var wg sync.WaitGroup
	defer wg.Wait()
	locked, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	releaseA := func() { once.Do(func() { close(release) }) }
	defer releaseA()

	txDone := make(chan error, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		txDone <- e.db.InTx(t.Context(), func(ctx context.Context) error {
			if _, err := trips.FindByIDForUpdate(ctx, trip.ID); err != nil {
				return err
			}
			close(locked)
			<-release
			return trips.SetStatus(ctx, trip.ID, enums.TripStatusDeparted)
		})
	}()
	select {
	case <-locked:
	case err := <-txDone:
		t.Fatalf("tx A: %v", err)
	}

	type result struct {
		views []CheckInTicketView
		err   error
	}
	res := make(chan result, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		v, err := uc.CheckIn(t.Context(), staff, trip.PublicID, checkInIn(enums.CheckInMethodQR, tk))
		res <- result{v, err}
	}()
	select {
	case r := <-res:
		t.Fatalf("check-in did not wait for the trip lock: %+v", r)
	case <-time.After(200 * time.Millisecond):
	}
	releaseA()
	if err := <-txDone; err != nil {
		t.Fatalf("tx A: %v", err)
	}
	r := <-res
	if r.err != nil {
		t.Fatal(r.err)
	}
	if len(r.views) != 1 || r.views[0].Outcome != enums.CheckInDeparted || r.views[0].CheckIn != nil {
		t.Fatalf("views = %+v", r.views)
	}
	if n := e.checkInRowCount(t); n != 0 {
		t.Fatalf("check-in rows = %d", n)
	}
}

func TestCheckIn_RejectsBadInput(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b1 := e.paidOn(t, e.customer(t, "c1@example.com"), leg(trip, "1A")).Bookings[0]
	b2 := e.paidOn(t, e.customer(t, "c2@example.com"), leg(trip, "1B")).Bookings[0]
	t1, t2 := e.ticketsOf(t, b1.PublicID)[0], e.ticketsOf(t, b2.PublicID)[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	uc := e.checkInUC()

	seven := make([]string, 7)
	for i := range seven {
		seven[i] = id.New()
	}
	for name, ids := range map[string][]string{
		"none":         nil,
		"seven":        seven,
		"duplicate":    {t1.PublicID, t1.PublicID},
		"two bookings": {t1.PublicID, t2.PublicID},
		"unknown":      {t1.PublicID, id.New()},
	} {
		_, err := uc.CheckIn(t.Context(), staff, trip.PublicID, CheckInInput{TicketIDs: ids, Method: enums.CheckInMethodManual})
		if err == nil {
			t.Fatalf("%s: no error", name)
		}
		requireField(t, asAppError(t, err), "ticketIds", "INVALID_VALUE")
	}
	_, err := uc.CheckIn(t.Context(), staff, trip.PublicID, CheckInInput{TicketIDs: []string{t1.PublicID}, Method: "nfc"})
	if err == nil {
		t.Fatal("nfc: no error")
	}
	requireField(t, asAppError(t, err), "method", "INVALID_VALUE")
	if n := e.checkInRowCount(t); n != 0 {
		t.Fatalf("check-in rows = %d", n)
	}
}

func TestCheckIn_CheckerOutOfScope404(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A")).Bookings[0]
	tk := e.ticketsOf(t, b.PublicID)[0]
	checker := e.statusActor(t, "ck@example.com", enums.StaffPresetChecker)
	uc := e.checkInUC()
	if _, err := uc.Lookup(t.Context(), checker, trip.PublicID, b.Reference); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Fatalf("Lookup err = %v", err)
	}
	if _, err := uc.CheckIn(t.Context(), checker, trip.PublicID, checkInIn(enums.CheckInMethodQR, tk)); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Fatalf("CheckIn err = %v", err)
	}
	if _, err := uc.CheckIn(t.Context(), checker, id.New(), checkInIn(enums.CheckInMethodQR, tk)); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Fatalf("unknown trip err = %v", err)
	}
	// Ticket IDs are not resolved before the access check: an unknown or
	// mixed-booking ID still answers TRIP_NOT_FOUND, not VALIDATION_FAILED.
	if _, err := uc.CheckIn(t.Context(), checker, trip.PublicID, CheckInInput{
		TicketIDs: []string{id.New()}, Method: enums.CheckInMethodQR,
	}); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Fatalf("unknown ticket err = %v", err)
	}
	if _, err := uc.Lookup(t.Context(), checker, trip.PublicID, "ZZZZZZ"); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Fatalf("Lookup unknown reference err = %v", err)
	}
	if n := e.checkInRowCount(t); n != 0 {
		t.Fatalf("check-in rows = %d", n)
	}
}

func TestCheckIn_CancelledAfterCheckInStaysOnManifest(t *testing.T) {
	e := newHoldEnv(t)
	out := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	ret := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(5*time.Hour))
	o := e.paidOn(t, e.customer(t, "c@example.com"), leg(out, "1A"), leg(ret, "1A"))
	b, rb := o.Bookings[0], o.Bookings[1]
	outTicket, retTicket := e.ticketsOf(t, b.PublicID)[0], e.ticketsOf(t, rb.PublicID)[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	uc := e.checkInUC()
	// The return booking's ticket on the outbound trip is wrong_trip and names
	// its trip.
	wrong, err := uc.Verify(t.Context(), staff, out.PublicID, ticketqr.Sign(checkInQRSecret, retTicket.PublicID))
	if err != nil || wrong.Outcome != enums.CheckInWrongTrip || wrong.RealTrip == nil || wrong.RealTrip.PublicID != ret.PublicID {
		t.Fatalf("verify return ticket = %+v, %v", wrong, err)
	}
	got, err := uc.CheckIn(t.Context(), staff, out.PublicID, checkInIn(enums.CheckInMethodQR, outTicket))
	if err != nil || len(got) != 1 || got[0].Outcome != enums.CheckInCheckedIn || got[0].TicketID != outTicket.PublicID {
		t.Fatalf("check-in = %+v, %v", got, err)
	}
	// The operator then cancels the outbound trip: the checked-in booking is
	// cancelled (its ticket too), its check-in row stays as the boarding
	// record, and the return booking is untouched.
	admin := e.admin(t, "Admin", "a@example.com")
	if _, err := e.tripOps().CancelTrip(t.Context(), admin.ID, out.PublicID); err != nil {
		t.Fatalf("CancelTrip: %v", err)
	}
	e.requireTripCancelled(t, b.PublicID)
	if s := e.bookingRow(t, rb.PublicID).Status; s != enums.BookingStatusConfirmed {
		t.Errorf("return booking = %s, want confirmed", s)
	}
	if n := e.checkInRowCount(t); n != 1 {
		t.Errorf("check-in rows = %d, want 1", n)
	}
	m, err := uc.Manifest(t.Context(), *admin, out.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if m.CheckedIn != 1 || m.Total != 1 || len(m.Rows) != 1 || !m.Rows[0].BookingCancelled || m.Rows[0].CheckIn == nil ||
		m.Rows[0].TicketID != outTicket.PublicID {
		t.Fatalf("manifest = %+v", m)
	}
}

func TestCheckIn_BookingOnOtherTripIsUnknown(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	other := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(5*time.Hour))
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(other, "1A")).Bookings[0]
	tk := e.ticketsOf(t, b.PublicID)[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)

	got, err := e.checkInUC().CheckIn(t.Context(), staff, trip.PublicID, checkInIn(enums.CheckInMethodManual, tk))
	if got != nil {
		t.Fatalf("views = %+v, want none", got)
	}
	requireField(t, asAppError(t, err), "ticketIds", "INVALID_VALUE")
	if n := e.checkInRowCount(t); n != 0 {
		t.Fatalf("check-in rows = %d", n)
	}
}

func TestStaffTrips_CheckInCounts(t *testing.T) {
	e := newHoldEnv(t)
	day := clock.StartOfDay(holdNow)
	dep := day.Add(13 * time.Hour)
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A", "1B", "1C")).Bookings[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	e.checkInDirect(t, e.ticketsOf(t, b.PublicID)[0], trip.ID, staff.ID)

	_, views := staffTripIDs(t, e, staff, "")
	if len(views) != 1 {
		t.Fatalf("views = %d", len(views))
	}
	v := views[0]
	if v.Passengers != 3 || v.CheckedIn != 1 || !v.CheckInOpensAt.Equal(dep.Add(-2*time.Hour)) {
		t.Fatalf("passengers %d, checked in %d, opens %v", v.Passengers, v.CheckedIn, v.CheckInOpensAt)
	}
}

func TestStaffUpcomingTrips_Window(t *testing.T) {
	e := newHoldEnv(t)
	day := clock.StartOfDay(holdNow)
	_ = e.cat.Trip(t, e.cat.RouteAB, day.Add(9*time.Hour))
	d1 := e.cat.Trip(t, e.cat.RouteAB, day.AddDate(0, 0, 1).Add(6*time.Hour))
	d7 := e.cat.Trip(t, e.cat.RouteAB, day.AddDate(0, 0, 7).Add(6*time.Hour))
	_ = e.cat.Trip(t, e.cat.RouteBA, day.AddDate(0, 0, 8).Add(6*time.Hour))
	sup := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	got, err := e.tripOps().StaffUpcomingTrips(t.Context(), sup)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, len(got))
	for i, v := range got {
		ids[i] = v.Trip.PublicID
		if v.CarriedOver {
			t.Errorf("%s carried over", v.Trip.PublicID)
		}
	}
	if !sameIDs(ids, d1.PublicID, d7.PublicID) {
		t.Fatalf("upcoming = %v, want [%s %s]", ids, d1.PublicID, d7.PublicID)
	}
	chk := e.statusActor(t, "c@example.com", enums.StaffPresetChecker)
	empty, err := e.tripOps().StaffUpcomingTrips(t.Context(), chk)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("checker = %v, %v", empty, err)
	}
}

func TestGetBooking_CheckedInAt(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	u := e.customer(t, "c@example.com")
	b := e.paidOn(t, u, leg(trip, "1A", "1B")).Bookings[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	tks := e.ticketsOf(t, b.PublicID)
	e.checkInDirect(t, tks[0], trip.ID, staff.ID)

	check := func(label string) {
		t.Helper()
		v, err := e.bk.GetBooking(t.Context(), u.ID, b.PublicID)
		if err != nil {
			t.Fatal(err)
		}
		by := map[string]*time.Time{}
		for _, tv := range v.Tickets {
			by[tv.PublicID] = tv.CheckedInAt
		}
		if by[tks[0].PublicID] == nil || !by[tks[0].PublicID].Equal(holdNow) || by[tks[1].PublicID] != nil {
			t.Fatalf("%s: checkedInAt = %v", label, by)
		}
	}
	check("confirmed")

	admin := e.admin(t, "Admin", "admin@example.com")
	if _, err := e.tripOps().CancelTrip(t.Context(), admin.ID, trip.PublicID); err != nil {
		t.Fatal(err)
	}
	check("trip cancelled")
}

// The payment status on a verdict is the booking's own (from its order's
// attempts and its own refund): after the return booking of a paid round trip
// is refunded, its tickets read refunded while the outbound's read succeeded.
func TestCheckIn_PaymentStatusFromOrder(t *testing.T) {
	e := newPayEnv(t)
	e.payOrder(t)
	ret := e.retBooking()
	v, err := e.requestOn(t.Context(), ret.PublicID)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	admin := e.admin(t, "Admin", "a@example.com")
	if _, err := e.reviewUC(e.clk.Now).Approve(t.Context(), admin.ID, v.Cancellation.Request.PublicID); err != nil {
		t.Fatalf("approve: %v", err)
	}
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	uc := e.checkInUC()

	retTicket := e.ticketsOf(t, ret.PublicID)[0]
	got, err := uc.Verify(t.Context(), staff, e.ret.PublicID, ticketqr.Sign(checkInQRSecret, retTicket.PublicID))
	if err != nil || got.Outcome != enums.CheckInTicketCancelled || got.PaymentStatus != enums.PaymentStatusRefunded {
		t.Fatalf("verify return = %+v, %v, want ticket_cancelled with payment refunded", got, err)
	}
	lv, err := uc.Lookup(t.Context(), staff, e.ret.PublicID, ret.Reference)
	if err != nil || lv.PaymentStatus != enums.PaymentStatusRefunded || len(lv.Tickets) != 2 {
		t.Fatalf("lookup return = %+v, %v, want refunded with 2 tickets", lv, err)
	}

	outTicket := e.ticketsOf(t, e.bk1.PublicID)[0]
	got, err = uc.Verify(t.Context(), staff, e.out.PublicID, ticketqr.Sign(checkInQRSecret, outTicket.PublicID))
	if err != nil || got.PaymentStatus != enums.PaymentStatusSucceeded || got.BookingStatus != enums.BookingStatusConfirmed {
		t.Fatalf("verify outbound = %+v, %v, want confirmed and succeeded", got, err)
	}
}
