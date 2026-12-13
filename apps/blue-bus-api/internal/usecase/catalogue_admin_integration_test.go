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
