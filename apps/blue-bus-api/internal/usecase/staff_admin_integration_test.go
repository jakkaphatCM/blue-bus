//go:build integration

package usecase

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/password"
)

// staffNow is 09:00 on 10 Dec in Bangkok.
var staffNow = bangkok(10, 9, 0)

type staffEnv struct {
	db       *repo.DB
	cat      *testsupport.Catalogue
	uc       StaffAdminUsecase
	auth     AuthUsecase
	admin    *models.User
	staff    *models.User
	customer *models.User
}

func (e *staffEnv) newUser(t *testing.T, email, name string, role enums.Role, status enums.UserStatus) *models.User {
	t.Helper()
	u := &models.User{PublicID: id.New(), Name: name, Email: email, Role: role, Status: status}
	if err := repository.NewUserRepository(e.db).Create(t.Context(), u); err != nil {
		t.Fatalf("create %s: %v", email, err)
	}
	return u
}

func newStaffEnv(t *testing.T) *staffEnv {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)
	e := &staffEnv{db: db, cat: testsupport.NewCatalogue(t, db)}
	cfg := &config.Config{
		AppEnv: "development", JWTAccessSecret: "integration-test-secret",
		AccessTokenTTL: time.Hour, RefreshTokenTTL: 7 * 24 * time.Hour, SessionMaxAge: 30 * 24 * time.Hour,
		PasswordResetTTL: 30 * time.Minute, PasswordResetCooldown: time.Minute,
		ClientURL: "http://client.test", BackofficeURL: "http://backoffice.test",
	}
	e.auth = NewAuthUsecase(AuthDeps{
		Tx: db, Users: repository.NewUserRepository(db), Sessions: repository.NewSessionRepository(db),
		Resets: repository.NewPasswordResetRepository(db), Mailer: testsupport.NewFakeMailer(),
		Google: testsupport.NewFakeGoogle(), Tokens: engine.NewJWT(cfg.JWTAccessSecret, cfg.AccessTokenTTL),
		Clock: clock.Real(), Config: cfg, Log: zap.NewNop(),
	})
	e.uc = NewStaffAdminUsecase(StaffAdminDeps{
		Tx: db, Users: repository.NewUserRepository(db), Access: repository.NewStaffAccessRepository(db),
		Stations: repository.NewStationRepository(db), Trips: repository.NewTripRepository(db),
		Clock: func() time.Time { return staffNow }, Auth: e.auth,
	})
	e.admin = e.newUser(t, "admin@example.com", "Admin Somsri", enums.RoleAdmin, enums.UserStatusActive)
	e.staff = e.newUser(t, "staff@example.com", "Staff Somchai", enums.RoleStaff, enums.UserStatusActive)
	e.customer = e.newUser(t, "cust@example.com", "Customer", enums.RoleCustomer, enums.UserStatusActive)
	return e
}

func (e *staffEnv) count(t *testing.T, table string) int64 {
	t.Helper()
	var n int64
	if err := e.db.Table(table).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func wantAppErr(t *testing.T, err error, want *apperror.AppError) *apperror.AppError {
	t.Helper()
	if err == nil {
		t.Fatalf("err = nil, want %s", want.Code)
	}
	ae := asAppError(t, err)
	if ae.Code != want.Code || ae.Status != want.Status {
		t.Fatalf("err = %v, want %s %d", err, want.Code, want.Status)
	}
	return ae
}

func TestStaffAdmin_Assign(t *testing.T) {
	e := newStaffEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, bangkok(12, 8, 0))

	v, err := e.uc.AssignTrip(t.Context(), e.admin.ID, e.staff.PublicID, trip.PublicID)
	if err != nil {
		t.Fatalf("assign: %v", err)
	}
	if v.Trip.PublicID != trip.PublicID || v.AssignedByName == nil || *v.AssignedByName != "Admin Somsri" ||
		v.Trip.Origin.PublicID != e.cat.StationA.PublicID || v.Trip.Origin.Address != "1 Main Road" {
		t.Fatalf("view = %+v", v)
	}
	again, err := e.uc.AssignTrip(t.Context(), e.admin.ID, e.staff.PublicID, trip.PublicID)
	if err != nil || again.Trip.PublicID != v.Trip.PublicID || !again.AssignedAt.Equal(v.AssignedAt) {
		t.Fatalf("repeat = %+v, %v; want the same pair", again, err)
	}
	if n := e.count(t, "trip_staff_assignments"); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}

	// Parallel identical calls on a fresh pair.
	trip2 := e.cat.Trip(t, e.cat.RouteBA, bangkok(12, 12, 0))
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = e.uc.AssignTrip(t.Context(), e.admin.ID, e.staff.PublicID, trip2.PublicID)
		}()
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatalf("parallel errs = %v, %v", errs[0], errs[1])
	}
	if n := e.count(t, "trip_staff_assignments"); n != 2 {
		t.Fatalf("rows = %d, want 2", n)
	}
}

