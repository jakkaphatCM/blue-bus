package usecase

import (
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestCatalogueRules(t *testing.T) {
	type res struct {
		r  enums.CatalogueBlockReason
		ok bool // blocked
	}
	cases := []struct {
		name string
		got  func() (enums.CatalogueBlockReason, bool)
		want res
	}{
		{"deactivate station, none", func() (enums.CatalogueBlockReason, bool) { return StationDeactivateBlock(0) }, res{"", false}},
		{"deactivate station, active routes", func() (enums.CatalogueBlockReason, bool) { return StationDeactivateBlock(2) }, res{enums.HasActiveRoutes, true}},
		{"delete station, none", func() (enums.CatalogueBlockReason, bool) { return StationDeleteBlock(0, 0) }, res{"", false}},
		{"delete station, routes", func() (enums.CatalogueBlockReason, bool) { return StationDeleteBlock(1, 0) }, res{enums.HasRoutes, true}},
		{"delete station, home staff", func() (enums.CatalogueBlockReason, bool) { return StationDeleteBlock(0, 1) }, res{enums.HomeStation, true}},
		{"delete station, routes and home staff", func() (enums.CatalogueBlockReason, bool) { return StationDeleteBlock(1, 1) }, res{enums.HasRoutes, true}},
		{"deactivate route, none", func() (enums.CatalogueBlockReason, bool) { return RouteDeactivateBlock(0, 0) }, res{"", false}},
		{"deactivate route, slots", func() (enums.CatalogueBlockReason, bool) { return RouteDeactivateBlock(1, 0) }, res{enums.HasActiveSchedules, true}},
		{"deactivate route, trips", func() (enums.CatalogueBlockReason, bool) { return RouteDeactivateBlock(0, 3) }, res{enums.HasUpcomingTrips, true}},
		{"deactivate route, slots and trips", func() (enums.CatalogueBlockReason, bool) { return RouteDeactivateBlock(1, 3) }, res{enums.HasActiveSchedules, true}},
		{"route history, none", func() (enums.CatalogueBlockReason, bool) { return RouteHistoryBlock(0, 0) }, res{"", false}},
		{"route history, trips", func() (enums.CatalogueBlockReason, bool) { return RouteHistoryBlock(1, 0) }, res{enums.HasTrips, true}},
		{"route history, schedules", func() (enums.CatalogueBlockReason, bool) { return RouteHistoryBlock(0, 1) }, res{enums.HasSchedules, true}},
		{"route history, both", func() (enums.CatalogueBlockReason, bool) { return RouteHistoryBlock(1, 1) }, res{enums.HasTrips, true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, blocked := c.got()
			if r != c.want.r || blocked != c.want.ok {
				t.Errorf("got (%q, %v), want (%q, %v)", r, blocked, c.want.r, c.want.ok)
			}
		})
	}
}

func TestBusLayoutBlock(t *testing.T) {
	if r, blocked := BusLayoutBlock(0); blocked || r != "" {
		t.Errorf("0 trips: got (%q, %v), want (\"\", false)", r, blocked)
	}
	if r, blocked := BusLayoutBlock(1); !blocked || r != enums.HasTrips {
		t.Errorf("1 trip: got (%q, %v), want (%q, true)", r, blocked, enums.HasTrips)
	}
}

func TestBusDeleteBlock(t *testing.T) {
	cases := []struct {
		name             string
		trips, schedules int
		want             enums.CatalogueBlockReason
		blocked          bool
	}{
		{"none", 0, 0, "", false},
		{"trips", 1, 0, enums.HasTrips, true},
		{"schedules", 0, 1, enums.HasSchedules, true},
		{"both", 2, 3, enums.HasTrips, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, blocked := BusDeleteBlock(c.trips, c.schedules)
			if r != c.want || blocked != c.blocked {
				t.Errorf("got (%q, %v), want (%q, %v)", r, blocked, c.want, c.blocked)
			}
		})
	}
}
