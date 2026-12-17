//go:build integration

package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

func (e *holdEnv) tripOpsDeps() TripOpsDeps {
	return TripOpsDeps{
		Tx: e.db, Trips: repository.NewTripRepository(e.db), Routes: repository.NewRouteRepository(e.db),
		Buses: repository.NewBusRepository(e.db),
		Holds: repository.NewHoldRepository(e.db), Seats: repository.NewTripSeatRepository(e.db), Bookings: repository.NewBookingRepository(e.db),
		Orders: repository.NewOrderRepository(e.db),
		Access: repository.NewStaffAccessRepository(e.db), Clock: e.clk.Now,
		Users: repository.NewUserRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
		Tickets: repository.NewTicketRepository(e.db), CancellationRequests: repository.NewCancellationRequestRepository(e.db),
		CheckIns: repository.NewCheckInRepository(e.db), PaymentRefunds: repository.NewPaymentRefundRepository(e.db),
		Emails: NewEmailEnqueuer(repository.NewEmailOutboxRepository(e.db), e.clk.Now, &config.Config{ClientURL: "http://client.test/"}),
	}
}

func (e *holdEnv) tripOps() TripOpsUsecase {
	return NewTripOpsUsecase(e.tripOpsDeps())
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
	e.mustOrder(t, users[0], e.mustHold(t, users[0], leg(trip, "2A"))) // converted hold: pending payment
	e.mustHold(t, users[1], leg(trip, "3A"))                           // active hold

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
	e.mustOrder(t, u, e.mustHold(t, u, leg(trip, "2A")))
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
	if v := e.mustOrder(t, u, hold); v.Status != enums.OrderStatusPendingPayment {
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

// rfc formats a time the way the edit body carries it.
func rfc(t time.Time) string { return t.Format(time.RFC3339) }

// editOf is the edit body that changes nothing on the trip as stored now.
func (e *holdEnv) editOf(t *testing.T, trip *models.Trip) EditTripInput {
	t.Helper()
	var r struct {
		RoutePublicID string    `gorm:"column:route_public_id"`
		BusPublicID   string    `gorm:"column:bus_public_id"`
		Price         string    `gorm:"column:price"`
		DepartureAt   time.Time `gorm:"column:departure_at"`
		ArrivalAt     time.Time `gorm:"column:arrival_at"`
	}
	if err := e.db.Raw(`SELECT routes.public_id AS route_public_id, buses.public_id AS bus_public_id, trips.price::text AS price,
		trips.departure_at, trips.arrival_at
		FROM trips JOIN routes ON routes.id = trips.route_id JOIN buses ON buses.id = trips.bus_id WHERE trips.id = ?`, trip.ID).
		Scan(&r).Error; err != nil {
		t.Fatal(err)
	}
	return EditTripInput{
		RouteID: r.RoutePublicID, BusID: r.BusPublicID, Price: r.Price,
		DepartureAt: rfc(r.DepartureAt), ArrivalAt: rfc(r.ArrivalAt),
	}
}

// tripRow reads the trip as stored now.
func (e *holdEnv) tripRow(t *testing.T, tripID uint) models.Trip {
	t.Helper()
	var tr models.Trip
	if err := e.db.Where("id = ?", tripID).First(&tr).Error; err != nil {
		t.Fatal(err)
	}
	return tr
}

func (e *holdEnv) outbox(t *testing.T) []models.EmailOutbox {
	t.Helper()
	var rows []models.EmailOutbox
	if err := e.db.Order("id").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	return rows
}

// confirmBooking marks the pending one-way order of a booking paid the way
// BookByHold, MarkPaid and ConfirmByOrder leave it, without going through the
// payment flow.
func (e *holdEnv) confirmBooking(t *testing.T, bookingPublicID string) {
	t.Helper()
	mustExecUC(t, e.db, `UPDATE trip_seats SET status = 'booked', hold_id = NULL, held_until = NULL
		WHERE hold_id = (SELECT o.hold_id FROM orders o JOIN bookings b ON b.order_id = o.id WHERE b.public_id = ?)`, bookingPublicID)
	mustExecUC(t, e.db, `UPDATE orders SET status = 'paid', paid_at = now()
		WHERE id = (SELECT order_id FROM bookings WHERE public_id = ?)`, bookingPublicID)
	mustExecUC(t, e.db, "UPDATE bookings SET status = 'confirmed', confirmed_at = now() WHERE public_id = ?", bookingPublicID)
}

// wantEditField asserts a VALIDATION_FAILED carrying exactly one field error.
func wantEditField(t *testing.T, err error, field, code string) apperror.FieldError {
	t.Helper()
	ae := wantAppErr(t, err, apperror.Validation())
	return requireField(t, ae, field, code)
}

func TestEditTrip_NoBookingsAllFields(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour)) // bus 0, 2-2 x 10
	newBus := e.cat.Buses[3]                                        // 2-1 x 8
	dep := holdNow.Add(72 * time.Hour)                              // another day: free without live business
	// Blocking a seat bumps it to version 1; the old bus's block is dropped
	// and the new rows continue from version 2.
	mustExecUC(t, e.db, "UPDATE trip_seats SET status = 'blocked' WHERE trip_id = ? AND seat_no = '1A'", trip.ID)

	v, err := e.tripOps().EditTrip(t.Context(), trip.PublicID, EditTripInput{
		RouteID: e.cat.RouteBA.PublicID, BusID: newBus.PublicID,
		DepartureAt: rfc(dep), ArrivalAt: rfc(dep.Add(3 * time.Hour)), Price: "720.00",
	})
	if err != nil {
		t.Fatal(err)
	}
	var busSeats int64
	if err := e.db.Raw(`SELECT count(*) FROM bus_seats WHERE bus_id = ?`, newBus.ID).Scan(&busSeats).Error; err != nil {
		t.Fatal(err)
	}
	if v.RouteID != e.cat.RouteBA.PublicID || v.Price.StringFixed(2) != "720.00" || v.Source != TripSourceOverride ||
		!v.ScheduleOverride || v.Seats.Capacity != int(busSeats) || v.Capacity != int(busSeats) || v.Seats.Free != int(busSeats) {
		t.Fatalf("view = %+v (bus seats %d)", v, busSeats)
	}
	got := e.tripRow(t, trip.ID)
	if got.RouteID != e.cat.RouteBA.ID || got.BusID != newBus.ID || !got.DepartureAt.Equal(dep) ||
		!got.ArrivalAt.Equal(dep.Add(3*time.Hour)) || got.Price.StringFixed(2) != "720.00" || !got.ScheduleOverride {
		t.Fatalf("trip = %+v", got)
	}
	var onNewBus, all int64
	if err := e.db.Raw(`SELECT count(*) FILTER (WHERE bs.bus_id = ?), count(*) FROM trip_seats ts
		JOIN bus_seats bs ON bs.id = ts.bus_seat_id WHERE ts.trip_id = ?`, newBus.ID, trip.ID).Row().Scan(&onNewBus, &all); err != nil {
		t.Fatal(err)
	}
	if all != busSeats || onNewBus != busSeats {
		t.Errorf("trip seats = %d (%d on the new bus), want %d", all, onNewBus, busSeats)
	}
	var minV, maxV, blocked int64
	if err := e.db.Raw(`SELECT min(version), max(version), count(*) FILTER (WHERE status <> 'available') FROM trip_seats WHERE trip_id = ?`,
		trip.ID).Row().Scan(&minV, &maxV, &blocked); err != nil {
		t.Fatal(err)
	}
	if minV != 2 || maxV != 2 || blocked != 0 {
		t.Errorf("rebuilt seats: versions %d..%d, %d not available; want all version 2 and available", minV, maxV, blocked)
	}
	if rows := e.outbox(t); len(rows) != 0 {
		t.Errorf("outbox = %d rows, want none without bookings", len(rows))
	}
}

