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

	switch {
	case in.DepartureTime == "":
		fields = append(fields, apperror.Required("departureTime"))
	case !clockPattern.MatchString(in.DepartureTime):
		fields = append(fields, apperror.InvalidValue("departureTime"))
	default:
		m, err := timetable.ParseClock(in.DepartureTime)
		if err != nil {
			fields = append(fields, apperror.InvalidValue("departureTime"))
		}
		out.slot.DepartureMinute = m
	}

	if in.DurationMinutes < 1 || in.DurationMinutes > 1439 {
		fields = append(fields, apperror.InvalidValue("durationMinutes"))
	}
	out.slot.DurationMinutes = in.DurationMinutes

	if len(in.Weekdays) == 0 {
		fields = append(fields, apperror.Required("weekdays"))
	} else if w, err := timetable.FromISO(in.Weekdays); err != nil {
		fields = append(fields, apperror.InvalidValue("weekdays"))
	} else {
		out.slot.Weekdays = w
	}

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
