package seed

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

var day0 = time.Date(2026, 12, 2, 0, 0, 0, 0, clock.Bangkok)

func mustPlan(t *testing.T, now time.Time, days int) []PlannedTrip {
	t.Helper()
	trips, err := Plan(now, days)
	if err != nil {
		t.Fatal(err)
	}
	return trips
}

func ymd(tm time.Time) string { return tm.In(clock.Bangkok).Format("2006-01-02") }

// find returns the trips of service idx (by origin/destination/plate pool) on a date.
func serviceTrips(trips []PlannedTrip, svc int, date string) []PlannedTrip {
	s := Services[svc]
	p := RoutePairs[s.Pair]
	var out []PlannedTrip
	for _, tr := range trips {
		if ymd(tr.DepartureAt) != date {
			continue
		}
		for _, plate := range s.Buses {
			if tr.Plate == plate && ((tr.Origin == p.A && tr.Destination == p.B) || (tr.Origin == p.B && tr.Destination == p.A)) {
				out = append(out, tr)
			}
		}
	}
	return out
}

func TestPlan_FullDayCount(t *testing.T) {
	trips := mustPlan(t, day0, 0)
	if len(trips) != 46 {
		t.Fatalf("got %d trips, want 46", len(trips))
	}
	for _, tr := range trips {
		if ymd(tr.DepartureAt) != "2026-12-02" {
			t.Fatalf("trip departs %v", tr.DepartureAt)
		}
	}
}

func TestPlan_DayCountAndRange(t *testing.T) {
	trips := mustPlan(t, day0, 14)
	if len(trips) != 15*46 {
		t.Fatalf("got %d trips, want %d", len(trips), 15*46)
	}
	if ymd(trips[0].DepartureAt) != "2026-12-02" || ymd(trips[len(trips)-1].DepartureAt) != "2026-12-16" {
		t.Fatalf("range %v .. %v", trips[0].DepartureAt, trips[len(trips)-1].DepartureAt)
	}
}

func TestPlan_SkipsDeparturesAtOrBeforeNow(t *testing.T) {
	now := day0.Add(8 * time.Hour)
	trips := mustPlan(t, now, 1)
	for _, tr := range trips {
		if !tr.DepartureAt.After(now) {
			t.Fatalf("trip at %v is not after now", tr.DepartureAt)
		}
	}
	if got := serviceTrips(trips, 0, "2026-12-02"); len(got) != 0 {
		t.Fatalf("service 0 on 2 Dec: %d trips, want 0", len(got))
	}
	if got := serviceTrips(trips, 0, "2026-12-03"); len(got) != 2 {
		t.Fatalf("service 0 on 3 Dec: %d trips, want 2", len(got))
	}
}

func TestPlan_TodayIsBangkokDate(t *testing.T) {
	now := time.Date(2026, 12, 2, 18, 30, 0, 0, time.UTC) // 01:30 on 3 Dec in Bangkok
	trips := mustPlan(t, now, 0)
	if len(trips) == 0 {
		t.Fatal("no trips")
	}
	if got := ymd(trips[0].DepartureAt); got != "2026-12-03" {
		t.Fatalf("earliest departure date %s, want 2026-12-03", got)
	}
}

func TestPlan_OvernightArrival(t *testing.T) {
	trips := mustPlan(t, day0, 0)
	p := RoutePairs[Services[1].Pair]
	for _, tr := range serviceTrips(trips, 1, "2026-12-02") {
		if tr.Origin != p.A {
			continue
		}
		wantDep := time.Date(2026, 12, 2, 20, 0, 0, 0, clock.Bangkok)
		wantArr := time.Date(2026, 12, 3, 6, 0, 0, 0, clock.Bangkok)
		if !tr.DepartureAt.Equal(wantDep) || !tr.ArrivalAt.Equal(wantArr) {
			t.Fatalf("dep %v arr %v", tr.DepartureAt, tr.ArrivalAt)
		}
		return
	}
	t.Fatal("service 1 A→B trip not found")
}

