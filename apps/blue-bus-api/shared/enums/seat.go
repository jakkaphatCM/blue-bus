package enums

// HoldStatus is the stored state of a seat hold. Correctness never reads
// "expired"; only the deadline counts.
type HoldStatus string

const (
	HoldStatusActive    HoldStatus = "active"
	HoldStatusReleased  HoldStatus = "released"
	HoldStatusExpired   HoldStatus = "expired"
	HoldStatusConverted HoldStatus = "converted"
)

func (s HoldStatus) Valid() bool {
	switch s {
	case HoldStatusActive, HoldStatusReleased, HoldStatusExpired, HoldStatusConverted:
		return true
	}
	return false
}

// SeatStatus is the stored state of a trip seat. "Held" is not stored: it is
// derived from the hold deadline (see SeatState).
type SeatStatus string

const (
	SeatStatusAvailable SeatStatus = "available"
	SeatStatusBlocked   SeatStatus = "blocked"
	SeatStatusBooked    SeatStatus = "booked"
)

func (s SeatStatus) Valid() bool {
	return s == SeatStatusAvailable || s == SeatStatusBlocked || s == SeatStatusBooked
}

// SeatState is the public state of a seat at a given instant.
type SeatState string

const (
	SeatStateAvailable SeatState = "available"
	SeatStateHeld      SeatState = "held"
	SeatStateBooked    SeatState = "booked"
	SeatStateBlocked   SeatState = "blocked"
)

func (s SeatState) Valid() bool {
	switch s {
	case SeatStateAvailable, SeatStateHeld, SeatStateBooked, SeatStateBlocked:
		return true
	}
	return false
}