func TestEditTrip_LivePriceLocked(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	u := e.customer(t, "a@example.com")
	e.mustHold(t, u, leg(trip, "1A"))
	uc := e.tripOps()

	in := e.editOf(t, trip)
	in.Price = "700.00"
	_, err := uc.EditTrip(t.Context(), trip.PublicID, in)
	wantEditField(t, err, "price", "FIELD_LOCKED")

	in = e.editOf(t, trip)
	in.RouteID, in.BusID = e.cat.RouteBA.PublicID, e.cat.Buses[3].PublicID
	_, err = uc.EditTrip(t.Context(), trip.PublicID, in)
	ae := wantAppErr(t, err, apperror.Validation())
	codes := map[string]string{}
	for _, f := range ae.Fields {
		codes[f.Field] = f.Code
	}
	if len(ae.Fields) != 2 || codes["routeId"] != "FIELD_LOCKED" || codes["busId"] != "FIELD_LOCKED" {
		t.Fatalf("fields = %+v", ae.Fields)
	}
	if got := e.tripRow(t, trip.ID); got.Price.StringFixed(2) != "650.00" || got.ScheduleOverride {
		t.Errorf("refused edit changed the trip: %+v", got)
	}
}

func TestEditTrip_HistoryOnlyBusLocked(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	u := e.customer(t, "a@example.com")
	e.mustOrder(t, u, e.mustHold(t, u, leg(trip, "1A")))
	e.clk.Advance(holdTTL + time.Second) // the pending booking is past its deadline: history only
	uc := e.tripOps()

	in := e.editOf(t, trip)
	in.Price, in.RouteID = "700.00", e.cat.RouteBA.PublicID
	v, err := uc.EditTrip(t.Context(), trip.PublicID, in)
	if err != nil {
		t.Fatalf("price and route with history only: %v", err)
	}
	if v.Price.StringFixed(2) != "700.00" || v.RouteID != e.cat.RouteBA.PublicID {
		t.Errorf("view = %+v", v)
	}

	in = e.editOf(t, trip)
	in.BusID = e.cat.Buses[3].PublicID
	_, err = uc.EditTrip(t.Context(), trip.PublicID, in)
	wantEditField(t, err, "busId", "FIELD_LOCKED")
	if got := e.tripRow(t, trip.ID); got.BusID != e.cat.Buses[0].ID {
		t.Errorf("bus = %d", got.BusID)
	}
}

func TestEditTrip_LiveMoveDayRefused(t *testing.T) {
	e := newHoldEnv(t)
	dep := holdNow.Add(48 * time.Hour) // 12 Dec 08:00 Bangkok (01:00 UTC)
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	u := e.customer(t, "a@example.com")
	e.mustHold(t, u, leg(trip, "1A"))
	uc := e.tripOps()

	// 13 Dec 06:00 Bangkok is still 12 Dec in UTC: the Bangkok day decides.
	for _, to := range []time.Time{dep.Add(22 * time.Hour), dep.Add(24 * time.Hour)} {
		in := e.editOf(t, trip)
		in.DepartureAt, in.ArrivalAt = rfc(to), rfc(to.Add(2*time.Hour))
		_, err := uc.EditTrip(t.Context(), trip.PublicID, in)
		wantEditField(t, err, "departureAt", "DATE_MOVE_LOCKED")
	}

	// A late departure the same Bangkok day, arriving after midnight, is fine.
	late := time.Date(2026, 12, 12, 23, 0, 0, 0, clock.Bangkok)
	in := e.editOf(t, trip)
	in.DepartureAt, in.ArrivalAt = rfc(late), rfc(late.Add(2*time.Hour))
	if _, err := uc.EditTrip(t.Context(), trip.PublicID, in); err != nil {
		t.Fatalf("same-day move: %v", err)
	}
	if got := e.tripRow(t, trip.ID); !got.DepartureAt.Equal(late) || !got.ScheduleOverride {
		t.Errorf("trip = %+v", got)
	}
}

