package usecase

import (
	"regexp"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/timetable"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
)

var (
	clockPattern = regexp.MustCompile(`^[0-9]{2}:[0-9]{2}$`)
	// pricePattern fits numeric(10,2): at most 8 integer digits and 2
	// decimals, no sign.
	pricePattern = regexp.MustCompile(`^[0-9]{1,8}(\.[0-9]{1,2})?$`)
)

// scheduleSpec is a validated ScheduleInput.
type scheduleSpec struct {
	slot   timetable.Slot
	price  decimal.Decimal
	active bool
}

// parsePrice reads a THB amount: a decimal string, > 0, at most 2 decimals,
// fitting numeric(10,2).
func parsePrice(s string) (decimal.Decimal, bool) {
	if !pricePattern.MatchString(s) {
		return decimal.Decimal{}, false
	}
	d, err := decimal.NewFromString(s)
	if err != nil || !d.IsPositive() {
		return decimal.Decimal{}, false
	}
	return d, true
}

// validateSlotFields checks the three fields that define a weekly slot's
// shape. A slot save and a bus slot probe both use it, so they cannot drift.
func validateSlotFields(departureTime string, durationMinutes int, weekdays []int) (timetable.Slot, []apperror.FieldError) {
	var slot timetable.Slot
	var fields []apperror.FieldError
	switch {
	case departureTime == "":
		fields = append(fields, apperror.Required("departureTime"))
	case !clockPattern.MatchString(departureTime):
		fields = append(fields, apperror.InvalidValue("departureTime"))
	default:
		m, err := timetable.ParseClock(departureTime)
		if err != nil {
			fields = append(fields, apperror.InvalidValue("departureTime"))
		}
		slot.DepartureMinute = m
	}
	if durationMinutes < 1 || durationMinutes > 1439 {
		fields = append(fields, apperror.InvalidValue("durationMinutes"))
	}
	slot.DurationMinutes = durationMinutes
	if len(weekdays) == 0 {
		fields = append(fields, apperror.Required("weekdays"))
	} else if w, err := timetable.FromISO(weekdays); err != nil {
		fields = append(fields, apperror.InvalidValue("weekdays"))
	} else {
		slot.Weekdays = w
	}
	return slot, fields
}

// validateScheduleInput checks every field and reports all problems at once.
// slotRouteID is "" for a create (routeId required) and the slot's route
// public ID for an update (routeId optional but must match).
func validateScheduleInput(in ScheduleInput, slotRouteID string) (scheduleSpec, error) {
	var out scheduleSpec
	var fields []apperror.FieldError

	switch {
	case slotRouteID == "" && in.RouteID == "":
		fields = append(fields, apperror.Required("routeId"))
	case slotRouteID != "" && in.RouteID != "" && in.RouteID != slotRouteID:
		fields = append(fields, apperror.InvalidValue("routeId"))
	}

	slot, slotFields := validateSlotFields(in.DepartureTime, in.DurationMinutes, in.Weekdays)
	out.slot = slot
	fields = append(fields, slotFields...)

	if in.BusID == "" {
		fields = append(fields, apperror.Required("busId"))
	}

	if in.Price == "" {
		fields = append(fields, apperror.Required("price"))
	} else if p, ok := parsePrice(in.Price); !ok {
		fields = append(fields, apperror.InvalidValue("price"))
	} else {
		out.price = p
	}

	if in.Active == nil {
		fields = append(fields, apperror.Required("active"))
	} else {
		out.active = *in.Active
	}

	if len(fields) > 0 {
		return scheduleSpec{}, apperror.Validation(fields...)
	}
	return out, nil
}
