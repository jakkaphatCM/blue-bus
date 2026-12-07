//go:build integration

package usecase

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func (e *holdEnv) tripOps() TripOpsUsecase {
	return NewTripOpsUsecase(TripOpsDeps{
		Tx: e.db, Trips: repository.NewTripRepository(e.db), Routes: repository.NewRouteRepository(e.db),
		Holds: repository.NewHoldRepository(e.db), Bookings: repository.NewBookingRepository(e.db),
		Access: repository.NewStaffAccessRepository(e.db), Clock: e.clk.Now,
	})
}

func TestTripOpsDetail_Counts(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	uc := e.tripOps()
	users := e.customers(t, 2)

	v, err := uc.Detail(t.Context(), trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if v.Seats != (repository.SeatCounts{Free: 40, Capacity: 40}) || v.Source != TripSourceManual || v.DeleteBlock != nil ||
		v.Locks != (EditLocks{}) || !v.Cancellable || len(v.AllowedSteps) != 0 || v.UnfinishedCancel != 0 {
		t.Fatalf("empty trip = %+v", v)
	}

	if err := e.db.Exec(`UPDATE trip_seats SET status = 'booked' WHERE trip_id = ? AND seat_no IN ('1A','1B')`, trip.ID).Error; err != nil {
		t.Fatal(err)
	}
	e.mustBook(t, users[0], e.mustHold(t, users[0], leg(trip, "2A"))) // converted hold: pending payment
	e.mustHold(t, users[1], leg(trip, "3A"))                          // active hold

	v, err = uc.Detail(t.Context(), trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	want := repository.SeatCounts{Sold: 2, PendingPayment: 1, Held: 1, Free: 36, Capacity: 40}
	if v.Seats != want {
		t.Fatalf("seats = %+v, want %+v", v.Seats, want)
	}
	if v.SeatsSold != 2 || v.Capacity != 40 {
		t.Errorf("list item seats = %d/%d", v.SeatsSold, v.Capacity)
	}
	if !v.Locks.Route || !v.Locks.Bus || !v.Locks.Price || !v.Locks.DateMove {
		t.Errorf("live business must lock everything: %+v", v.Locks)
	}
	if v.DeleteBlock == nil || *v.DeleteBlock != DeleteBlockHasBookings {
		t.Errorf("deleteBlock = %v", v.DeleteBlock)
	}

	// Once the hold deadlines pass nothing is live; the booking row still locks the bus.
	e.clk.Advance(holdTTL + time.Second)
	v, err = uc.Detail(t.Context(), trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if v.Seats.PendingPayment != 0 || v.Seats.Held != 0 || v.Seats.Sold != 2 || v.Seats.Free != 38 {
		t.Errorf("after deadline seats = %+v", v.Seats)
	}
	if v.Locks != (EditLocks{Bus: true}) {
		t.Errorf("after deadline locks = %+v", v.Locks)
	}
}

func TestTripOpsDetail_CancelledUnfinished(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	u := e.customer(t, "c@example.com")
	e.mustBook(t, u, e.mustHold(t, u, leg(trip, "2A")))
	if err := e.db.Exec(`UPDATE trips SET status = 'cancelled' WHERE id = ?`, trip.ID).Error; err != nil {
		t.Fatal(err)
	}
	v, err := e.tripOps().Detail(t.Context(), trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if v.UnfinishedCancel != 1 || v.Cancellable || v.Status != enums.TripStatusCancelled || len(v.AllowedSteps) != 0 {
		t.Fatalf("cancelled = %+v", v)
	}
}

func TestTripOpsDetail_NotFound(t *testing.T) {
	e := newHoldEnv(t)
	_, err := e.tripOps().Detail(t.Context(), "01ARZ3NDEKTSV4RRFFQ69G5FAV")
	wantAppErr(t, err, apperror.ErrTripNotFound)
}

func TestTripOpsDetail_Coverage(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	access := repository.NewStaffAccessRepository(e.db)
	admin := e.customer(t, "admin@example.com")
	staff := func(email, name string, preset enums.StaffPreset, status enums.UserStatus) uint {
		t.Helper()
		if err := e.db.Exec(`INSERT INTO users (public_id, name, email, role, status, staff_preset) VALUES (?, ?, ?, 'staff', ?, ?)`,
			id.New(), name, email, status, preset).Error; err != nil {
			t.Fatal(err)
		}
		var uid uint
		if err := e.db.Raw(`SELECT id FROM users WHERE email = ?`, email).Scan(&uid).Error; err != nil {
			t.Fatal(err)
		}
		return uid
	}
	viaHome := staff("h@example.com", "Bravo1234", enums.StaffPresetChecker, enums.UserStatusActive)
	viaAssign := staff("a@example.com", "Alpha1234", enums.StaffPresetChecker, enums.UserStatusActive)
	both := staff("b@example.com", "Charlie123", enums.StaffPresetChecker, enums.UserStatusActive)
	super := staff("s@example.com", "Delta12345", enums.StaffPresetSupervisor, enums.UserStatusActive)
	inactive := staff("i@example.com", "Echo123456", enums.StaffPresetChecker, enums.UserStatusInactive)
	arrivalOnly := staff("r@example.com", "Foxtrot123", enums.StaffPresetChecker, enums.UserStatusActive)

	ctx := t.Context()
	for _, u := range []uint{viaHome, both, super, inactive} {
		if err := access.AddHomeStation(ctx, u, e.cat.StationA.ID, admin.ID, holdNow); err != nil {
			t.Fatal(err)
		}
	}
	if err := access.AddHomeStation(ctx, arrivalOnly, e.cat.StationB.ID, admin.ID, holdNow); err != nil {
		t.Fatal(err)
	}
	for _, u := range []uint{viaAssign, both, super, inactive} {
		if err := access.AssignTrip(ctx, u, trip.ID, admin.ID, holdNow); err != nil {
			t.Fatal(err)
		}
	}

	v, err := e.tripOps().Detail(ctx, trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range v.Coverage {
		got[c.Name] = c.Via
		if c.Preset != enums.StaffPresetChecker || c.UserPublicID == "" {
			t.Errorf("row %+v", c)
		}
	}
	want := map[string]string{"Alpha1234": "assigned", "Bravo1234": "home_station", "Charlie123": "home_station"}
	if len(got) != len(want) || len(v.Coverage) != 3 {
		t.Fatalf("coverage = %+v", v.Coverage)
	}
	for n, via := range want {
		if got[n] != via {
			t.Errorf("%s via %q, want %q", n, got[n], via)
		}
	}
	if v.Coverage[0].Name != "Alpha1234" || v.Coverage[2].Name != "Charlie123" {
		t.Errorf("not ordered by name: %+v", v.Coverage)
	}
}
