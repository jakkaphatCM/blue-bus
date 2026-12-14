//go:build integration

package repository_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func createBus(t *testing.T, buses repository.BusRepository, plate string, typ enums.BusType, status enums.CatalogueStatus) *models.Bus {
	t.Helper()
	b := newBus(plate)
	b.BusType, b.Status = typ, status
	seats, err := seatlayout.Generate(b.LayoutTemplate, b.RowCount)
	if err != nil {
		t.Fatal(err)
	}
	if err := buses.CreateWithSeats(t.Context(), b, seats); err != nil {
		t.Fatalf("create bus %s: %v", plate, err)
	}
	return b
}

func TestBusListAdmin_FiltersAndCounts(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	buses := repository.NewBusRepository(db)
	now := time.Date(2030, 1, 10, 3, 0, 0, 0, time.UTC)

	vip1 := createBus(t, buses, "11-1001", enums.BusTypeVIP, enums.CatalogueStatusActive)
	vip2 := createBus(t, buses, "11-1002", enums.BusTypeVIP, enums.CatalogueStatusActive)
	std := createBus(t, buses, "22-2001", enums.BusTypeStandard, enums.CatalogueStatusInactive)

	vip := enums.BusTypeVIP
	rows, counts, err := buses.ListAdmin(ctx, repository.BusListQuery{Q: "11-", Type: &vip}, now)
	if err != nil {
		t.Fatalf("ListAdmin: %v", err)
	}
	if len(rows) != 2 || rows[0].ID != vip1.ID || rows[1].ID != vip2.ID {
		t.Fatalf("rows = %+v, want vip1, vip2", rows)
	}
	if counts != (repository.StatusCounts{Active: 2}) {
		t.Errorf("counts = %+v, want {2 0}", counts)
	}
	// Status filters rows but not counts.
	inactive := enums.CatalogueStatusInactive
	rows, counts, err = buses.ListAdmin(ctx, repository.BusListQuery{Status: &inactive}, now)
	if err != nil || len(rows) != 1 || rows[0].ID != std.ID {
		t.Fatalf("inactive rows = %+v, err %v", rows, err)
	}
	if counts.Inactive != 1 || counts.Active < 2 {
		t.Errorf("counts = %+v, want inactive 1 and active >= 2", counts)
	}

	cat.Schedule(t, cat.RouteAB, vip1, "08:00", 120, []int{1}, "650.00", true)
	cat.Schedule(t, cat.RouteAB, vip1, "09:00", 120, []int{1}, "650.00", false)
	day := 24 * time.Hour
	cat.Trip(t, cat.RouteAB, now.Add(day), func(tr *models.Trip) { tr.BusID = vip1.ID })
	cat.Trip(t, cat.RouteAB, now.Add(2*day), func(tr *models.Trip) {
		tr.BusID = vip1.ID
		tr.Status = enums.TripStatusCancelled
	})
	rows, _, err = buses.ListAdmin(ctx, repository.BusListQuery{Q: "11-1001"}, now)
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows = %+v, err %v", rows, err)
	}
	if rows[0].ActiveScheduleCount != 1 || rows[0].UpcomingTripCount != 1 {
		t.Errorf("counts = %d slots, %d trips, want 1 and 1", rows[0].ActiveScheduleCount, rows[0].UpcomingTripCount)
	}

	if rows, _, _ = buses.ListAdmin(ctx, repository.BusListQuery{Q: "%"}, now); len(rows) != 0 {
		t.Errorf("q=%% = %d rows, want 0", len(rows))
	}
	if rows, _, _ = buses.ListAdmin(ctx, repository.BusListQuery{Q: "11_1"}, now); len(rows) != 0 {
		t.Errorf("q=11_1 = %d rows, want 0 (underscore is literal)", len(rows))
	}
}