func TestEditTrip_LiveTimeChangeEmails(t *testing.T) {
	e := newHoldEnv(t)
	dep := holdNow.Add(48 * time.Hour) // Sat 12 Dec 2026 08:00 Bangkok
	trip := e.cat.Trip(t, e.cat.RouteAB, dep)
	users := e.customers(t, 3)
	paid := map[uint]string{}
	for i, seat := range []string{"1A", "2A"} {
		b := e.mustOrder(t, users[i], e.mustHold(t, users[i], leg(trip, seat))).Bookings[0]
		e.confirmBooking(t, b.PublicID)
		paid[e.bookingRow(t, b.PublicID).ID] = b.Reference
	}
	e.mustOrder(t, users[2], e.mustHold(t, users[2], leg(trip, "3A")))
	e.clk.Advance(holdTTL + time.Second) // the third booking expires: no email for it
	uc := e.tripOps()

	// The email names the route in Thai and in English (feature 28).
	mustExecUC(t, e.db, "UPDATE stations SET province = 'ชลบุรี'")
	mustExecUC(t, e.db, "UPDATE stations SET name_en = 'Alpha' WHERE id = ?", e.cat.StationA.ID)

	in := e.editOf(t, trip)
	in.DepartureAt, in.ArrivalAt = rfc(dep.Add(30*time.Minute)), rfc(dep.Add(150*time.Minute))
	if _, err := uc.EditTrip(t.Context(), trip.PublicID, in); err != nil {
		t.Fatal(err)
	}
	rows := e.outbox(t)
	if len(rows) != 2 {
		t.Fatalf("outbox = %d rows, want 2", len(rows))
	}
	for _, r := range rows {
		if r.Kind != enums.EmailKindTripTimeChanged || r.ToEmail != "customer@example.com" || r.BookingID == nil {
			t.Fatalf("row = %+v", r)
		}
		ref, ok := paid[*r.BookingID]
		if !ok {
			t.Fatalf("email for booking %d, which is not a live booking", *r.BookingID)
		}
		var d mailer.TripTimeChangedData
		if err := json.Unmarshal(r.Payload, &d); err != nil {
			t.Fatal(err)
		}
		want := mailer.TripTimeChangedData{
			Reference: ref, Route: "ชลบุรี (A) → ชลบุรี (B)", RouteEN: "Chon Buri (Alpha) → Chon Buri (B)",
			OldDepartureTH: "ส. 12 ธ.ค. 2569 08:00 น.", NewDepartureTH: "ส. 12 ธ.ค. 2569 08:30 น.",
			OldDepartureEN: "Sat, 12 Dec 2026 08:00", NewDepartureEN: "Sat, 12 Dec 2026 08:30",
			OldArrival: "2026-12-12 10:00", NewArrival: "2026-12-12 10:30",
		}
		link := d.Link
		d.Link = ""
		if d != want {
			t.Errorf("payload = %+v\nwant      %+v", d, want)
		}
		if !strings.HasPrefix(link, "http://client.test/bookings/") {
			t.Errorf("link = %q", link)
		}
	}

	// Saving the same values again changes no time and sends nothing.
	if _, err := uc.EditTrip(t.Context(), trip.PublicID, e.editOf(t, trip)); err != nil {
		t.Fatal(err)
	}
	if rows := e.outbox(t); len(rows) != 2 {
		t.Errorf("after a no-op save outbox = %d rows, want 2", len(rows))
	}
}

func TestEditTrip_BeforeHoldDeadline(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(3*time.Hour))
	users := e.customers(t, 2)
	e.mustHold(t, users[0], leg(trip, "1A"))
	deadline := holdNow.Add(holdTTL)
	uc := e.tripOps()

	in := e.editOf(t, trip)
	in.DepartureAt, in.ArrivalAt = rfc(deadline.Add(4*time.Minute)), rfc(deadline.Add(2*time.Hour))
	_, err := uc.EditTrip(t.Context(), trip.PublicID, in)
	f := wantEditField(t, err, "departureAt", "BEFORE_HOLD_DEADLINE")
	if f.Params["deadline"] != deadline.UTC().Format(time.RFC3339) {
		t.Errorf("params = %v", f.Params)
	}

	// Exactly the deadline + 5 minutes is allowed.
	in.DepartureAt = rfc(deadline.Add(5 * time.Minute))
	if _, err := uc.EditTrip(t.Context(), trip.PublicID, in); err != nil {
		t.Fatalf("deadline + 5m: %v", err)
	}

	// A pending booking's deadline counts the same way.
	e.clk.Advance(time.Minute)
	trip2 := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(5*time.Hour))
	e.mustOrder(t, users[1], e.mustHold(t, users[1], leg(trip2, "1A")))
	in = e.editOf(t, trip2)
	in.DepartureAt, in.ArrivalAt = rfc(holdNow.Add(time.Minute+holdTTL+4*time.Minute)), rfc(holdNow.Add(3*time.Hour))
	_, err = uc.EditTrip(t.Context(), trip2.PublicID, in)
	wantEditField(t, err, "departureAt", "BEFORE_HOLD_DEADLINE")
}

