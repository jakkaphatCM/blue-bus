package usecase

import (
	"reflect"
	"testing"
)

func TestValidateHoldRequest(t *testing.T) {
	leg := func(trip string, seats ...string) HoldLegInput {
		return HoldLegInput{TripPublicID: trip, SeatNos: seats}
	}
	type fe struct {
		field, code string
		params      map[string]any
	}
	tests := []struct {
		name string
		legs []HoldLegInput
		want []fe
	}{
		{"valid one leg", []HoldLegInput{leg("t1", "1A", "15D")}, nil},
		{"valid round trip", []HoldLegInput{leg("t1", "1A", "1B"), leg("t2", "9C", "9D")}, nil},
		{"no legs", nil, []fe{{"legs", "REQUIRED", nil}}},
		{"three legs", []HoldLegInput{leg("t1", "1A"), leg("t2", "1A"), leg("t3", "1A")},
			[]fe{{"legs", "TOO_LONG", map[string]any{"max": 2}}}},
		{"blank trip id", []HoldLegInput{leg(" ", "1A")}, []fe{{"legs[0].tripId", "REQUIRED", nil}}},
		{"no seats", []HoldLegInput{leg("t1")}, []fe{{"legs[0].seatNos", "REQUIRED", nil}}},
		{"seven seats", []HoldLegInput{leg("t1", "1A", "1B", "1C", "1D", "2A", "2B", "2C")},
			[]fe{{"legs[0].seatNos", "TOO_LONG", map[string]any{"max": 6}}}},
		{"lowercase seat", []HoldLegInput{leg("t1", "1a")}, []fe{{"legs[0].seatNos", "INVALID_VALUE", nil}}},
		{"row zero", []HoldLegInput{leg("t1", "0A")}, []fe{{"legs[0].seatNos", "INVALID_VALUE", nil}}},
		{"column E", []HoldLegInput{leg("t1", "1E")}, []fe{{"legs[0].seatNos", "INVALID_VALUE", nil}}},
		{"three-digit row", []HoldLegInput{leg("t1", "100A")}, []fe{{"legs[0].seatNos", "INVALID_VALUE", nil}}},
		{"padded seat", []HoldLegInput{leg("t1", " 1A")}, []fe{{"legs[0].seatNos", "INVALID_VALUE", nil}}},
		{"duplicate seat", []HoldLegInput{leg("t1", "1A", "1A")}, []fe{{"legs[0].seatNos", "INVALID_VALUE", nil}}},
		{"count mismatch", []HoldLegInput{leg("t1", "1A", "1B"), leg("t2", "1A")},
			[]fe{{"legs[1].seatNos", "SEAT_COUNT_MISMATCH", map[string]any{"expected": 2}}}},
		{"same trip twice", []HoldLegInput{leg("t1", "1A"), leg("t1", "2A")},
			[]fe{{"legs[1].tripId", "INVALID_RETURN_TRIP", nil}}},
		{"errors on both legs", []HoldLegInput{leg("", "1A"), leg("t2", "zz")},
			[]fe{{"legs[0].tripId", "REQUIRED", nil}, {"legs[1].seatNos", "INVALID_VALUE", nil}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateHoldRequest(CreateHoldInput{UserID: 1, Legs: tt.legs})
			if len(got) != len(tt.want) {
				t.Fatalf("fields = %+v, want %+v", got, tt.want)
			}
			for i, w := range tt.want {
				g := got[i]
				if g.Field != w.field || g.Code != w.code {
					t.Errorf("field %d = %s:%s, want %s:%s", i, g.Field, g.Code, w.field, w.code)
				}
				if w.params != nil && !reflect.DeepEqual(g.Params, w.params) {
					t.Errorf("field %d params = %v, want %v", i, g.Params, w.params)
				}
			}
		})
	}
}