func TestStaffAdmin_AssignRefusals(t *testing.T) {
	e := newStaffEnv(t)
	ctx := t.Context()
	good := e.cat.Trip(t, e.cat.RouteAB, bangkok(12, 8, 0))
	cancelled := e.cat.Trip(t, e.cat.RouteAB, bangkok(12, 9, 0), func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })
	inactive := e.newUser(t, "off@example.com", "Off", enums.RoleStaff, enums.UserStatusInactive)

	_, err := e.uc.AssignTrip(ctx, e.admin.ID, e.customer.PublicID, good.PublicID)
	wantAppErr(t, err, apperror.ErrStaffNotFound)
	_, err = e.uc.AssignTrip(ctx, e.admin.ID, inactive.PublicID, good.PublicID)
	wantAppErr(t, err, apperror.ErrStaffInactive)
	_, err = e.uc.AssignTrip(ctx, e.admin.ID, e.staff.PublicID, id.New())
	wantAppErr(t, err, apperror.ErrTripNotFound)
	_, err = e.uc.AssignTrip(ctx, e.admin.ID, e.staff.PublicID, cancelled.PublicID)
	ae := wantAppErr(t, err, apperror.ErrTripNotAssignable)
	if len(ae.Fields) != 1 || ae.Fields[0].Field != "trip" || ae.Fields[0].Params["reason"] != "cancelled" {
		t.Fatalf("fields = %+v", ae.Fields)
	}

	// An existing pair whose trip was cancelled afterwards is still refused.
	if _, err := e.uc.AssignTrip(ctx, e.admin.ID, e.staff.PublicID, good.PublicID); err != nil {
		t.Fatal(err)
	}
	if err := e.db.Exec("UPDATE trips SET status = 'cancelled' WHERE id = ?", good.ID).Error; err != nil {
		t.Fatal(err)
	}
	_, err = e.uc.AssignTrip(ctx, e.admin.ID, e.staff.PublicID, good.PublicID)
	wantAppErr(t, err, apperror.ErrTripNotAssignable)

	// Unassign still works for inactive staff and for a cancelled trip.
	if err := e.uc.UnassignTrip(ctx, e.staff.PublicID, good.PublicID); err != nil {
		t.Fatalf("unassign: %v", err)
	}
	if n := e.count(t, "trip_staff_assignments"); n != 0 {
		t.Fatalf("rows = %d, want 0", n)
	}
	wantAppErr(t, e.uc.UnassignTrip(ctx, e.customer.PublicID, good.PublicID), apperror.ErrStaffNotFound)
}