func TestEditTrip_ReturnOrder(t *testing.T) {
	e := newHoldEnv(t)
	d := holdNow.Add(48 * time.Hour)
	out := e.cat.Trip(t, e.cat.RouteAB, d)                  // d .. d+2h
	ret := e.cat.Trip(t, e.cat.RouteBA, d.Add(4*time.Hour)) // d+4h .. d+6h
	u := e.customer(t, "a@example.com")
	e.mustOrder(t, u, e.mustHold(t, u, leg(out, "1A"), leg(ret, "1A")))
	uc := e.tripOps()

	for name, c := range map[string]struct {
		trip     *models.Trip
		dep, arr time.Time
	}{
		"outbound arrives after the return departs":  {out, d.Add(3 * time.Hour), d.Add(5 * time.Hour)},
		"outbound departs after the return departs":  {out, d.Add(5 * time.Hour), d.Add(5*time.Hour + 30*time.Minute)},
		"return departs before the outbound arrives": {ret, d.Add(time.Hour), d.Add(3 * time.Hour)},
	} {
		in := e.editOf(t, c.trip)
		in.DepartureAt, in.ArrivalAt = rfc(c.dep), rfc(c.arr)
		_, err := uc.EditTrip(t.Context(), c.trip.PublicID, in)
		if err == nil {
			t.Fatalf("%s: accepted", name)
		}
		wantEditField(t, err, "departureAt", "RETURN_ORDER")
	}

	// The outbound may move as long as it still arrives by the return departure.
	in := e.editOf(t, out)
	in.DepartureAt, in.ArrivalAt = rfc(d.Add(2*time.Hour)), rfc(d.Add(4*time.Hour))
	if _, err := uc.EditTrip(t.Context(), out.PublicID, in); err != nil {
		t.Fatalf("still in order: %v", err)
	}
}

// sameDayRoundTrip makes out 08:00-12:00 and ret 14:00-16:00 on one Bangkok
// day (12 Dec) and returns the edit that moves ret to 11:00, before out
// arrives.
func (e *holdEnv) sameDayRoundTrip(t *testing.T) (out, ret *models.Trip, early EditTripInput) {
	t.Helper()
	d := holdNow.Add(48 * time.Hour)
	out = e.cat.Trip(t, e.cat.RouteAB, d, func(tr *models.Trip) { tr.ArrivalAt = d.Add(4 * time.Hour) })
	ret = e.cat.Trip(t, e.cat.RouteBA, d.Add(6*time.Hour))
	early = e.editOf(t, ret)
	early.DepartureAt, early.ArrivalAt = rfc(d.Add(3*time.Hour)), rfc(d.Add(5*time.Hour))
	return out, ret, early
}

// The leg order holds while the round trip is still one unpaid order.
func TestEditTrip_PendingRoundTripOrderKeepsLegOrder(t *testing.T) {
	e := newHoldEnv(t)
	out, ret, early := e.sameDayRoundTrip(t)
	u := e.customer(t, "a@example.com")
	e.mustOrder(t, u, e.mustHold(t, u, leg(out, "1A"), leg(ret, "1A")))

	_, err := e.tripOps().EditTrip(t.Context(), ret.PublicID, early)
	wantEditField(t, err, "departureAt", "RETURN_ORDER")
	if got := e.tripRow(t, ret.ID); !got.DepartureAt.Equal(ret.DepartureAt) || got.ScheduleOverride {
		t.Errorf("refused edit changed the trip: %+v", got)
	}
}

// Once paid, the two bookings are independent: the return may move before
// the outbound arrives.
func TestEditTrip_PaidRoundTripNoLegOrderCheck(t *testing.T) {
	e := newHoldEnv(t)
	out, ret, early := e.sameDayRoundTrip(t)
	u := e.customer(t, "a@example.com")
	e.paidOn(t, u, leg(out, "1A"), leg(ret, "1A"))

	if _, err := e.tripOps().EditTrip(t.Context(), ret.PublicID, early); err != nil {
		t.Fatalf("paid round trip edit: %v", err)
	}
	if got := e.tripRow(t, ret.ID); !got.DepartureAt.Equal(holdNow.Add(51*time.Hour)) || !got.ScheduleOverride {
		t.Errorf("trip = %+v, want departing 11:00, hand-edited", got)
	}
}

func TestEditTrip_BusOverlap(t *testing.T) {
	e := newHoldEnv(t)
	d := holdNow.Add(48 * time.Hour)
	a := e.cat.Trip(t, e.cat.RouteAB, d)                  // bus 0, d .. d+2h
	b := e.cat.Trip(t, e.cat.RouteAB, d.Add(5*time.Hour)) // bus 1
	uc := e.tripOps()

	in := e.editOf(t, b)
	in.BusID, in.DepartureAt, in.ArrivalAt = e.cat.Buses[0].PublicID, rfc(d.Add(time.Hour)), rfc(d.Add(3*time.Hour))
	_, err := uc.EditTrip(t.Context(), b.PublicID, in)
	wantAppErr(t, err, apperror.ErrTripBusOverlap)

	// A trip never overlaps itself.
	in = e.editOf(t, a)
	in.DepartureAt, in.ArrivalAt = rfc(d.Add(30*time.Minute)), rfc(d.Add(150*time.Minute))
	if _, err := uc.EditTrip(t.Context(), a.PublicID, in); err != nil {
		t.Fatalf("shift within its own range: %v", err)
	}
}

func TestEditTrip_RefusedInput(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	uc := e.tripOps()

	_, err := uc.EditTrip(t.Context(), trip.PublicID, EditTripInput{})
	ae := wantAppErr(t, err, apperror.Validation())
	if len(ae.Fields) != 5 {
		t.Errorf("empty body fields = %+v", ae.Fields)
	}
	in := e.editOf(t, trip)
	in.DepartureAt = rfc(holdNow.Add(-time.Minute))
	_, err = uc.EditTrip(t.Context(), trip.PublicID, in)
	wantEditField(t, err, "departureAt", "DATE_IN_PAST")

	_, err = uc.EditTrip(t.Context(), id.New(), e.editOf(t, trip))
	wantAppErr(t, err, apperror.ErrTripNotFound)

	for _, st := range []string{"departed", "cancelled"} {
		mustExecUC(t, e.db, "UPDATE trips SET status = ? WHERE id = ?", st, trip.ID)
		_, err := uc.EditTrip(t.Context(), trip.PublicID, e.editOf(t, trip))
		wantAppErr(t, err, apperror.ErrTripNotEditable)
	}
}

