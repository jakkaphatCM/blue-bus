//go:build integration

package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func (e *holdEnv) tripOps() TripOpsUsecase {
	return NewTripOpsUsecase(TripOpsDeps{
		Tx: e.db, Trips: repository.NewTripRepository(e.db), Routes: repository.NewRouteRepository(e.db),
		Holds: repository.NewHoldRepository(e.db), Seats: repository.NewTripSeatRepository(e.db), Bookings: repository.NewBookingRepository(e.db),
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

// statusActor inserts a staff user and returns it with its row.
func (e *holdEnv) statusActor(t *testing.T, email string, preset enums.StaffPreset) models.User {
	t.Helper()
	if err := e.db.Exec(`INSERT INTO users (public_id, name, email, role, status, staff_preset) VALUES (?, 'Checker1234', ?, 'staff', 'active', ?)`,
		id.New(), email, preset).Error; err != nil {
		t.Fatal(err)
	}
	var u models.User
	if err := e.db.Raw(`SELECT * FROM users WHERE email = ?`, email).Scan(&u).Error; err != nil {
		t.Fatal(err)
	}
	return u
}

func (e *holdEnv) tripStatus(t *testing.T, tripID uint) enums.TripStatus {
	t.Helper()
	var s enums.TripStatus
	if err := e.db.Raw(`SELECT status FROM trips WHERE id = ?`, tripID).Scan(&s).Error; err != nil {
		t.Fatal(err)
	}
	return s
}

func allowedOf(t *testing.T, err error) []string {
	t.Helper()
	ae := asAppError(t, err)
	if len(ae.Fields) != 1 || ae.Fields[0].Code != "TRIP_STATUS_STEP" {
		t.Fatalf("fields = %+v", ae.Fields)
	}
	a, _ := ae.Fields[0].Params["allowed"].([]string)
	return a
}

func TestSetStatus_AdminDepartsInsideWindow(t *testing.T) {
	e := newHoldEnv(t)
	dep := holdNow.Add(48 * time.Hour)
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	e.setClock(dep.Add(-5 * time.Minute))
	v, err := e.tripOps().SetStatus(t.Context(), *admin, trip.PublicID, enums.TripStatusDeparted)
	if err != nil {
		t.Fatal(err)
	}
	if v.Status != enums.TripStatusDeparted || e.tripStatus(t, trip.ID) != enums.TripStatusDeparted {
		t.Fatalf("status = %s", v.Status)
	}
}

func TestSetStatus_TooEarly(t *testing.T) {
	e := newHoldEnv(t)
	dep := holdNow.Add(48 * time.Hour)
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	e.setClock(dep.Add(-6 * time.Minute))
	_, err := e.tripOps().SetStatus(t.Context(), *admin, trip.PublicID, enums.TripStatusDeparted)
	wantAppErr(t, err, apperror.ErrTripStatusInvalid)
	if a := allowedOf(t, err); a == nil || len(a) != 0 {
		t.Errorf("allowed = %#v, want []", a)
	}
	if s := e.tripStatus(t, trip.ID); s != enums.TripStatusScheduled {
		t.Errorf("status = %s", s)
	}
}

func TestSetStatus_UndoOneStep(t *testing.T) {
	e := newHoldEnv(t)
	dep := holdNow.Add(48 * time.Hour)
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	uc := e.tripOps()
	e.setClock(dep)
	for _, to := range []enums.TripStatus{enums.TripStatusDeparted, enums.TripStatusScheduled, enums.TripStatusDeparted, enums.TripStatusCompleted} {
		if _, err := uc.SetStatus(t.Context(), *admin, trip.PublicID, to); err != nil {
			t.Fatalf("to %s: %v", to, err)
		}
	}
	_, err := uc.SetStatus(t.Context(), *admin, trip.PublicID, enums.TripStatusScheduled)
	wantAppErr(t, err, apperror.ErrTripStatusInvalid)
	if a := allowedOf(t, err); len(a) != 1 || a[0] != "departed" {
		t.Errorf("allowed = %v", a)
	}
	if s := e.tripStatus(t, trip.ID); s != enums.TripStatusCompleted {
		t.Errorf("status = %s", s)
	}
}

func TestSetStatus_CheckerInScope(t *testing.T) {
	e := newHoldEnv(t)
	dep := holdNow.Add(48 * time.Hour)
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	chk := e.statusActor(t, "c1@example.com", enums.StaffPresetChecker)
	if err := repository.NewStaffAccessRepository(e.db).AddHomeStation(t.Context(), chk.ID, e.cat.StationA.ID, admin.ID, holdNow); err != nil {
		t.Fatal(err)
	}
	e.setClock(dep.Add(-time.Minute))
	if _, err := e.tripOps().SetStatus(t.Context(), chk, trip.PublicID, enums.TripStatusDeparted); err != nil {
		t.Fatal(err)
	}
	if s := e.tripStatus(t, trip.ID); s != enums.TripStatusDeparted {
		t.Errorf("status = %s", s)
	}
}

func TestSetStatus_CheckerOutOfScope404(t *testing.T) {
	e := newHoldEnv(t)
	dep := holdNow.Add(48 * time.Hour)
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	chk := e.statusActor(t, "c1@example.com", enums.StaffPresetChecker)
	// Home station at the destination only: an arrival grants nothing.
	if err := repository.NewStaffAccessRepository(e.db).AddHomeStation(t.Context(), chk.ID, e.cat.StationB.ID, admin.ID, holdNow); err != nil {
		t.Fatal(err)
	}
	e.setClock(dep.Add(-time.Minute))
	_, err := e.tripOps().SetStatus(t.Context(), chk, trip.PublicID, enums.TripStatusDeparted)
	wantAppErr(t, err, apperror.ErrTripNotFound)
	if s := e.tripStatus(t, trip.ID); s != enums.TripStatusScheduled {
		t.Errorf("status = %s", s)
	}
}

func TestSetStatus_ScopeRevokedMidway(t *testing.T) {
	e := newHoldEnv(t)
	dep := holdNow.Add(48 * time.Hour)
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	chk := e.statusActor(t, "c1@example.com", enums.StaffPresetChecker)
	access := repository.NewStaffAccessRepository(e.db)
	if err := access.AddHomeStation(t.Context(), chk.ID, e.cat.StationA.ID, admin.ID, holdNow); err != nil {
		t.Fatal(err)
	}
	if err := access.RemoveHomeStation(t.Context(), chk.ID, e.cat.StationA.ID); err != nil {
		t.Fatal(err)
	}
	e.setClock(dep.Add(-time.Minute))
	_, err := e.tripOps().SetStatus(t.Context(), chk, trip.PublicID, enums.TripStatusDeparted)
	wantAppErr(t, err, apperror.ErrTripNotFound)
	if s := e.tripStatus(t, trip.ID); s != enums.TripStatusScheduled {
		t.Errorf("status = %s", s)
	}
}

func TestSetStatus_CancelledFinal(t *testing.T) {
	e := newHoldEnv(t)
	dep := holdNow.Add(48 * time.Hour)
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	if err := e.db.Exec(`UPDATE trips SET status = 'cancelled' WHERE id = ?`, trip.ID).Error; err != nil {
		t.Fatal(err)
	}
	e.setClock(dep)
	for _, to := range []enums.TripStatus{enums.TripStatusScheduled, enums.TripStatusDeparted, enums.TripStatusCompleted} {
		_, err := e.tripOps().SetStatus(t.Context(), *admin, trip.PublicID, to)
		wantAppErr(t, err, apperror.ErrTripStatusInvalid)
		if a := allowedOf(t, err); a == nil || len(a) != 0 {
			t.Errorf("allowed = %#v", a)
		}
	}
}

func TestSetStatus_UnknownTripAndTarget(t *testing.T) {
	e := newHoldEnv(t)
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	_, err := e.tripOps().SetStatus(t.Context(), *admin, id.New(), enums.TripStatusDeparted)
	wantAppErr(t, err, apperror.ErrTripNotFound)
}

func (e *holdEnv) tripFlags(t *testing.T, tripID uint) (open, override bool) {
	t.Helper()
	var r struct {
		BookingOpen      bool
		ScheduleOverride bool
	}
	if err := e.db.Raw(`SELECT booking_open, schedule_override FROM trips WHERE id = ?`, tripID).Scan(&r).Error; err != nil {
		t.Fatal(err)
	}
	return r.BookingOpen, r.ScheduleOverride
}

func TestSetBookingOpen_CloseThenHoldRefused(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	u := e.customer(t, "a@example.com")
	v, err := e.tripOps().SetBookingOpen(t.Context(), trip.PublicID, false)
	if err != nil {
		t.Fatal(err)
	}
	if v.BookingOpen {
		t.Error("view still open")
	}
	if _, err := e.hold(t.Context(), u, leg(trip, "1A")); !errors.Is(err, apperror.ErrTripNotBookable) {
		t.Fatalf("hold err = %v, want TRIP_NOT_BOOKABLE", err)
	}
	if _, err := e.tripOps().SetBookingOpen(t.Context(), trip.PublicID, true); err != nil {
		t.Fatal(err)
	}
	e.mustHold(t, u, leg(trip, "1A"))
}

func TestSetBookingOpen_ConcurrentHold(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A"))
	seats := repository.NewTripSeatRepository(e.db)

	locked, release := make(chan struct{}), make(chan struct{})
	txDone := make(chan error, 1)
	go func() { // a seat-changing transaction that is still open
		txDone <- e.db.InTx(t.Context(), func(ctx context.Context) error {
			if err := seats.LockByTrips(ctx, []uint{trip.ID}); err != nil {
				return err
			}
			close(locked)
			<-release
			return nil
		})
	}()
	<-locked
	closeDone := make(chan error, 1)
	go func() {
		_, err := e.tripOps().SetBookingOpen(t.Context(), trip.PublicID, false)
		closeDone <- err
	}()
	select {
	case err := <-closeDone:
		t.Fatalf("close finished while the seat lock was held: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	if err := <-txDone; err != nil {
		t.Fatal(err)
	}
	if err := <-closeDone; err != nil {
		t.Fatalf("close after commit: %v", err)
	}
	// ATR-05: the hold made before the close still books.
	if v := e.mustBook(t, u, hold); v.Status != enums.BookingStatusPendingPayment {
		t.Errorf("status = %s", v.Status)
	}
}

func TestSetBookingOpen_SetsOverride(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	if open, ov := e.tripFlags(t, trip.ID); !open || ov {
		t.Fatalf("start flags = %v %v", open, ov)
	}
	v, err := e.tripOps().SetBookingOpen(t.Context(), trip.PublicID, false)
	if err != nil {
		t.Fatal(err)
	}
	if open, ov := e.tripFlags(t, trip.ID); open || !ov {
		t.Errorf("flags = open %v override %v", open, ov)
	}
	if v.Source != TripSourceOverride || !v.ScheduleOverride {
		t.Errorf("source = %q override = %v", v.Source, v.ScheduleOverride)
	}
}

func TestSetBookingOpen_NotScheduled409(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	for _, st := range []string{"departed", "cancelled"} {
		mustExecUC(t, e.db, "UPDATE trips SET status = ? WHERE id = ?", st, trip.ID)
		_, err := e.tripOps().SetBookingOpen(t.Context(), trip.PublicID, false)
		if !errors.Is(err, apperror.ErrTripNotEditable) {
			t.Fatalf("%s: err = %v", st, err)
		}
	}
	if _, err := e.tripOps().SetBookingOpen(t.Context(), "01ZZZZZZZZZZZZZZZZZZZZZZZZ", false); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Errorf("unknown err = %v", err)
	}
}
