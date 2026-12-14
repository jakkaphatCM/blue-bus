//go:build integration

package usecase

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

type taEnv struct {
	*ttEnv
	ta    TripAdminUsecase
	staff StaffAdminUsecase
}

func newTAEnv(t *testing.T) *taEnv {
	t.Helper()
	e := newTTEnv(t)
	access := repository.NewStaffAccessRepository(e.db)
	clk := func() time.Time { return ttNow }
	return &taEnv{
		ttEnv: e,
		ta: NewTripAdminUsecase(TripAdminDeps{
			Tx: e.db, Trips: e.trips, Buses: repository.NewBusRepository(e.db), Routes: repository.NewRouteRepository(e.db),
			Schedules: e.schedules, Access: access, Clock: clk,
		}),
		staff: NewStaffAdminUsecase(StaffAdminDeps{
			Tx: e.db, Users: repository.NewUserRepository(e.db), Access: access,
			Stations: repository.NewStationRepository(e.db), Trips: e.trips, Clock: clk,
		}),
	}
}

func findBus(t *testing.T, views []AdminBusView, b *models.Bus) AdminBusView {
	t.Helper()
	for _, v := range views {
		if v.PublicID == b.PublicID {
			return v
		}
	}
	t.Fatalf("bus %s not listed", b.PlateNumber)
	return AdminBusView{}
}

