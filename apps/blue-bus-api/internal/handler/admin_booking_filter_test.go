package handler

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

func TestParseAdminBookingFilter(t *testing.T) {
	fe := func(field, code string) apperror.FieldError { return apperror.FieldError{Field: field, Code: code} }
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, clock.Bangkok) }
	tests := []struct {
		name       string
		query      map[string]string
		withStatus bool
		wantFrom   *time.Time
		wantTo     *time.Time
		wantStatus bool
		wantErrs   []apperror.FieldError
	}{
		{"range, to exclusive", map[string]string{"from": "2026-12-11", "to": "2026-12-17"}, false, ptr(day(11)), ptr(day(18)), false, nil},
		{"from after to", map[string]string{"from": "2026-12-17", "to": "2026-12-11"}, false, nil, nil, false, []apperror.FieldError{fe("to", "INVALID_VALUE")}},
		{"bad month", map[string]string{"from": "2026-13-01"}, false, nil, nil, false, []apperror.FieldError{fe("from", "INVALID_VALUE")}},
		{"q too long", map[string]string{"q": strings.Repeat("ก", 101)}, false, nil, nil, false, []apperror.FieldError{fe("q", "TOO_LONG")}},
		{"status ignored without withStatus", map[string]string{"status": "bogus"}, false, nil, nil, false, nil},
		{"status valid ignored without withStatus", map[string]string{"status": "confirmed"}, false, nil, nil, false, nil},
		{"status bad with withStatus", map[string]string{"status": "bogus"}, true, nil, nil, false, []apperror.FieldError{fe("status", "INVALID_VALUE")}},
		{"status valid with withStatus", map[string]string{"status": "confirmed"}, true, nil, nil, true, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, errs := parseAdminBookingFilter(func(k string) string { return tt.query[k] }, tt.withStatus)
			if len(errs) != len(tt.wantErrs) || (len(errs) > 0 && !reflect.DeepEqual(codes(errs), codes(tt.wantErrs))) {
				t.Fatalf("errs = %v, want %v", errs, tt.wantErrs)
			}
			if len(errs) > 0 {
				return
			}
			if !timeEq(f.From, tt.wantFrom) || !timeEq(f.To, tt.wantTo) {
				t.Errorf("from/to = %v/%v, want %v/%v", f.From, f.To, tt.wantFrom, tt.wantTo)
			}
			if (f.Status != nil) != tt.wantStatus {
				t.Errorf("status = %v, want set=%v", f.Status, tt.wantStatus)
			}
		})
	}
}

func ptr(t time.Time) *time.Time { return &t }

func timeEq(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}

func codes(errs []apperror.FieldError) []string {
	out := make([]string, len(errs))
	for i, e := range errs {
		out[i] = e.Field + ":" + e.Code
	}
	return out
}
