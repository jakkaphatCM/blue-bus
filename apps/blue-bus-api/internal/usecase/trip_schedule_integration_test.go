//go:build integration

package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// ttNow is 10:00 on Sunday 6 Dec 2026 in Bangkok, so today's 08:00 is past
// and the window's due days are 7..20 Dec.
var ttNow = bangkok(6, 10, 0)

var everyDay = []int{1, 2, 3, 4, 5, 6, 7}

type ttEnv struct {
	db        *repo.DB
	cat       *testsupport.Catalogue
	uc        TripScheduleUsecase
	schedules repository.TripScheduleRepository
	trips     repository.TripRepository
	admin     *models.User
	users     int
}

func newTTEnv(t *testing.T) *ttEnv {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)
	e := &ttEnv{
		db: db, cat: testsupport.NewCatalogue(t, db),
		schedules: repository.NewTripScheduleRepository(db), trips: repository.NewTripRepository(db),
	}
	e.uc = NewTripScheduleUsecase(TripScheduleDeps{
		Tx: db, Schedules: e.schedules, Trips: e.trips, Seats: repository.NewTripSeatRepository(db),
		Buses: repository.NewBusRepository(db), Routes: repository.NewRouteRepository(db),
		Clock: func() time.Time { return ttNow }, Log: zap.NewNop(),
	})
	e.admin = e.user(t, "Admin", enums.RoleAdmin)
	return e
}

func (e *ttEnv) user(t *testing.T, name string, role enums.Role) *models.User {
	t.Helper()
	e.users++
	u := &models.User{PublicID: id.New(), Name: name, Email: fmt.Sprintf("u%d@example.com", e.users), Role: role, Status: enums.UserStatusActive}
	if err := repository.NewUserRepository(e.db).Create(t.Context(), u); err != nil {
		t.Fatalf("create user: %v", err)
	}
	return u
}

func (e *ttEnv) input(route *models.Route, bus *models.Bus, dep string, dur int, days []int, price string, active bool) ScheduleInput {
	return ScheduleInput{
		RouteID: route.PublicID, DepartureTime: dep, DurationMinutes: dur, Weekdays: days,
		BusID: bus.PublicID, Price: price, Active: &active,
	}
}

func (e *ttEnv) create(t *testing.T, in ScheduleInput) (*ScheduleView, *SyncReport) {
	t.Helper()
	v, rep, err := e.uc.Create(t.Context(), e.admin.ID, in)
	if err != nil {
		t.Fatalf("create slot: %v", err)
	}
	return v, rep
}

func (e *ttEnv) update(t *testing.T, slotID string, in ScheduleInput) (*ScheduleView, *SyncReport) {
	t.Helper()
	v, rep, err := e.uc.Update(t.Context(), slotID, in)
	if err != nil {
		t.Fatalf("update slot: %v", err)
	}
	return v, rep
}

func (e *ttEnv) slot(t *testing.T, publicID string) *models.TripSchedule {
	t.Helper()
	s, err := e.schedules.FindByPublicID(t.Context(), publicID)
	if err != nil {
		t.Fatalf("find slot: %v", err)
	}
	return s
}

// slotTrips returns every trip linked to the slot, by departure.
func (e *ttEnv) slotTrips(t *testing.T, slotID uint) []models.Trip {
	t.Helper()
	var out []models.Trip
	if err := e.db.Where("schedule_id = ?", slotID).Order("departure_at, id").Find(&out).Error; err != nil {
		t.Fatal(err)
	}
	return out
}

func (e *ttEnv) trip(t *testing.T, publicID string) models.Trip {
	t.Helper()
	tr, err := e.trips.FindByPublicID(t.Context(), publicID)
	if err != nil {
		t.Fatalf("find trip: %v", err)
	}
	return *tr
}