func TestStaffAdmin_HomeStations(t *testing.T) {
	e := newStaffEnv(t)
	ctx := t.Context()
	for range 2 {
		v, err := e.uc.AddHomeStation(ctx, e.admin.ID, e.staff.PublicID, e.cat.StationA.PublicID)
		if err != nil || v.Station.PublicID != e.cat.StationA.PublicID || v.AssignedByName == nil || *v.AssignedByName != "Admin Somsri" {
			t.Fatalf("add = %+v, %v", v, err)
		}
	}
	if n := e.count(t, "staff_home_stations"); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
	e.db.Exec("UPDATE stations SET status = 'inactive' WHERE id = ?", e.cat.StationB.ID)
	_, err := e.uc.AddHomeStation(ctx, e.admin.ID, e.staff.PublicID, e.cat.StationB.PublicID)
	wantAppErr(t, err, apperror.ErrStationNotAssignable)
	_, err = e.uc.AddHomeStation(ctx, e.admin.ID, e.staff.PublicID, id.New())
	wantAppErr(t, err, apperror.ErrStationNotFound)
	_, err = e.uc.AddHomeStation(ctx, e.admin.ID, e.customer.PublicID, e.cat.StationA.PublicID)
	wantAppErr(t, err, apperror.ErrStaffNotFound)

	e.db.Exec("UPDATE users SET status = 'inactive' WHERE id = ?", e.staff.ID)
	_, err = e.uc.AddHomeStation(ctx, e.admin.ID, e.staff.PublicID, e.cat.StationA.PublicID)
	wantAppErr(t, err, apperror.ErrStaffInactive)
	if err := e.uc.RemoveHomeStation(ctx, e.staff.PublicID, e.cat.StationA.PublicID); err != nil {
		t.Fatalf("remove for inactive staff: %v", err)
	}
	if n := e.count(t, "staff_home_stations"); n != 0 {
		t.Fatalf("rows = %d, want 0", n)
	}
}

// deletingAccess deletes the station on its own connection just before the
// home-station insert, as a DeleteStation committing between the lookup and
// the insert would.
type deletingAccess struct {
	repository.StaffAccessRepository
	db *repo.DB
}

func (a deletingAccess) AddHomeStation(ctx context.Context, userID, stationID, by uint, at time.Time) error {
	if err := a.db.Gorm().Exec("DELETE FROM stations WHERE id = ?", stationID).Error; err != nil {
		return err
	}
	return a.StaffAccessRepository.AddHomeStation(ctx, userID, stationID, by, at)
}

func TestStaffAdmin_AddHomeStationDeletedConcurrently(t *testing.T) {
	e := newStaffEnv(t)
	st := &models.Station{PublicID: id.New(), NameTH: "C", Province: "Chonburi", Address: "2 Main Road", Status: enums.CatalogueStatusActive}
	if err := repository.NewStationRepository(e.db).Create(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	uc := NewStaffAdminUsecase(StaffAdminDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db),
		Access:   deletingAccess{StaffAccessRepository: repository.NewStaffAccessRepository(e.db), db: e.db},
		Stations: repository.NewStationRepository(e.db), Trips: repository.NewTripRepository(e.db),
		Clock: func() time.Time { return staffNow },
	})
	_, err := uc.AddHomeStation(t.Context(), e.admin.ID, e.staff.PublicID, st.PublicID)
	wantAppErr(t, err, apperror.ErrStationNotFound)
}

func TestStaffAdmin_AssignLocksUser(t *testing.T) {
	e := newStaffEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, bangkok(12, 8, 0))
	locked := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- e.db.InTx(t.Context(), func(ctx context.Context) error {
			if err := e.db.Conn(ctx).Exec("SELECT id FROM users WHERE id = ? FOR UPDATE", e.staff.ID).Error; err != nil {
				return err
			}
			close(locked)
			time.Sleep(100 * time.Millisecond)
			return e.db.Conn(ctx).Exec("UPDATE users SET status = 'inactive' WHERE id = ?", e.staff.ID).Error
		})
	}()
	<-locked
	_, err := e.uc.AssignTrip(t.Context(), e.admin.ID, e.staff.PublicID, trip.PublicID)
	if txErr := <-done; txErr != nil {
		t.Fatal(txErr)
	}
	wantAppErr(t, err, apperror.ErrStaffInactive)
	if n := e.count(t, "trip_staff_assignments"); n != 0 {
		t.Fatalf("rows = %d, want 0", n)
	}
}

