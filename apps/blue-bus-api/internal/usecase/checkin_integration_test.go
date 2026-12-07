//go:build integration

package usecase

import (
	"errors"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ticketqr"
)

var checkInQRSecret = []byte("0123456789abcdef0123456789abcdef")

func (e *holdEnv) checkInUC() CheckInUsecase {
	return NewCheckInUsecase(CheckInDeps{
		Tx: e.db, Trips: repository.NewTripRepository(e.db), Bookings: repository.NewBookingRepository(e.db),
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
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A"))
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
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A"))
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
	bk := e.paidOn(t, e.customer(t, "c@example.com"), leg(a, "1A"))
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

func TestCheckInVerify_TooEarlyGivesOpensAt(t *testing.T) {
	e := newHoldEnv(t)
	dep := holdNow.Add(3 * time.Hour)
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A"))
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
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A"))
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
	b1 := e.paidOn(t, e.customer(t, "c1@example.com"), leg(trip, "2B", "1A"))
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
