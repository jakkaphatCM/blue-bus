package usecase

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// DepartWindow is how long before departure_at a trip may be marked departed.
const DepartWindow = 5 * time.Minute

// Reasons DeleteBlock gives; they are the params.reason of TRIP_NOT_DELETABLE.
const (
	DeleteBlockGenerated   = "generated"
	DeleteBlockHasBookings = "has_bookings"
	DeleteBlockHeld        = "held"
)

// AllowedSteps is the only definition of the status steps an Admin or staff
// member may take from status at now. A scheduled trip may depart from
// DepartWindow before departure_at; a departed one completes or goes back to
// scheduled; a completed one goes back to departed; a cancelled one has none.
// The result is never nil.
func AllowedSteps(status enums.TripStatus, departureAt, now time.Time) []enums.TripStatus {
	switch status {
	case enums.TripStatusScheduled:
		if !now.Before(departureAt.Add(-DepartWindow)) {
			return []enums.TripStatus{enums.TripStatusDeparted}
		}
	case enums.TripStatusDeparted:
		return []enums.TripStatus{enums.TripStatusCompleted, enums.TripStatusScheduled}
	case enums.TripStatusCompleted:
		return []enums.TripStatus{enums.TripStatusDeparted}
	}
	return []enums.TripStatus{}
}

// Overdue reports a trip still scheduled at or after its departure time.
func Overdue(status enums.TripStatus, departureAt, now time.Time) bool {
	return status == enums.TripStatusScheduled && !now.Before(departureAt)
}

// EditLocks says which trip fields an edit may not change.
type EditLocks struct {
	Route, Bus, Price, DateMove bool
}

// EditLocksFor is the only definition of edit locks: live business (a
// confirmed booking, a pending one before its deadline, or a live hold) locks
// route, bus, price and moving the trip to another day; any booking row at
// all locks the bus.
func EditLocksFor(hasLive, hasBookings bool) EditLocks {
	if hasLive {
		return EditLocks{Route: true, Bus: true, Price: true, DateMove: true}
	}
	return EditLocks{Bus: hasBookings}
}

// HoldDeadlineMargin is how long before departure every live hold and
// pending booking on a trip must have ended. Starting a hold already ensures
// it (BookingCutoff is at least the hold TTL); an edit that moves the
// departure must keep it.
const HoldDeadlineMargin = 5 * time.Minute

// SameServiceDay reports whether two departures fall on the same service day,
// the Asia/Bangkok date. With live business an edit may not change it.
func SameServiceDay(a, b time.Time) bool {
	return clock.DayNumber(a) == clock.DayNumber(b)
}

// ClearsHoldDeadline reports whether a departure stays at least
// HoldDeadlineMargin after deadline, the latest end of the trip's live holds
// and pending bookings. A zero deadline (none live) never limits it.
func ClearsHoldDeadline(departure, deadline time.Time) bool {
	return deadline.IsZero() || !departure.Before(deadline.Add(HoldDeadlineMargin))
}

// LegsInOrder reports whether an outbound leg and the return leg departing at
// retDep still form a round trip: the outbound departs before the return
// departs, and the return departs at or after the outbound arrives (the rule
// CreateHold applies when the legs are first held).
func LegsInOrder(outDep, outArr, retDep time.Time) bool {
	return outDep.Before(retDep) && !retDep.Before(outArr)
}

// DeleteBlock is the only definition of deletability. A trip generated from
// the timetable is never deleted by hand, then one with any booking history,
// then one with a live hold, checked in that order.
func DeleteBlock(isGenerated, hasBookings, hasLiveHold bool) (reason string, blocked bool) {
	switch {
	case isGenerated:
		return DeleteBlockGenerated, true
	case hasBookings:
		return DeleteBlockHasBookings, true
	case hasLiveHold:
		return DeleteBlockHeld, true
	}
	return "", false
}

// Cancellable reports whether a trip in status may be cancelled: scheduled only.
func Cancellable(status enums.TripStatus) bool {
	return status == enums.TripStatusScheduled
}
