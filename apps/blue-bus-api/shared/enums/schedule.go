package enums

// ScheduleGapReason says why a timetable slot has no trip on a due day.
// Pending means nothing blocks it and generation has not run yet.
type ScheduleGapReason string

const (
	ScheduleGapBusBusy       ScheduleGapReason = "bus_busy"
	ScheduleGapBusInactive   ScheduleGapReason = "bus_inactive"
	ScheduleGapRouteInactive ScheduleGapReason = "route_inactive"
	ScheduleGapPending       ScheduleGapReason = "pending"
)

func (r ScheduleGapReason) Valid() bool {
	switch r {
	case ScheduleGapBusBusy, ScheduleGapBusInactive, ScheduleGapRouteInactive, ScheduleGapPending:
		return true
	}
	return false
}

// OutdatedReason names one way a slot's trip differs from the slot.
type OutdatedReason string

const (
	OutdatedBus      OutdatedReason = "bus"
	OutdatedTime     OutdatedReason = "time"
	OutdatedPrice    OutdatedReason = "price"
	OutdatedWeekday  OutdatedReason = "weekday"
	OutdatedInactive OutdatedReason = "inactive"
)

func (r OutdatedReason) Valid() bool {
	switch r {
	case OutdatedBus, OutdatedTime, OutdatedPrice, OutdatedWeekday, OutdatedInactive:
		return true
	}
	return false
}