func (e *ttEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if err := e.db.Exec(sql, args...).Error; err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func (e *ttEnv) firstSeat(t *testing.T, trip models.Trip) models.TripSeat {
	t.Helper()
	var seat models.TripSeat
	if err := e.db.Where("trip_id = ?", trip.ID).Order("id").First(&seat).Error; err != nil {
		t.Fatal(err)
	}
	return seat
}

// book puts a fresh customer's one-seat booking on the trip, in an order of
// the matching status (pending, paid or expired). A confirmed booking also
// marks the seat booked, as BookByHold does.
func (e *ttEnv) book(t *testing.T, trip models.Trip, status enums.BookingStatus, expiresAt time.Time) {
	t.Helper()
	ctx := t.Context()
	u := e.user(t, "Customer", enums.RoleCustomer)
	hold := &models.Hold{PublicID: id.New(), UserID: u.ID, ExpiresAt: expiresAt, Status: enums.HoldStatusConverted}
	if err := e.db.Create(hold).Error; err != nil {
		t.Fatal(err)
	}
	o := &models.Order{
		PublicID: id.New(), UserID: u.ID, HoldID: hold.ID, ContactPhone: "0812345678",
		ContactEmail: u.Email, ExpiresAt: expiresAt, Total: trip.Price,
	}
	switch status {
	case enums.BookingStatusPendingPayment:
		o.Status = enums.OrderStatusPendingPayment
	case enums.BookingStatusConfirmed:
		paidAt := expiresAt
		o.Status, o.PaidAt = enums.OrderStatusPaid, &paidAt
	case enums.BookingStatusExpired:
		o.Status = enums.OrderStatusExpired
	default:
		t.Fatalf("book: status %s not supported", status)
	}
	if err := repository.NewOrderRepository(e.db).Create(ctx, o); err != nil {
		t.Fatalf("order: %v", err)
	}
	b := &models.Booking{
		PublicID: id.New(), UserID: u.ID, OrderID: o.ID, Status: status, ContactPhone: "0812345678",
		ContactEmail: u.Email, ExpiresAt: expiresAt, Total: trip.Price,
	}
	bookings := repository.NewBookingRepository(e.db)
	ref := fmt.Sprintf("TT%04d", e.users)
	if err := bookings.CreateWithReference(ctx, b, func() string { return ref }, 1); err != nil {
		t.Fatalf("booking: %v", err)
	}
	p := &models.BookingPassenger{BookingID: b.ID, Position: 1, FullName: "P", IDType: enums.IDDocNationalID, IDNumber: "1234567890123"}
	if err := bookings.AddPassengers(ctx, []*models.BookingPassenger{p}); err != nil {
		t.Fatal(err)
	}
	seat := e.firstSeat(t, trip)
	item := models.BookingItem{BookingID: b.ID, PassengerID: p.ID, TripID: trip.ID, TripSeatID: seat.ID, SeatNo: seat.SeatNo, Price: trip.Price}
	if err := bookings.AddItems(ctx, []models.BookingItem{item}); err != nil {
		t.Fatal(err)
	}
	if status == enums.BookingStatusConfirmed {
		e.exec(t, "UPDATE trip_seats SET status = 'booked' WHERE id = ?", seat.ID)
	}
}

// holdSeat gives a fresh customer a live hold on the trip's first seat.
func (e *ttEnv) holdSeat(t *testing.T, trip models.Trip, until time.Time) {
	t.Helper()
	u := e.user(t, "Holder", enums.RoleCustomer)
	hold := &models.Hold{PublicID: id.New(), UserID: u.ID, ExpiresAt: until, Status: enums.HoldStatusActive}
	if err := e.db.Create(hold).Error; err != nil {
		t.Fatal(err)
	}
	seat := e.firstSeat(t, trip)
	if err := repository.NewTripSeatRepository(e.db).Claim(t.Context(), []uint{seat.ID}, hold.ID, until); err != nil {
		t.Fatal(err)
	}
}

func (e *ttEnv) newBus(t *testing.T, plate string) *models.Bus {
	t.Helper()
	seats, err := seatlayout.Generate(enums.Layout22, 10)
	if err != nil {
		t.Fatal(err)
	}
	b := &models.Bus{
		PublicID: id.New(), PlateNumber: plate, BusType: enums.BusTypeStandard,
		LayoutTemplate: enums.Layout22, RowCount: 10, Status: enums.CatalogueStatusActive,
	}
	if err := repository.NewBusRepository(e.db).CreateWithSeats(t.Context(), b, seats); err != nil {
		t.Fatal(err)
	}
	return b
}

func decDay(d int) string { return fmt.Sprintf("2026-12-%02d", d) }

func serviceDay(t *testing.T, tr models.Trip) string {
	t.Helper()
	if tr.ServiceDate == nil {
		t.Fatalf("trip %s has no service date", tr.PublicID)
	}
	return tr.ServiceDate.Format("2006-01-02")
}

func publicIDs(trips []models.Trip) []string {
	out := make([]string, len(trips))
	for i, tr := range trips {
		out[i] = tr.PublicID
	}
	return out
}

func TestSchedule_CreateGenerates(t *testing.T) {
	e := newTTEnv(t)
	v, rep := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	if rep.Created != 14 || rep.Removed != 0 || rep.Repriced != 0 || len(rep.Kept) != 0 || len(rep.Skipped) != 0 {
		t.Fatalf("report = %+v", rep)
	}
	if v.DepartureTime != "08:00" || v.ArrivalTime != "10:00" || v.ArrivesNextDay || v.TripsPerWeek != 7 ||
		v.Price.StringFixed(2) != "850.00" || !v.Active || len(v.Gaps) != 0 || len(v.OutdatedTrips) != 0 {
		t.Fatalf("view = %+v", v)
	}
	if v.Route.PublicID != e.cat.RouteAB.PublicID || v.Route.Origin.NameTH != "A" || !v.Route.Active ||
		v.Bus.PublicID != e.cat.Buses[0].PublicID || v.Bus.Plate != e.cat.Buses[0].PlateNumber || v.Bus.Capacity != 40 {
		t.Fatalf("view refs = %+v %+v", v.Route, v.Bus)
	}
	s := e.slot(t, v.PublicID)
	if s.CreatedBy == nil || *s.CreatedBy != e.admin.ID {
		t.Errorf("created_by = %v", s.CreatedBy)
	}
	trips := e.slotTrips(t, s.ID)
	if len(trips) != 14 {
		t.Fatalf("trips = %d, want 14", len(trips))
	}
	for i, tr := range trips {
		d := 7 + i
		if !tr.DepartureAt.Equal(bangkok(d, 8, 0)) || !tr.ArrivalAt.Equal(bangkok(d, 10, 0)) {
			t.Errorf("trip %d departs %s", i, tr.DepartureAt)
		}
		if serviceDay(t, tr) != decDay(d) || !tr.BookingOpen || tr.Status != enums.TripStatusScheduled ||
			tr.Price.StringFixed(2) != "850.00" || tr.BusID != e.cat.Buses[0].ID || tr.RouteID != e.cat.RouteAB.ID {
			t.Errorf("trip %d = %+v", i, tr)
		}
	}
}

func TestSchedule_OvernightView(t *testing.T) {
	e := newTTEnv(t)
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "22:30", 600, []int{5}, "999.99", true))
	if v.ArrivalTime != "08:30" || !v.ArrivesNextDay || v.TripsPerWeek != 1 || !slices.Equal(v.Weekdays, []int{5}) {
		t.Fatalf("view = %+v", v)
	}
}

func TestSchedule_NotFound(t *testing.T) {
	e := newTTEnv(t)
	ctx := t.Context()
	_, _, err := e.uc.Create(ctx, e.admin.ID, e.input(&models.Route{PublicID: id.New()}, e.cat.Buses[0], "08:00", 60, everyDay, "100", true))
	wantAppErr(t, err, apperror.ErrRouteNotFound)
	_, _, err = e.uc.Create(ctx, e.admin.ID, e.input(e.cat.RouteAB, &models.Bus{PublicID: id.New()}, "08:00", 60, everyDay, "100", true))
	wantAppErr(t, err, apperror.ErrBusNotFound)
	_, _, err = e.uc.Update(ctx, id.New(), e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 60, everyDay, "100", true))
	wantAppErr(t, err, apperror.ErrScheduleNotFound)
	_, err = e.uc.Delete(ctx, id.New())
	wantAppErr(t, err, apperror.ErrScheduleNotFound)

	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 60, everyDay, "100", false))
	_, _, err = e.uc.Update(ctx, v.PublicID, e.input(e.cat.RouteBA, e.cat.Buses[0], "08:00", 60, everyDay, "100", false))
	ae := wantAppErr(t, err, apperror.Validation())
	if len(ae.Fields) != 1 || ae.Fields[0].Field != "routeId" || ae.Fields[0].Code != "INVALID_VALUE" {
		t.Fatalf("fields = %+v", ae.Fields)
	}
}

