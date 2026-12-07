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

func TestTripScheduleRepo_CRUDAndList(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	schedules := repository.NewTripScheduleRepository(db)

	late := cat.Schedule(t, cat.RouteAB, cat.Buses[0], "18:00", 120, []int{1, 2, 3}, "650.00", true)
	early := cat.Schedule(t, cat.RouteAB, cat.Buses[1], "06:30", 120, []int{4}, "700.00", false)
	ba := cat.Schedule(t, cat.RouteBA, cat.Buses[2], "07:00", 120, []int{1}, "650.00", true)

	all, err := schedules.ListAll(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Origin A sorts before origin B (same province, names "A" < "B"), then departure_time.
	want := []uint{early.ID, late.ID, ba.ID}
	if len(all) != 3 {
		t.Fatalf("ListAll = %d rows, want 3", len(all))
	}
	for i, id := range want {
		if all[i].Schedule.ID != id {
			t.Errorf("row %d = slot %d, want %d", i, all[i].Schedule.ID, id)
		}
	}
	if all[0].Bus.PlateNumber != cat.Buses[1].PlateNumber || all[0].Bus.Capacity == 0 {
		t.Errorf("bus not carried: %+v", all[0].Bus)
	}
	if all[0].Origin.NameTH != "A" || all[0].Destination.NameTH != "B" || all[0].RouteStatus != enums.CatalogueStatusActive {
		t.Errorf("route not carried: %+v %+v %s", all[0].Origin, all[0].Destination, all[0].RouteStatus)
	}
	if all[2].Origin.NameTH != "B" {
		t.Errorf("third row origin = %q, want B", all[2].Origin.NameTH)
	}
	ab, err := schedules.ListAll(ctx, &cat.RouteAB.ID)
	if err != nil || len(ab) != 2 {
		t.Fatalf("ListAll(RouteAB) = %d, %v; want 2", len(ab), err)
	}

	active, err := schedules.ListActive(ctx)
	if err != nil || len(active) != 2 {
		t.Fatalf("ListActive = %d, %v; want 2", len(active), err)
	}
	byBus, err := schedules.ListActiveByBus(ctx, cat.Buses[1].ID)
	if err != nil || len(byBus) != 0 {
		t.Fatalf("ListActiveByBus(inactive slot bus) = %d, %v; want 0", len(byBus), err)
	}

	got, err := schedules.FindByPublicID(ctx, late.PublicID)
	if err != nil || got.ID != late.ID {
		t.Fatalf("FindByPublicID: %v %+v", err, got)
	}
	if _, err := schedules.FindByPublicID(ctx, id.New()); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("unknown slot err = %v, want ErrNotFound", err)
	}

	late.Price = decimal.RequireFromString("800.00")
	late.Active = false
	if err := schedules.Save(ctx, late); err != nil {
		t.Fatal(err)
	}
	got, _ = schedules.FindByPublicID(ctx, late.PublicID)
	if got.Active || got.Price.StringFixed(2) != "800.00" {
		t.Errorf("Save not applied: %+v", got)
	}

	err = db.InTx(ctx, func(ctx context.Context) error {
		if _, err := schedules.FindByIDForUpdate(ctx, late.ID); err != nil {
			return err
		}
		_, err := schedules.FindByIDForShare(ctx, late.ID)
		return err
	})
	if err != nil {
		t.Fatalf("locked reads: %v", err)
	}

	if err := schedules.Delete(ctx, ba.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := schedules.FindByPublicID(ctx, ba.PublicID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("deleted slot err = %v, want ErrNotFound", err)
	}
}

func scheduleTrip(t *testing.T, db *repo.DB, cat *testsupport.Catalogue, s *models.TripSchedule, bus *models.Bus, dep time.Time, day string) (*models.Trip, error) {
	t.Helper()
	d, err := time.Parse("2006-01-02", day)
	if err != nil {
		t.Fatal(err)
	}
	trip := &models.Trip{
		PublicID: id.New(), RouteID: s.RouteID, BusID: bus.ID, DepartureAt: dep, ArrivalAt: dep.Add(2 * time.Hour),
		Price: decimal.RequireFromString("650.00"), Status: enums.TripStatusScheduled, BookingOpen: true,
		ScheduleID: &s.ID, ServiceDate: &d,
	}
	return trip, repository.NewTripRepository(db).Create(t.Context(), trip)
}

func TestTripRepo_ScheduleDayKey(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	s := cat.Schedule(t, cat.RouteAB, cat.Buses[0], "08:00", 120, []int{1}, "650.00", true)
	trips := repository.NewTripRepository(db)
	dep := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Hour)

	first, err := scheduleTrip(t, db, cat, s, cat.Buses[0], dep, "2030-01-07")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scheduleTrip(t, db, cat, s, cat.Buses[1], dep.Add(24*time.Hour), "2030-01-07"); !errors.Is(err, repository.ErrScheduleDayTaken) {
		t.Fatalf("same slot and day err = %v, want ErrScheduleDayTaken", err)
	}
	exists, err := trips.ExistsScheduleDay(ctx, s.ID, *first.ServiceDate)
	if err != nil || !exists {
		t.Errorf("ExistsScheduleDay = %v, %v; want true", exists, err)
	}
	other, _ := time.Parse("2006-01-02", "2030-01-08")
	if exists, _ := trips.ExistsScheduleDay(ctx, s.ID, other); exists {
		t.Error("ExistsScheduleDay(other day) = true")
	}

	bad := &models.Trip{
		PublicID: id.New(), RouteID: s.RouteID, BusID: cat.Buses[2].ID, DepartureAt: dep, ArrivalAt: dep.Add(time.Hour),
		Price: decimal.RequireFromString("650.00"), Status: enums.TripStatusScheduled, BookingOpen: true, ScheduleID: &s.ID,
	}
	err = trips.Create(ctx, bad)
	if err == nil || errors.Is(err, repository.ErrScheduleDayTaken) {
		t.Fatalf("schedule_id without service_date err = %v, want the pair check", err)
	}
}

