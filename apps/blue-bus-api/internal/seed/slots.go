package seed

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// SlotFixture is one timetable slot that runs every day. Origin and
// Destination are station Keys; Departure is the Bangkok time after midnight.
type SlotFixture struct {
	Origin, Destination, Plate string
	Departure, Duration        time.Duration
	Price                      decimal.Decimal
}

// Slots returns two slots per service, in service order: the A→B leg first
// (Buses[0] at OutDep), then the B→A leg (the last bus at RetDep). The bus
// position is not modelled, so a two-bus service keeps one bus per direction.
func Slots() []SlotFixture {
	out := make([]SlotFixture, 0, 2*len(Services))
	for _, s := range Services {
		pair := RoutePairs[s.Pair]
		price := pair.Fare.Standard
		if s.Type == enums.BusTypeVIP {
			price = pair.Fare.VIP
		}
		out = append(out,
			SlotFixture{pair.A, pair.B, s.Buses[0], s.OutDep, s.Duration, price},
			SlotFixture{pair.B, pair.A, s.Buses[len(s.Buses)-1], s.RetDep, s.Duration, price},
		)
	}
	return out
}

// ClosedSlotIndex is the index in Slots of the A→B slot of ClosedService.
func ClosedSlotIndex() int { return 2 * ClosedService }