func TestSchedule_InactiveRouteOrBus(t *testing.T) {
	e := newTTEnv(t)
	ctx := t.Context()

	e.exec(t, "UPDATE routes SET status = 'inactive' WHERE id = ?", e.cat.RouteAB.ID)
	_, _, err := e.uc.Create(ctx, e.admin.ID, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	wantAppErr(t, err, apperror.ErrRouteInactive)
	_, rep := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", false))
	if rep.Created != 0 {
		t.Errorf("inactive slot created %d trips", rep.Created)
	}

	e.exec(t, "UPDATE buses SET status = 'inactive' WHERE id = ?", e.cat.Buses[1].ID)
	_, _, err = e.uc.Create(ctx, e.admin.ID, e.input(e.cat.RouteBA, e.cat.Buses[1], "08:00", 120, everyDay, "850", true))
	wantAppErr(t, err, apperror.ErrBusInactive)
	e.create(t, e.input(e.cat.RouteBA, e.cat.Buses[1], "08:00", 120, everyDay, "850", false))

	// A station deactivated under an active route also blocks an active slot.
	e.exec(t, "UPDATE routes SET status = 'active' WHERE id = ?", e.cat.RouteAB.ID)
	e.exec(t, "UPDATE stations SET status = 'inactive' WHERE id = ?", e.cat.StationB.ID)
	_, _, err = e.uc.Create(ctx, e.admin.ID, e.input(e.cat.RouteAB, e.cat.Buses[2], "08:00", 120, everyDay, "850", true))
	wantAppErr(t, err, apperror.ErrRouteInactive)
	e.exec(t, "UPDATE stations SET status = 'active' WHERE id = ?", e.cat.StationB.ID)

	// Switching off an existing slot whose route was deactivated later works,
	// and so does editing it while off.
	// 12:00 today is still ahead at 10:00, so today runs too.
	v, rep := e.create(t, e.input(e.cat.RouteBA, e.cat.Buses[2], "12:00", 120, everyDay, "850", true))
	if rep.Created != 15 {
		t.Fatalf("created = %d", rep.Created)
	}
	e.exec(t, "UPDATE routes SET status = 'inactive' WHERE id = ?", e.cat.RouteBA.ID)
	_, _, err = e.uc.Update(ctx, v.PublicID, e.input(e.cat.RouteBA, e.cat.Buses[2], "13:00", 120, everyDay, "850", true))
	wantAppErr(t, err, apperror.ErrRouteInactive)
	off, rep := e.update(t, v.PublicID, e.input(e.cat.RouteBA, e.cat.Buses[2], "12:00", 120, everyDay, "850", false))
	if off.Active || rep.Removed != 15 || rep.Created != 0 {
		t.Fatalf("switch off: view active %v, report %+v", off.Active, rep)
	}
	e.update(t, v.PublicID, e.input(e.cat.RouteBA, e.cat.Buses[1], "14:00", 60, []int{1}, "500", false))
}

func TestSchedule_BusConflict(t *testing.T) {
	e := newTTEnv(t)
	ctx := t.Context()
	bus := e.cat.Buses[0]
	first, _ := e.create(t, e.input(e.cat.RouteAB, bus, "08:00", 120, everyDay, "850", true))

	_, _, err := e.uc.Create(ctx, e.admin.ID, e.input(e.cat.RouteBA, bus, "09:00", 60, []int{1}, "850", true))
	ae := wantAppErr(t, err, apperror.ErrScheduleBusConflict)
	if len(ae.Fields) != 1 || ae.Fields[0].Field != "busId" || ae.Fields[0].Code != "SCHEDULE_BUS_CONFLICT" {
		t.Fatalf("fields = %+v", ae.Fields)
	}
	p := ae.Fields[0].Params
	origin, _ := p["origin"].(map[string]any)
	if p["scheduleId"] != first.PublicID || p["departureTime"] != "08:00" || p["arrivalTime"] != "10:00" ||
		!slices.Equal(p["weekdays"].([]int), everyDay) || origin["nameTh"] != "A" || origin["province"] != "Chonburi" {
		t.Fatalf("params = %+v", p)
	}

	// Back to back is not a clash.
	e.create(t, e.input(e.cat.RouteBA, bus, "10:00", 60, everyDay, "850", true))

	second, _ := e.create(t, e.input(e.cat.RouteBA, bus, "09:00", 60, []int{1}, "850", false))
	_, _, err = e.uc.Update(ctx, second.PublicID, e.input(e.cat.RouteBA, bus, "09:00", 60, []int{1}, "850", true))
	wantAppErr(t, err, apperror.ErrScheduleBusConflict)

	// A slot never clashes with itself.
	e.update(t, first.PublicID, e.input(e.cat.RouteAB, bus, "07:30", 150, everyDay, "850", true))
}

func TestSchedule_ConcurrentSavesSameBus(t *testing.T) {
	e := newTTEnv(t)
	bus := e.cat.Buses[0]
	ins := []ScheduleInput{
		e.input(e.cat.RouteAB, bus, "08:00", 120, everyDay, "850", true),
		e.input(e.cat.RouteBA, bus, "09:00", 120, everyDay, "850", true),
	}

	// Hold the bus row in a side transaction so both saves queue on the
	// slot write's bus lock, then let them through together.
	locked, release := make(chan struct{}), make(chan struct{})
	txErr := make(chan error, 1)
	go func() {
		txErr <- e.db.InTx(context.Background(), func(ctx context.Context) error {
			if err := repository.NewBusRepository(e.db).LockNoKeyUpdate(ctx, []uint{bus.ID}); err != nil {
				return err
			}
			close(locked)
			<-release
			return nil
		})
	}()
	<-locked

	errs := make([]error, len(ins))
	done := make(chan struct{})
	var wg sync.WaitGroup
	for i := range ins {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, errs[i] = e.uc.Create(context.Background(), e.admin.ID, ins[i])
		}()
	}
	go func() { wg.Wait(); close(done) }()
	time.Sleep(300 * time.Millisecond)
	select {
	case <-done:
		t.Fatal("saves did not wait for the bus lock")
	default:
	}
	close(release)
	if err := <-txErr; err != nil {
		t.Fatalf("side tx: %v", err)
	}
	<-done

	ok, conflicts := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case asAppError(t, err).Code == apperror.ErrScheduleBusConflict.Code:
			conflicts++
		default:
			t.Fatalf("unexpected err %v", err)
		}
	}
	if ok != 1 || conflicts != 1 {
		t.Fatalf("ok = %d, conflicts = %d; errs = %v", ok, conflicts, errs)
	}
	var n int64
	e.db.Table("trip_schedules").Count(&n)
	if n != 1 {
		t.Fatalf("slots = %d, want 1", n)
	}
}

// failingViews makes the post-commit view read fail.
type failingViews struct {
	repository.TripScheduleRepository
}

func (failingViews) ListAll(context.Context, *uint) ([]repository.ScheduleRow, error) {
	return nil, errors.New("view read failed")
}

func TestSchedule_SaveSurvivesViewFailure(t *testing.T) {
	e := newTTEnv(t)
	uc := NewTripScheduleUsecase(TripScheduleDeps{
		Tx: e.db, Schedules: failingViews{e.schedules}, Trips: e.trips, Seats: repository.NewTripSeatRepository(e.db),
		Buses: repository.NewBusRepository(e.db), Routes: repository.NewRouteRepository(e.db),
		Clock: func() time.Time { return ttNow }, Log: zap.NewNop(),
	})
	v, rep, err := uc.Create(t.Context(), e.admin.ID, e.input(e.cat.RouteAB, e.cat.Buses[0], "22:30", 600, everyDay, "850", true))
	if err != nil {
		t.Fatalf("create after commit answered %v", err)
	}
	if rep.Created != 15 { // 22:30 today is still ahead
		t.Fatalf("report = %+v", rep)
	}
	if v.PublicID == "" || v.DepartureTime != "22:30" || v.ArrivalTime != "08:30" || !v.ArrivesNextDay ||
		v.Price.StringFixed(2) != "850.00" || v.Route.PublicID != e.cat.RouteAB.PublicID || v.Bus.PublicID != e.cat.Buses[0].PublicID {
		t.Fatalf("fallback view = %+v", v)
	}
	if len(e.slotTrips(t, e.slot(t, v.PublicID).ID)) != 15 {
		t.Fatal("slot or trips not saved")
	}
}

// cancelAfterWrite cancels the request context once a transaction commits, as
// a client abort between the slot write and the generation would.
type cancelAfterWrite struct {
	TxRunner
	cancel context.CancelFunc
}

func (c cancelAfterWrite) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	err := c.TxRunner.InTx(ctx, fn)
	c.cancel()
	return err
}

