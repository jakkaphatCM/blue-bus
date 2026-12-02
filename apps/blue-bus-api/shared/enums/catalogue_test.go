package enums

import "testing"

func TestCatalogueEnums_Valid(t *testing.T) {
	for _, s := range []CatalogueStatus{CatalogueStatusActive, CatalogueStatusInactive} {
		if !s.Valid() {
			t.Fatalf("CatalogueStatus %q must be valid", s)
		}
	}
	for _, b := range []BusType{BusTypeStandard, BusTypeVIP} {
		if !b.Valid() {
			t.Fatalf("BusType %q must be valid", b)
		}
	}
	for _, l := range []LayoutTemplate{Layout22, Layout21} {
		if !l.Valid() {
			t.Fatalf("LayoutTemplate %q must be valid", l)
		}
	}
	for _, s := range []TripStatus{TripStatusScheduled, TripStatusDeparted, TripStatusCompleted, TripStatusCancelled} {
		if !s.Valid() {
			t.Fatalf("TripStatus %q must be valid", s)
		}
	}
}

func TestCatalogueEnums_Invalid(t *testing.T) {
	if CatalogueStatus("").Valid() || CatalogueStatus("deleted").Valid() {
		t.Fatal("unknown CatalogueStatus must be invalid")
	}
	if BusType("").Valid() || BusType("first_class").Valid() {
		t.Fatal("unknown BusType must be invalid")
	}
	if LayoutTemplate("").Valid() || LayoutTemplate("1-1").Valid() {
		t.Fatal("unknown LayoutTemplate must be invalid")
	}
	if TripStatus("").Valid() || TripStatus("late").Valid() {
		t.Fatal("unknown TripStatus must be invalid")
	}
}

func TestCatalogueEnums_Values(t *testing.T) {
	if Layout22 != "2-2" || Layout21 != "2-1" || BusTypeVIP != "vip" || TripStatusCancelled != "cancelled" {
		t.Fatal("enum wire values changed")
	}
}