func TestBuses_SlotProbeMatchesSave(t *testing.T) {
	e := newTAEnv(t)
	ctx := t.Context()
	bus := e.cat.Buses[0]
	// Existing slot: 08:00-10:00 on Mon-Wed.
	existing, _ := e.create(t, e.input(e.cat.RouteAB, bus, "08:00", 120, []int{1, 2, 3}, "850", true))

	probes := []struct {
		name string
		p    SlotProbe
	}{
		{"overlapping", SlotProbe{DepartureTime: "09:00", DurationMinutes: 120, Weekdays: []int{2}}},
		{"touching", SlotProbe{DepartureTime: "10:00", DurationMinutes: 60, Weekdays: []int{2}}},
		{"other weekday", SlotProbe{DepartureTime: "08:00", DurationMinutes: 120, Weekdays: []int{5}}},
	}
	for _, tc := range probes {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.p
			got, _, err := e.ta.Buses(ctx, BusQuery{Slot: &p})
			if err != nil {
				t.Fatal(err)
			}
			conflicts := findBus(t, got, bus).SlotConflicts
			_, _, saveErr := e.uc.Create(ctx, e.admin.ID, e.input(e.cat.RouteBA, bus, p.DepartureTime, p.DurationMinutes, p.Weekdays, "700", true))
			saved := saveErr == nil
			if saveErr != nil {
				wantAppErr(t, saveErr, apperror.ErrScheduleBusConflict)
			}
			if (len(conflicts) > 0) == saved {
				t.Fatalf("probe conflicts = %+v but save err = %v", conflicts, saveErr)
			}
			if len(conflicts) > 0 {
				c := conflicts[0]
				if c.ScheduleID != existing.PublicID || c.DepartureTime != "08:00" || c.ArrivalTime != "10:00" ||
					!slices.Equal(c.Weekdays, []int{1, 2, 3}) || c.Route.PublicID != e.cat.RouteAB.PublicID {
					t.Fatalf("conflict = %+v", c)
				}
			}
			// Other buses are free and the slice is non-nil when probing.
			if o := findBus(t, got, e.cat.Buses[1]); o.SlotConflicts == nil || len(o.SlotConflicts) != 0 || o.TripConflicts != nil {
				t.Fatalf("free bus = %+v", o)
			}
			if saved { // keep the bus's slots as they were for the next probe
				e.exec(t, "DELETE FROM trips WHERE schedule_id IN (SELECT id FROM trip_schedules WHERE route_id = ?)", e.cat.RouteBA.ID)
				e.exec(t, "DELETE FROM trip_schedules WHERE route_id = ?", e.cat.RouteBA.ID)
			}
		})
	}

	t.Run("exclude hides the slot itself", func(t *testing.T) {
		p := SlotProbe{DepartureTime: "09:00", DurationMinutes: 120, Weekdays: []int{2}, ExcludeScheduleID: existing.PublicID}
		got, _, err := e.ta.Buses(ctx, BusQuery{Slot: &p})
		if err != nil || len(findBus(t, got, bus).SlotConflicts) != 0 {
			t.Fatalf("got %+v, err %v", got, err)
		}
	})

	t.Run("no probe leaves conflicts nil", func(t *testing.T) {
		got, _, err := e.ta.Buses(ctx, BusQuery{})
		if err != nil || len(got) != 4 {
			t.Fatalf("got %d, err %v", len(got), err)
		}
		for _, v := range got {
			if v.SlotConflicts != nil || v.TripConflicts != nil {
				t.Fatalf("conflicts set: %+v", v)
			}
		}
		if v := got[0]; v.Plate == "" || v.Capacity == 0 || v.Layout == "" || v.Type == "" {
			t.Fatalf("view = %+v", v)
		}
	})

	t.Run("bad probes", func(t *testing.T) {
		ok := SlotProbe{DepartureTime: "09:00", DurationMinutes: 60, Weekdays: []int{1}}
		trip := TripProbe{DepartureAt: bangkok(8, 8, 0), ArrivalAt: bangkok(8, 9, 0)}
		for name, q := range map[string]BusQuery{
			"both":          {Slot: &ok, Trip: &trip},
			"partial slot":  {Slot: &SlotProbe{DepartureTime: "09:00"}},
			"bad time":      {Slot: &SlotProbe{DepartureTime: "9am", DurationMinutes: 60, Weekdays: []int{1}}},
			"zero trip":     {Trip: &TripProbe{}},
			"reversed trip": {Trip: &TripProbe{DepartureAt: trip.ArrivalAt, ArrivalAt: trip.DepartureAt}},
		} {
			_, _, err := e.ta.Buses(ctx, q)
			if ae := asAppError(t, err); ae.Code != "VALIDATION_FAILED" {
				t.Errorf("%s: err = %v", name, err)
			}
		}
		_, _, err := e.ta.Buses(ctx, BusQuery{Trip: &TripProbe{}})
		if ae := asAppError(t, err); len(ae.Fields) != 2 || ae.Fields[0].Field != "departureAt" || ae.Fields[0].Code != "REQUIRED" ||
			ae.Fields[1].Field != "arrivalAt" || ae.Fields[1].Code != "REQUIRED" {
			t.Errorf("zero trip probe fields = %+v", ae.Fields)
		}
	})

	t.Run("status filter", func(t *testing.T) {
		e.exec(t, "UPDATE buses SET status = 'inactive' WHERE id = ?", e.cat.Buses[3].ID)
		active := enums.CatalogueStatusActive
		got, _, err := e.ta.Buses(ctx, BusQuery{Status: &active})
		if err != nil || len(got) != 3 {
			t.Fatalf("got %d, err %v", len(got), err)
		}
	})
}