func TestTripRepo_ScheduleDays(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	s := cat.Schedule(t, cat.RouteAB, cat.Buses[0], "08:00", 120, []int{1}, "650.00", true)
	dep := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Hour)
	if _, err := scheduleTrip(t, db, cat, s, cat.Buses[0], dep, "2030-01-07"); err != nil {
		t.Fatal(err)
	}
	if _, err := scheduleTrip(t, db, cat, s, cat.Buses[0], dep.Add(24*time.Hour), "2030-01-14"); err != nil {
		t.Fatal(err)
	}
	from, _ := time.Parse("2006-01-02", "2030-01-07")
	to, _ := time.Parse("2006-01-02", "2030-01-13")
	days, err := repository.NewTripRepository(db).ScheduleDays(ctx, []uint{s.ID}, from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(days[s.ID]) != 1 {
		t.Fatalf("days = %v, want only 2030-01-07", days[s.ID])
	}
	if _, ok := days[s.ID]["2030-01-07"]; !ok {
		t.Errorf("missing key 2030-01-07: %v", days[s.ID])
	}
}

// bookOnTrip adds a booking on the trip and, for confirmed bookings, marks the
// seat booked (what BookByHold does).
func bookOnTrip(t *testing.T, db *repo.DB, userID uint, ref string, status enums.BookingStatus, expiresAt time.Time, trip *models.Trip) {
	t.Helper()
	ctx := t.Context()
	b := bookingFor(t, db, userID, ref, expiresAt)
	setStatus(b, status)
	bookings := repository.NewBookingRepository(db)
	if err := bookings.CreateWithReference(ctx, b, fixedRef(ref), 1); err != nil {
		t.Fatalf("booking: %v", err)
	}
	p := &models.BookingPassenger{BookingID: b.ID, Position: 1, FullName: "P", IDType: enums.IDDocNationalID, IDNumber: "1234567890123"}
	if err := bookings.AddPassengers(ctx, []*models.BookingPassenger{p}); err != nil {
		t.Fatalf("passenger: %v", err)
	}
	var seat models.TripSeat
	if err := db.Conn(ctx).Where("trip_id = ?", trip.ID).Order("id").First(&seat).Error; err != nil {
		t.Fatal(err)
	}
	item := models.BookingItem{BookingID: b.ID, PassengerID: p.ID, TripID: trip.ID, TripSeatID: seat.ID, SeatNo: seat.SeatNo, Price: decimal.RequireFromString("650.00")}
	if err := bookings.AddItems(ctx, []models.BookingItem{item}); err != nil {
		t.Fatalf("item: %v", err)
	}
	if status == enums.BookingStatusConfirmed {
		mustExec(t, db, "UPDATE trip_seats SET status = 'booked' WHERE id = ?", seat.ID)
	}
}

