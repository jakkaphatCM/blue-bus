package seed

import (
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/timetable"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestFixtures_Consistent(t *testing.T) {
	// stations: Key is unique, and so is the name within a province
	stations := map[string]StationFixture{}
	names := map[[2]string]string{} // (province, name) -> key, TH, EN and former TH names
	inactive := 0
	for _, s := range Stations {
		if s.Key == "" || s.NameTH == "" || s.NameEN == "" || s.Province == "" || s.Address == "" || len(s.Address) > 500 {
			t.Fatalf("station %q incomplete", s.Key)
		}
		if _, dup := stations[s.Key]; dup {
			t.Fatalf("duplicate station key %q", s.Key)
		}
		stations[s.Key] = s
		for _, n := range append([]string{s.NameTH, "en:" + s.NameEN}, s.FormerTH...) {
			k := [2]string{s.Province, n}
			if other, dup := names[k]; dup {
				t.Fatalf("station %q: name %q in %q also used by %q", s.Key, n, s.Province, other)
			}
			names[k] = s.Key
		}
		if strings.HasPrefix(s.NameTH, s.Province) {
			t.Fatalf("station %q repeats its province in its name", s.Key)
		}
		if strings.Contains(s.NameTH, s.Province) {
			t.Fatalf("station %q: name %q contains its province %q", s.Key, s.NameTH, s.Province)
		}
		if !s.Active {
			inactive++
			if s.Province != "นครราชสีมา" {
				t.Fatalf("unexpected inactive station %q", s.Key)
			}
		}
	}
	if inactive != 1 {
		t.Fatalf("inactive stations = %d, want 1", inactive)
	}

	// route pairs
	seenPair := map[[2]string]bool{}
	for i, p := range RoutePairs {
		a, okA := stations[p.A]
		b, okB := stations[p.B]
		if p.A == p.B || !okA || !okB || !a.Active || !b.Active {
			t.Fatalf("pair %d invalid: %q ↔ %q", i, p.A, p.B)
		}
		if seenPair[[2]string{p.A, p.B}] || seenPair[[2]string{p.B, p.A}] {
			t.Fatalf("pair %d repeated", i)
		}
		seenPair[[2]string{p.A, p.B}] = true
		if !p.Fare.Standard.IsPositive() || !p.Fare.VIP.IsPositive() ||
			p.Fare.Standard.Exponent() != -2 || p.Fare.VIP.Exponent() != -2 {
			t.Fatalf("pair %d fare must be > 0 with 2 decimals", i)
		}
	}

	// buses
	buses := map[string]BusFixture{}
	inactiveBuses := 0
	for _, b := range Buses {
		if _, dup := buses[b.Plate]; dup {
			t.Fatalf("duplicate plate %q", b.Plate)
		}
		buses[b.Plate] = b
		if strings.Join(strings.Fields(b.Plate), " ") != b.Plate {
			t.Fatalf("plate %q not normalized", b.Plate)
		}
		if b.Rows < seatlayout.MinRows || b.Rows > seatlayout.MaxRows {
			t.Fatalf("plate %q rows out of bounds", b.Plate)
		}
		if _, ok := seatlayout.Lookup(b.Layout); !ok {
			t.Fatalf("plate %q unknown layout", b.Plate)
		}
		if !b.Active {
			inactiveBuses++
		}
	}
	if inactiveBuses != 1 {
		t.Fatalf("inactive buses = %d, want 1", inactiveBuses)
	}

	// services
	used := map[string]int{}
	for i, s := range Services {
		if s.Pair < 0 || s.Pair >= len(RoutePairs) {
			t.Fatalf("service %d pair out of range", i)
		}
		if len(s.Buses) != 1 && len(s.Buses) != 2 {
			t.Fatalf("service %d has %d buses", i, len(s.Buses))
		}
		if s.Duration <= 0 || s.Duration >= 24*time.Hour {
			t.Fatalf("service %d duration invalid", i)
		}
		for _, plate := range s.Buses {
			b, ok := buses[plate]
			if !ok {
				t.Fatalf("service %d unknown plate %q", i, plate)
			}
			if b.Type != s.Type || !b.Active {
				t.Fatalf("service %d bus %q wrong type or inactive", i, plate)
			}
			used[plate]++
		}
	}
	for plate, n := range used {
		if n != 1 {
			t.Fatalf("plate %q used by %d services", plate, n)
		}
	}
	for _, b := range Buses {
		if b.Active && used[b.Plate] == 0 {
			t.Fatalf("active bus %q used by no service", b.Plate)
		}
		if !b.Active && used[b.Plate] != 0 {
			t.Fatalf("inactive bus %q is used", b.Plate)
		}
	}
	if len(Buses) != 35 {
		t.Fatalf("buses = %d, want 35", len(Buses))
	}

	// provinces with several active stations
	perProvince := map[string]int{}
	for _, s := range Stations {
		if s.Active {
			perProvince[s.Province]++
		}
	}
	for _, p := range []string{"กรุงเทพมหานคร", "เชียงใหม่"} {
		if perProvince[p] < 2 {
			t.Fatalf("province %q has %d active stations, want at least 2", p, perProvince[p])
		}
	}
	// every active station is served by at least one service
	served := map[string]bool{}
	for _, s := range Services {
		served[RoutePairs[s.Pair].A] = true
		served[RoutePairs[s.Pair].B] = true
	}
	for _, s := range Stations {
		if s.Active && !served[s.Key] {
			t.Fatalf("active station %q has no service", s.Key)
		}
	}
}

func TestFixtures_NoBusConflicts(t *testing.T) {
	slots := Slots()
	if len(slots) != 2*len(Services) {
		t.Fatalf("slots = %d, want %d", len(slots), 2*len(Services))
	}
	all, _ := timetable.FromISO([]int{1, 2, 3, 4, 5, 6, 7})
	byPlate := map[string][]timetable.Slot{}
	for _, s := range slots {
		byPlate[s.Plate] = append(byPlate[s.Plate], timetable.Slot{
			DepartureMinute: int(s.Departure / time.Minute),
			DurationMinutes: int(s.Duration / time.Minute),
			Weekdays:        all,
		})
	}
	for plate, list := range byPlate {
		for i := range list {
			for j := i + 1; j < len(list); j++ {
				if timetable.Conflicts(list[i], list[j]) {
					t.Fatalf("bus %q: slots %d and %d conflict", plate, i, j)
				}
			}
		}
	}
	if c := Slots()[ClosedSlotIndex()]; c.Plate != Services[ClosedService].Buses[0] || c.Departure != Services[ClosedService].OutDep {
		t.Fatalf("closed slot = %+v", c)
	}
}

func TestFixtures_VIPPlatesRenamedFromFormerClass(t *testing.T) {
	n := 0
	for _, b := range Buses {
		if b.Type != enums.BusTypeVIP {
			if len(b.FormerPlates) != 0 {
				t.Fatalf("standard bus %q has former plates", b.Plate)
			}
			continue
		}
		n++
		if !strings.HasPrefix(b.Plate, "11-11") || len(b.FormerPlates) != 1 || !strings.HasPrefix(b.FormerPlates[0], "30-30") {
			t.Fatalf("vip bus %q former %v", b.Plate, b.FormerPlates)
		}
	}
	if n != 15 || Buses[20].Plate != "11-1101 กรุงเทพมหานคร" || Buses[20].FormerPlates[0] != "30-3001 กรุงเทพมหานคร" {
		t.Fatalf("vip buses = %d, first %+v", n, Buses[20])
	}
}
