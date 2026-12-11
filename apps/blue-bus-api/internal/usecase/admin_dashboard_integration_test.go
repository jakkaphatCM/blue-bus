//go:build integration

package usecase

import (
	"sort"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

func (e *holdEnv) dashboardUC() AdminDashboardUsecase {
	return NewAdminDashboardUsecase(BookingDeps{
		Tx: e.db, Trips: repository.NewTripRepository(e.db), Bookings: repository.NewBookingRepository(e.db),
		CheckIns: repository.NewCheckInRepository(e.db), Clock: e.clk.Now,
	})
}

func (e *holdEnv) mustDashboard(t *testing.T) *AdminDashboardView {
	t.Helper()
	v, err := e.dashboardUC().Get(t.Context())
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	return v
}

// onBus is a Catalogue.Trip option fixing the bus and, when length is not
// zero, the trip's length.
func onBus(bus *models.Bus, length time.Duration) func(*models.Trip) {
	return func(tr *models.Trip) {
		tr.BusID = bus.ID
		if length > 0 {
			tr.ArrivalAt = tr.DepartureAt.Add(length)
		}
	}
}

func TestAdminDashboard_Revenue(t *testing.T) {
	e := newHoldEnv(t)
	today := clock.StartOfDay(e.clk.Now())
	bus := e.cat.Buses[0]
	day := func(n int) *models.Trip { return e.cat.Trip(t, e.cat.RouteAB, holdNow.AddDate(0, 0, n), onBus(bus, 0)) }
	paid := func(email string, trip *models.Trip) *OrderBookingView {
		return &e.paidOn(t, e.customer(t, email), leg(trip, "1A")).Bookings[0]
	}
	setConfirmed := func(b *OrderBookingView, at time.Time) {
		mustExecUC(t, e.db, "UPDATE bookings SET confirmed_at = ? WHERE public_id = ?", at, b.PublicID)
	}

	paid("today@example.com", day(1))                                        // 650 today
	setConfirmed(paid("edge@example.com", day(2)), today.Add(-time.Second))  // last 7 days only
	setConfirmed(paid("six@example.com", day(3)), today.AddDate(0, 0, -6))   // last 7 days only
	setConfirmed(paid("seven@example.com", day(4)), today.AddDate(0, 0, -7)) // all time only
	// A round trip: two bookings of 650 each, both today.
	rt := e.paidOn(t, e.customer(t, "rt@example.com"), leg(day(5), "1A"),
		leg(e.cat.Trip(t, e.cat.RouteBA, holdNow.AddDate(0, 0, 6), onBus(bus, 0)), "1A"))
	if len(rt.Bookings) != 2 {
		t.Fatalf("round trip bookings = %d", len(rt.Bookings))
	}
	// Excluded: cancelled and expired bookings, both confirmed today.
	c := paid("cancelled@example.com", day(7))
	mustExecUC(t, e.db, "UPDATE bookings SET status = 'cancelled', cancellation_reason = 'customer', cancelled_at = ? WHERE public_id = ?", e.clk.Now(), c.PublicID)
	x := paid("expired@example.com", day(8))
	mustExecUC(t, e.db, "UPDATE bookings SET status = 'expired' WHERE public_id = ?", x.PublicID)
	// A travelled booking (arrival in the past) still counts.
	tr := day(9)
	paid("travelled@example.com", tr)
	e.moveTrip(t, tr, holdNow.Add(-5*time.Hour))

	v := e.mustDashboard(t)
	if got := v.RevenueToday.StringFixed(2); got != "2600.00" {
		t.Errorf("today = %s, want 2600.00", got)
	}
	if got := v.RevenueLast7Days.StringFixed(2); got != "3900.00" {
		t.Errorf("last 7 days = %s, want 3900.00", got)
	}
	if got := v.RevenueAllTime.StringFixed(2); got != "4550.00" {
		t.Errorf("all time = %s, want 4550.00", got)
	}
	if !v.ServerTime.Equal(e.clk.Now()) {
		t.Errorf("ServerTime = %s", v.ServerTime)
	}
}

func TestAdminDashboard_UpcomingTrips(t *testing.T) {
	e := newHoldEnv(t)
	b := e.cat.Buses
	ab := e.cat.RouteAB
	status := func(s enums.TripStatus) func(*models.Trip) { return func(tr *models.Trip) { tr.Status = s } }
	both := func(fs ...func(*models.Trip)) func(*models.Trip) {
		return func(tr *models.Trip) {
			for _, f := range fs {
				f(tr)
			}
		}
	}
	short := 30 * time.Minute
	// Excluded: cancelled, departed, overdue and departing exactly now.
	e.cat.Trip(t, ab, holdNow.Add(2*time.Hour), both(onBus(b[2], short), status(enums.TripStatusCancelled)))
	e.cat.Trip(t, ab, holdNow.Add(4*time.Hour), both(onBus(b[2], short), status(enums.TripStatusDeparted)))
	e.cat.Trip(t, ab, holdNow.Add(-time.Minute), onBus(b[3], 30*time.Second))
	e.cat.Trip(t, ab, holdNow, onBus(b[3], short))

	// 11 eligible trips on one bus, plus one on another bus at the same
	// departure as the sixth: 12 in all, 10 shown.
	var eligible []*models.Trip
	for i := 0; i < 11; i++ {
		eligible = append(eligible, e.cat.Trip(t, ab, holdNow.Add(time.Duration(i+1)*3*time.Hour), onBus(b[0], 2*time.Hour)))
	}
	eligible = append(eligible, e.cat.Trip(t, ab, eligible[5].DepartureAt, onBus(b[1], 2*time.Hour)))
	e.paidOn(t, e.customer(t, "sold@example.com"), leg(eligible[0], "1A"))

	sorted := append([]*models.Trip(nil), eligible...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if !sorted[i].DepartureAt.Equal(sorted[j].DepartureAt) {
			return sorted[i].DepartureAt.Before(sorted[j].DepartureAt)
		}
		return sorted[i].ID < sorted[j].ID
	})
	v := e.mustDashboard(t)
	if len(v.UpcomingTrips) != DashboardUpcomingLimit {
		t.Fatalf("upcoming = %d, want %d", len(v.UpcomingTrips), DashboardUpcomingLimit)
	}
	for i, tv := range v.UpcomingTrips {
		if tv.Trip.PublicID != sorted[i].PublicID {
			t.Errorf("upcoming[%d] = %s, want %s", i, tv.Trip.PublicID, sorted[i].PublicID)
		}
	}
	var capacity int
	if err := e.db.Raw("SELECT count(*) FROM trip_seats WHERE trip_id = ?", eligible[0].ID).Scan(&capacity).Error; err != nil {
		t.Fatal(err)
	}
	first := v.UpcomingTrips[0]
	if first.Trip.PublicID != eligible[0].PublicID || first.SeatsSold != 1 || first.Capacity != capacity || capacity == 0 {
		t.Errorf("first = %+v (capacity want %d)", first, capacity)
	}
	if v.UpcomingTrips[1].SeatsSold != 0 {
		t.Errorf("second SeatsSold = %d", v.UpcomingTrips[1].SeatsSold)
	}
}