func TestTripRepo_Activity(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trips := repository.NewTripRepository(db)
	now := time.Now().UTC()
	dep := now.Add(48 * time.Hour)
	user := newUser(t, db, "c@example.com")

	confirmed := cat.Trip(t, cat.RouteAB, dep)
	held := cat.Trip(t, cat.RouteAB, dep.Add(3*time.Hour))
	expired := cat.Trip(t, cat.RouteAB, dep.Add(6*time.Hour))
	staffed := cat.Trip(t, cat.RouteAB, dep.Add(9*time.Hour))
	empty := legTrip(t, db, cat.RouteBA, dep, dep.Add(2*time.Hour))

	bookOnTrip(t, db, user.ID, "AAAAAA", enums.BookingStatusConfirmed, now.Add(-time.Hour), confirmed)
	bookOnTrip(t, db, user.ID, "BBBBBB", enums.BookingStatusPendingPayment, now.Add(-time.Minute), expired)

	hold, err := newHold(t, db, user.ID, enums.HoldStatusActive)
	if err != nil {
		t.Fatal(err)
	}
	var seat models.TripSeat
	if err := db.Conn(ctx).Where("trip_id = ?", held.ID).First(&seat).Error; err != nil {
		t.Fatal(err)
	}
	if err := repository.NewTripSeatRepository(db).Claim(ctx, []uint{seat.ID}, hold.ID, now.Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}

	staff := newStaff(t, db, "s@example.com", "Somchai", enums.StaffPresetChecker)
	if err := repository.NewStaffAccessRepository(db).AssignTrip(ctx, staff.ID, staffed.ID, staff.ID, now); err != nil {
		t.Fatal(err)
	}

	ids := []uint{confirmed.ID, held.ID, expired.ID, staffed.ID, empty.ID}
	got, err := trips.Activity(ctx, ids, now)
	if err != nil {
		t.Fatal(err)
	}
	if a := got[confirmed.ID]; !a.Live || !a.History || a.SeatsSold == 0 {
		t.Errorf("confirmed = %+v, want live, history, seats sold", a)
	}
	if a := got[held.ID]; !a.Live || a.History {
		t.Errorf("held = %+v, want live without history", a)
	}
	if a := got[expired.ID]; a.Live || !a.History {
		t.Errorf("expired pending = %+v, want history only", a)
	}
	if a := got[staffed.ID]; a.Live || !a.History || len(a.Staff) != 1 || a.Staff[0] != "Somchai" {
		t.Errorf("staffed = %+v, want history with Somchai", a)
	}
	if a := got[empty.ID]; a.Live || a.History || a.SeatsSold != 0 || len(a.Staff) != 0 {
		t.Errorf("empty = %+v, want zero", a)
	}
	if len(got) != len(ids) {
		t.Errorf("got %d entries, want %d", len(got), len(ids))
	}

	// A pending booking before its deadline is live; at the deadline it is not.
	live := legTrip(t, db, cat.RouteBA, dep.Add(3*time.Hour), dep.Add(5*time.Hour))
	deadline := now.Add(5 * time.Minute)
	bookOnTrip(t, db, newUser(t, db, "c2@example.com").ID, "CCCCCC", enums.BookingStatusPendingPayment, deadline, live)
	a, _ := trips.Activity(ctx, []uint{live.ID}, now)
	if !a[live.ID].Live {
		t.Error("pending before deadline must be live")
	}
	a, _ = trips.Activity(ctx, []uint{live.ID}, deadline)
	if a[live.ID].Live {
		t.Error("pending at its deadline must not be live")
	}
}

