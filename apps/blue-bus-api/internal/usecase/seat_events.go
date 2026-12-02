package usecase

import "github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"

// SeatEvent is one seat's new public state on a trip, as broadcast by the
// trip_seats trigger. Version orders events for the same seat.
type SeatEvent struct {
	SeatNo  string
	Status  enums.SeatState
	Version int64
}

// SeatSignal is what a subscriber receives: either a seat event or, when
// Resync is set, a notice that events may have been missed and the seat map
// snapshot must be reloaded.
type SeatSignal struct {
	Resync bool
	Event  SeatEvent
}

// SeatSubscription is one subscriber's feed for one trip. C is closed when
// the source shuts down. Close stops delivery and closes C; it is idempotent.
type SeatSubscription interface {
	C() <-chan SeatSignal
	Close()
}

// SeatEventSource hands out per-trip seat event subscriptions.
type SeatEventSource interface {
	Subscribe(tripPublicID string) SeatSubscription
}