func TestSchedule_ClientAbortAfterCommitStillGenerates(t *testing.T) {
	e := newTTEnv(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	uc := NewTripScheduleUsecase(TripScheduleDeps{
		Tx: cancelAfterWrite{e.db, cancel}, Schedules: e.schedules, Trips: e.trips, Seats: repository.NewTripSeatRepository(e.db),
		Buses: repository.NewBusRepository(e.db), Routes: repository.NewRouteRepository(e.db),
		Clock: func() time.Time { return ttNow }, Log: zap.NewNop(),
	})
	v, rep, err := uc.Create(ctx, e.admin.ID, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if ctx.Err() == nil {
		t.Fatal("test did not cancel the context")
	}
	if rep.Created != 14 {
		t.Fatalf("report = %+v", rep)
	}
	if n := len(e.slotTrips(t, e.slot(t, v.PublicID).ID)); n != 14 {
		t.Fatalf("trips = %d, want 14", n)
	}
}

func TestReconcile_PriceOnlyInPlace(t *testing.T) {
	e := newTTEnv(t)
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	s := e.slot(t, v.PublicID)
	before := e.slotTrips(t, s.ID)
	e.book(t, before[0], enums.BookingStatusConfirmed, ttNow.Add(-time.Hour))

	v, rep := e.update(t, v.PublicID, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "900.5", true))
	if rep.Repriced != 13 || rep.Removed != 0 || rep.Created != 0 || len(rep.Kept) != 1 {
		t.Fatalf("report = %+v", rep)
	}
	k := rep.Kept[0]
	if k.TripID != before[0].PublicID || k.Date != decDay(7) || !k.DepartureAt.Equal(bangkok(7, 8, 0)) || k.SeatsSold != 1 ||
		!slices.Equal(k.Reasons, []enums.OutdatedReason{enums.OutdatedPrice}) {
		t.Fatalf("kept = %+v", k)
	}
	after := e.slotTrips(t, s.ID)
	if !slices.Equal(publicIDs(after), publicIDs(before)) {
		t.Fatal("price edit changed trip public IDs")
	}
	if after[0].Price.StringFixed(2) != "850.00" {
		t.Errorf("booked trip price = %s", after[0].Price)
	}
	for _, tr := range after[1:] {
		if tr.Price.StringFixed(2) != "900.50" {
			t.Errorf("trip %s price = %s", tr.PublicID, tr.Price)
		}
	}
	if len(v.OutdatedTrips) != 1 || v.OutdatedTrips[0].TripID != before[0].PublicID {
		t.Errorf("outdated = %+v", v.OutdatedTrips)
	}
}

func TestReconcile_TimeChange(t *testing.T) {
	e := newTTEnv(t)
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	s := e.slot(t, v.PublicID)
	before := e.slotTrips(t, s.ID)
	booked := before[1]
	e.book(t, booked, enums.BookingStatusConfirmed, ttNow.Add(-time.Hour))

	_, rep := e.update(t, v.PublicID, e.input(e.cat.RouteAB, e.cat.Buses[0], "09:00", 120, everyDay, "850", true))
	if rep.Removed != 13 || rep.Created != 13 || rep.Repriced != 0 || len(rep.Kept) != 1 ||
		rep.Kept[0].TripID != booked.PublicID || !slices.Equal(rep.Kept[0].Reasons, []enums.OutdatedReason{enums.OutdatedTime}) {
		t.Fatalf("report = %+v", rep)
	}
	after := e.slotTrips(t, s.ID)
	if len(after) != 14 {
		t.Fatalf("trips = %d, want 14", len(after))
	}
	for i, tr := range after {
		d := 7 + i
		if serviceDay(t, tr) != decDay(d) {
			t.Fatalf("trip %d day %s, want %s", i, serviceDay(t, tr), decDay(d))
		}
		if d == 8 {
			if tr.PublicID != booked.PublicID || !tr.DepartureAt.Equal(bangkok(8, 8, 0)) {
				t.Errorf("booked day trip = %+v", tr)
			}
			continue
		}
		if !tr.DepartureAt.Equal(bangkok(d, 9, 0)) || slices.Contains(publicIDs(before), tr.PublicID) {
			t.Errorf("trip %d = %s at %s", i, tr.PublicID, tr.DepartureAt)
		}
	}
	var gone int64
	e.db.Model(&models.Trip{}).Where("public_id IN ?", publicIDs(before)).Count(&gone)
	if gone != 1 {
		t.Errorf("old trips left = %d, want only the booked one", gone)
	}
}

func TestReconcile_KeepsLiveHold(t *testing.T) {
	e := newTTEnv(t)
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	trips := e.slotTrips(t, e.slot(t, v.PublicID).ID)
	e.holdSeat(t, trips[0], ttNow.Add(10*time.Minute))

	_, rep := e.update(t, v.PublicID, e.input(e.cat.RouteAB, e.cat.Buses[0], "09:00", 120, everyDay, "850", true))
	if len(rep.Kept) != 1 || rep.Kept[0].TripID != trips[0].PublicID || rep.Kept[0].SeatsSold != 0 {
		t.Fatalf("kept = %+v", rep.Kept)
	}
	if tr := e.trip(t, trips[0].PublicID); tr.Status != enums.TripStatusScheduled || tr.ScheduleID == nil {
		t.Errorf("held trip = %+v", tr)
	}
}

func TestReconcile_KeepsPendingBooking(t *testing.T) {
	e := newTTEnv(t)
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	trips := e.slotTrips(t, e.slot(t, v.PublicID).ID)
	e.book(t, trips[0], enums.BookingStatusPendingPayment, ttNow.Add(5*time.Minute))

	_, rep := e.update(t, v.PublicID, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "900", true))
	if len(rep.Kept) != 1 || rep.Kept[0].TripID != trips[0].PublicID || rep.Repriced != 13 {
		t.Fatalf("report = %+v", rep)
	}
	if tr := e.trip(t, trips[0].PublicID); tr.Price.StringFixed(2) != "850.00" {
		t.Errorf("pending trip repriced to %s", tr.Price)
	}
}

func TestReconcile_HistoryCancelsAndDetaches(t *testing.T) {
	e := newTTEnv(t)
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	s := e.slot(t, v.PublicID)
	trips := e.slotTrips(t, s.ID)
	expired, staffed := trips[0], trips[1]
	e.book(t, expired, enums.BookingStatusExpired, ttNow.Add(-time.Hour))
	staff := e.user(t, "Somchai", enums.RoleStaff)
	if err := repository.NewStaffAccessRepository(e.db).AssignTrip(t.Context(), staff.ID, staffed.ID, e.admin.ID, ttNow); err != nil {
		t.Fatal(err)
	}

	_, rep := e.update(t, v.PublicID, e.input(e.cat.RouteAB, e.cat.Buses[0], "09:00", 120, everyDay, "850", true))
	if rep.Removed != 14 || rep.Created != 14 || len(rep.Kept) != 0 {
		t.Fatalf("report = %+v", rep)
	}
	if len(rep.Unassigned) != 1 || rep.Unassigned[0] != (UnassignedStaff{Date: decDay(8), TripID: staffed.PublicID, StaffName: "Somchai"}) {
		t.Fatalf("unassigned = %+v", rep.Unassigned)
	}
	for _, old := range []models.Trip{expired, staffed} {
		tr := e.trip(t, old.PublicID)
		if tr.Status != enums.TripStatusCancelled || tr.ScheduleID != nil || tr.ServiceDate != nil {
			t.Errorf("history trip = %+v", tr)
		}
	}
	after := e.slotTrips(t, s.ID)
	if len(after) != 14 || !after[0].DepartureAt.Equal(bangkok(7, 9, 0)) || !after[1].DepartureAt.Equal(bangkok(8, 9, 0)) {
		t.Fatalf("regenerated = %d trips, first at %s", len(after), after[0].DepartureAt)
	}
}

