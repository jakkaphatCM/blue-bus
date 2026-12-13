//go:build integration

package usecase

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// catNow is 09:00 on 10 Dec in Bangkok.
var catNow = bangkok(10, 9, 0)

type catEnv struct {
	db  *repo.DB
	cat *testsupport.Catalogue
	uc  CatalogueAdminUsecase
}

func newCatEnv(t *testing.T) *catEnv {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)
	return &catEnv{
		db:  db,
		cat: testsupport.NewCatalogue(t, db),
		uc: NewCatalogueAdminUsecase(CatalogueAdminDeps{
			Tx: db, Stations: repository.NewStationRepository(db), Routes: repository.NewRouteRepository(db),
			Clock: func() time.Time { return catNow },
		}),
	}
}

// staffUser creates an active staff user (preset checker).
func (e *catEnv) staffUser(t *testing.T, email, name string) *models.User {
	t.Helper()
	u := &models.User{PublicID: id.New(), Name: name, Email: email, Role: enums.RoleStaff, Status: enums.UserStatusActive}
	if err := repository.NewUserRepository(e.db).Create(t.Context(), u); err != nil {
		t.Fatalf("create %s: %v", email, err)
	}
	return u
}

func (e *catEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if err := e.db.Gorm().Exec(sql, args...).Error; err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (e *catEnv) stationStatus(t *testing.T, s *models.Station) enums.CatalogueStatus {
	t.Helper()
	var st enums.CatalogueStatus
	if err := e.db.Gorm().Raw("SELECT status FROM stations WHERE id = ?", s.ID).Scan(&st).Error; err != nil {
		t.Fatal(err)
	}
	return st
}

// waitForLockWait polls until some backend of the test database waits on a
// lock, or fails after 10s (see holdEnv.waitForLockWait; needs -p 1).
func (e *catEnv) waitForLockWait(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var n int64
		if err := e.db.Raw(`SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&n).Error; err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("no backend waited on a lock")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// wantRefusal checks err is want with one field naming reason.
func wantRefusal(t *testing.T, err error, want *apperror.AppError, field string, reason enums.CatalogueBlockReason) {
	t.Helper()
	ae := wantAppErr(t, err, want)
	if len(ae.Fields) != 1 || ae.Fields[0].Field != field || ae.Fields[0].Params["reason"] != string(reason) {
		t.Fatalf("fields = %+v, want %s reason %s", ae.Fields, field, reason)
	}
}

func wantNameTaken(t *testing.T, err error, field string) {
	t.Helper()
	ae := wantAppErr(t, err, apperror.ErrStationNameTaken)
	if len(ae.Fields) != 1 || ae.Fields[0].Field != field {
		t.Fatalf("fields = %+v, want %s", ae.Fields, field)
	}
}

func TestStationCreateUpdate(t *testing.T) {
	e := newCatEnv(t)
	ctx := t.Context()

	d, err := e.uc.CreateStation(ctx, StationInput{
		NameTH: " พัทยา ", NameEN: ptr("Pattaya"), Province: "ชลบุรี", Address: " 1 ถนนสุขุมวิท ",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if d.PublicID == "" || d.NameTH != "พัทยา" || d.NameEN == nil || *d.NameEN != "Pattaya" || d.Province != "ชลบุรี" ||
		d.Address != "1 ถนนสุขุมวิท" || d.Status != enums.CatalogueStatusActive || d.ActiveRouteCount != 0 ||
		len(d.Routes) != 0 || !d.Deactivate.Allowed || !d.Delete.Allowed || d.Delete.HomeStaff == nil {
		t.Fatalf("created = %+v", d)
	}
	if got, err := e.uc.GetStation(ctx, d.PublicID); err != nil || got.NameTH != "พัทยา" {
		t.Fatalf("get: %+v, %v", got, err)
	}

	_, err = e.uc.CreateStation(ctx, StationInput{NameTH: "Nowhere", Province: "Atlantis", Address: "x"})
	if got := fieldCodes(t, err); len(got) != 1 || got[0] != "province:INVALID_VALUE" {
		t.Fatalf("unknown province: %v", got)
	}

	// Review Focus 1: the fixture's province "Chonburi" is not in the list,
	// but an edit that leaves it alone must still succeed.
	a := e.cat.StationA
	d, err = e.uc.UpdateStation(ctx, a.PublicID, StationPatch{Address: ptr(" 2 Side Road "), Province: ptr("Chonburi")})
	if err != nil {
		t.Fatalf("patch address: %v", err)
	}
	if d.Address != "2 Side Road" || d.Province != "Chonburi" || d.NameTH != "A" || d.ActiveRouteCount != 2 || len(d.Routes) != 2 {
		t.Fatalf("patched = %+v", d)
	}
	_, err = e.uc.UpdateStation(ctx, a.PublicID, StationPatch{Province: ptr("Rayong")})
	if got := fieldCodes(t, err); len(got) != 1 || got[0] != "province:INVALID_VALUE" {
		t.Fatalf("changed province: %v", got)
	}

	// Review Focus 2: names differing only by case or spaces clash within a
	// province, on the field whose index is violated.
	_, err = e.uc.CreateStation(ctx, StationInput{NameTH: "พัทยา  ", Province: "ชลบุรี", Address: "x"})
	wantNameTaken(t, err, "nameTh")
	_, err = e.uc.CreateStation(ctx, StationInput{NameTH: "พัทยาใต้", NameEN: ptr("PATTAYA"), Province: "ชลบุรี", Address: "x"})
	wantNameTaken(t, err, "nameEn")
	_, err = e.uc.UpdateStation(ctx, e.cat.StationB.PublicID, StationPatch{NameTH: ptr("a")})
	wantNameTaken(t, err, "nameTh")
	if _, err = e.uc.CreateStation(ctx, StationInput{NameTH: "พัทยา", NameEN: ptr("Pattaya"), Province: "ระยอง", Address: "x"}); err != nil {
		t.Fatalf("same name in another province: %v", err)
	}

	var cleared *string
	d, err = e.uc.UpdateStation(ctx, e.cat.StationB.PublicID, StationPatch{NameEN: ptr(ptr("B-en"))})
	if err != nil || d.NameEN == nil || *d.NameEN != "B-en" {
		t.Fatalf("set nameEn: %+v, %v", d, err)
	}
	d, err = e.uc.UpdateStation(ctx, e.cat.StationB.PublicID, StationPatch{NameEN: &cleared})
	if err != nil || d.NameEN != nil {
		t.Fatalf("clear nameEn: %+v, %v", d, err)
	}

	_, err = e.uc.UpdateStation(ctx, id.New(), StationPatch{Address: ptr("x")})
	wantAppErr(t, err, apperror.ErrStationNotFound)
	_, err = e.uc.GetStation(ctx, id.New())
	wantAppErr(t, err, apperror.ErrStationNotFound)
}

func TestStationList(t *testing.T) {
	e := newCatEnv(t)
	ctx := t.Context()
	c, err := e.uc.CreateStation(ctx, StationInput{NameTH: "หมอชิต 2", Province: "กรุงเทพมหานคร", Address: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.uc.SetStationActive(ctx, c.PublicID, false); err != nil {
		t.Fatalf("deactivate free station: %v", err)
	}

	rows, counts, err := e.uc.ListStations(ctx, CatalogueListInput{Status: "active"})
	if err != nil || len(rows) != 2 || counts != (repository.StatusCounts{Active: 2, Inactive: 1}) {
		t.Fatalf("active: %+v %+v %v", rows, counts, err)
	}
	if rows[0].PublicID != e.cat.StationA.PublicID || rows[0].ActiveRouteCount != 2 || rows[0].Address != "1 Main Road" {
		t.Fatalf("row = %+v", rows[0])
	}
	rows, counts, err = e.uc.ListStations(ctx, CatalogueListInput{Q: "  กรุงเทพ "})
	if err != nil || len(rows) != 1 || rows[0].PublicID != c.PublicID || rows[0].Status != enums.CatalogueStatusInactive ||
		counts != (repository.StatusCounts{Active: 0, Inactive: 1}) {
		t.Fatalf("search: %+v %+v %v", rows, counts, err)
	}
	_, _, err = e.uc.ListStations(ctx, CatalogueListInput{Status: "gone"})
	if got := fieldCodes(t, err); len(got) != 1 || got[0] != "status:INVALID_VALUE" {
		t.Fatalf("bad status: %v", got)
	}
}

func TestStationDeactivate(t *testing.T) {
	e := newCatEnv(t)
	ctx := t.Context()
	a := e.cat.StationA

	d, err := e.uc.GetStation(ctx, a.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Deactivate.Allowed || d.Deactivate.Reason == nil || *d.Deactivate.Reason != enums.HasActiveRoutes || d.Deactivate.Count != 2 {
		t.Fatalf("deactivate verdict before = %+v", d.Deactivate)
	}
	_, err = e.uc.SetStationActive(ctx, a.PublicID, false)
	wantRefusal(t, err, apperror.ErrStationNotDeactivatable, "station", enums.HasActiveRoutes)
	if st := e.stationStatus(t, a); st != enums.CatalogueStatusActive {
		t.Fatalf("status after refusal = %s", st)
	}

	e.exec(t, "UPDATE routes SET status = 'inactive' WHERE id IN (?, ?)", e.cat.RouteAB.ID, e.cat.RouteBA.ID)
	d, err = e.uc.GetStation(ctx, a.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Deactivate.Allowed || d.Deactivate.Reason != nil || d.Deactivate.Count != 0 || len(d.Routes) != 2 || d.Routes[0].Usable {
		t.Fatalf("detail after = %+v", d)
	}
	d, err = e.uc.SetStationActive(ctx, a.PublicID, false)
	if err != nil || d.Status != enums.CatalogueStatusInactive {
		t.Fatalf("deactivate: %+v, %v", d, err)
	}
	if d, err = e.uc.SetStationActive(ctx, a.PublicID, false); err != nil || d.Status != enums.CatalogueStatusInactive {
		t.Fatalf("deactivate again (no-op): %+v, %v", d, err)
	}
	if d, err = e.uc.SetStationActive(ctx, a.PublicID, true); err != nil || d.Status != enums.CatalogueStatusActive {
		t.Fatalf("activate: %+v, %v", d, err)
	}
	_, err = e.uc.SetStationActive(ctx, id.New(), true)
	wantAppErr(t, err, apperror.ErrStationNotFound)
}

func TestStationDelete(t *testing.T) {
	e := newCatEnv(t)
	ctx := t.Context()

	d, err := e.uc.GetStation(ctx, e.cat.StationA.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Delete.Allowed || *d.Delete.Reason != enums.HasRoutes || d.Delete.RouteCount != 2 {
		t.Fatalf("delete verdict = %+v", d.Delete)
	}
	err = e.uc.DeleteStation(ctx, e.cat.StationA.PublicID)
	wantRefusal(t, err, apperror.ErrStationNotDeletable, "station", enums.HasRoutes)

	home, err := e.uc.CreateStation(ctx, StationInput{NameTH: "C", Province: "ระยอง", Address: "x"})
	if err != nil {
		t.Fatal(err)
	}
	staff := e.staffUser(t, "staff@example.com", "Staff Somchai")
	e.exec(t, "INSERT INTO staff_home_stations (user_id, station_id) SELECT ?, id FROM stations WHERE public_id = ?", staff.ID, home.PublicID)
	d, err = e.uc.GetStation(ctx, home.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Delete.Allowed || *d.Delete.Reason != enums.HomeStation || d.Delete.RouteCount != 0 ||
		len(d.Delete.HomeStaff) != 1 || d.Delete.HomeStaff[0].PublicID != staff.PublicID || d.Delete.HomeStaff[0].Name != "Staff Somchai" {
		t.Fatalf("delete verdict = %+v", d.Delete)
	}
	err = e.uc.DeleteStation(ctx, home.PublicID)
	wantRefusal(t, err, apperror.ErrStationNotDeletable, "station", enums.HomeStation)

	free, err := e.uc.CreateStation(ctx, StationInput{NameTH: "D", Province: "ระยอง", Address: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.uc.DeleteStation(ctx, free.PublicID); err != nil {
		t.Fatalf("delete free station: %v", err)
	}
	_, err = e.uc.GetStation(ctx, free.PublicID)
	wantAppErr(t, err, apperror.ErrStationNotFound)
	err = e.uc.DeleteStation(ctx, free.PublicID)
	wantAppErr(t, err, apperror.ErrStationNotFound)
}

// A route activation locks both stations FOR SHARE and then flips the route.
// A station deactivation that waits on that lock must count the route the
// activation committed.
func TestStationDeactivate_RacesRouteActivate(t *testing.T) {
	e := newCatEnv(t)
	a, b := e.cat.StationA, e.cat.StationB
	e.exec(t, "UPDATE routes SET status = 'inactive' WHERE id IN (?, ?)", e.cat.RouteAB.ID, e.cat.RouteBA.ID)

	side := e.db.Gorm().Begin()
	defer side.Rollback()
	if err := side.Exec("SELECT 1 FROM stations WHERE id IN (?, ?) ORDER BY id FOR SHARE", a.ID, b.ID).Error; err != nil {
		t.Fatalf("side lock: %v", err)
	}
	if err := side.Exec("UPDATE routes SET status = 'active' WHERE id = ?", e.cat.RouteAB.ID).Error; err != nil {
		t.Fatalf("side update: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := e.uc.SetStationActive(t.Context(), a.PublicID, false)
		done <- err
	}()
	e.waitForLockWait(t)
	if err := side.Commit().Error; err != nil {
		t.Fatalf("side commit: %v", err)
	}
	wantRefusal(t, <-done, apperror.ErrStationNotDeactivatable, "station", enums.HasActiveRoutes)
	if st := e.stationStatus(t, a); st != enums.CatalogueStatusActive {
		t.Fatalf("status = %s, want active", st)
	}
}

// wantFieldErr checks err is want with exactly one field error on field.
func wantFieldErr(t *testing.T, err error, want *apperror.AppError, field string) {
	t.Helper()
	ae := wantAppErr(t, err, want)
	if len(ae.Fields) != 1 || ae.Fields[0].Field != field {
		t.Fatalf("fields = %+v, want one on %s", ae.Fields, field)
	}
}

func (e *catEnv) routeCount(t *testing.T) int64 {
	t.Helper()
	var n int64
	if err := e.db.Gorm().Raw("SELECT count(*) FROM routes").Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

// station creates an active station in province ระยอง.
func (e *catEnv) station(t *testing.T, name string) *AdminStationDetail {
	t.Helper()
	s, err := e.uc.CreateStation(t.Context(), StationInput{NameTH: name, Province: "ระยอง", Address: name + " address"})
	if err != nil {
		t.Fatalf("create station %s: %v", name, err)
	}
	return s
}

func TestRouteCreate(t *testing.T) {
	e := newCatEnv(t)
	ctx := t.Context()
	c, d := e.station(t, "C"), e.station(t, "D")

	got, err := e.uc.CreateRoute(ctx, RouteInput{OriginID: c.PublicID, DestinationID: d.PublicID, CreateReverse: true})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	r := got.Route
	if r.PublicID == "" || r.Origin.PublicID != c.PublicID || r.Destination.PublicID != d.PublicID ||
		r.Origin.Address != "C address" || r.Status != enums.CatalogueStatusActive || !r.Usable ||
		!r.StationsEditable || !r.Deactivate.Allowed || !r.Delete.Allowed {
		t.Fatalf("route = %+v", r)
	}
	if got.Reverse == nil || !got.Reverse.Created || got.Reverse.PublicID == "" {
		t.Fatalf("reverse = %+v", got.Reverse)
	}
	if r.Reverse == nil || r.Reverse.PublicID != got.Reverse.PublicID || r.Reverse.Status != enums.CatalogueStatusActive {
		t.Fatalf("detail reverse = %+v", r.Reverse)
	}
	rev, err := e.uc.GetRoute(ctx, got.Reverse.PublicID)
	if err != nil || rev.Origin.PublicID != d.PublicID || rev.Destination.PublicID != c.PublicID ||
		rev.Reverse == nil || rev.Reverse.PublicID != r.PublicID {
		t.Fatalf("reverse route = %+v, %v", rev, err)
	}

	_, err = e.uc.CreateRoute(ctx, RouteInput{OriginID: c.PublicID, DestinationID: d.PublicID})
	wantFieldErr(t, err, apperror.ErrRouteExists, "destinationId")

	_, err = e.uc.CreateRoute(ctx, RouteInput{OriginID: c.PublicID, DestinationID: c.PublicID})
	if codes := fieldCodes(t, err); len(codes) != 1 || codes[0] != "destinationId:SAME_AS_ORIGIN" {
		t.Fatalf("same station: %v", codes)
	}
	_, err = e.uc.CreateRoute(ctx, RouteInput{})
	if codes := fieldCodes(t, err); len(codes) != 2 || codes[0] != "originId:REQUIRED" || codes[1] != "destinationId:REQUIRED" {
		t.Fatalf("empty: %v", codes)
	}
	_, err = e.uc.CreateRoute(ctx, RouteInput{OriginID: c.PublicID, DestinationID: id.New()})
	wantFieldErr(t, err, apperror.ErrStationNotFound, "destinationId")

	inactive := e.station(t, "E")
	if _, err := e.uc.SetStationActive(ctx, inactive.PublicID, false); err != nil {
		t.Fatal(err)
	}
	_, err = e.uc.CreateRoute(ctx, RouteInput{OriginID: c.PublicID, DestinationID: inactive.PublicID, CreateReverse: true})
	wantFieldErr(t, err, apperror.ErrRouteStationInactive, "destinationId")

	// Review Focus 3, first half: the reverse already exists, so only the
	// forward route is created and reverse.created is false.
	f := e.station(t, "F")
	ba, err := e.uc.CreateRoute(ctx, RouteInput{OriginID: f.PublicID, DestinationID: c.PublicID})
	if err != nil || ba.Reverse != nil {
		t.Fatalf("create F->C: %+v, %v", ba, err)
	}
	before := e.routeCount(t)
	got, err = e.uc.CreateRoute(ctx, RouteInput{OriginID: c.PublicID, DestinationID: f.PublicID, CreateReverse: true})
	if err != nil {
		t.Fatalf("create C->F: %v", err)
	}
	if got.Reverse == nil || got.Reverse.Created || got.Reverse.PublicID != ba.Route.PublicID {
		t.Fatalf("existing reverse = %+v", got.Reverse)
	}
	if n := e.routeCount(t); n != before+1 {
		t.Fatalf("routes = %d, want %d", n, before+1)
	}

	// Review Focus 3, second half: the pair exists but its reverse does not;
	// nothing is created, not even the reverse alone.
	g := e.station(t, "G")
	if _, err := e.uc.CreateRoute(ctx, RouteInput{OriginID: c.PublicID, DestinationID: g.PublicID}); err != nil {
		t.Fatal(err)
	}
	before = e.routeCount(t)
	_, err = e.uc.CreateRoute(ctx, RouteInput{OriginID: c.PublicID, DestinationID: g.PublicID, CreateReverse: true})
	wantFieldErr(t, err, apperror.ErrRouteExists, "destinationId")
	if n := e.routeCount(t); n != before {
		t.Fatalf("routes = %d, want %d (nothing created)", n, before)
	}

	rows, counts, err := e.uc.ListRoutes(ctx, CatalogueListInput{})
	if err != nil || len(rows) != int(before) || counts.Active != int(before) || counts.Inactive != 0 {
		t.Fatalf("list: %d rows %+v %v", len(rows), counts, err)
	}
	rows, _, err = e.uc.ListRoutes(ctx, CatalogueListInput{Q: "G"})
	if err != nil || len(rows) != 1 || rows[0].PublicID == "" || rows[0].HasReverse || rows[0].Destination.PublicID != g.PublicID {
		t.Fatalf("search G: %+v %v", rows, err)
	}
}

func TestRouteDeactivate(t *testing.T) {
	e := newCatEnv(t)
	ctx := t.Context()
	ab := e.cat.RouteAB
	bus := e.cat.Buses[len(e.cat.Buses)-1]
	slot := e.cat.Schedule(t, ab, bus, "08:00", 120, []int{1, 2, 3}, "650.00", true)

	d, err := e.uc.GetRoute(ctx, ab.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Deactivate.Allowed || *d.Deactivate.Reason != enums.HasActiveSchedules || len(d.Deactivate.ActiveSchedules) != 1 ||
		d.Deactivate.ActiveSchedules[0].PublicID != slot.PublicID || d.Deactivate.ActiveSchedules[0].BusPlate != bus.PlateNumber ||
		d.Reverse == nil || d.Reverse.PublicID != e.cat.RouteBA.PublicID {
		t.Fatalf("detail = %+v", d)
	}
	_, err = e.uc.SetRouteActive(ctx, ab.PublicID, false)
	wantRefusal(t, err, apperror.ErrRouteNotDeactivatable, "route", enums.HasActiveSchedules)

	e.exec(t, "UPDATE trip_schedules SET active = false WHERE id = ?", slot.ID)
	trip := e.cat.Trip(t, ab, bangkok(12, 8, 0))
	e.exec(t, "UPDATE trip_seats SET status = 'booked' WHERE trip_id = ? AND seat_no IN ('1A', '1B')", trip.ID)
	d, err = e.uc.GetRoute(ctx, ab.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Deactivate.Allowed || *d.Deactivate.Reason != enums.HasUpcomingTrips || len(d.Deactivate.ActiveSchedules) != 0 ||
		len(d.Deactivate.UpcomingTrips) != 1 || d.Deactivate.UpcomingTrips[0].PublicID != trip.PublicID ||
		d.Deactivate.UpcomingTrips[0].Booked != 2 {
		t.Fatalf("deactivate = %+v", d.Deactivate)
	}
	_, err = e.uc.SetRouteActive(ctx, ab.PublicID, false)
	wantRefusal(t, err, apperror.ErrRouteNotDeactivatable, "route", enums.HasUpcomingTrips)

	e.exec(t, "UPDATE trips SET status = 'cancelled' WHERE id = ?", trip.ID)
	d, err = e.uc.SetRouteActive(ctx, ab.PublicID, false)
	if err != nil || d.Status != enums.CatalogueStatusInactive || d.Usable {
		t.Fatalf("deactivate: %+v, %v", d, err)
	}
	if d, err = e.uc.GetRoute(ctx, ab.PublicID); err != nil || d.Status != enums.CatalogueStatusInactive {
		t.Fatalf("get after: %+v, %v", d, err)
	}
	if d, err = e.uc.SetRouteActive(ctx, ab.PublicID, false); err != nil || d.Status != enums.CatalogueStatusInactive {
		t.Fatalf("deactivate again (no-op): %+v, %v", d, err)
	}

	e.exec(t, "UPDATE routes SET status = 'inactive' WHERE id = ?", e.cat.RouteBA.ID)
	if _, err := e.uc.SetStationActive(ctx, e.cat.StationB.PublicID, false); err != nil {
		t.Fatal(err)
	}
	_, err = e.uc.SetRouteActive(ctx, ab.PublicID, true)
	wantFieldErr(t, err, apperror.ErrRouteStationInactive, "destinationId")
	if _, err := e.uc.SetStationActive(ctx, e.cat.StationB.PublicID, true); err != nil {
		t.Fatal(err)
	}
	if d, err = e.uc.SetRouteActive(ctx, ab.PublicID, true); err != nil || d.Status != enums.CatalogueStatusActive || !d.Usable {
		t.Fatalf("activate: %+v, %v", d, err)
	}
	_, err = e.uc.SetRouteActive(ctx, id.New(), true)
	wantAppErr(t, err, apperror.ErrRouteNotFound)
}

func TestRouteStationsAndDelete(t *testing.T) {
	e := newCatEnv(t)
	ctx := t.Context()
	c, d := e.station(t, "C"), e.station(t, "D")
	cd, err := e.uc.CreateRoute(ctx, RouteInput{OriginID: c.PublicID, DestinationID: d.PublicID})
	if err != nil {
		t.Fatal(err)
	}
	id1 := cd.Route.PublicID

	got, err := e.uc.UpdateRouteStations(ctx, id1, RouteStationsInput{OriginID: c.PublicID, DestinationID: e.cat.StationA.PublicID})
	if err != nil || got.PublicID != id1 || got.Destination.PublicID != e.cat.StationA.PublicID || got.Destination.Address != "1 Main Road" {
		t.Fatalf("change stations: %+v, %v", got, err)
	}
	_, err = e.uc.UpdateRouteStations(ctx, id1, RouteStationsInput{OriginID: e.cat.StationA.PublicID, DestinationID: e.cat.StationB.PublicID})
	wantFieldErr(t, err, apperror.ErrRouteExists, "destinationId")
	_, err = e.uc.UpdateRouteStations(ctx, id1, RouteStationsInput{OriginID: c.PublicID, DestinationID: c.PublicID})
	if codes := fieldCodes(t, err); len(codes) != 1 || codes[0] != "destinationId:SAME_AS_ORIGIN" {
		t.Fatalf("same station: %v", codes)
	}
	if err := e.uc.DeleteRoute(ctx, id1); err != nil {
		t.Fatalf("delete: %v", err)
	}
	_, err = e.uc.GetRoute(ctx, id1)
	wantAppErr(t, err, apperror.ErrRouteNotFound)
	err = e.uc.DeleteRoute(ctx, id1)
	wantAppErr(t, err, apperror.ErrRouteNotFound)

	ab := e.cat.RouteAB
	trip := e.cat.Trip(t, ab, bangkok(12, 8, 0))
	e.exec(t, "UPDATE trips SET status = 'cancelled' WHERE id = ?", trip.ID)
	dt, err := e.uc.GetRoute(ctx, ab.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if dt.StationsEditable || dt.Delete.Allowed || *dt.Delete.Reason != enums.HasTrips || dt.Delete.TripCount != 1 || dt.Delete.ScheduleCount != 0 {
		t.Fatalf("detail = %+v", dt)
	}
	_, err = e.uc.UpdateRouteStations(ctx, ab.PublicID, RouteStationsInput{OriginID: c.PublicID, DestinationID: d.PublicID})
	wantRefusal(t, err, apperror.ErrRouteStationsLocked, "route", enums.HasTrips)
	err = e.uc.DeleteRoute(ctx, ab.PublicID)
	wantRefusal(t, err, apperror.ErrRouteNotDeletable, "route", enums.HasTrips)

	ba := e.cat.RouteBA
	e.cat.Schedule(t, ba, e.cat.Buses[0], "08:00", 120, []int{1}, "650.00", false)
	dt, err = e.uc.GetRoute(ctx, ba.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if dt.StationsEditable || *dt.Delete.Reason != enums.HasSchedules || dt.Delete.ScheduleCount != 1 || !dt.Deactivate.Allowed {
		t.Fatalf("detail = %+v", dt)
	}
	err = e.uc.DeleteRoute(ctx, ba.PublicID)
	wantRefusal(t, err, apperror.ErrRouteNotDeletable, "route", enums.HasSchedules)
}

// A slot save takes the route FOR SHARE before it inserts an active slot. A
// route deactivation that waits on that lock must count the committed slot.
func TestRouteDeactivate_RacesSlotSave(t *testing.T) {
	e := newCatEnv(t)
	ab := e.cat.RouteAB

	side := e.db.Gorm().Begin()
	defer side.Rollback()
	if err := side.Exec("SELECT 1 FROM routes WHERE id = ? FOR SHARE", ab.ID).Error; err != nil {
		t.Fatalf("side lock: %v", err)
	}
	if err := side.Exec(`INSERT INTO trip_schedules (public_id, route_id, bus_id, departure_time, duration_minutes, weekdays, price, active)
		VALUES (?, ?, ?, '08:00', 120, 1, 650, true)`, id.New(), ab.ID, e.cat.Buses[0].ID).Error; err != nil {
		t.Fatalf("side insert: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := e.uc.SetRouteActive(t.Context(), ab.PublicID, false)
		done <- err
	}()
	e.waitForLockWait(t)
	if err := side.Commit().Error; err != nil {
		t.Fatalf("side commit: %v", err)
	}
	wantRefusal(t, <-done, apperror.ErrRouteNotDeactivatable, "route", enums.HasActiveSchedules)
	d, err := e.uc.GetRoute(t.Context(), ab.PublicID)
	if err != nil || d.Status != enums.CatalogueStatusActive {
		t.Fatalf("route = %+v, %v", d, err)
	}
}