// gate pauses a goroutine at a chosen call until Release.
type gate struct {
	paused, release chan struct{}
	pauseOnce       sync.Once
	releaseOnce     sync.Once
}

func newGate(t *testing.T) *gate {
	g := &gate{paused: make(chan struct{}), release: make(chan struct{})}
	t.Cleanup(g.Release) // never leave a transaction open for the next test
	return g
}

func (g *gate) wait() {
	g.pauseOnce.Do(func() {
		close(g.paused)
		<-g.release
	})
}

func (g *gate) Release() { g.releaseOnce.Do(func() { close(g.release) }) }

// pausingTrips pauses CreateHold at its second IsBookable call, the re-check
// made after LockForHold, so the hold transaction holds its seat locks.
type pausingTrips struct {
	repository.TripRepository
	g     *gate
	calls atomic.Int32
}

func (p *pausingTrips) IsBookable(ctx context.Context, tripID uint, now time.Time) (bool, error) {
	if p.calls.Add(1) == 2 {
		p.g.wait()
	}
	return p.TripRepository.IsBookable(ctx, tripID, now)
}

// pausingBookings pauses EditTrip at LiveByTrip, after it locked the trip's
// seats and the trip row.
type pausingBookings struct {
	repository.BookingRepository
	g *gate
}

func (p *pausingBookings) LiveByTrip(ctx context.Context, tripID uint, now time.Time) ([]repository.LiveTripBooking, error) {
	p.g.wait()
	return p.BookingRepository.LiveByTrip(ctx, tripID, now)
}

func (e *holdEnv) holdUCWith(trips repository.TripRepository) HoldUsecase {
	return NewHoldUsecase(HoldDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: trips, Seats: repository.NewTripSeatRepository(e.db),
		Holds: repository.NewHoldRepository(e.db), Orders: repository.NewOrderRepository(e.db), Bookings: repository.NewBookingRepository(e.db),
		Payments: repository.NewPaymentRepository(e.db), Clock: e.clk.Now, TTL: holdTTL,
	})
}

// heldPastDeparture counts seats of the trip whose live hold would end less
// than 5 minutes before the trip departs: the state the edit guard forbids.
func (e *holdEnv) heldPastDeparture(t *testing.T, tripID uint) int64 {
	t.Helper()
	var n int64
	if err := e.db.Raw(`SELECT count(*) FROM trip_seats ts JOIN trips t ON t.id = ts.trip_id
		WHERE ts.trip_id = ? AND ts.hold_id IS NOT NULL AND ts.held_until + interval '5 minutes' > t.departure_at`, tripID).
		Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

// TestEditTrip_ConcurrentHold races a CreateHold with an edit that moves the
// departure from 11:00 to 08:12 at 08:00: inside the booking cutoff (08:15)
// and before a new hold's deadline (08:10) + 5 minutes. Whichever transaction
// takes the trip's seat lock first wins; the other must refuse.
func TestEditTrip_ConcurrentHold(t *testing.T) {
	const blocked = 300 * time.Millisecond
	setup := func(t *testing.T) (*holdEnv, *models.Trip, *models.User, EditTripInput) {
		e := newHoldEnv(t)
		trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(3*time.Hour))
		u := e.customer(t, "a@example.com")
		in := e.editOf(t, trip)
		moved := holdNow.Add(12 * time.Minute)
		in.DepartureAt, in.ArrivalAt = rfc(moved), rfc(moved.Add(2*time.Hour))
		return e, trip, u, in
	}

	t.Run("hold commits first", func(t *testing.T) {
		e, trip, u, in := setup(t)
		g := newGate(t)
		hu := e.holdUCWith(&pausingTrips{TripRepository: repository.NewTripRepository(e.db), g: g})
		holdDone := make(chan error, 1)
		go func() {
			_, err := hu.CreateHold(context.Background(), CreateHoldInput{UserID: u.ID, Legs: []HoldLegInput{leg(trip, "1A")}})
			holdDone <- err
		}()
		<-g.paused // the hold transaction holds seat 1A's lock
		editDone := make(chan error, 1)
		go func() {
			_, err := e.tripOps().EditTrip(context.Background(), trip.PublicID, in)
			editDone <- err
		}()
		select {
		case err := <-editDone:
			t.Fatalf("edit finished while the hold held the seat lock: %v", err)
		case <-time.After(blocked):
		}
		g.Release()
		if err := <-holdDone; err != nil {
			t.Fatalf("hold: %v", err)
		}
		wantEditField(t, <-editDone, "departureAt", "BEFORE_HOLD_DEADLINE")
		if got := e.tripRow(t, trip.ID); !got.DepartureAt.Equal(holdNow.Add(3 * time.Hour)) {
			t.Errorf("departure moved to %s", got.DepartureAt)
		}
		if n := e.heldPastDeparture(t, trip.ID); n != 0 {
			t.Errorf("%d seats held past the departure guard", n)
		}
	})

	t.Run("edit commits first", func(t *testing.T) {
		e, trip, u, in := setup(t)
		g := newGate(t)
		deps := e.tripOpsDeps()
		deps.Bookings = &pausingBookings{BookingRepository: repository.NewBookingRepository(e.db), g: g}
		editDone := make(chan error, 1)
		go func() {
			_, err := NewTripOpsUsecase(deps).EditTrip(context.Background(), trip.PublicID, in)
			editDone <- err
		}()
		<-g.paused // the edit holds every seat lock of the trip and the trip row
		holdDone := make(chan error, 1)
		go func() {
			_, err := e.hold(context.Background(), u, leg(trip, "1A"))
			holdDone <- err
		}()
		select {
		case err := <-holdDone:
			t.Fatalf("hold finished while the edit held the seat locks: %v", err)
		case <-time.After(blocked):
		}
		g.Release()
		if err := <-editDone; err != nil {
			t.Fatalf("edit: %v", err)
		}
		if err := <-holdDone; !errors.Is(err, apperror.ErrTripNotBookable) {
			t.Fatalf("hold err = %v, want TRIP_NOT_BOOKABLE", err)
		}
		if h := e.seatHolder(t, trip, "1A"); h != 0 {
			t.Errorf("seat 1A held by %d", h)
		}
	})

	t.Run("free race", func(t *testing.T) {
		e, trip, u, in := setup(t)
		for i := range 8 {
			mustExecUC(t, e.db, "UPDATE trips SET departure_at = ?, arrival_at = ? WHERE id = ?",
				holdNow.Add(3*time.Hour), holdNow.Add(5*time.Hour), trip.ID)
			mustExecUC(t, e.db, "UPDATE trip_seats SET hold_id = NULL, held_until = NULL WHERE trip_id = ?", trip.ID)
			mustExecUC(t, e.db, "UPDATE holds SET status = 'released' WHERE status = 'active'")

			start := make(chan struct{})
			holdDone, editDone := make(chan error, 1), make(chan error, 1)
			go func() {
				<-start
				_, err := e.hold(context.Background(), u, leg(trip, "1A"))
				holdDone <- err
			}()
			go func() {
				<-start
				_, err := e.tripOps().EditTrip(context.Background(), trip.PublicID, in)
				editDone <- err
			}()
			close(start)
			holdErr, editErr := <-holdDone, <-editDone
			switch {
			case holdErr == nil && editErr == nil:
				t.Fatalf("run %d: both the hold and the edit succeeded", i)
			case holdErr != nil && editErr != nil:
				t.Fatalf("run %d: both failed: hold %v, edit %v", i, holdErr, editErr)
			case holdErr != nil && !errors.Is(holdErr, apperror.ErrTripNotBookable):
				t.Fatalf("run %d: hold err = %v", i, holdErr)
			case editErr != nil:
				wantEditField(t, editErr, "departureAt", "BEFORE_HOLD_DEADLINE")
			}
			if n := e.heldPastDeparture(t, trip.ID); n != 0 {
				t.Fatalf("run %d: %d seats held past the departure guard", i, n)
			}
		}
	})
}