func TestReconcile_BlockedOnlyTripIsDetached(t *testing.T) {
	e := newTTEnv(t)
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	s := e.slot(t, v.PublicID)
	trips := e.slotTrips(t, s.ID)
	blocked := trips[0]
	e.exec(t, "UPDATE trip_seats SET status = 'blocked' WHERE id = ?", e.firstSeat(t, blocked).ID)

	_, rep := e.update(t, v.PublicID, e.input(e.cat.RouteAB, e.cat.Buses[0], "09:00", 120, everyDay, "850", true))
	if rep.Removed != 14 || len(rep.Kept) != 0 {
		t.Fatalf("report = %+v", rep)
	}
	tr := e.trip(t, blocked.PublicID)
	if tr.Status != enums.TripStatusCancelled || tr.ScheduleID != nil || tr.ServiceDate != nil {
		t.Fatalf("blocked trip = %+v, want cancelled and detached", tr)
	}

	// Price-only change keeps the trip and its block, updating the price in place.
	v2, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[1], "08:00", 120, []int{1}, "850", true))
	s2 := e.slot(t, v2.PublicID)
	t2 := e.slotTrips(t, s2.ID)[0]
	e.exec(t, "UPDATE trip_seats SET status = 'blocked' WHERE id = ?", e.firstSeat(t, t2).ID)
	e.update(t, v2.PublicID, e.input(e.cat.RouteAB, e.cat.Buses[1], "08:00", 120, []int{1}, "900", true))
	after := e.trip(t, t2.PublicID)
	if after.Status != enums.TripStatusScheduled || after.ScheduleID == nil || after.Price.StringFixed(2) != "900.00" {
		t.Fatalf("repriced trip = %+v", after)
	}
}

func TestReconcile_MatchingTripUntouched(t *testing.T) {
	e := newTTEnv(t)
	v, rep := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, []int{1}, "850", true))
	if rep.Created != 2 {
		t.Fatalf("created = %d, want the Mondays 7 and 14 Dec", rep.Created)
	}
	s := e.slot(t, v.PublicID)
	mondays := e.slotTrips(t, s.ID)

	_, rep = e.update(t, v.PublicID, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, []int{1, 3}, "850", true))
	if rep.Created != 2 || rep.Removed != 0 || rep.Repriced != 0 || len(rep.Kept) != 0 {
		t.Fatalf("report = %+v", rep)
	}
	after := e.slotTrips(t, s.ID)
	var days []string
	for _, tr := range after {
		days = append(days, serviceDay(t, tr))
	}
	if !slices.Equal(days, []string{decDay(7), decDay(9), decDay(14), decDay(16)}) {
		t.Fatalf("days = %v", days)
	}
	if after[0].PublicID != mondays[0].PublicID || after[2].PublicID != mondays[1].PublicID {
		t.Error("matching Monday trips were replaced")
	}
}

func TestSchedule_DisableAndDelete(t *testing.T) {
	e := newTTEnv(t)
	ctx := t.Context()
	in := e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true)
	v, _ := e.create(t, in)
	s := e.slot(t, v.PublicID)
	trips := e.slotTrips(t, s.ID)
	booked := trips[2]
	e.book(t, booked, enums.BookingStatusConfirmed, ttNow.Add(-time.Hour))

	off := false
	in.Active = &off
	v, rep := e.update(t, v.PublicID, in)
	if rep.Removed != 13 || rep.Created != 0 || len(rep.Kept) != 1 ||
		!slices.Equal(rep.Kept[0].Reasons, []enums.OutdatedReason{enums.OutdatedInactive}) {
		t.Fatalf("disable report = %+v", rep)
	}
	if len(v.Gaps) != 0 || len(v.OutdatedTrips) != 1 || v.OutdatedTrips[0].TripID != booked.PublicID {
		t.Fatalf("disabled view gaps %+v outdated %+v", v.Gaps, v.OutdatedTrips)
	}
	if left := e.slotTrips(t, s.ID); len(left) != 1 || left[0].PublicID != booked.PublicID {
		t.Fatalf("trips left = %v", publicIDs(left))
	}

	// A past trip of the slot (yesterday) is detached on delete too.
	yesterday := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	past := &models.Trip{
		PublicID: id.New(), RouteID: s.RouteID, BusID: s.BusID, DepartureAt: bangkok(5, 8, 0), ArrivalAt: bangkok(5, 10, 0),
		Price: decimal.RequireFromString("850.00"), Status: enums.TripStatusCompleted, BookingOpen: true,
		ScheduleID: &s.ID, ServiceDate: &yesterday,
	}
	if err := e.trips.Create(ctx, past); err != nil {
		t.Fatal(err)
	}

	rep, err := e.uc.Delete(ctx, v.PublicID)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if len(rep.Kept) != 1 || rep.Kept[0].TripID != booked.PublicID || rep.Removed != 0 {
		t.Fatalf("delete report = %+v", rep)
	}
	if _, err := e.schedules.FindByPublicID(ctx, v.PublicID); err == nil {
		t.Fatal("slot still exists")
	}
	for _, id := range []string{booked.PublicID, past.PublicID} {
		tr := e.trip(t, id)
		if tr.ScheduleID != nil || tr.ServiceDate != nil || tr.Status == enums.TripStatusCancelled {
			t.Errorf("trip after delete = %+v", tr)
		}
	}
}

func TestSchedule_DeleteRemovesUnbooked(t *testing.T) {
	e := newTTEnv(t)
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	rep, err := e.uc.Delete(t.Context(), v.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Removed != 14 || len(rep.Kept) != 0 {
		t.Fatalf("report = %+v", rep)
	}
	var n int64
	e.db.Model(&models.Trip{}).Count(&n)
	if n != 0 {
		t.Fatalf("trips left = %d", n)
	}
}

func TestGenerate_Idempotent(t *testing.T) {
	e := newTTEnv(t)
	ctx := t.Context()
	s := e.cat.Schedule(t, e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850.00", true)

	res, err := e.uc.Generate(ctx, ttNow, 14)
	if err != nil || res.Created != 14 || res.Failed != 0 {
		t.Fatalf("first run = %+v, %v", res, err)
	}
	res, err = e.uc.Generate(ctx, ttNow, 14)
	if err != nil || res.Created != 0 || res.Failed != 0 || len(res.Skipped) != 0 {
		t.Fatalf("second run = %+v, %v", res, err)
	}

	s2 := e.cat.Schedule(t, e.cat.RouteBA, e.cat.Buses[1], "08:00", 120, everyDay, "850.00", true)
	results := make([]GenerateResult, 2)
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = e.uc.Generate(ctx, ttNow, 14)
		}()
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatalf("errs = %v", errs)
	}
	if got := results[0].Created + results[1].Created; got != 14 {
		t.Errorf("created together = %d, want 14 (%+v)", got, results)
	}
	for _, r := range results {
		if r.Failed != 0 || len(r.Skipped) != 0 {
			t.Errorf("concurrent run = %+v", r)
		}
	}
	if n := len(e.slotTrips(t, s.ID)); n != 14 {
		t.Errorf("first slot trips = %d", n)
	}
	if n := len(e.slotTrips(t, s2.ID)); n != 14 {
		t.Errorf("second slot trips = %d", n)
	}
}