func TestStaffAdmin_UpdatePresetAndViews(t *testing.T) {
	e := newStaffEnv(t)
	ctx := t.Context()
	trip := e.cat.Trip(t, e.cat.RouteAB, bangkok(12, 8, 0))
	if _, err := e.uc.AddHomeStation(ctx, e.admin.ID, e.staff.PublicID, e.cat.StationA.PublicID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.uc.AssignTrip(ctx, e.admin.ID, e.staff.PublicID, trip.PublicID); err != nil {
		t.Fatal(err)
	}
	sup := enums.StaffPresetSupervisor
	v, err := e.uc.Update(ctx, e.staff.PublicID, nil, &sup)
	if err != nil || v.Preset != enums.StaffPresetSupervisor || len(v.HomeStations) != 1 || v.UpcomingTrips != 1 {
		t.Fatalf("view = %+v, %v", v, err)
	}
	got, err := e.uc.Get(ctx, e.staff.PublicID)
	if err != nil || got.Preset != enums.StaffPresetSupervisor || got.Email != "staff@example.com" {
		t.Fatalf("get = %+v, %v", got, err)
	}
	chk := enums.StaffPresetChecker
	wantAppErr(t, func() error { _, err := e.uc.Update(ctx, e.customer.PublicID, nil, &chk); return err }(), apperror.ErrStaffNotFound)
	bogus := enums.StaffPreset("bogus")
	_, err = e.uc.Update(ctx, e.staff.PublicID, nil, &bogus)
	wantAppErr(t, err, apperror.Validation())

	list, total, err := e.uc.List(ctx, enums.UserStatusActive, 1, 10)
	if err != nil || total != 1 || len(list) != 1 || len(list[0].HomeStations) != 1 {
		t.Fatalf("list = %+v, %d, %v", list, total, err)
	}
	trips, total, err := e.uc.ListTrips(ctx, e.staff.PublicID, enums.StaffTripScopeUpcoming, 1, 10)
	if err != nil || total != 1 || trips[0].Trip.PublicID != trip.PublicID {
		t.Fatalf("trips = %+v, %d, %v", trips, total, err)
	}
}

// tripGoneRepo makes the unlocked trip read succeed and then deletes the
// trip, as a concurrent delete between the read and the assignment insert
// would.
type tripGoneRepo struct {
	repository.TripRepository
	db *repo.DB
}

func (r tripGoneRepo) FindByPublicID(ctx context.Context, publicID string) (*models.Trip, error) {
	trip, err := r.TripRepository.FindByPublicID(ctx, publicID)
	if err != nil {
		return nil, err
	}
	if err := r.db.Conn(ctx).Exec("DELETE FROM trip_seats WHERE trip_id = ?", trip.ID).Error; err != nil {
		return nil, err
	}
	if err := r.db.Conn(ctx).Exec("DELETE FROM trips WHERE id = ?", trip.ID).Error; err != nil {
		return nil, err
	}
	return trip, nil
}

func TestStaffAdmin_AssignTripDeletedRace(t *testing.T) {
	e := newStaffEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, bangkok(12, 8, 0))
	uc := NewStaffAdminUsecase(StaffAdminDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db), Access: repository.NewStaffAccessRepository(e.db),
		Stations: repository.NewStationRepository(e.db), Trips: tripGoneRepo{TripRepository: repository.NewTripRepository(e.db), db: e.db},
		Clock: func() time.Time { return staffNow },
	})
	_, err := uc.AssignTrip(t.Context(), e.admin.ID, e.staff.PublicID, trip.PublicID)
	wantAppErr(t, err, apperror.ErrTripNotFound)
	if n := e.count(t, "trip_staff_assignments"); n != 0 {
		t.Fatalf("assignments = %d, want 0", n)
	}
}

// fieldSet returns the field names of a VALIDATION_FAILED error.
func fieldSet(t *testing.T, err error) map[string]string {
	t.Helper()
	ae := wantAppErr(t, err, apperror.Validation())
	out := map[string]string{}
	for _, f := range ae.Fields {
		out[f.Field] = f.Code
	}
	return out
}

func (e *staffEnv) status(t *testing.T, u *models.User) (enums.UserStatus, string) {
	t.Helper()
	got, err := repository.NewUserRepository(e.db).FindByID(t.Context(), u.ID)
	if err != nil {
		t.Fatal(err)
	}
	hash := ""
	if got.PasswordHash != nil {
		hash = *got.PasswordHash
	}
	return got.Status, hash
}