func TestTripRepo_CancelAndDetach(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trips := repository.NewTripRepository(db)
	s := cat.Schedule(t, cat.RouteAB, cat.Buses[0], "08:00", 120, []int{1}, "650.00", true)
	dep := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Hour)
	trip, err := scheduleTrip(t, db, cat, s, cat.Buses[0], dep, "2030-01-07")
	if err != nil {
		t.Fatal(err)
	}
	if err := trips.CancelAndDetach(ctx, trip.ID); err != nil {
		t.Fatal(err)
	}
	got, err := trips.FindByPublicID(ctx, trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != enums.TripStatusCancelled || got.ScheduleID != nil || got.ServiceDate != nil {
		t.Errorf("after detach: %+v", got)
	}
	if _, err := scheduleTrip(t, db, cat, s, cat.Buses[0], dep, "2030-01-07"); err != nil {
		t.Errorf("same bus, time and slot day after detach: %v", err)
	}
}

func TestTripRepo_DeleteAndUpdatePrice(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trips := repository.NewTripRepository(db)
	dep := time.Now().UTC().Add(48 * time.Hour)
	trip := cat.Trip(t, cat.RouteAB, dep)
	if err := trips.UpdatePrice(ctx, trip.ID, decimal.RequireFromString("999.00")); err != nil {
		t.Fatal(err)
	}
	got, _ := trips.FindByPublicID(ctx, trip.PublicID)
	if got.Price.StringFixed(2) != "999.00" {
		t.Errorf("price = %s", got.Price)
	}
	if err := trips.Delete(ctx, trip.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := trips.FindByPublicID(ctx, trip.PublicID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("deleted trip err = %v", err)
	}
	var n int64
	db.Table("trip_seats").Where("trip_id = ?", trip.ID).Count(&n)
	if n != 0 {
		t.Errorf("trip_seats left = %d", n)
	}
}

func TestTripRepo_ListDay(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trips := repository.NewTripRepository(db)
	user := newUser(t, db, "c@example.com")
	s := cat.Schedule(t, cat.RouteAB, cat.Buses[0], "08:00", 120, []int{1}, "650.00", true)
	day := time.Now().UTC().Add(48 * time.Hour).Truncate(24 * time.Hour)

	generated, err := scheduleTrip(t, db, cat, s, cat.Buses[0], day.Add(8*time.Hour), "2030-01-07")
	if err != nil {
		t.Fatal(err)
	}
	oneOff := cat.Trip(t, cat.RouteBA, day.Add(10*time.Hour))
	cancelled := cat.Trip(t, cat.RouteBA, day.Add(12*time.Hour), func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })
	cat.Trip(t, cat.RouteAB, day.Add(30*time.Hour)) // another day
	bookOnTrip(t, db, user.ID, "AAAAAA", enums.BookingStatusConfirmed, day, generated)

	q := repository.AdminTripQuery{From: day, To: day.Add(24 * time.Hour)}
	all, err := trips.ListDay(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 || all[0].Trip.ID != generated.ID || all[1].Trip.ID != oneOff.ID || all[2].Trip.ID != cancelled.ID {
		t.Fatalf("ListDay = %d rows, want generated, oneOff, cancelled in order", len(all))
	}
	if all[0].SeatsSold != 1 || all[0].Capacity != cat.Buses[0].Capacity || all[0].RouteID != cat.RouteAB.ID {
		t.Errorf("counts = sold %d capacity %d route %d; bus capacity %d", all[0].SeatsSold, all[0].Capacity, all[0].RouteID, cat.Buses[0].Capacity)
	}
	if all[0].SchedulePublicID == nil || *all[0].SchedulePublicID != s.PublicID {
		t.Errorf("generated trip SchedulePublicID = %v", all[0].SchedulePublicID)
	}
	if all[1].SchedulePublicID != nil {
		t.Errorf("one-off SchedulePublicID = %v, want nil", all[1].SchedulePublicID)
	}
	if all[0].BusPlate != cat.Buses[0].PlateNumber || all[0].Origin.NameTH != "A" {
		t.Errorf("detail not hydrated: %+v", all[0])
	}

	byRoute := q
	byRoute.RouteID = &cat.RouteBA.ID
	if rows, _ := trips.ListDay(ctx, byRoute); len(rows) != 2 {
		t.Errorf("RouteID filter = %d rows, want 2", len(rows))
	}
	status := enums.TripStatusCancelled
	byStatus := q
	byStatus.Status = &status
	if rows, _ := trips.ListDay(ctx, byStatus); len(rows) != 1 || rows[0].Trip.ID != cancelled.ID {
		t.Errorf("Status filter = %d rows, want the cancelled trip", len(rows))
	}
	province, other := "Chonburi", "Nowhere"
	byProv := q
	byProv.OriginProvince = &province
	if rows, _ := trips.ListDay(ctx, byProv); len(rows) != 3 {
		t.Errorf("OriginProvince filter = %d rows, want 3", len(rows))
	}
	byProv.OriginProvince = &other
	if rows, _ := trips.ListDay(ctx, byProv); len(rows) != 0 {
		t.Errorf("OriginProvince(other) = %d rows, want 0", len(rows))
	}
	// Narrowing: origin province must be the origin's, so give B a new province.
	mustExec(t, db, "UPDATE stations SET province = 'Rayong' WHERE id = ?", cat.StationB.ID)
	rayong := "Rayong"
	byProv.OriginProvince = &rayong
	if rows, _ := trips.ListDay(ctx, byProv); len(rows) != 2 {
		t.Errorf("OriginProvince(Rayong) = %d rows, want the 2 BA trips", len(rows))
	}
}

func TestTripRepo_OverlappingTrips(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trips := repository.NewTripRepository(db)
	dep := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Hour)
	trip := cat.Trip(t, cat.RouteAB, dep) // bus 0, [dep, dep+2h)
	cancelled := cat.Trip(t, cat.RouteAB, dep.Add(5*time.Hour), func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })
	busIDs := []uint{cat.Buses[0].ID, cat.Buses[1].ID}

	rows, err := trips.OverlappingTrips(ctx, busIDs, trip.ArrivalAt, trip.ArrivalAt.Add(time.Hour))
	if err != nil || len(rows) != 0 {
		t.Errorf("touching range = %d rows, %v; want 0", len(rows), err)
	}
	rows, err = trips.OverlappingTrips(ctx, busIDs, trip.ArrivalAt.Add(-time.Minute), trip.ArrivalAt.Add(time.Hour))
	if err != nil || len(rows) != 1 || rows[0].Trip.ID != trip.ID || rows[0].BusPlate == "" {
		t.Errorf("overlapping range = %v, %v; want the trip", rows, err)
	}
	rows, _ = trips.OverlappingTrips(ctx, busIDs, cancelled.DepartureAt, cancelled.ArrivalAt)
	if len(rows) != 0 {
		t.Errorf("cancelled trip reported: %d rows", len(rows))
	}
	rows, _ = trips.OverlappingTrips(ctx, []uint{cat.Buses[1].ID}, trip.DepartureAt, trip.ArrivalAt)
	if len(rows) != 0 {
		t.Errorf("other bus reported: %d rows", len(rows))
	}
}