func TestBuses_TripProbe(t *testing.T) {
	e := newTAEnv(t)
	ctx := t.Context()
	bus := e.cat.Buses[0]
	inRange := e.cat.Trip(t, e.cat.RouteAB, bangkok(8, 8, 0), func(tr *models.Trip) { tr.BusID = bus.ID })
	// A cancelled trip does not hold the bus, so another trip fits in its time.
	e.cat.Trip(t, e.cat.RouteAB, bangkok(8, 12, 0), func(tr *models.Trip) { tr.BusID = bus.ID; tr.Status = enums.TripStatusCancelled })
	e.cat.Trip(t, e.cat.RouteAB, bangkok(8, 14, 0), func(tr *models.Trip) { tr.BusID = bus.ID }) // touches 14:00 end

	probe := func(dep, arr time.Time) AdminBusView {
		got, _, err := e.ta.Buses(ctx, BusQuery{Trip: &TripProbe{DepartureAt: dep, ArrivalAt: arr}})
		if err != nil {
			t.Fatal(err)
		}
		return findBus(t, got, bus)
	}
	v := probe(bangkok(8, 9, 0), bangkok(8, 13, 0)) // overlaps 08-10 only; touches 14-16 not; cancelled 12-14 ignored
	if len(v.TripConflicts) != 1 || v.TripConflicts[0].TripID != inRange.PublicID ||
		!v.TripConflicts[0].DepartureAt.Equal(inRange.DepartureAt) || v.TripConflicts[0].Route.PublicID != e.cat.RouteAB.PublicID ||
		v.SlotConflicts != nil {
		t.Fatalf("conflicts = %+v", v)
	}
	if v := probe(bangkok(8, 10, 0), bangkok(8, 14, 0)); len(v.TripConflicts) != 0 || v.TripConflicts == nil {
		t.Fatalf("touching/cancelled listed: %+v", v.TripConflicts)
	}
}

func TestBusUsage(t *testing.T) {
	e := newTAEnv(t)
	ctx := t.Context()
	bus := e.cat.Buses[0]
	late, _ := e.create(t, e.input(e.cat.RouteBA, bus, "14:00", 120, []int{1, 2, 3}, "700", true))
	early, _ := e.create(t, e.input(e.cat.RouteAB, bus, "08:00", 120, []int{4, 5}, "800", true))
	off, _ := e.create(t, e.input(e.cat.RouteAB, bus, "20:00", 60, []int{6, 7}, "800", false))
	e.exec(t, "UPDATE buses SET status = 'inactive' WHERE id = ?", e.cat.Buses[2].ID)

	got, err := e.ta.BusUsage(ctx)
	if err != nil || len(got) != 4 {
		t.Fatalf("got %d, err %v", len(got), err)
	}
	by := map[string]BusUsageView{}
	for _, v := range got {
		by[v.Bus.PublicID] = v
	}
	u := by[bus.PublicID]
	var ids []string
	for _, s := range u.Slots {
		ids = append(ids, s.ScheduleID)
	}
	if !slices.Equal(ids, []string{early.PublicID, late.PublicID, off.PublicID}) {
		t.Fatalf("slots = %v", ids)
	}
	if u.TripsPerWeek != 5 || u.Slots[2].Active || !u.Slots[0].Active || u.Slots[0].DepartureTime != "08:00" ||
		u.Slots[0].DurationMinutes != 120 || !slices.Equal(u.Slots[0].Weekdays, []int{4, 5}) ||
		u.Slots[0].Route.PublicID != e.cat.RouteAB.PublicID {
		t.Fatalf("usage = %+v", u)
	}
	idle := by[e.cat.Buses[1].PublicID]
	if idle.Slots == nil || len(idle.Slots) != 0 || idle.TripsPerWeek != 0 {
		t.Fatalf("idle = %+v", idle)
	}
	if inactive, ok := by[e.cat.Buses[2].PublicID]; !ok || inactive.Bus.Status != enums.CatalogueStatusInactive {
		t.Fatalf("inactive bus = %+v, %v", inactive, ok)
	}
}

