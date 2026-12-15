//go:build integration

package usecase

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// busEnv is the trip admin env (ttNow, Sunday 6 Dec 10:00 Bangkok) plus the
// catalogue admin usecase wired for buses, generating through the env's
// trip schedule usecase.
type busEnv struct {
	*taEnv
	buses repository.BusRepository
	bus   CatalogueAdminUsecase
}

func newBusEnv(t *testing.T) *busEnv {
	t.Helper()
	e := newTAEnv(t)
	buses := repository.NewBusRepository(e.db)
	return &busEnv{
		taEnv: e,
		buses: buses,
		bus: NewCatalogueAdminUsecase(CatalogueAdminDeps{
			Tx: e.db, Stations: repository.NewStationRepository(e.db), Routes: repository.NewRouteRepository(e.db),
			Buses: buses, Schedules: e.schedules, Trips: e.trips, Generator: e.uc,
			Images: repository.NewBusImageRepository(e.db), Deletions: repository.NewObjectDeletionRepository(e.db),
			Store: testsupport.NewFakeStore("http://img.test"),
			Clock: func() time.Time { return ttNow },
		}),
	}
}

// createBus creates a bus through the usecase and returns its model.
func (e *busEnv) createBus(t *testing.T, plate string, layout string, rows int) *models.Bus {
	t.Helper()
	d, err := e.bus.CreateBus(t.Context(), BusInput{Plate: plate, Type: "standard", Layout: layout, RowCount: rows})
	if err != nil {
		t.Fatalf("create bus %s: %v", plate, err)
	}
	return e.busModel(t, d.PublicID)
}

func (e *busEnv) busModel(t *testing.T, publicID string) *models.Bus {
	t.Helper()
	b, err := e.buses.FindByPublicID(t.Context(), publicID)
	if err != nil {
		t.Fatalf("find bus: %v", err)
	}
	return b
}

// tripOn creates a trip of bus on route A->B departing dep with status st.
func (e *busEnv) tripOn(t *testing.T, bus *models.Bus, dep time.Time, st enums.TripStatus) *models.Trip {
	t.Helper()
	return e.cat.Trip(t, e.cat.RouteAB, dep, func(tr *models.Trip) { tr.BusID, tr.Status = bus.ID, st })
}

// wantBusRefusal checks err is code with one CATALOGUE_BLOCKED field on "bus"
// naming reason.
func wantBusRefusal(t *testing.T, err error, code string, reason enums.CatalogueBlockReason) {
	t.Helper()
	ae := asAppError(t, err)
	if ae.Code != code || ae.Status != 409 || len(ae.Fields) != 1 {
		t.Fatalf("err = %v (%+v), want 409 %s", err, ae.Fields, code)
	}
	f := ae.Fields[0]
	if f.Field != "bus" || f.Code != "CATALOGUE_BLOCKED" || f.Params["reason"] != string(reason) {
		t.Fatalf("field = %+v, want bus CATALOGUE_BLOCKED %s", f, reason)
	}
}

func TestCreateBus_PlateNormalizedAndClashes(t *testing.T) {
	e := newBusEnv(t)
	ctx := t.Context()
	d, err := e.bus.CreateBus(ctx, BusInput{Plate: "  10-1001   กรุงเทพมหานคร ", Type: "standard", Layout: "2-1", RowCount: 8})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if d.Plate != "10-1001 กรุงเทพมหานคร" || d.Type != enums.BusTypeStandard || d.Layout != enums.Layout21 ||
		d.RowCount != 8 || d.Capacity != 24 || len(d.Seats) != 24 || d.Status != enums.CatalogueStatusActive {
		t.Fatalf("detail = %+v", d)
	}
	if d.Seats[0] != (BusSeatView{SeatNo: "1A", Row: 1, Col: 0}) {
		t.Errorf("first seat = %+v", d.Seats[0])
	}
	if !d.LayoutVerdict.Allowed || !d.Delete.Allowed {
		t.Errorf("verdicts = %+v / %+v", d.LayoutVerdict, d.Delete)
	}

	_, err = e.bus.CreateBus(ctx, BusInput{Plate: "10-1001 กรุงเทพมหานคร", Type: "vip", Layout: "2-2", RowCount: 10})
	ae := asAppError(t, err)
	if ae.Code != "BUS_PLATE_TAKEN" || ae.Status != 409 || len(ae.Fields) != 1 ||
		ae.Fields[0].Field != "plate" || ae.Fields[0].Code != "PLATE_TAKEN" {
		t.Fatalf("err = %v (%+v), want BUS_PLATE_TAKEN on plate", err, ae.Fields)
	}

	_, err = e.bus.CreateBus(ctx, BusInput{Plate: " ", Type: "bus", Layout: "2-1", RowCount: 0})
	if got := fieldCodes(t, err); !reflect.DeepEqual(got, []string{"plate:REQUIRED", "type:INVALID_VALUE", "rowCount:INVALID_VALUE"}) {
		t.Fatalf("fields = %v", got)
	}
}

