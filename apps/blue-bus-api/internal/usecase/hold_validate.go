package usecase

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
)

const (
	maxHoldLegs     = 2
	maxSeatsPerLeg  = 6
	legTripIDField  = "legs[%d].tripId"
	legSeatNosField = "legs[%d].seatNos"
)

var seatNoPattern = regexp.MustCompile(`^[1-9][0-9]?[A-D]$`)

// ValidateHoldRequest checks the shape of a hold request without touching the
// database. It reports at most one error per field and returns nil when the
// request is well formed. Field names use the request's leg index.
func ValidateHoldRequest(in CreateHoldInput) []apperror.FieldError {
	switch {
	case len(in.Legs) == 0:
		return []apperror.FieldError{apperror.Required("legs")}
	case len(in.Legs) > maxHoldLegs:
		return []apperror.FieldError{apperror.TooLong("legs", maxHoldLegs)}
	}

	var fields []apperror.FieldError
	seatsOK := make([]bool, len(in.Legs))
	for i, l := range in.Legs {
		if strings.TrimSpace(l.TripPublicID) == "" {
			fields = append(fields, apperror.Required(fmt.Sprintf(legTripIDField, i)))
		} else if i == 1 && l.TripPublicID == in.Legs[0].TripPublicID {
			fields = append(fields, apperror.InvalidReturnTrip(fmt.Sprintf(legTripIDField, i)))
		}

		if fe, bad := validateSeatNos(fmt.Sprintf(legSeatNosField, i), l.SeatNos); bad {
			fields = append(fields, fe)
			continue
		}
		seatsOK[i] = true
		if i == 1 && seatsOK[0] && len(l.SeatNos) != len(in.Legs[0].SeatNos) {
			fields = append(fields, apperror.SeatCountMismatch(fmt.Sprintf(legSeatNosField, i), len(in.Legs[0].SeatNos)))
		}
	}
	return fields
}

// validateSeatNos reports the first problem with one leg's seat list.
func validateSeatNos(field string, seatNos []string) (apperror.FieldError, bool) {
	switch {
	case len(seatNos) == 0:
		return apperror.Required(field), true
	case len(seatNos) > maxSeatsPerLeg:
		return apperror.TooLong(field, maxSeatsPerLeg), true
	}
	seen := make(map[string]bool, len(seatNos))
	for _, s := range seatNos {
		if !seatNoPattern.MatchString(s) || seen[s] {
			return apperror.InvalidValue(field), true
		}
		seen[s] = true
	}
	return apperror.FieldError{}, false
}