// noOverlapPrecheck hides the OverlappingTrips pre-check so the
// trips_bus_no_overlap backstop fires inside the edit's transaction.
type noOverlapPrecheck struct{ repository.TripRepository }

func (noOverlapPrecheck) OverlappingTrips(context.Context, []uint, time.Time, time.Time) ([]repository.TripDetailRow, error) {
	return nil, nil
}

// failingEmails accepts the first email and fails the next.
type failingEmails struct {
	EmailEnqueuer
	calls atomic.Int32
}

func (f *failingEmails) TripTimeChanged(ctx context.Context, bookingID uint, bookingPublicID, to string, d mailer.TripTimeChangedData) error {
	if f.calls.Add(1) > 1 {
		return errors.New("mail queue down")
	}
	return f.EmailEnqueuer.TripTimeChanged(ctx, bookingID, bookingPublicID, to, d)
}

func TestEditTrip_RollbackSendsNothing(t *testing.T) {
	e := newHoldEnv(t)
	d := holdNow.Add(48 * time.Hour)
	trip := e.cat.Trip(t, e.cat.RouteAB, d) // bus 0
	bus0 := e.cat.Buses[0].ID
	e.cat.Trip(t, e.cat.RouteAB, d.Add(4*time.Hour), func(tr *models.Trip) { tr.BusID = bus0 })
	users := e.customers(t, 2)
	for i, seat := range []string{"1A", "2A"} {
		e.confirmBooking(t, e.mustOrder(t, users[i], e.mustHold(t, users[i], leg(trip, seat))).Bookings[0].PublicID)
	}

	t.Run("overlap backstop", func(t *testing.T) {
		deps := e.tripOpsDeps()
		deps.Trips = noOverlapPrecheck{deps.Trips}
		in := e.editOf(t, trip)
		in.DepartureAt, in.ArrivalAt = rfc(d.Add(3*time.Hour)), rfc(d.Add(5*time.Hour))
		_, err := NewTripOpsUsecase(deps).EditTrip(t.Context(), trip.PublicID, in)
		wantAppErr(t, err, apperror.ErrTripBusOverlap)
	})
	t.Run("second email fails", func(t *testing.T) {
		deps := e.tripOpsDeps()
		deps.Emails = &failingEmails{EmailEnqueuer: deps.Emails}
		in := e.editOf(t, trip)
		in.DepartureAt, in.ArrivalAt = rfc(d.Add(time.Hour)), rfc(d.Add(3*time.Hour))
		if _, err := NewTripOpsUsecase(deps).EditTrip(t.Context(), trip.PublicID, in); err == nil {
			t.Fatal("edit succeeded although an email could not be queued")
		}
	})
	if rows := e.outbox(t); len(rows) != 0 {
		t.Errorf("outbox = %d rows after rolled-back edits", len(rows))
	}
	if got := e.tripRow(t, trip.ID); !got.DepartureAt.Equal(d) || got.ScheduleOverride {
		t.Errorf("trip = %+v", got)
	}
}