func TestTripSeatRepo_LockByTrips(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	seats := repository.NewTripSeatRepository(db)
	dep := time.Now().UTC().Add(48 * time.Hour)
	a := cat.Trip(t, cat.RouteAB, dep)
	b := cat.Trip(t, cat.RouteBA, dep)

	err := db.InTx(ctx, func(ctx context.Context) error {
		if err := seats.LockByTrips(ctx, []uint{a.ID, b.ID}); err != nil {
			return err
		}
		// A second connection (outside this transaction) cannot lock the seats.
		for _, tripID := range []uint{a.ID, b.ID} {
			other := db.Gorm().Begin()
			lockErr := other.Exec("SELECT id FROM trip_seats WHERE trip_id = ? ORDER BY id LIMIT 1 FOR UPDATE NOWAIT", tripID).Error
			other.Rollback()
			if lockErr == nil {
				t.Errorf("second transaction locked a seat of trip %d held by the first", tripID)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("LockByTrips: %v", err)
	}
	if err := seats.LockByTrips(ctx, nil); err != nil {
		t.Errorf("empty ids: %v", err)
	}
}

func TestRouteRepo_ListAllUsable(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	routes := repository.NewRouteRepository(db)

	rows, err := routes.ListAll(ctx)
	if err != nil || len(rows) != 2 {
		t.Fatalf("ListAll = %d, %v", len(rows), err)
	}
	if rows[0].Route.ID != cat.RouteAB.ID || rows[0].Origin.NameTH != "A" || rows[0].Destination.NameTH != "B" {
		t.Errorf("order or stations wrong: %+v", rows[0])
	}
	for _, r := range rows {
		if !r.Usable() {
			t.Errorf("route %d must be usable", r.Route.ID)
		}
	}
	mustExec(t, db, "UPDATE stations SET status = 'inactive' WHERE id = ?", cat.StationB.ID)
	rows, _ = routes.ListAll(ctx)
	for _, r := range rows {
		if r.Usable() {
			t.Errorf("route %d must not be usable with station B inactive", r.Route.ID)
		}
	}
	got, err := routes.FindByPublicID(ctx, cat.RouteBA.PublicID)
	if err != nil || got.Origin.NameTH != "B" || got.Usable() {
		t.Errorf("FindByPublicID = %+v, %v", got, err)
	}
	if _, err := routes.FindByPublicID(ctx, id.New()); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("unknown route err = %v", err)
	}
}

func TestBusRepo_ListAndLock(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	buses := repository.NewBusRepository(db)
	mustExec(t, db, "UPDATE buses SET status = 'inactive' WHERE id = ?", cat.Buses[3].ID)

	all, err := buses.ListAll(ctx, nil)
	if err != nil || len(all) != 4 || all[0].PlateNumber != "10-3001" {
		t.Fatalf("ListAll = %d, %v", len(all), err)
	}
	active := enums.CatalogueStatusActive
	if got, _ := buses.ListAll(ctx, &active); len(got) != 3 {
		t.Errorf("active buses = %d, want 3", len(got))
	}
	b, err := buses.FindByPublicID(ctx, cat.Buses[1].PublicID)
	if err != nil || b.ID != cat.Buses[1].ID {
		t.Errorf("FindByPublicID: %v %+v", err, b)
	}
	if _, err := buses.FindByPublicID(ctx, id.New()); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("unknown bus err = %v", err)
	}
	err = db.InTx(ctx, func(ctx context.Context) error {
		return buses.LockNoKeyUpdate(ctx, []uint{cat.Buses[2].ID, cat.Buses[0].ID})
	})
	if err != nil {
		t.Errorf("LockNoKeyUpdate: %v", err)
	}
}

func TestTripRepo_ScheduleOverridePersists(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trips := repository.NewTripRepository(db)

	dep := time.Now().Add(48 * time.Hour).Truncate(time.Minute)
	mk := func(bus *models.Bus, override bool) *models.Trip {
		trip := &models.Trip{
			PublicID: id.New(), RouteID: cat.RouteAB.ID, BusID: bus.ID, DepartureAt: dep, ArrivalAt: dep.Add(2 * time.Hour),
			Price: decimal.RequireFromString("650.00"), Status: enums.TripStatusScheduled, BookingOpen: true,
			ScheduleOverride: override,
		}
		if err := trips.Create(ctx, trip); err != nil {
			t.Fatal(err)
		}
		got, err := trips.FindByPublicID(ctx, trip.PublicID)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if !mk(cat.Buses[0], true).ScheduleOverride {
		t.Error("ScheduleOverride true did not round trip")
	}
	if mk(cat.Buses[1], false).ScheduleOverride {
		t.Error("ScheduleOverride default must be false")
	}
}