func TestGenerate_OverlapBecomesGap(t *testing.T) {
	e := newTTEnv(t)
	bus := e.cat.Buses[0]
	e.cat.Trip(t, e.cat.RouteBA, bangkok(9, 9, 0), func(tr *models.Trip) { tr.BusID = bus.ID })

	v, rep := e.create(t, e.input(e.cat.RouteAB, bus, "08:00", 120, everyDay, "850", true))
	if rep.Created != 13 || len(rep.Skipped) != 1 || rep.Skipped[0] != (Gap{Date: decDay(9), Reason: enums.ScheduleGapBusBusy}) {
		t.Fatalf("report = %+v", rep)
	}
	list, err := e.uc.List(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].PublicID != v.PublicID ||
		!slices.Equal(list[0].Gaps, []Gap{{Date: decDay(9), Reason: enums.ScheduleGapBusBusy}}) {
		t.Fatalf("list = %+v", list)
	}
	res, err := e.uc.Generate(t.Context(), ttNow, 14)
	if err != nil || res.Created != 0 || res.Skipped[enums.ScheduleGapBusBusy] != 1 {
		t.Fatalf("generate = %+v, %v", res, err)
	}
}

// createCounter counts the inserts a TripRepository is asked to make.
type createCounter struct {
	repository.TripRepository
	creates int
}

func (c *createCounter) Create(ctx context.Context, t *models.Trip) error {
	c.creates++
	return c.TripRepository.Create(ctx, t)
}

// A day the bus is already busy is found by the look-up, so no INSERT is
// attempted (a failed one would be logged with a stack trace).
func TestGenerate_BusyDayAttemptsNoInsert(t *testing.T) {
	e := newTTEnv(t)
	bus := e.cat.Buses[0]
	e.cat.Trip(t, e.cat.RouteBA, bangkok(9, 9, 0), func(tr *models.Trip) { tr.BusID = bus.ID })
	s := e.cat.Schedule(t, e.cat.RouteAB, bus, "08:00", 120, everyDay, "850", true)

	counter := &createCounter{TripRepository: e.trips}
	uc := NewTripScheduleUsecase(TripScheduleDeps{
		Tx: e.db, Schedules: e.schedules, Trips: counter, Seats: repository.NewTripSeatRepository(e.db),
		Buses: repository.NewBusRepository(e.db), Routes: repository.NewRouteRepository(e.db),
		Clock: func() time.Time { return ttNow }, Log: zap.NewNop(),
	})
	res, err := uc.GenerateSchedule(t.Context(), s.ID, ttNow, 14)
	if err != nil {
		t.Fatal(err)
	}
	if res.Created != 13 || res.Skipped[enums.ScheduleGapBusBusy] != 1 || res.Failed != 0 {
		t.Fatalf("result = %+v", res)
	}
	if counter.creates != 13 {
		t.Fatalf("Create called %d times, want 13 (none for the busy day)", counter.creates)
	}
}

// lockSlotThen holds the slot FOR UPDATE, applies edit and saves it, runs
// GenerateSchedule while the lock is held, then commits. It returns what the
// generation produced.
func lockSlotThen(t *testing.T, e *ttEnv, s *models.TripSchedule, edit func(*models.TripSchedule)) GenerateResult {
	t.Helper()
	locked, release := make(chan struct{}), make(chan struct{})
	txErr := make(chan error, 1)
	go func() {
		txErr <- e.db.InTx(context.Background(), func(ctx context.Context) error {
			row, err := e.schedules.FindByIDForUpdate(ctx, s.ID)
			if err != nil {
				return err
			}
			edit(row)
			if err := e.schedules.Save(ctx, row); err != nil {
				return err
			}
			close(locked)
			<-release
			return nil
		})
	}()
	<-locked

	done := make(chan struct{})
	var res GenerateResult
	var genErr error
	go func() {
		defer close(done)
		res, genErr = e.uc.GenerateSchedule(context.Background(), s.ID, ttNow, 14)
	}()
	time.Sleep(300 * time.Millisecond)
	select {
	case <-done:
		t.Fatal("generation did not wait for the slot lock")
	default:
	}
	close(release)
	if err := <-txErr; err != nil {
		t.Fatalf("tx: %v", err)
	}
	<-done
	if genErr != nil {
		t.Fatalf("generate: %v", genErr)
	}
	return res
}

func TestGenerate_RereadsSlotUnderLock(t *testing.T) {
	e := newTTEnv(t)

	off := e.cat.Schedule(t, e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850.00", true)
	res := lockSlotThen(t, e, off, func(s *models.TripSchedule) { s.Active = false })
	if res.Created != 0 || len(e.slotTrips(t, off.ID)) != 0 {
		t.Fatalf("switched-off slot generated %+v", res)
	}

	moved := e.cat.Schedule(t, e.cat.RouteBA, e.cat.Buses[1], "08:00", 120, everyDay, "850.00", true)
	res = lockSlotThen(t, e, moved, func(s *models.TripSchedule) { s.DepartureTime = "09:00:00" })
	trips := e.slotTrips(t, moved.ID)
	if res.Created != 14 || len(trips) != 14 {
		t.Fatalf("time edit generated %+v, %d trips", res, len(trips))
	}
	for _, tr := range trips {
		if h := tr.DepartureAt.In(bangkok(1, 0, 0).Location()).Hour(); h != 9 {
			t.Errorf("trip %s departs at hour %d, want 9", tr.PublicID, h)
		}
	}
}

func TestList_GapsAndOutdated(t *testing.T) {
	e := newTTEnv(t)
	ctx := t.Context()
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	trips := e.slotTrips(t, e.slot(t, v.PublicID).ID)
	e.book(t, trips[0], enums.BookingStatusConfirmed, ttNow.Add(-time.Hour))
	e.update(t, v.PublicID, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "900", true))

	idle := e.cat.Schedule(t, e.cat.RouteBA, e.cat.Buses[1], "12:00", 60, []int{1, 2}, "500.00", true)
	e.exec(t, "UPDATE buses SET status = 'inactive' WHERE id = ?", e.cat.Buses[1].ID)
	e.cat.Schedule(t, e.cat.RouteBA, e.cat.Buses[2], "15:00", 60, []int{1}, "500.00", false)

	list, err := e.uc.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 {
		t.Fatalf("list = %d slots, want 3", len(list))
	}
	ab := list[0]
	if ab.PublicID != v.PublicID || len(ab.Gaps) != 0 || len(ab.OutdatedTrips) != 1 {
		t.Fatalf("AB slot = %+v", ab)
	}
	if o := ab.OutdatedTrips[0]; o.Date != decDay(7) || o.TripID != trips[0].PublicID ||
		!slices.Equal(o.Reasons, []enums.OutdatedReason{enums.OutdatedPrice}) {
		t.Fatalf("outdated = %+v", o)
	}
	busy := list[1]
	if busy.PublicID != idle.PublicID || busy.Bus.Status != enums.CatalogueStatusInactive {
		t.Fatalf("second slot = %+v", busy)
	}
	want := []Gap{{decDay(7), enums.ScheduleGapBusInactive}, {decDay(8), enums.ScheduleGapBusInactive},
		{decDay(14), enums.ScheduleGapBusInactive}, {decDay(15), enums.ScheduleGapBusInactive}}
	if !slices.Equal(busy.Gaps, want) {
		t.Fatalf("gaps = %+v, want %+v", busy.Gaps, want)
	}
	if list[2].Active || len(list[2].Gaps) != 0 {
		t.Fatalf("inactive slot = %+v", list[2])
	}

	res, err := e.uc.Generate(ctx, ttNow, 14)
	if err != nil || res.Created != 0 || res.Skipped[enums.ScheduleGapBusInactive] != 4 {
		t.Fatalf("generate = %+v, %v", res, err)
	}

	only, err := e.uc.List(ctx, e.cat.RouteAB.PublicID)
	if err != nil || len(only) != 1 || only[0].PublicID != v.PublicID {
		t.Fatalf("list by route = %+v, %v", only, err)
	}
	_, err = e.uc.List(ctx, id.New())
	wantAppErr(t, err, apperror.ErrRouteNotFound)
}

