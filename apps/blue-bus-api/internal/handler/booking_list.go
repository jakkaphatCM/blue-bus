package handler

import (
	"strconv"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

const (
	defaultBookingPerPage = 10
	maxBookingPerPage     = 50
	// maxBookingPage keeps (page-1)*perPage far from overflow.
	maxBookingPage = 1_000_000
)

func invalidValue(field string) apperror.FieldError {
	return apperror.FieldError{Field: field, Code: "INVALID_VALUE"}
}

// parseBookingList validates the list query, one field error per bad field.
// An empty page or perPage means the default.
func parseBookingList(tab, page, perPage string) (enums.BookingTab, int, int, []apperror.FieldError) {
	var errs []apperror.FieldError
	t := enums.BookingTab(tab)
	switch {
	case tab == "":
		errs = append(errs, apperror.Required("tab"))
	case !t.Valid():
		errs = append(errs, invalidValue("tab"))
	}
	pg, perr := parseIntIn(page, 1, 1, maxBookingPage)
	if perr {
		errs = append(errs, invalidValue("page"))
	}
	pp, perr := parseIntIn(perPage, defaultBookingPerPage, 1, maxBookingPerPage)
	if perr {
		errs = append(errs, invalidValue("perPage"))
	}
	if len(errs) > 0 {
		return "", 0, 0, errs
	}
	return t, pg, pp, nil
}

// parseIntIn parses s as an integer in [min, max]; empty is def.
func parseIntIn(s string, def, min, max int) (n int, bad bool) {
	if s == "" {
		return def, false
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < min || n > max {
		return 0, true
	}
	return n, false
}
