// Package seed holds the demo catalogue fixtures and the pure planner that
// turns them into the trips to create.
package seed

import (
	"errors"
	"sort"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// MaxDays is the largest window Plan accepts.
const MaxDays = 60

// ErrDaysOutOfRange is returned when days is outside 0..MaxDays.
var ErrDaysOutOfRange = errors.New("seed: days out of range")

// StationFixture is one demo station. Names do not repeat the city (the
// province says it), so two provinces may share a name such as "บขส. 2";
// a station is identified by (Province, NameTH), and fixtures refer to each
// other by Key.
type StationFixture struct {
	Key                               string // stable fixture key, never stored
	NameTH, NameEN, Province, Address string
	Active                            bool
	// FormerTH lists earlier name_th values in the same province. A row found
	// under one of them is renamed in place (same public ID), not duplicated.
	FormerTH []string
}

type BusFixture struct {
	Plate  string
	Type   enums.BusType
	Layout enums.LayoutTemplate
	Rows   int
	Active bool
}

type Fare struct{ Standard, VIP decimal.Decimal }

// RoutePair names two stations by Key; both directions are created.
type RoutePair struct {
	A, B string
	Fare Fare
}

// Service is one daily departure each way on RoutePairs[Pair].
//
//	len(Buses)==1: shuttle, the bus runs A→B at OutDep and B→A at RetDep.
//	len(Buses)==2: on even DayNumber Buses[0] runs A→B and Buses[1] runs B→A;
//	odd days swap.
type Service struct {
	Pair           int
	Type           enums.BusType
	OutDep, RetDep time.Duration // local time after Bangkok midnight
	Duration       time.Duration
	Buses          []string // plates
}

type PlannedTrip struct {
	Origin, Destination    string // station Key
	Plate                  string
	DepartureAt, ArrivalAt time.Time // in clock.Bangkok
	Price                  decimal.Decimal
	BookingOpen            bool
}

// Plan returns every trip for the Bangkok dates today..today+days (inclusive)
// whose departure is strictly after now, ordered by DepartureAt then Plate.
func Plan(now time.Time, days int) ([]PlannedTrip, error) {
	if days < 0 || days > MaxDays {
		return nil, ErrDaysOutOfRange
	}
	y, m, d := now.In(clock.Bangkok).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, clock.Bangkok)

	var trips []PlannedTrip
	for i := 0; i <= days; i++ {
		midnight := today.AddDate(0, 0, i)
		even := clock.DayNumber(midnight)%2 == 0
		for si, s := range Services {
			pair := RoutePairs[s.Pair]
			price := pair.Fare.Standard
			if s.Type == enums.BusTypeVIP {
				price = pair.Fare.VIP
			}
			outBus, retBus := s.Buses[0], s.Buses[0]
			if len(s.Buses) == 2 {
				if even {
					outBus, retBus = s.Buses[0], s.Buses[1]
				} else {
					outBus, retBus = s.Buses[1], s.Buses[0]
				}
			}
			legs := []struct {
				from, to, plate string
				dep             time.Duration
				closed          bool
			}{
				{pair.A, pair.B, outBus, s.OutDep, si == ClosedService && clock.DayNumber(midnight)%7 == 0},
				{pair.B, pair.A, retBus, s.RetDep, false},
			}
			for _, l := range legs {
				dep := midnight.Add(l.dep)
				if !dep.After(now) {
					continue
				}
				trips = append(trips, PlannedTrip{
					Origin: l.from, Destination: l.to, Plate: l.plate,
					DepartureAt: dep, ArrivalAt: dep.Add(s.Duration),
					Price: price, BookingOpen: !l.closed,
				})
			}
		}
	}
	sort.SliceStable(trips, func(i, j int) bool {
		if !trips[i].DepartureAt.Equal(trips[j].DepartureAt) {
			return trips[i].DepartureAt.Before(trips[j].DepartureAt)
		}
		return trips[i].Plate < trips[j].Plate
	})
	return trips, nil
}
