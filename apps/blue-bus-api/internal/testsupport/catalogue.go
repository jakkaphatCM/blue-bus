//go:build integration

package testsupport

import (
	"fmt"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/timetable"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// Catalogue is a ready-made catalogue: active stations A and B, routes A->B
// and B->A, and four buses (three 2-2 x 10 rows, one 2-1 x 8 rows).
type Catalogue struct {
	DB       *repo.DB
	StationA *models.Station
	StationB *models.Station
	RouteAB  *models.Route
	RouteBA  *models.Route
	Buses    []*models.Bus

	nextBus int
}

// NewCatalogue creates the catalogue in db. It fails the test on any error.
func NewCatalogue(t *testing.T, db *repo.DB) *Catalogue {
	t.Helper()
	ctx := t.Context()
	c := &Catalogue{DB: db}

	stations := repository.NewStationRepository(db)
	for _, s := range []**models.Station{&c.StationA, &c.StationB} {
		name := "A"
		if s == &c.StationB {
			name = "B"
		}
		*s = &models.Station{
			PublicID: id.New(), NameTH: name, Province: "Chonburi", Address: "1 Main Road",
			Status: enums.CatalogueStatusActive,
		}
		if err := stations.Create(ctx, *s); err != nil {
			t.Fatalf("create station %s: %v", name, err)
		}
	}

	routes := repository.NewRouteRepository(db)
	mk := func(from, to *models.Station) *models.Route {
		r := &models.Route{
			PublicID: id.New(), OriginStationID: from.ID, DestinationStationID: to.ID,
			Status: enums.CatalogueStatusActive,
		}
		if err := routes.Create(ctx, r); err != nil {
			t.Fatalf("create route: %v", err)
		}
		return r
	}
	c.RouteAB = mk(c.StationA, c.StationB)
	c.RouteBA = mk(c.StationB, c.StationA)

	buses := repository.NewBusRepository(db)
	specs := []struct {
		layout enums.LayoutTemplate
		rows   int
	}{{enums.Layout22, 10}, {enums.Layout22, 10}, {enums.Layout22, 10}, {enums.Layout21, 8}}
	for i, sp := range specs {
		seats, err := seatlayout.Generate(sp.layout, sp.rows)
		if err != nil {
			t.Fatalf("generate seats: %v", err)
		}
		b := &models.Bus{
			PublicID: id.New(), PlateNumber: fmt.Sprintf("10-300%d", i+1), BusType: enums.BusTypeStandard,
			LayoutTemplate: sp.layout, RowCount: sp.rows, Status: enums.CatalogueStatusActive,
		}
		if err := buses.CreateWithSeats(ctx, b, seats); err != nil {
			t.Fatalf("create bus: %v", err)
		}
		c.Buses = append(c.Buses, b)
	}
	return c
}

// Trip creates a scheduled, bookable trip on route using the next unused bus
// (arrival dep+2h, price 650.00). opts may adjust the trip before it is
// inserted. It fails the test when the buses run out.
func (c *Catalogue) Trip(t *testing.T, route *models.Route, dep time.Time, opts ...func(*models.Trip)) *models.Trip {
	t.Helper()
	trip := &models.Trip{
		PublicID:    id.New(),
		RouteID:     route.ID,
		DepartureAt: dep,
		ArrivalAt:   dep.Add(2 * time.Hour),
		Price:       decimal.RequireFromString("650.00"),
		Status:      enums.TripStatusScheduled,
		BookingOpen: true,
	}
	for _, o := range opts {
		o(trip)
	}
	// Without an explicit BusID (an option may set one, e.g. many back-to-back
	// trips of one bus) the trip takes the next unused bus.
	if trip.BusID == 0 {
		if c.nextBus >= len(c.Buses) {
			t.Fatalf("catalogue has only %d buses", len(c.Buses))
		}
		trip.BusID = c.Buses[c.nextBus].ID
		c.nextBus++
	}
	if err := repository.NewTripRepository(c.DB).Create(t.Context(), trip); err != nil {
		t.Fatalf("create trip: %v", err)
	}
	return trip
}

// Schedule creates a timetable slot. dep is "HH:MM" Bangkok wall-clock time
// and isoDays the ISO weekdays (1 = Monday ... 7 = Sunday). It does not
// generate trips.
func (c *Catalogue) Schedule(t *testing.T, route *models.Route, bus *models.Bus, dep string, durationMin int,
	isoDays []int, price string, active bool) *models.TripSchedule {
	t.Helper()
	w, err := timetable.FromISO(isoDays)
	if err != nil {
		t.Fatalf("weekdays: %v", err)
	}
	s := &models.TripSchedule{
		PublicID: id.New(), RouteID: route.ID, BusID: bus.ID, DepartureTime: dep + ":00",
		DurationMinutes: durationMin, Weekdays: int16(w), Price: decimal.RequireFromString(price), Active: active,
	}
	if err := repository.NewTripScheduleRepository(c.DB).Create(t.Context(), s); err != nil {
		t.Fatalf("create schedule: %v", err)
	}
	return s
}