func TestBusUsage_SplitsMovableTrips(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	buses := repository.NewBusRepository(db)
	user := newUser(t, db, "u@example.com")
	now := time.Date(2030, 1, 10, 3, 0, 0, 0, time.UTC)
	bus := cat.Buses[0]
	day := 24 * time.Hour

	cat.Schedule(t, cat.RouteAB, bus, "18:00", 120, []int{1}, "650.00", true)
	cat.Schedule(t, cat.RouteAB, bus, "06:30", 120, []int{2}, "650.00", true)
	cat.Schedule(t, cat.RouteAB, bus, "07:00", 120, []int{3}, "650.00", false)
	withBooking := cat.Trip(t, cat.RouteAB, now.Add(day), func(tr *models.Trip) { tr.BusID = bus.ID })
	cat.Trip(t, cat.RouteAB, now.Add(2*day), func(tr *models.Trip) { tr.BusID = bus.ID })
	cat.Trip(t, cat.RouteAB, now.Add(-3*day), func(tr *models.Trip) {
		tr.BusID = bus.ID
		tr.Status = enums.TripStatusCancelled
	})
	bookOnTrip(t, db, user.ID, "AAAAAA", enums.BookingStatusConfirmed, now.Add(time.Hour), withBooking)

	u, err := buses.Usage(ctx, bus.ID, now)
	if err != nil {
		t.Fatalf("Usage: %v", err)
	}
	if len(u.UpcomingTrips) != 2 || u.UpcomingTrips[0].PublicID != withBooking.PublicID {
		t.Fatalf("upcoming = %+v", u.UpcomingTrips)
	}
	if u.UpcomingTrips[0].BookingRows != 1 || u.UpcomingTrips[0].Booked != 1 ||
		u.UpcomingTrips[1].BookingRows != 0 || u.UpcomingTrips[1].Booked != 0 {
		t.Errorf("booking rows/booked = %+v", u.UpcomingTrips)
	}
	if len(u.ActiveSchedules) != 2 || u.ActiveSchedules[0].DepartureTime != "06:30" || u.ActiveSchedules[1].DepartureTime != "18:00" {
		t.Fatalf("slots = %+v", u.ActiveSchedules)
	}
	// Both lists carry full station refs (public ID, names, province, address).
	for name, ends := range map[string]repository.RouteEndsRow{
		"trip": u.UpcomingTrips[0].RouteEndsRow, "slot": u.ActiveSchedules[0].RouteEndsRow,
	} {
		if ends.OriginPublicID != cat.StationA.PublicID || ends.OriginNameTH != "A" || ends.OriginProvince != "Chonburi" ||
			ends.OriginAddress != "1 Main Road" || ends.DestinationPublicID != cat.StationB.PublicID ||
			ends.DestinationNameTH != "B" || ends.DestinationProvince != "Chonburi" || ends.DestinationAddress != "1 Main Road" {
			t.Errorf("%s stations = %+v", name, ends)
		}
	}
	if u.UpcomingTrips[0].TripID != withBooking.ID || u.UpcomingTrips[0].Status != enums.TripStatusScheduled {
		t.Errorf("trip id/status = %+v", u.UpcomingTrips[0])
	}
	if u.AllTrips != 3 || u.AllSchedules != 3 {
		t.Errorf("totals = %d trips, %d slots, want 3 and 3", u.AllTrips, u.AllSchedules)
	}
}