// The bus check applies only to a bus that changes: a time-only shift of a
// trip whose bus was deactivated later is fine. The route must be usable
// whenever the edited trip departs after now (see
// TestEditTrip_InactiveRouteOverdueTrip); a changed route to an inactive one
// is refused.
func TestEditTrip_InactiveRouteBusOnlyWhenChanged(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour)) // bus 0
	mustExecUC(t, e.db, "UPDATE buses SET status = 'inactive' WHERE id IN (?, ?)", e.cat.Buses[0].ID, e.cat.Buses[3].ID)
	mustExecUC(t, e.db, "UPDATE routes SET status = 'inactive' WHERE id = ?", e.cat.RouteBA.ID)
	uc := e.tripOps()

	in := e.editOf(t, trip)
	dep := holdNow.Add(49 * time.Hour)
	in.DepartureAt, in.ArrivalAt = rfc(dep), rfc(dep.Add(2*time.Hour))
	if _, err := uc.EditTrip(t.Context(), trip.PublicID, in); err != nil {
		t.Fatalf("time-only shift on an inactive bus: %v", err)
	}

	in = e.editOf(t, trip)
	in.BusID = e.cat.Buses[3].PublicID
	_, err := uc.EditTrip(t.Context(), trip.PublicID, in)
	wantAppErr(t, err, apperror.ErrBusInactive)

	in = e.editOf(t, trip)
	in.RouteID = e.cat.RouteBA.PublicID
	_, err = uc.EditTrip(t.Context(), trip.PublicID, in)
	wantAppErr(t, err, apperror.ErrRouteInactive)

	in = e.editOf(t, trip)
	in.BusID = id.New()
	_, err = uc.EditTrip(t.Context(), trip.PublicID, in)
	wantAppErr(t, err, apperror.ErrBusNotFound)
}

// Route deactivation ignores an overdue scheduled trip (departure <= now), so
// an edit must not move such a trip into the future on the inactive route:
// that would leave an upcoming, bookable trip there.
func TestEditTrip_InactiveRouteOverdueTrip(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(-30*time.Minute))
	cat := NewCatalogueAdminUsecase(CatalogueAdminDeps{
		Tx: e.db, Stations: repository.NewStationRepository(e.db), Routes: repository.NewRouteRepository(e.db),
		Clock: e.clk.Now,
	})
	if _, err := cat.SetRouteActive(t.Context(), e.cat.RouteAB.PublicID, false); err != nil {
		t.Fatalf("deactivate route with an overdue trip: %v", err)
	}
	uc := e.tripOps()

	in := e.editOf(t, trip)
	dep := holdNow.Add(48 * time.Hour)
	in.DepartureAt, in.ArrivalAt = rfc(dep), rfc(dep.Add(2*time.Hour))
	_, err := uc.EditTrip(t.Context(), trip.PublicID, in)
	wantAppErr(t, err, apperror.ErrRouteInactive)
	if got := e.tripRow(t, trip.ID); !got.DepartureAt.Equal(trip.DepartureAt) || got.ScheduleOverride {
		t.Errorf("trip changed: %+v", got)
	}
}

func wantNotDeletable(t *testing.T, err error, reason string) {
	t.Helper()
	var ae *apperror.AppError
	if !errors.As(err, &ae) || ae.Code != "TRIP_NOT_DELETABLE" || len(ae.Fields) != 1 || ae.Fields[0].Params["reason"] != reason {
		t.Fatalf("err = %v, want TRIP_NOT_DELETABLE reason %q", err, reason)
	}
}

func (e *holdEnv) tripExists(t *testing.T, tripID uint) bool {
	t.Helper()
	var n int64
	if err := e.db.Raw(`SELECT count(*) FROM trips WHERE id = ?`, tripID).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func TestDeleteTrip_OneOffNoBookings(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	admin := e.customer(t, "admin@example.com")
	staff := e.statusActor(t, "c@example.com", enums.StaffPresetChecker)
	if err := repository.NewStaffAccessRepository(e.db).AssignTrip(t.Context(), staff.ID, trip.ID, admin.ID, holdNow); err != nil {
		t.Fatal(err)
	}
	if err := e.tripOps().DeleteTrip(t.Context(), trip.PublicID); err != nil {
		t.Fatal(err)
	}
	var seats, assigns int64
	e.db.Raw(`SELECT count(*) FROM trip_seats WHERE trip_id = ?`, trip.ID).Scan(&seats)
	e.db.Raw(`SELECT count(*) FROM trip_staff_assignments WHERE trip_id = ?`, trip.ID).Scan(&assigns)
	if e.tripExists(t, trip.ID) || seats != 0 || assigns != 0 {
		t.Fatalf("left behind: trip %v seats %d assignments %d", e.tripExists(t, trip.ID), seats, assigns)
	}
	if err := e.tripOps().DeleteTrip(t.Context(), trip.PublicID); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Errorf("second delete err = %v", err)
	}
}

func TestDeleteTrip_GeneratedRefused(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	slot := e.cat.Schedule(t, e.cat.RouteAB, e.cat.Buses[3], "10:00", 120, []int{1, 2, 3, 4, 5, 6, 7}, "650", true)
	mustExecUC(t, e.db, `UPDATE trips SET schedule_id = ?, service_date = '2026-12-09' WHERE id = ?`, slot.ID, trip.ID)
	wantNotDeletable(t, e.tripOps().DeleteTrip(t.Context(), trip.PublicID), "generated")
	if !e.tripExists(t, trip.ID) {
		t.Fatal("trip deleted")
	}
}

func TestDeleteTrip_ExpiredBookingRefused(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	u := e.customers(t, 1)[0]
	e.mustOrder(t, u, e.mustHold(t, u, leg(trip, "1A")))
	e.clk.Advance(time.Hour) // past the booking deadline
	wantNotDeletable(t, e.tripOps().DeleteTrip(t.Context(), trip.PublicID), "has_bookings")
	if !e.tripExists(t, trip.ID) {
		t.Fatal("trip deleted")
	}
}

func TestDeleteTrip_LiveHoldRefused(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	u := e.customers(t, 1)[0]
	e.mustHold(t, u, leg(trip, "1A"))
	wantNotDeletable(t, e.tripOps().DeleteTrip(t.Context(), trip.PublicID), "held")
	if !e.tripExists(t, trip.ID) {
		t.Fatal("trip deleted")
	}
}