func TestTripsForDay_Filters(t *testing.T) {
	e := newTAEnv(t)
	ctx := t.Context()
	ab := e.cat.Trip(t, e.cat.RouteAB, bangkok(12, 8, 0))
	ba := e.cat.Trip(t, e.cat.RouteBA, bangkok(12, 9, 0), func(tr *models.Trip) { tr.BookingOpen = false })
	cx := e.cat.Trip(t, e.cat.RouteAB, bangkok(12, 10, 0), func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })
	e.cat.Trip(t, e.cat.RouteAB, bangkok(13, 8, 0)) // another day
	staff := e.user(t, "Staff", enums.RoleStaff)
	e.exec(t, "UPDATE users SET staff_preset = 'checker' WHERE id = ?", staff.ID)
	if _, err := e.staff.AddHomeStation(ctx, e.admin.ID, staff.PublicID, e.cat.StationA.PublicID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.staff.AssignTrip(ctx, e.admin.ID, staff.PublicID, ba.PublicID); err != nil {
		t.Fatal(err)
	}
	// Seats sold on ab.
	e.exec(t, "UPDATE trip_seats SET status = 'booked' WHERE id IN (SELECT id FROM trip_seats WHERE trip_id = ? ORDER BY id LIMIT 2)", ab.ID)
	e.exec(t, "UPDATE trips SET schedule_id = NULL WHERE id = ?", ab.ID)

	list := func(q TripDayQuery) []AdminTripListItem {
		t.Helper()
		q.Date = "2026-12-12"
		got, err := e.ta.TripsForDay(ctx, q)
		if err != nil {
			t.Fatalf("%+v: %v", q, err)
		}
		if got.Total != int64(len(got.Items)) {
			t.Fatalf("unpaged total = %d, items = %d", got.Total, len(got.Items))
		}
		return got.Items
	}
	ids := func(items []AdminTripListItem) []string {
		var out []string
		for _, it := range items {
			out = append(out, it.Trip.PublicID)
		}
		return out
	}

	all := list(TripDayQuery{StaffID: staff.PublicID})
	if !slices.Equal(ids(all), []string{ab.PublicID, ba.PublicID, cx.PublicID}) {
		t.Fatalf("all = %v", ids(all))
	}
	if p := all[0]; !p.Assignable || p.Assigned || !p.CoveredByHomeStation || p.RouteID != e.cat.RouteAB.PublicID ||
		p.Price.StringFixed(2) != "650.00" || !p.BookingOpen || p.SeatsSold != 2 || p.Capacity != 40 || p.ScheduleID != nil {
		t.Fatalf("ab = %+v", p)
	}
	if p := all[1]; !p.Assignable || !p.Assigned || p.CoveredByHomeStation || p.BookingOpen || p.RouteID != e.cat.RouteBA.PublicID {
		t.Fatalf("ba = %+v", p)
	}
	if p := all[2]; p.Assignable || p.NotAssignableReason == nil || *p.NotAssignableReason != "cancelled" {
		t.Fatalf("cancelled = %+v", p)
	}
	for _, p := range list(TripDayQuery{}) {
		if p.Assigned || p.CoveredByHomeStation {
			t.Fatalf("flags set without staff: %+v", p)
		}
	}

	if got := list(TripDayQuery{OriginProvince: "Chonburi"}); len(got) != 3 {
		t.Fatalf("province = %d", len(got))
	}
	if got := list(TripDayQuery{OriginProvince: "Phuket"}); len(got) != 0 {
		t.Fatalf("other province = %d", len(got))
	}
	if got := list(TripDayQuery{RouteID: e.cat.RouteBA.PublicID}); !slices.Equal(ids(got), []string{ba.PublicID}) {
		t.Fatalf("route = %v", ids(got))
	}
	if got := list(TripDayQuery{Status: "cancelled"}); !slices.Equal(ids(got), []string{cx.PublicID}) {
		t.Fatalf("status = %v", ids(got))
	}
	if got, err := e.ta.TripsForDay(ctx, TripDayQuery{Date: "2026-12-09"}); err != nil || len(got.Items) != 0 || got.Total != 0 {
		t.Fatalf("empty day: %v, %v", got, err)
	}

	_, err := e.ta.TripsForDay(ctx, TripDayQuery{Date: "2026-12-12", StaffID: id.New()})
	wantAppErr(t, err, apperror.ErrStaffNotFound)
	_, err = e.ta.TripsForDay(ctx, TripDayQuery{Date: "2026-12-12", RouteID: id.New()})
	wantAppErr(t, err, apperror.ErrRouteNotFound)
	for _, bad := range []string{"12/12/2026", ""} {
		_, err = e.ta.TripsForDay(ctx, TripDayQuery{Date: bad})
		wantAppErr(t, err, apperror.Validation())
	}
	_, err = e.ta.TripsForDay(ctx, TripDayQuery{Date: "nope"})
	if ae := asAppError(t, err); len(ae.Fields) != 1 || ae.Fields[0].Field != "date" || ae.Fields[0].Code != "INVALID_VALUE" {
		t.Fatalf("fields = %+v", ae.Fields)
	}
	_, err = e.ta.TripsForDay(ctx, TripDayQuery{Date: "2026-12-12", Status: "late"})
	if ae := asAppError(t, err); len(ae.Fields) != 1 || ae.Fields[0].Field != "status" {
		t.Fatalf("fields = %+v", ae.Fields)
	}
}