func (e *ttEnv) markOverride(t *testing.T, trip models.Trip) {
	t.Helper()
	e.exec(t, "UPDATE trips SET schedule_override = true WHERE id = ?", trip.ID)
}

func TestReconcile_SkipsOverrideOnSave(t *testing.T) {
	e := newTTEnv(t)
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	s := e.slot(t, v.PublicID)
	before := e.slotTrips(t, s.ID)
	e.markOverride(t, before[0])

	v, rep := e.update(t, v.PublicID, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "900", true))
	if rep.Repriced != 13 || len(rep.Kept) != 0 {
		t.Fatalf("report = %+v", rep)
	}
	after := e.slotTrips(t, s.ID)
	if after[0].Price.StringFixed(2) != "850.00" {
		t.Errorf("overridden trip price = %s", after[0].Price)
	}
	if after[1].Price.StringFixed(2) != "900.00" {
		t.Errorf("sibling price = %s", after[1].Price)
	}
	if len(v.OutdatedTrips) != 0 {
		t.Errorf("outdated = %+v", v.OutdatedTrips)
	}
}

func TestReconcile_DisableStillRemovesOverride(t *testing.T) {
	e := newTTEnv(t)
	in := e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true)
	v, _ := e.create(t, in)
	s := e.slot(t, v.PublicID)
	trips := e.slotTrips(t, s.ID)
	e.markOverride(t, trips[0])
	e.markOverride(t, trips[1])
	e.book(t, trips[1], enums.BookingStatusConfirmed, ttNow.Add(-time.Hour))

	off := false
	in.Active = &off
	_, rep := e.update(t, v.PublicID, in)
	if rep.Removed != 13 || len(rep.Kept) != 1 || rep.Kept[0].TripID != trips[1].PublicID {
		t.Fatalf("report = %+v", rep)
	}
	if left := e.slotTrips(t, s.ID); len(left) != 1 || left[0].PublicID != trips[1].PublicID {
		t.Fatalf("trips left = %v", publicIDs(left))
	}
}

func TestScheduleView_OverrideNotOutdated(t *testing.T) {
	e := newTTEnv(t)
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	trips := e.slotTrips(t, e.slot(t, v.PublicID).ID)
	e.exec(t, "UPDATE trips SET price = 999, schedule_override = true WHERE id = ?", trips[0].ID)
	e.exec(t, "UPDATE trips SET price = 777 WHERE id = ?", trips[1].ID)
	list, err := e.uc.List(t.Context(), "")
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %+v, %v", list, err)
	}
	if o := list[0].OutdatedTrips; len(o) != 1 || o[0].TripID != trips[1].PublicID {
		t.Fatalf("outdated = %+v", o)
	}
}

// scheduleUCWith is e.uc over seats instead of the plain seat repository.
func (e *ttEnv) scheduleUCWith(seats repository.TripSeatRepository) TripScheduleUsecase {
	return NewTripScheduleUsecase(TripScheduleDeps{
		Tx: e.db, Schedules: e.schedules, Trips: e.trips, Seats: seats,
		Buses: repository.NewBusRepository(e.db), Routes: repository.NewRouteRepository(e.db),
		Clock: func() time.Time { return ttNow }, Log: zap.NewNop(),
	})
}

// tripOpsWith is the trip-ops usecase at ttNow over trips.
func (e *ttEnv) tripOpsWith(trips repository.TripRepository) TripOpsUsecase {
	now := func() time.Time { return ttNow }
	return NewTripOpsUsecase(TripOpsDeps{
		Tx: e.db, Trips: trips, Routes: repository.NewRouteRepository(e.db), Buses: repository.NewBusRepository(e.db),
		Holds: repository.NewHoldRepository(e.db), Seats: repository.NewTripSeatRepository(e.db), Bookings: repository.NewBookingRepository(e.db),
		Orders: repository.NewOrderRepository(e.db),
		Access: repository.NewStaffAccessRepository(e.db), Clock: now,
		Users: repository.NewUserRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
		Tickets: repository.NewTicketRepository(e.db), CancellationRequests: repository.NewCancellationRequestRepository(e.db),
		Emails: NewEmailEnqueuer(repository.NewEmailOutboxRepository(e.db), now, &config.Config{ClientURL: "http://client.test/"}),
	})
}

// pauseAfterTripWrite pauses a trip-ops transaction right after it wrote the
// trip row (SetBookingOpen or MarkCancelled), so the transaction still holds
// the trip's seat locks and row lock and its write is not committed.
type pauseAfterTripWrite struct {
	repository.TripRepository
	g *gate
}

func (p *pauseAfterTripWrite) SetBookingOpen(ctx context.Context, id uint, open bool) error {
	err := p.TripRepository.SetBookingOpen(ctx, id, open)
	p.g.wait()
	return err
}

func (p *pauseAfterTripWrite) MarkCancelled(ctx context.Context, id uint) error {
	err := p.TripRepository.MarkCancelled(ctx, id)
	p.g.wait()
	return err
}

// signalSeats closes reached when LockByTrips is first called: reconcile has
// read the slot's trips by then.
type signalSeats struct {
	repository.TripSeatRepository
	reached chan struct{}
	once    sync.Once
}

func (s *signalSeats) LockByTrips(ctx context.Context, ids []uint) error {
	s.once.Do(func() { close(s.reached) })
	return s.TripSeatRepository.LockByTrips(ctx, ids)
}

