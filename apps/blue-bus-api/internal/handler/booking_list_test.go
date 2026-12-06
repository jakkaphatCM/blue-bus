package handler

import (
	"reflect"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestParseBookingList(t *testing.T) {
	fe := func(field, code string) apperror.FieldError { return apperror.FieldError{Field: field, Code: code} }
	tests := []struct {
		name               string
		tab, page, perPage string
		wantTab            enums.BookingTab
		wantPage, wantPer  int
		wantErrs           []apperror.FieldError
	}{
		{"defaults", "upcoming", "", "", enums.BookingTabUpcoming, 1, 10, nil},
		{"explicit", "history", "2", "50", enums.BookingTabHistory, 2, 50, nil},
		{"tab missing", "", "", "", "", 1, 10, []apperror.FieldError{fe("tab", "REQUIRED")}},
		{"tab invalid", "all", "", "", "", 1, 10, []apperror.FieldError{fe("tab", "INVALID_VALUE")}},
		{"page zero", "upcoming", "0", "", "", 0, 0, []apperror.FieldError{fe("page", "INVALID_VALUE")}},
		{"page text", "upcoming", "x", "", "", 0, 0, []apperror.FieldError{fe("page", "INVALID_VALUE")}},
		{"perPage over", "upcoming", "", "51", "", 0, 0, []apperror.FieldError{fe("perPage", "INVALID_VALUE")}},
		{"perPage zero", "upcoming", "", "0", "", 0, 0, []apperror.FieldError{fe("perPage", "INVALID_VALUE")}},
		{"page max", "upcoming", "1000000", "", enums.BookingTabUpcoming, 1000000, 10, nil},
		{"page over max", "upcoming", "1000001", "", "", 0, 0, []apperror.FieldError{fe("page", "INVALID_VALUE")}},
		{"page overflow", "upcoming", "9223372036854775807", "10", "", 0, 0, []apperror.FieldError{fe("page", "INVALID_VALUE")}},
		{"all bad", "all", "-1", "99", "", 0, 0, []apperror.FieldError{fe("tab", "INVALID_VALUE"), fe("page", "INVALID_VALUE"), fe("perPage", "INVALID_VALUE")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tab, page, per, errs := parseBookingList(tt.tab, tt.page, tt.perPage)
			if !reflect.DeepEqual(errs, tt.wantErrs) {
				t.Fatalf("errs = %v, want %v", errs, tt.wantErrs)
			}
			if len(errs) == 0 && (tab != tt.wantTab || page != tt.wantPage || per != tt.wantPer) {
				t.Errorf("got %q %d %d, want %q %d %d", tab, page, per, tt.wantTab, tt.wantPage, tt.wantPer)
			}
		})
	}
}