// staffTripIDs lists the public IDs of StaffTrips in order.
func staffTripIDs(t *testing.T, e *holdEnv, actor models.User, date string) ([]string, []StaffTripView) {
	t.Helper()
	views, err := e.tripOps().StaffTrips(t.Context(), actor, date)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, len(views))
	for i, v := range views {
		ids[i] = v.Trip.PublicID
	}
	return ids, views
}

func sameIDs(got []string, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestStaffTrips_CheckerScope(t *testing.T) {
	e := newHoldEnv(t)
	day := clock.StartOfDay(holdNow)
	home := e.cat.Trip(t, e.cat.RouteAB, day.Add(10*time.Hour))
	assigned := e.cat.Trip(t, e.cat.RouteBA, day.Add(12*time.Hour))
	_ = e.cat.Trip(t, e.cat.RouteBA, day.Add(11*time.Hour)) // arrives at the home station only
	_ = e.cat.Trip(t, e.cat.RouteAB, day.Add(48*time.Hour)) // another day
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	chk := e.statusActor(t, "c1@example.com", enums.StaffPresetChecker)
	access := repository.NewStaffAccessRepository(e.db)
	if err := access.AddHomeStation(t.Context(), chk.ID, e.cat.StationA.ID, admin.ID, holdNow); err != nil {
		t.Fatal(err)
	}
	if err := access.AssignTrip(t.Context(), chk.ID, assigned.ID, admin.ID, holdNow); err != nil {
		t.Fatal(err)
	}

	for _, date := range []string{"", day.Format("2006-01-02")} {
		ids, views := staffTripIDs(t, e, chk, date)
		if !sameIDs(ids, home.PublicID, assigned.PublicID) {
			t.Fatalf("date %q = %v, want [%s %s]", date, ids, home.PublicID, assigned.PublicID)
		}
		for _, v := range views {
			if v.CarriedOver {
				t.Errorf("%s carried over", v.Trip.PublicID)
			}
			if v.AllowedSteps == nil {
				t.Errorf("%s AllowedSteps nil", v.Trip.PublicID)
			}
		}
	}
}

func TestStaffTrips_SupervisorAll(t *testing.T) {
	e := newHoldEnv(t)
	day := clock.StartOfDay(holdNow)
	a := e.cat.Trip(t, e.cat.RouteBA, day.Add(9*time.Hour))
	b := e.cat.Trip(t, e.cat.RouteAB, day.Add(11*time.Hour))
	sup := e.statusActor(t, "s1@example.com", enums.StaffPresetSupervisor)
	ids, _ := staffTripIDs(t, e, sup, day.Format("2006-01-02"))
	if !sameIDs(ids, a.PublicID, b.PublicID) {
		t.Fatalf("supervisor = %v", ids)
	}
	// A Checker with no home station and no assignment sees nothing.
	chk := e.statusActor(t, "c2@example.com", enums.StaffPresetChecker)
	if ids, _ := staffTripIDs(t, e, chk, ""); len(ids) != 0 {
		t.Fatalf("empty checker = %v", ids)
	}
}

func TestStaffTrips_CarriesOverDeparted(t *testing.T) {
	e := newHoldEnv(t)
	day := clock.StartOfDay(holdNow)
	stuck := e.cat.Trip(t, e.cat.RouteAB, day.Add(-4*time.Hour)) // yesterday 20:00
	_ = e.cat.Trip(t, e.cat.RouteAB, day.Add(-6*time.Hour))      // yesterday 18:00, still scheduled: not listed
	today := e.cat.Trip(t, e.cat.RouteAB, day.Add(9*time.Hour))
	if err := e.db.Exec(`UPDATE trips SET status = 'departed' WHERE id = ?`, stuck.ID).Error; err != nil {
		t.Fatal(err)
	}
	sup := e.statusActor(t, "s1@example.com", enums.StaffPresetSupervisor)

	ids, views := staffTripIDs(t, e, sup, "")
	if !sameIDs(ids, stuck.PublicID, today.PublicID) {
		t.Fatalf("list = %v, want [%s %s]", ids, stuck.PublicID, today.PublicID)
	}
	if !views[0].CarriedOver || views[1].CarriedOver {
		t.Errorf("CarriedOver = %v, %v", views[0].CarriedOver, views[1].CarriedOver)
	}
	if len(views[0].AllowedSteps) == 0 {
		t.Error("carried-over trip has no steps")
	}

	if err := e.db.Exec(`UPDATE trips SET status = 'completed' WHERE id = ?`, stuck.ID).Error; err != nil {
		t.Fatal(err)
	}
	ids, _ = staffTripIDs(t, e, sup, "")
	if !sameIDs(ids, today.PublicID) {
		t.Fatalf("after completing = %v", ids)
	}

	_, err := e.tripOps().StaffTrips(t.Context(), sup, "07-12-2026")
	if err == nil {
		t.Fatal("malformed date accepted")
	}
}

// A route change waits on the requested route's lock, so a deactivation
// committing meanwhile refuses it.
func TestEditTrip_WaitsForRouteDeactivation(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	in := e.editOf(t, trip)
	in.RouteID = e.cat.RouteBA.PublicID

	side := e.db.Gorm().Begin()
	defer side.Rollback()
	if err := side.Exec("UPDATE routes SET status = 'inactive' WHERE id = ?", e.cat.RouteBA.ID).Error; err != nil {
		t.Fatalf("side update: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := e.tripOps().EditTrip(context.Background(), trip.PublicID, in)
		done <- err
	}()
	e.waitForLockWait(t)
	if err := side.Commit().Error; err != nil {
		t.Fatalf("side commit: %v", err)
	}
	wantAppErr(t, <-done, apperror.ErrRouteInactive)
	if got := e.tripRow(t, trip.ID); got.RouteID != e.cat.RouteAB.ID {
		t.Errorf("route = %d, want unchanged", got.RouteID)
	}
}