// TestReconcile_RechecksTripsUnderLock: a booking close (which marks the trip
// hand-edited) and a trip cancel each hold their trip's seat locks while a
// slot save that moves the time reads the slot's trips (still plain and
// scheduled) and then waits on those seat locks. After both commit, the save
// must judge the trips as they are now: the closed trip is skipped as
// hand-edited, the cancelled trip is no longer scheduled, and neither day is
// regenerated.
func TestReconcile_RechecksTripsUnderLock(t *testing.T) {
	e := newTTEnv(t)
	in := e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true)
	v, _ := e.create(t, in)
	s := e.slot(t, v.PublicID)
	trips := e.slotTrips(t, s.ID)
	closed, cancelled := trips[0], trips[1]

	gClose, gCancel := newGate(t), newGate(t)
	closeDone, cancelDone := make(chan error, 1), make(chan error, 1)
	go func() {
		_, err := e.tripOpsWith(&pauseAfterTripWrite{TripRepository: e.trips, g: gClose}).
			SetBookingOpen(context.Background(), closed.PublicID, false)
		closeDone <- err
	}()
	<-gClose.paused
	go func() {
		_, err := e.tripOpsWith(&pauseAfterTripWrite{TripRepository: e.trips, g: gCancel}).
			CancelTrip(context.Background(), e.admin.ID, cancelled.PublicID)
		cancelDone <- err
	}()
	<-gCancel.paused

	seats := &signalSeats{TripSeatRepository: repository.NewTripSeatRepository(e.db), reached: make(chan struct{})}
	in.DepartureTime = "09:00"
	var rep *SyncReport
	saveDone := make(chan error, 1)
	go func() {
		var err error
		_, rep, err = e.scheduleUCWith(seats).Update(context.Background(), v.PublicID, in)
		saveDone <- err
	}()
	<-seats.reached // the save has read the trips before either write committed
	select {
	case err := <-saveDone:
		t.Fatalf("save finished while the seat locks were held: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	gClose.Release()
	gCancel.Release()
	if err := <-closeDone; err != nil {
		t.Fatalf("close: %v", err)
	}
	if err := <-cancelDone; err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if err := <-saveDone; err != nil {
		t.Fatalf("save: %v", err)
	}

	if rep.Removed != 12 || rep.Created != 12 || len(rep.Kept) != 0 || rep.Repriced != 0 {
		t.Errorf("report = %+v, want the 12 plain trips replaced", rep)
	}
	got := e.trip(t, closed.PublicID)
	if got.Status != enums.TripStatusScheduled || got.BookingOpen || !got.ScheduleOverride ||
		got.ScheduleID == nil || *got.ScheduleID != s.ID || !got.DepartureAt.Equal(bangkok(7, 8, 0)) {
		t.Errorf("closed trip = %+v, want it untouched", got)
	}
	got = e.trip(t, cancelled.PublicID)
	if got.Status != enums.TripStatusCancelled || got.ScheduleID == nil || *got.ScheduleID != s.ID ||
		got.ServiceDate == nil || serviceDay(t, got) != decDay(8) {
		t.Errorf("cancelled trip = %+v, want it cancelled and still holding its slot day", got)
	}
	res, err := e.uc.GenerateSchedule(t.Context(), s.ID, ttNow, repository.ScheduleHorizonDays)
	if err != nil || res.Created != 0 || res.Failed != 0 {
		t.Fatalf("generate = %+v, %v, want nothing new", res, err)
	}
	after := e.slotTrips(t, s.ID)
	if len(after) != 14 {
		t.Fatalf("slot trips = %d, want 14", len(after))
	}
	for _, tr := range after {
		switch serviceDay(t, tr) {
		case decDay(7):
			if tr.PublicID != closed.PublicID {
				t.Errorf("day 7 trip = %s, want the closed trip", tr.PublicID)
			}
		case decDay(8):
			if tr.PublicID != cancelled.PublicID {
				t.Errorf("day 8 trip = %s, want the cancelled trip", tr.PublicID)
			}
		}
	}
}

// TestSchedule_DeleteAppliesRulesToOverride: deleting a slot reconciles as a
// disable, so a hand-edited trip is not skipped: with no business it is
// removed, with a confirmed booking it is kept and detached.
func TestSchedule_DeleteAppliesRulesToOverride(t *testing.T) {
	e := newTTEnv(t)
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true))
	trips := e.slotTrips(t, e.slot(t, v.PublicID).ID)
	plain, booked := trips[0], trips[1]
	e.markOverride(t, plain)
	e.markOverride(t, booked)
	e.book(t, booked, enums.BookingStatusConfirmed, ttNow.Add(-time.Hour))

	rep, err := e.uc.Delete(t.Context(), v.PublicID)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if rep.Removed != 13 || len(rep.Kept) != 1 || rep.Kept[0].TripID != booked.PublicID {
		t.Fatalf("report = %+v", rep)
	}
	if _, err := e.trips.FindByPublicID(t.Context(), plain.PublicID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("hand-edited trip without business: err = %v, want it deleted", err)
	}
	got := e.trip(t, booked.PublicID)
	if got.Status != enums.TripStatusScheduled || got.ScheduleID != nil || got.ServiceDate != nil || !got.ScheduleOverride {
		t.Errorf("booked hand-edited trip = %+v, want it kept and detached", got)
	}
}

// waitForLockWait polls until some backend of the test database waits on a
// lock, or fails after 10s (see holdEnv.waitForLockWait; needs -p 1).
func (e *ttEnv) waitForLockWait(t *testing.T) {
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

// deactivateRouteDuring runs write while a side transaction holds the route
// switched off but uncommitted. write must wait on the route lock; the side
// then commits and write's error is returned, so a write that locks the route
// FOR SHARE sees the route inactive.
func (e *ttEnv) deactivateRouteDuring(t *testing.T, route *models.Route, write func() error) error {
	t.Helper()
	side := e.db.Gorm().Begin()
	defer side.Rollback()
	if err := side.Exec("UPDATE routes SET status = 'inactive' WHERE id = ?", route.ID).Error; err != nil {
		t.Fatalf("side update: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- write() }()
	e.waitForLockWait(t)
	if err := side.Commit().Error; err != nil {
		t.Fatalf("side commit: %v", err)
	}
	return <-done
}

func (e *ttEnv) countSlots(t *testing.T) int64 {
	t.Helper()
	var n int64
	if err := e.db.Gorm().Model(&models.TripSchedule{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestScheduleCreate_WaitsForRouteDeactivation(t *testing.T) {
	e := newTTEnv(t)
	in := e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true)
	err := e.deactivateRouteDuring(t, e.cat.RouteAB, func() error {
		_, _, err := e.uc.Create(context.Background(), e.admin.ID, in)
		return err
	})
	wantAppErr(t, err, apperror.ErrRouteInactive)
	if n := e.countSlots(t); n != 0 {
		t.Fatalf("slots = %d, want none", n)
	}
}

func TestScheduleUpdate_WaitsForRouteDeactivation(t *testing.T) {
	e := newTTEnv(t)
	v, _ := e.create(t, e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", false))
	on := e.input(e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850", true)
	err := e.deactivateRouteDuring(t, e.cat.RouteAB, func() error {
		_, _, err := e.uc.Update(context.Background(), v.PublicID, on)
		return err
	})
	wantAppErr(t, err, apperror.ErrRouteInactive)
	s := e.slot(t, v.PublicID)
	if s.Active || len(e.slotTrips(t, s.ID)) != 0 {
		t.Fatalf("slot active %v with %d trips, want off with none", s.Active, len(e.slotTrips(t, s.ID)))
	}
}

// This tests the lock alone: the real route deactivation refuses while an
// active slot uses the route.
func TestGenerate_WaitsForRouteDeactivation(t *testing.T) {
	e := newTTEnv(t)
	s := e.cat.Schedule(t, e.cat.RouteAB, e.cat.Buses[0], "08:00", 120, everyDay, "850.00", true)
	var res GenerateResult
	err := e.deactivateRouteDuring(t, e.cat.RouteAB, func() error {
		var err error
		res, err = e.uc.GenerateSchedule(context.Background(), s.ID, ttNow, 14)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Created != 0 || res.Skipped[enums.ScheduleGapRouteInactive] != 14 || res.Failed != 0 {
		t.Fatalf("result = %+v", res)
	}
	if n := len(e.slotTrips(t, s.ID)); n != 0 {
		t.Fatalf("trips = %d, want none", n)
	}
}
