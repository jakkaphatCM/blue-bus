package usecase

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
)

// tripFields is a validated trip body, shared by CreateTrip and EditTrip.
type tripFields struct {
	DepartureAt, ArrivalAt time.Time
	Price                  decimal.Decimal
}

// parseTripFields validates the raw trip body the way ATR-01 does: every
// field is required, the times are RFC 3339 with the departure after now and
// the arrival after the departure, and the price is a positive amount. Any
// problem is VALIDATION_FAILED listing every bad field.
func parseTripFields(routeID, busID, departureAt, arrivalAt, price string, now time.Time) (tripFields, error) {
	var fields []apperror.FieldError
	if routeID == "" {
		fields = append(fields, apperror.Required("routeId"))
	}
	if busID == "" {
		fields = append(fields, apperror.Required("busId"))
	}
	dep, arr, timeFields := parseTripTimes(departureAt, arrivalAt, now)
	fields = append(fields, timeFields...)
	p, okPrice := parsePrice(price)
	switch {
	case price == "":
		fields = append(fields, apperror.Required("price"))
	case !okPrice:
		fields = append(fields, apperror.InvalidValue("price"))
	}
	if len(fields) > 0 {
		return tripFields{}, apperror.Validation(fields...)
	}
	return tripFields{DepartureAt: dep, ArrivalAt: arr, Price: p}, nil
}

// parseTripTimes parses the RFC 3339 departure and arrival of a trip body.
// Both are required; the departure must be after now and the arrival after
// the departure.
func parseTripTimes(departureAt, arrivalAt string, now time.Time) (dep, arr time.Time, fields []apperror.FieldError) {
	var okDep, okArr bool
	for _, f := range []struct {
		name string
		raw  string
		to   *time.Time
		ok   *bool
	}{{"departureAt", departureAt, &dep, &okDep}, {"arrivalAt", arrivalAt, &arr, &okArr}} {
		switch t, err := time.Parse(time.RFC3339, f.raw); {
		case f.raw == "":
			fields = append(fields, apperror.Required(f.name))
		case err != nil:
			fields = append(fields, apperror.InvalidValue(f.name))
		default:
			*f.to, *f.ok = t, true
		}
	}
	if okDep && !dep.After(now) {
		fields = append(fields, apperror.DateInPast("departureAt"))
	}
	if okDep && okArr && !arr.After(dep) {
		fields = append(fields, apperror.InvalidValue("arrivalAt"))
	}
	return dep, arr, fields
}