func (e *staffEnv) unrevoked(t *testing.T, u *models.User) int64 {
	t.Helper()
	var n int64
	if err := e.db.Table("sessions").Where("user_id = ? AND revoked_at IS NULL", u.ID).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestStaffAdmin_Create(t *testing.T) {
	e := newStaffEnv(t)
	ctx := t.Context()
	sup := enums.StaffPresetSupervisor
	v, err := e.uc.Create(ctx, CreateStaffInput{Name: " New Staff ", Email: " New@Example.com ", Password: "password-123", Preset: &sup})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if v.Name != "New Staff" || v.Email != "new@example.com" || v.Preset != sup || v.Status != enums.UserStatusActive {
		t.Fatalf("view = %+v", v)
	}
	got, err := repository.NewUserRepository(e.db).FindByEmail(ctx, "new@example.com")
	if err != nil || got.Role != enums.RoleStaff {
		t.Fatalf("user = %+v, %v", got, err)
	}
	if _, err := e.auth.Login(ctx, LoginInput{Email: "new@example.com", Password: "password-123", App: enums.AppBackoffice}); err != nil {
		t.Fatalf("login: %v", err)
	}

	_, err = e.uc.Create(ctx, CreateStaffInput{Name: "Dup", Email: "NEW@example.com", Password: "password-123", Preset: &sup})
	wantAppErr(t, err, apperror.ErrEmailTaken)

	bogus := enums.StaffPreset("bogus")
	for _, p := range []*enums.StaffPreset{nil, &bogus} {
		_, err = e.uc.Create(ctx, CreateStaffInput{Name: "", Email: "nope", Password: "short", Preset: p})
		f := fieldSet(t, err)
		if len(f) != 4 || f["name"] != "REQUIRED" || f["email"] != "INVALID_EMAIL" || f["password"] != "TOO_SHORT" || f["preset"] == "" {
			t.Fatalf("fields = %v", f)
		}
	}
	if f := fieldSet(t, func() error {
		_, err := e.uc.Create(ctx, CreateStaffInput{Name: "Ok", Email: "ok@example.com", Password: "password-123"})
		return err
	}()); len(f) != 1 || f["preset"] != "REQUIRED" {
		t.Fatalf("missing preset fields = %v", f)
	}
	if _, err := repository.NewUserRepository(e.db).FindByEmail(ctx, "ok@example.com"); err == nil {
		t.Fatal("a user was created without a preset")
	}
}

func TestStaffAdmin_Update(t *testing.T) {
	e := newStaffEnv(t)
	ctx := t.Context()
	name, sup := "  Renamed  ", enums.StaffPresetSupervisor
	v, err := e.uc.Update(ctx, e.staff.PublicID, &name, nil)
	if err != nil || v.Name != "Renamed" || v.Preset != enums.StaffPresetChecker {
		t.Fatalf("name only = %+v, %v", v, err)
	}
	v, err = e.uc.Update(ctx, e.staff.PublicID, nil, &sup)
	if err != nil || v.Name != "Renamed" || v.Preset != sup {
		t.Fatalf("preset only = %+v, %v", v, err)
	}
	n2, chk := "Both", enums.StaffPresetChecker
	v, err = e.uc.Update(ctx, e.staff.PublicID, &n2, &chk)
	if err != nil || v.Name != "Both" || v.Preset != chk {
		t.Fatalf("both = %+v, %v", v, err)
	}
	got, _ := e.uc.Get(ctx, e.staff.PublicID)
	if got.Name != "Both" || got.Preset != chk {
		t.Fatalf("persisted = %+v", got)
	}

	_, err = e.uc.Update(ctx, e.staff.PublicID, nil, nil)
	if f := fieldSet(t, err); len(f) != 1 || f["name"] != "REQUIRED" {
		t.Fatalf("neither = %v", f)
	}
	long := strings.Repeat("ก", 101)
	_, err = e.uc.Update(ctx, e.staff.PublicID, &long, nil)
	if f := fieldSet(t, err); f["name"] != "TOO_LONG" {
		t.Fatalf("long = %v", f)
	}
	empty := "   "
	_, err = e.uc.Update(ctx, e.staff.PublicID, &empty, &sup)
	if f := fieldSet(t, err); f["name"] != "REQUIRED" {
		t.Fatalf("empty = %v", f)
	}
	got, _ = e.uc.Get(ctx, e.staff.PublicID)
	if got.Name != "Both" || got.Preset != chk {
		t.Fatalf("refused update changed data: %+v", got)
	}
}

func TestStaffAdmin_SetActive(t *testing.T) {
	e := newStaffEnv(t)
	ctx := t.Context()
	hash, _ := password.Hash("password-123")
	if err := repository.NewUserRepository(e.db).SetPasswordHash(ctx, e.staff.ID, &hash); err != nil {
		t.Fatal(err)
	}
	if _, err := e.auth.Login(ctx, LoginInput{Email: e.staff.Email, Password: "password-123", App: enums.AppBackoffice}); err != nil {
		t.Fatal(err)
	}
	if n := e.unrevoked(t, e.staff); n != 1 {
		t.Fatalf("sessions = %d, want 1", n)
	}
	v, err := e.uc.SetActive(ctx, e.staff.PublicID, false)
	if err != nil || v.Status != enums.UserStatusInactive {
		t.Fatalf("deactivate = %+v, %v", v, err)
	}
	if n := e.unrevoked(t, e.staff); n != 0 {
		t.Fatalf("unrevoked sessions = %d, want 0", n)
	}
	v, err = e.uc.SetActive(ctx, e.staff.PublicID, true)
	if err != nil || v.Status != enums.UserStatusActive {
		t.Fatalf("activate = %+v, %v", v, err)
	}
}

func TestStaffAdmin_SetPassword(t *testing.T) {
	e := newStaffEnv(t)
	ctx := t.Context()
	v, err := e.uc.SetPassword(ctx, e.staff.PublicID, "brand-new-pass")
	if err != nil || v.PublicID != e.staff.PublicID {
		t.Fatalf("set = %+v, %v", v, err)
	}
	if _, err := e.auth.Login(ctx, LoginInput{Email: e.staff.Email, Password: "brand-new-pass", App: enums.AppBackoffice}); err != nil {
		t.Fatalf("login: %v", err)
	}
	_, err = e.uc.SetPassword(ctx, e.staff.PublicID, "short")
	if f := fieldSet(t, err); f["password"] != "TOO_SHORT" {
		t.Fatalf("short = %v", f)
	}
}

func TestStaffAdmin_AccountRoutesRefuseNonStaff(t *testing.T) {
	e := newStaffEnv(t)
	ctx := t.Context()
	for _, u := range []*models.User{e.admin, e.customer} {
		beforeStatus, beforeHash := e.status(t, u)
		name, chk := "Hijack", enums.StaffPresetChecker
		check := func(label string, err error) {
			t.Helper()
			if err == nil {
				t.Fatalf("%s %s: err = nil", u.Role, label)
			}
			wantAppErr(t, err, apperror.ErrStaffNotFound)
		}
		_, err := e.uc.Update(ctx, u.PublicID, &name, &chk)
		check("update", err)
		_, err = e.uc.SetActive(ctx, u.PublicID, false)
		check("deactivate", err)
		_, err = e.uc.SetActive(ctx, u.PublicID, true)
		check("activate", err)
		_, err = e.uc.SetPassword(ctx, u.PublicID, "hijacked-pass")
		check("password", err)
		gotStatus, gotHash := e.status(t, u)
		if gotStatus != beforeStatus || gotHash != beforeHash {
			t.Fatalf("%s changed: %s/%s", u.Role, gotStatus, gotHash)
		}
		got, _ := repository.NewUserRepository(e.db).FindByID(ctx, u.ID)
		if got.Name != u.Name || got.StaffPreset != nil {
			t.Fatalf("%s name/preset changed: %+v", u.Role, got)
		}
	}
}