func TestReplaceSeats_ShrinkLeavesOnlyNewSeats(t *testing.T) {
	db, ctx := setup(t)
	buses := repository.NewBusRepository(db)
	b := createBus(t, buses, "11-3001", enums.BusTypeStandard, enums.CatalogueStatusActive)
	if b.Capacity != 40 {
		t.Fatalf("setup capacity = %d", b.Capacity)
	}
	seats, err := seatlayout.Generate(enums.Layout21, 3)
	if err != nil {
		t.Fatal(err)
	}
	b.LayoutTemplate, b.RowCount = enums.Layout21, 3
	if err := buses.ReplaceSeats(ctx, b, seats); err != nil {
		t.Fatalf("ReplaceSeats: %v", err)
	}
	got, err := buses.Seats(ctx, b.ID)
	if err != nil || len(got) != 9 {
		t.Fatalf("seats = %d, err %v, want 9", len(got), err)
	}
	if got[0].SeatNo != "1A" || got[8].SeatNo != "3C" {
		t.Errorf("seat range = %s..%s", got[0].SeatNo, got[8].SeatNo)
	}
	var row struct {
		Capacity       int
		LayoutTemplate string
		RowCount       int
	}
	if err := db.Raw("SELECT capacity, layout_template, row_count FROM buses WHERE id = ?", b.ID).Scan(&row).Error; err != nil {
		t.Fatal(err)
	}
	if row.Capacity != 9 || row.LayoutTemplate != "2-1" || row.RowCount != 3 || b.Capacity != 9 {
		t.Errorf("bus row = %+v, in-memory capacity %d", row, b.Capacity)
	}
	if err := buses.ReplaceSeats(ctx, b, nil); !errors.Is(err, repository.ErrNoSeats) {
		t.Errorf("empty seats err = %v, want ErrNoSeats", err)
	}
}

func TestReplaceSeats_ReferencedSeatsReturnErrReferenced(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	buses := repository.NewBusRepository(db)
	bus := cat.Buses[0]
	cat.Trip(t, cat.RouteAB, time.Now().Add(48*time.Hour), func(tr *models.Trip) { tr.BusID = bus.ID })
	before, _ := buses.Seats(ctx, bus.ID)

	seats, _ := seatlayout.Generate(enums.Layout21, 3)
	b := *bus
	b.LayoutTemplate, b.RowCount = enums.Layout21, 3
	if err := buses.ReplaceSeats(ctx, &b, seats); !errors.Is(err, repository.ErrReferenced) {
		t.Fatalf("err = %v, want ErrReferenced", err)
	}
	after, _ := buses.Seats(ctx, bus.ID)
	if len(after) != len(before) || len(after) != 40 {
		t.Errorf("seats before %d after %d, want 40 unchanged", len(before), len(after))
	}
}

func TestBusDelete_Referenced(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	buses := repository.NewBusRepository(db)
	cat.Schedule(t, cat.RouteAB, cat.Buses[0], "08:00", 120, []int{1}, "650.00", false)
	if err := buses.Delete(ctx, cat.Buses[0].ID); !errors.Is(err, repository.ErrReferenced) {
		t.Fatalf("err = %v, want ErrReferenced", err)
	}
	if err := buses.Delete(ctx, cat.Buses[1].ID); err != nil {
		t.Fatalf("delete free bus: %v", err)
	}
	if err := buses.Delete(ctx, cat.Buses[1].ID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("second delete err = %v, want ErrNotFound", err)
	}
}

func TestBusUpdateInfoAndSetStatus(t *testing.T) {
	db, ctx := setup(t)
	buses := repository.NewBusRepository(db)
	a := createBus(t, buses, "11-4001", enums.BusTypeStandard, enums.CatalogueStatusActive)
	b := createBus(t, buses, "11-4002", enums.BusTypeStandard, enums.CatalogueStatusActive)
	a.PlateNumber = b.PlateNumber
	if err := buses.UpdateInfo(ctx, a); !errors.Is(err, repository.ErrPlateTaken) {
		t.Fatalf("err = %v, want ErrPlateTaken", err)
	}
	a.PlateNumber, a.BusType = "11-4003", enums.BusTypeVIP
	if err := buses.UpdateInfo(ctx, a); err != nil {
		t.Fatalf("UpdateInfo: %v", err)
	}
	got, _ := buses.FindByID(ctx, a.ID)
	if got.PlateNumber != "11-4003" || got.BusType != enums.BusTypeVIP {
		t.Errorf("got %+v", got)
	}
	if err := buses.SetStatus(ctx, a.ID, enums.CatalogueStatusInactive); err != nil {
		t.Fatalf("SetStatus: %v", err)
	}
	if got, _ = buses.FindByID(ctx, a.ID); got.Status != enums.CatalogueStatusInactive {
		t.Errorf("status = %s", got.Status)
	}
}
