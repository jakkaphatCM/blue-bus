package seatlayout

import (
	"errors"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestGenerate_22_TenRows(t *testing.T) {
	seats, err := Generate(enums.Layout22, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(seats) != 40 {
		t.Fatalf("len = %d, want 40", len(seats))
	}
	if seats[0] != (Seat{SeatNo: "1A", Row: 1, Col: 0}) {
		t.Fatalf("seats[0] = %+v", seats[0])
	}
	if seats[3].SeatNo != "1D" || seats[4].SeatNo != "2A" {
		t.Fatalf("seats[3]=%s seats[4]=%s", seats[3].SeatNo, seats[4].SeatNo)
	}
	if seats[39] != (Seat{SeatNo: "10D", Row: 10, Col: 3}) {
		t.Fatalf("last = %+v", seats[39])
	}
}

func TestGenerate_21_EightRows(t *testing.T) {
	seats, err := Generate(enums.Layout21, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(seats) != 24 {
		t.Fatalf("len = %d, want 24", len(seats))
	}
	if seats[2].SeatNo != "1C" {
		t.Fatalf("seats[2] = %s", seats[2].SeatNo)
	}
	if seats[23] != (Seat{SeatNo: "8C", Row: 8, Col: 2}) {
		t.Fatalf("last = %+v", seats[23])
	}
}

func TestGenerate_RowsOutOfRange(t *testing.T) {
	for _, rows := range []int{0, 16} {
		if _, err := Generate(enums.Layout22, rows); !errors.Is(err, ErrRowsOutOfRange) {
			t.Fatalf("rows %d: err = %v", rows, err)
		}
	}
	for _, rows := range []int{1, 15} {
		if _, err := Generate(enums.Layout22, rows); err != nil {
			t.Fatalf("rows %d: %v", rows, err)
		}
	}
}

func TestGenerate_UnknownTemplate(t *testing.T) {
	for _, code := range []enums.LayoutTemplate{"1-1", ""} {
		if _, err := Generate(code, 5); !errors.Is(err, ErrUnknownTemplate) {
			t.Fatalf("code %q: err = %v", code, err)
		}
	}
}

func TestTemplate_Aisle(t *testing.T) {
	tpl, ok := Lookup(enums.Layout22)
	if !ok || tpl.Left != 2 || tpl.Right != 2 || tpl.SeatsPerRow() != 4 {
		t.Fatalf("2-2 = %+v ok=%v", tpl, ok)
	}
	tpl, ok = Lookup(enums.Layout21)
	if !ok || tpl.Left != 2 || tpl.Right != 1 || tpl.SeatsPerRow() != 3 {
		t.Fatalf("2-1 = %+v ok=%v", tpl, ok)
	}
	if _, ok := Lookup("1-1"); ok {
		t.Fatal("1-1 must not resolve")
	}
}