func TestCreateTrip_Rules(t *testing.T) {
	e := newTAEnv(t)
	ctx := t.Context()
	bus := e.cat.Buses[0]
	rfc := func(d time.Time) string { return d.Format(time.RFC3339) }
	in := CreateTripInput{
		RouteID: e.cat.RouteAB.PublicID, BusID: bus.PublicID,
		DepartureAt: rfc(bangkok(8, 8, 0)), ArrivalAt: rfc(bangkok(8, 10, 0)), Price: "650",
	}
	fieldOf := func(err error, field, code string) {
		t.Helper()
		ae := asAppError(t, err)
		if ae.Code != "VALIDATION_FAILED" || len(ae.Fields) != 1 || ae.Fields[0].Field != field || ae.Fields[0].Code != code {
			t.Fatalf("err = %v fields = %+v, want %s %s", err, ae.Fields, field, code)
		}
	}

	past := in
	past.DepartureAt, past.ArrivalAt = rfc(bangkok(6, 8, 0)), rfc(bangkok(6, 9, 0))
	_, err := e.ta.CreateTrip(ctx, past)
	fieldOf(err, "departureAt", "DATE_IN_PAST")

	now := in
	now.DepartureAt, now.ArrivalAt = rfc(ttNow), rfc(ttNow.Add(time.Hour))
	_, err = e.ta.CreateTrip(ctx, now)
	fieldOf(err, "departureAt", "DATE_IN_PAST")

	back := in
	back.ArrivalAt = in.DepartureAt
	_, err = e.ta.CreateTrip(ctx, back)
	fieldOf(err, "arrivalAt", "INVALID_VALUE")

	badPrice := in
	badPrice.Price = "0"
	_, err = e.ta.CreateTrip(ctx, badPrice)
	fieldOf(err, "price", "INVALID_VALUE")

	e.exec(t, "UPDATE routes SET status = 'inactive' WHERE id = ?", e.cat.RouteBA.ID)
	inactiveRoute := in
	inactiveRoute.RouteID = e.cat.RouteBA.PublicID
	_, err = e.ta.CreateTrip(ctx, inactiveRoute)
	wantAppErr(t, err, apperror.ErrRouteInactive)

	e.exec(t, "UPDATE buses SET status = 'inactive' WHERE id = ?", e.cat.Buses[1].ID)
	inactiveBus := in
	inactiveBus.BusID = e.cat.Buses[1].PublicID
	_, err = e.ta.CreateTrip(ctx, inactiveBus)
	wantAppErr(t, err, apperror.ErrBusInactive)

	unknown := in
	unknown.BusID = id.New()
	_, err = e.ta.CreateTrip(ctx, unknown)
	wantAppErr(t, err, apperror.ErrBusNotFound)

	got, err := e.ta.CreateTrip(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if got.RouteID != e.cat.RouteAB.PublicID || got.Price.StringFixed(2) != "650.00" || !got.BookingOpen || got.ScheduleID != nil ||
		got.SeatsSold != 0 || got.Capacity != 40 || !got.Assignable || got.Trip.BusPlate != bus.PlateNumber ||
		got.Trip.Status != enums.TripStatusScheduled {
		t.Fatalf("item = %+v", got)
	}
	stored := e.trip(t, got.Trip.PublicID)
	if stored.ScheduleID != nil || stored.ServiceDate != nil || !stored.BookingOpen {
		t.Fatalf("stored = %+v", stored)
	}
	var seats int64
	if err := e.db.Model(&models.TripSeat{}).Where("trip_id = ?", stored.ID).Count(&seats).Error; err != nil || seats != 40 {
		t.Fatalf("seats = %d, %v", seats, err)
	}

	overlap := in
	overlap.DepartureAt, overlap.ArrivalAt = rfc(bangkok(8, 9, 0)), rfc(bangkok(8, 11, 0))
	_, err = e.ta.CreateTrip(ctx, overlap)
	wantAppErr(t, err, apperror.ErrTripBusOverlap)
}

func TestTripsForDay_Paging(t *testing.T) {
	e := newTAEnv(t)
	ctx := t.Context()
	// 23 short trips of one bus, hourly on 2026-12-13 (Bangkok); the cancelled ones
	// (every fifth) let the status filter shrink the total.
	var want []string
	var cancelled []string
	for h := 0; h < 23; h++ {
		dep := bangkok(13, h, 0)
		isCx := h%5 == 0
		tr := e.cat.Trip(t, e.cat.RouteAB, dep, func(tr *models.Trip) {
			tr.BusID = e.cat.Buses[0].ID
			tr.ArrivalAt = dep.Add(30 * time.Minute)
			if isCx {
				tr.Status = enums.TripStatusCancelled
			}
		})
		want = append(want, tr.PublicID)
		if isCx {
			cancelled = append(cancelled, tr.PublicID)
		}
	}
	page := func(q TripDayQuery) *TripDayResult {
		t.Helper()
		q.Date = "2026-12-13"
		got, err := e.ta.TripsForDay(ctx, q)
		if err != nil {
			t.Fatalf("%+v: %v", q, err)
		}
		return got
	}
	ids := func(r *TripDayResult) []string {
		var out []string
		for _, it := range r.Items {
			out = append(out, it.Trip.PublicID)
		}
		return out
	}

	if all := page(TripDayQuery{}); len(all.Items) != 23 || all.Total != 23 {
		t.Fatalf("unpaged = %d items, total %d", len(all.Items), all.Total)
	}
	p1 := page(TripDayQuery{Page: 1, PerPage: 20})
	p2 := page(TripDayQuery{Page: 2, PerPage: 20})
	p3 := page(TripDayQuery{Page: 3, PerPage: 20})
	if p1.Total != 23 || p2.Total != 23 || p3.Total != 23 {
		t.Fatalf("totals = %d %d %d", p1.Total, p2.Total, p3.Total)
	}
	if !slices.Equal(ids(p1), want[:20]) || !slices.Equal(ids(p2), want[20:]) || len(p3.Items) != 0 {
		t.Fatalf("pages = %v | %v | %v", ids(p1), ids(p2), ids(p3))
	}
	// Filters apply before paging: the total is the filtered count.
	cx := page(TripDayQuery{Status: "cancelled", Page: 2, PerPage: 3})
	if cx.Total != int64(len(cancelled)) || !slices.Equal(ids(cx), cancelled[3:]) {
		t.Fatalf("cancelled page 2 = %v total %d, want %v of %d", ids(cx), cx.Total, cancelled[3:], len(cancelled))
	}
}

func TestCreateTrip_WaitsForRouteDeactivation(t *testing.T) {
	e := newTAEnv(t)
	in := CreateTripInput{
		RouteID: e.cat.RouteAB.PublicID, BusID: e.cat.Buses[0].PublicID,
		DepartureAt: rfc(bangkok(8, 8, 0)), ArrivalAt: rfc(bangkok(8, 10, 0)), Price: "650",
	}
	err := e.deactivateRouteDuring(t, e.cat.RouteAB, func() error {
		_, err := e.ta.CreateTrip(context.Background(), in)
		return err
	})
	wantAppErr(t, err, apperror.ErrRouteInactive)
	var n int64
	if err := e.db.Gorm().Model(&models.Trip{}).Count(&n).Error; err != nil || n != 0 {
		t.Fatalf("trips = %d, %v; want none", n, err)
	}
}