func TestPlan_AlternatingBuses(t *testing.T) {
	trips := mustPlan(t, day0, 1)
	p := RoutePairs[Services[0].Pair]
	outBus := func(date string) string {
		for _, tr := range serviceTrips(trips, 0, date) {
			if tr.Origin == p.A {
				return tr.Plate
			}
		}
		t.Fatalf("no A→B on %s", date)
		return ""
	}
	retBus := func(date string) string {
		for _, tr := range serviceTrips(trips, 0, date) {
			if tr.Origin == p.B {
				return tr.Plate
			}
		}
		t.Fatalf("no B→A on %s", date)
		return ""
	}
	d1, d2 := "2026-12-02", "2026-12-03"
	if outBus(d1) == retBus(d1) {
		t.Fatal("same bus both directions on one day")
	}
	if outBus(d1) != retBus(d2) || retBus(d1) != outBus(d2) {
		t.Fatalf("buses did not swap: %s/%s then %s/%s", outBus(d1), retBus(d1), outBus(d2), retBus(d2))
	}
}

func TestPlan_ShuttleSameBus(t *testing.T) {
	trips := mustPlan(t, day0, 0)
	got := serviceTrips(trips, 3, "2026-12-02")
	if len(got) != 2 {
		t.Fatalf("got %d trips, want 2", len(got))
	}
	if got[0].Plate != got[1].Plate || got[0].Plate != Services[3].Buses[0] {
		t.Fatalf("plates %q %q", got[0].Plate, got[1].Plate)
	}
	if got[0].Origin == got[1].Origin {
		t.Fatal("both trips in the same direction")
	}
}

func TestPlan_ClosedTripEverySeventhDay(t *testing.T) {
	now := day0
	trips := mustPlan(t, now, 14)
	svc := Services[ClosedService]
	pair := RoutePairs[svc.Pair]
	closed, want := 0, 0
	for i := 0; i <= 14; i++ {
		d := day0.AddDate(0, 0, i)
		if clock.DayNumber(d)%7 == 0 && d.Add(svc.OutDep).After(now) {
			want++
		}
	}
	for _, tr := range trips {
		isClosedSvc := tr.Plate == svc.Buses[0] && tr.Origin == pair.A
		shouldClose := isClosedSvc && clock.DayNumber(tr.DepartureAt)%7 == 0
		if tr.BookingOpen == shouldClose {
			t.Fatalf("trip %+v: BookingOpen=%v, shouldClose=%v", tr, tr.BookingOpen, shouldClose)
		}
		if !tr.BookingOpen {
			closed++
		}
	}
	if closed != want || want == 0 {
		t.Fatalf("closed %d, want %d (>0)", closed, want)
	}
}

func TestPlan_Deterministic(t *testing.T) {
	a := mustPlan(t, day0, 14)
	b := mustPlan(t, day0, 14)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("plans differ")
	}
}

func TestPlan_DaysOutOfRange(t *testing.T) {
	for _, d := range []int{-1, 61} {
		if _, err := Plan(day0, d); !errors.Is(err, ErrDaysOutOfRange) {
			t.Fatalf("days %d: err %v", d, err)
		}
	}
	for _, d := range []int{0, 60} {
		if _, err := Plan(day0, d); err != nil {
			t.Fatalf("days %d: %v", d, err)
		}
	}
}

func TestPlan_PriceFromFare(t *testing.T) {
	trips := mustPlan(t, day0, 0)
	for svc, want := range map[int]string{2: "850.00", 0: "550.00"} {
		got := serviceTrips(trips, svc, "2026-12-02")
		if len(got) != 2 {
			t.Fatalf("service %d: %d trips", svc, len(got))
		}
		for _, tr := range got {
			if !tr.Price.Equal(decimal.RequireFromString(want)) || tr.Price.Exponent() != -2 {
				t.Fatalf("service %d price %s, want %s", svc, tr.Price, want)
			}
		}
	}
}