func TestGetBus_Verdicts(t *testing.T) {
	e := newBusEnv(t)
	ctx := t.Context()
	bus := e.createBus(t, "20-0001", "2-2", 10)

	d, err := e.bus.GetBus(ctx, bus.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if !d.LayoutVerdict.Allowed || d.LayoutVerdict.Reason != nil || !d.Delete.Allowed || d.Delete.Reason != nil ||
		len(d.Seats) != 40 || len(d.ActiveSchedules) != 0 || len(d.UpcomingTrips) != 0 {
		t.Fatalf("unused bus = %+v", d)
	}

	e.cat.Schedule(t, e.cat.RouteAB, bus, "08:00", 120, everyDay, "650.00", true)
	d, err = e.bus.GetBus(ctx, bus.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if !d.LayoutVerdict.Allowed || d.Delete.Allowed || *d.Delete.Reason != enums.HasSchedules ||
		d.Delete.ScheduleCount != 1 || len(d.ActiveSchedules) != 1 {
		t.Fatalf("with a slot: layout %+v, delete %+v, slots %d", d.LayoutVerdict, d.Delete, len(d.ActiveSchedules))
	}
	a := StationRef{PublicID: e.cat.StationA.PublicID, NameTH: "A", Province: "Chonburi", Address: "1 Main Road"}
	b := StationRef{PublicID: e.cat.StationB.PublicID, NameTH: "B", Province: "Chonburi", Address: "1 Main Road"}
	if s := d.ActiveSchedules[0]; s.Origin != a || s.Destination != b || s.DepartureTime != "08:00" {
		t.Fatalf("slot = %+v, want station refs %+v -> %+v", s, a, b)
	}

	e.tripOn(t, bus, bangkok(1, 8, 0), enums.TripStatusCancelled)
	d, err = e.bus.GetBus(ctx, bus.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if d.LayoutVerdict.Allowed || *d.LayoutVerdict.Reason != enums.HasTrips || d.LayoutVerdict.TripCount != 1 ||
		d.Delete.Allowed || *d.Delete.Reason != enums.HasTrips || d.Delete.TripCount != 1 || len(d.UpcomingTrips) != 0 {
		t.Fatalf("with a cancelled trip: layout %+v, delete %+v, upcoming %d", d.LayoutVerdict, d.Delete, len(d.UpcomingTrips))
	}

	booked := e.tripOn(t, bus, bangkok(8, 12, 0), enums.TripStatusScheduled)
	free := e.tripOn(t, bus, bangkok(9, 12, 0), enums.TripStatusScheduled)
	e.book(t, *booked, enums.BookingStatusConfirmed, ttNow)
	d, err = e.bus.GetBus(ctx, bus.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.UpcomingTrips) != 2 || d.UpcomingTrips[0].PublicID != booked.PublicID || d.UpcomingTrips[0].Movable ||
		d.UpcomingTrips[0].Booked != 1 || d.UpcomingTrips[1].PublicID != free.PublicID || !d.UpcomingTrips[1].Movable {
		t.Fatalf("upcoming = %+v", d.UpcomingTrips)
	}
	if tr := d.UpcomingTrips[0]; tr.Origin != a || tr.Destination != b {
		t.Fatalf("trip stations = %+v -> %+v, want %+v -> %+v", tr.Origin, tr.Destination, a, b)
	}
	if d.Delete.TripCount != 3 || d.LayoutVerdict.TripCount != 3 {
		t.Errorf("counts: layout %+v, delete %+v", d.LayoutVerdict, d.Delete)
	}

	_, err = e.bus.GetBus(ctx, "01ARZ3NDEKTSV4RRFFQ69G5FAV")
	if ae := asAppError(t, err); ae.Code != "BUS_NOT_FOUND" {
		t.Fatalf("unknown bus: %v", err)
	}
}

// TestGetBus_MovableMatchesTripEdit pins movable to what trip edit accepts:
// a bus change on each listed trip succeeds exactly when the detail said
// movable. A live hold or a status other than scheduled refuses the move; a
// hold whose deadline equals now is not live.
func TestGetBus_MovableMatchesTripEdit(t *testing.T) {
	e := newBusEnv(t)
	ctx := t.Context()
	bus := e.createBus(t, "20-0020", "2-2", 10)
	other := e.createBus(t, "20-0021", "2-2", 10)

	free := e.tripOn(t, bus, bangkok(8, 12, 0), enums.TripStatusScheduled)
	held := e.tripOn(t, bus, bangkok(9, 12, 0), enums.TripStatusScheduled)
	e.holdSeat(t, *held, ttNow.Add(5*time.Minute))
	lapsed := e.tripOn(t, bus, bangkok(10, 12, 0), enums.TripStatusScheduled)
	e.holdSeat(t, *lapsed, ttNow)
	departed := e.tripOn(t, bus, bangkok(11, 12, 0), enums.TripStatusDeparted)

	d, err := e.bus.GetBus(ctx, bus.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{free.PublicID: true, held.PublicID: false, lapsed.PublicID: true, departed.PublicID: false}
	if len(d.UpcomingTrips) != len(want) {
		t.Fatalf("upcoming = %+v", d.UpcomingTrips)
	}
	for _, tr := range d.UpcomingTrips {
		if tr.Movable != want[tr.PublicID] {
			t.Errorf("trip %s movable = %v, want %v", tr.PublicID, tr.Movable, want[tr.PublicID])
		}
	}

	ops := e.tripOpsWith(e.trips)
	for _, trip := range []*models.Trip{free, held, lapsed, departed} {
		_, err := ops.EditTrip(ctx, trip.PublicID, EditTripInput{
			RouteID: e.cat.RouteAB.PublicID, BusID: other.PublicID,
			DepartureAt: rfc(trip.DepartureAt), ArrivalAt: rfc(trip.ArrivalAt), Price: trip.Price.StringFixed(2),
		})
		if (err == nil) != want[trip.PublicID] {
			t.Errorf("trip %s: move to another bus err = %v, movable said %v", trip.PublicID, err, want[trip.PublicID])
		}
	}
}

func TestUpdateBus_LayoutChangeRegeneratesSeats(t *testing.T) {
	e := newBusEnv(t)
	bus := e.createBus(t, "20-0002", "2-1", 10)
	d, err := e.bus.UpdateBus(t.Context(), bus.PublicID, BusPatch{Layout: ptr("2-2"), RowCount: ptr(11)})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if d.Layout != enums.Layout22 || d.RowCount != 11 || d.Capacity != 44 || len(d.Seats) != 44 || d.Seats[43].SeatNo != "11D" {
		t.Fatalf("detail = %+v", d)
	}
	seats, err := e.buses.Seats(t.Context(), bus.ID)
	if err != nil || len(seats) != 44 {
		t.Fatalf("stored seats = %d, %v", len(seats), err)
	}
}

func TestUpdateBus_LayoutLockedByAnyTrip(t *testing.T) {
	e := newBusEnv(t)
	bus := e.createBus(t, "20-0003", "2-2", 10)
	e.tripOn(t, bus, bangkok(1, 8, 0), enums.TripStatusCancelled)
	_, err := e.bus.UpdateBus(t.Context(), bus.PublicID, BusPatch{Plate: ptr("20-0099"), RowCount: ptr(9)})
	wantBusRefusal(t, err, "BUS_LAYOUT_LOCKED", enums.HasTrips)
	got := e.busModel(t, bus.PublicID)
	if got.RowCount != 10 || got.Capacity != 40 || got.PlateNumber != "20-0003" {
		t.Fatalf("bus changed: %+v", got)
	}
}

func TestUpdateBus_SameLayoutOnLockedBusIsNotAChange(t *testing.T) {
	e := newBusEnv(t)
	bus := e.createBus(t, "20-0004", "2-2", 10)
	e.tripOn(t, bus, bangkok(1, 8, 0), enums.TripStatusCancelled)
	d, err := e.bus.UpdateBus(t.Context(), bus.PublicID, BusPatch{
		Plate: ptr(" 20-0044  ชลบุรี"), Type: ptr("vip"), Layout: ptr("2-2"), RowCount: ptr(10),
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if d.Plate != "20-0044 ชลบุรี" || d.Type != enums.BusTypeVIP || d.Capacity != 40 {
		t.Fatalf("detail = %+v", d)
	}
}

func TestUpdateBus_TypeChangeAllowedWhenLocked(t *testing.T) {
	e := newBusEnv(t)
	bus := e.createBus(t, "20-0005", "2-2", 10)
	e.tripOn(t, bus, bangkok(8, 8, 0), enums.TripStatusScheduled)
	d, err := e.bus.UpdateBus(t.Context(), bus.PublicID, BusPatch{Type: ptr("vip")})
	if err != nil || d.Type != enums.BusTypeVIP || d.Plate != "20-0005" {
		t.Fatalf("got %+v, %v", d, err)
	}

	// A plate another bus uses is BUS_PLATE_TAKEN on plate.
	_, err = e.bus.UpdateBus(t.Context(), bus.PublicID, BusPatch{Plate: ptr(e.cat.Buses[0].PlateNumber)})
	if ae := asAppError(t, err); ae.Code != "BUS_PLATE_TAKEN" || ae.Fields[0].Field != "plate" {
		t.Fatalf("taken plate: %v", err)
	}
}

func TestUpdateBus_ShowImages(t *testing.T) {
	e := newBusEnv(t)
	bus := e.createBus(t, "20-0006", "2-2", 10)
	d, err := e.bus.GetBus(t.Context(), bus.PublicID)
	if err != nil || d.ShowImages {
		t.Fatalf("default = %+v, %v; want off", d, err)
	}
	d, err = e.bus.UpdateBus(t.Context(), bus.PublicID, BusPatch{ShowImages: ptr(true)})
	if err != nil || !d.ShowImages || !e.busModel(t, bus.PublicID).ShowImages {
		t.Fatalf("on = %+v, %v", d, err)
	}
	// A patch without the field keeps it.
	if d, err = e.bus.UpdateBus(t.Context(), bus.PublicID, BusPatch{Type: ptr("vip")}); err != nil || !d.ShowImages {
		t.Fatalf("keep = %+v, %v", d, err)
	}
	// Layout-locked bus (has trips): the switch alone is not a layout change.
	e.tripOn(t, bus, bangkok(1, 8, 0), enums.TripStatusCancelled)
	if d, err = e.bus.UpdateBus(t.Context(), bus.PublicID, BusPatch{ShowImages: ptr(false)}); err != nil || d.ShowImages {
		t.Fatalf("locked off = %+v, %v", d, err)
	}
	// Inactive bus.
	if _, err = e.bus.SetBusActive(t.Context(), bus.PublicID, false); err != nil {
		t.Fatal(err)
	}
	if d, err = e.bus.UpdateBus(t.Context(), bus.PublicID, BusPatch{ShowImages: ptr(true)}); err != nil || !d.ShowImages || d.Status != enums.CatalogueStatusInactive {
		t.Fatalf("inactive on = %+v, %v", d, err)
	}
}

func TestSetBusActive_DeactivateNeverRefused(t *testing.T) {
	e := newBusEnv(t)
	bus := e.createBus(t, "20-0006", "2-2", 10)
	e.cat.Schedule(t, e.cat.RouteAB, bus, "08:00", 120, everyDay, "650.00", true)
	trip := e.tripOn(t, bus, bangkok(8, 12, 0), enums.TripStatusScheduled)
	e.book(t, *trip, enums.BookingStatusConfirmed, ttNow)

	d, err := e.bus.SetBusActive(t.Context(), bus.PublicID, false)
	if err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	if d.Status != enums.CatalogueStatusInactive || len(d.ActiveSchedules) != 1 || len(d.UpcomingTrips) != 1 {
		t.Fatalf("detail = %+v", d)
	}
	if got := e.trip(t, trip.PublicID); got.Status != enums.TripStatusScheduled {
		t.Fatalf("trip status = %s", got.Status)
	}
}

func TestSetBusActive_NoOp(t *testing.T) {
	e := newBusEnv(t)
	bus := e.createBus(t, "20-0007", "2-2", 10)
	for i := range 2 {
		d, err := e.bus.SetBusActive(t.Context(), bus.PublicID, false)
		if err != nil || d.Status != enums.CatalogueStatusInactive {
			t.Fatalf("deactivate #%d: %+v, %v", i+1, d, err)
		}
	}
	_, err := e.bus.SetBusActive(t.Context(), "01ARZ3NDEKTSV4RRFFQ69G5FAV", true)
	if ae := asAppError(t, err); ae.Code != "BUS_NOT_FOUND" {
		t.Fatalf("unknown bus: %v", err)
	}
}

func TestSetBusActive_ActivateGeneratesGaps(t *testing.T) {
	e := newBusEnv(t)
	ctx := t.Context()
	bus := e.createBus(t, "20-0008", "2-2", 10)
	slot := e.cat.Schedule(t, e.cat.RouteAB, bus, "08:00", 120, everyDay, "650.00", true)
	if _, err := e.bus.SetBusActive(ctx, bus.PublicID, false); err != nil {
		t.Fatal(err)
	}
	res, err := e.uc.GenerateSchedule(ctx, slot.ID, ttNow, repository.ScheduleHorizonDays)
	if err != nil || res.Created != 0 || res.Skipped[enums.ScheduleGapBusInactive] == 0 {
		t.Fatalf("generate on an inactive bus = %+v, %v", res, err)
	}

	d, err := e.bus.SetBusActive(ctx, bus.PublicID, true)
	if err != nil {
		t.Fatalf("activate: %v", err)
	}
	// Due days are 7..20 Dec (today's 08:00 is past).
	if n := len(e.slotTrips(t, slot.ID)); n != 14 {
		t.Fatalf("trips after activation = %d, want 14", n)
	}
	if d.Status != enums.CatalogueStatusActive || len(d.UpcomingTrips) != 14 {
		t.Fatalf("detail: status %s, upcoming %d", d.Status, len(d.UpcomingTrips))
	}
}

func TestDeleteBus_Rules(t *testing.T) {
	e := newBusEnv(t)
	ctx := t.Context()

	slotted := e.createBus(t, "20-0010", "2-2", 10)
	e.cat.Schedule(t, e.cat.RouteAB, slotted, "08:00", 120, everyDay, "650.00", false)
	wantBusRefusal(t, e.bus.DeleteBus(ctx, slotted.PublicID), "BUS_NOT_DELETABLE", enums.HasSchedules)

	tripped := e.createBus(t, "20-0011", "2-2", 10)
	e.cat.Schedule(t, e.cat.RouteAB, tripped, "08:00", 120, everyDay, "650.00", false)
	e.tripOn(t, tripped, bangkok(1, 8, 0), enums.TripStatusCancelled)
	wantBusRefusal(t, e.bus.DeleteBus(ctx, tripped.PublicID), "BUS_NOT_DELETABLE", enums.HasTrips)

	unused := e.createBus(t, "20-0012", "2-2", 10)
	if err := e.bus.DeleteBus(ctx, unused.PublicID); err != nil {
		t.Fatalf("delete unused: %v", err)
	}
	_, err := e.bus.GetBus(ctx, unused.PublicID)
	if ae := asAppError(t, err); ae.Code != "BUS_NOT_FOUND" {
		t.Fatalf("get deleted: %v", err)
	}
	if ae := asAppError(t, e.bus.DeleteBus(ctx, unused.PublicID)); ae.Code != "BUS_NOT_FOUND" {
		t.Fatalf("delete twice: %v", ae)
	}
}

func TestListBuses_QTypeCounts(t *testing.T) {
	e := newBusEnv(t)
	ctx := t.Context()

	_, _, err := e.ta.Buses(ctx, BusQuery{Q: strings.Repeat("ก", 101), Type: ptr(enums.BusType("x"))})
	if got := fieldCodes(t, err); !reflect.DeepEqual(got, []string{"q:TOO_LONG", "type:INVALID_VALUE"}) {
		t.Fatalf("fields = %v", got)
	}

	vip := e.createBus(t, "30-0001", "2-1", 8)
	if _, err := e.bus.UpdateBus(ctx, vip.PublicID, BusPatch{Type: ptr("vip")}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.bus.SetBusActive(ctx, vip.PublicID, false); err != nil {
		t.Fatal(err)
	}
	vipType := enums.BusTypeVIP
	got, counts, err := e.ta.Buses(ctx, BusQuery{Type: &vipType})
	if err != nil || len(got) != 1 || got[0].PublicID != vip.PublicID || got[0].RowCount != 8 ||
		counts != (repository.StatusCounts{Active: 0, Inactive: 1}) {
		t.Fatalf("vip list = %+v, %+v, %v", got, counts, err)
	}
	active := enums.CatalogueStatusActive
	got, counts, err = e.ta.Buses(ctx, BusQuery{Type: &vipType, Status: &active})
	if err != nil || len(got) != 0 || counts != (repository.StatusCounts{Active: 0, Inactive: 1}) {
		t.Fatalf("active vip list = %+v, %+v, %v", got, counts, err)
	}

	// Q narrows the list and the counts; a trip probe still reports conflicts.
	bus := e.cat.Buses[0]
	e.cat.Schedule(t, e.cat.RouteAB, bus, "08:00", 120, everyDay, "650.00", true)
	trip := e.tripOn(t, bus, bangkok(8, 12, 0), enums.TripStatusScheduled)
	got, counts, err = e.ta.Buses(ctx, BusQuery{
		Q: " 10-300 ", Trip: &TripProbe{DepartureAt: trip.DepartureAt, ArrivalAt: trip.ArrivalAt},
	})
	if err != nil || len(got) != 4 || counts != (repository.StatusCounts{Active: 4}) {
		t.Fatalf("q list = %d buses, %+v, %v", len(got), counts, err)
	}
	v := findBus(t, got, bus)
	if len(v.TripConflicts) != 1 || v.TripConflicts[0].TripID != trip.PublicID ||
		v.ActiveScheduleCount != 1 || v.UpcomingTripCount != 1 || v.RowCount != 10 {
		t.Fatalf("bus view = %+v", v)
	}
	got, _, err = e.ta.Buses(ctx, BusQuery{Q: "10-3001"})
	if err != nil || len(got) != 1 || got[0].PublicID != bus.PublicID {
		t.Fatalf("exact q = %+v, %v", got, err)
	}
	// A pasted plate with NBSP and doubled spaces matches the normalized one.
	spaced := e.createBus(t, "20-0030 กรุงเทพมหานคร", "2-2", 10)
	got, _, err = e.ta.Buses(ctx, BusQuery{Q: "20-0030\u00a0\u00a0 กรุงเทพ"})
	if err != nil || len(got) != 1 || got[0].PublicID != spaced.PublicID {
		t.Fatalf("spaced q = %+v, %v", got, err)
	}
}

// failingGenerator is a BusSlotGenerator whose every run fails.
type failingGenerator struct{ calls int }

func (g *failingGenerator) GenerateSchedule(context.Context, uint, time.Time, int) (GenerateResult, error) {
	g.calls++
	return GenerateResult{}, errors.New("generation failed")
}

func TestSetBusActive_GeneratorFailureNotReturned(t *testing.T) {
	e := newBusEnv(t)
	ctx := t.Context()
	gen := &failingGenerator{}
	uc := NewCatalogueAdminUsecase(CatalogueAdminDeps{
		Tx: e.db, Stations: repository.NewStationRepository(e.db), Routes: repository.NewRouteRepository(e.db),
		Buses: e.buses, Schedules: e.schedules, Trips: e.trips, Generator: gen,
		Images: repository.NewBusImageRepository(e.db), Deletions: repository.NewObjectDeletionRepository(e.db),
		Store: testsupport.NewFakeStore("http://img.test"),
		Clock: func() time.Time { return ttNow },
	})
	bus := e.createBus(t, "20-0013", "2-2", 10)
	e.cat.Schedule(t, e.cat.RouteAB, bus, "08:00", 120, everyDay, "650.00", true)
	if _, err := uc.SetBusActive(ctx, bus.PublicID, false); err != nil {
		t.Fatal(err)
	}

	d, err := uc.SetBusActive(ctx, bus.PublicID, true)
	if err != nil {
		t.Fatalf("activate returned the generation failure: %v", err)
	}
	if d.Status != enums.CatalogueStatusActive || gen.calls != 1 {
		t.Fatalf("status %s, generator calls %d", d.Status, gen.calls)
	}
	if got := e.busModel(t, bus.PublicID); got.Status != enums.CatalogueStatusActive {
		t.Fatalf("stored status = %s", got.Status)
	}
}