func TestAdminDashboard_CheckInToday(t *testing.T) {
	e := newHoldEnv(t)
	b := e.cat.Buses
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	ab := e.cat.RouteAB
	t1 := e.cat.Trip(t, ab, holdNow.Add(2*time.Hour), onBus(b[0], 0))
	t2 := e.cat.Trip(t, ab, holdNow.Add(3*time.Hour), onBus(b[1], 0))
	cancelled := e.cat.Trip(t, ab, holdNow.Add(4*time.Hour), onBus(b[2], 0))
	tomorrow := e.cat.Trip(t, ab, holdNow.AddDate(0, 0, 1), onBus(b[3], 0))

	o1 := e.paidOn(t, e.customer(t, "a@example.com"), leg(t1, "1A", "1B"))
	e.checkInDirect(t, e.ticketsOf(t, o1.Bookings[0].PublicID)[0], t1.ID, staff.ID)
	e.paidOn(t, e.customer(t, "b@example.com"), leg(t2, "1A"))
	oc := e.paidOn(t, e.customer(t, "c@example.com"), leg(cancelled, "1A"))
	e.checkInDirect(t, e.ticketsOf(t, oc.Bookings[0].PublicID)[0], cancelled.ID, staff.ID)
	mustExecUC(t, e.db, "UPDATE trips SET status = 'cancelled' WHERE id = ?", cancelled.ID)
	e.paidOn(t, e.customer(t, "d@example.com"), leg(tomorrow, "1A"))

	counts, err := repository.NewCheckInRepository(e.db).CountsByTrips(t.Context(), []uint{t1.ID, t2.ID})
	if err != nil {
		t.Fatal(err)
	}
	var want DashboardCheckIn
	for _, c := range counts {
		want.CheckedIn += c.CheckedIn
		want.Expected += c.Total
	}
	want.Trips = 2
	v := e.mustDashboard(t)
	if v.CheckInToday != want {
		t.Errorf("CheckInToday = %+v, want %+v", v.CheckInToday, want)
	}
	if want != (DashboardCheckIn{CheckedIn: 1, Expected: 3, Trips: 2}) {
		t.Errorf("fixture sums = %+v", want)
	}
}
