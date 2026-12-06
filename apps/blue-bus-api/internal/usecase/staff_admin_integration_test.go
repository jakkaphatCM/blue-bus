//go:build integration

package usecase

import (
	"context"
	"sync"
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

// staffNow is 09:00 on 10 Dec in Bangkok.
var staffNow = bangkok(10, 9, 0)

type staffEnv struct {
	db       *repo.DB
	cat      *testsupport.Catalogue
	uc       StaffAdminUsecase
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
	e.uc = NewStaffAdminUsecase(StaffAdminDeps{
		Tx: db, Users: repository.NewUserRepository(db), Access: repository.NewStaffAccessRepository(db),
		Stations: repository.NewStationRepository(db), Trips: repository.NewTripRepository(db),
		Clock: func() time.Time { return staffNow },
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
		v.Trip.Origin.PublicID != e.cat.StationA.PublicID {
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

func TestStaffAdmin_TripsForDay(t *testing.T) {
	e := newStaffEnv(t)
	ctx := t.Context()
	ab := e.cat.Trip(t, e.cat.RouteAB, bangkok(12, 8, 0))
	ba := e.cat.Trip(t, e.cat.RouteBA, bangkok(12, 9, 0))
	cx := e.cat.Trip(t, e.cat.RouteAB, bangkok(12, 10, 0), func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })
	e.cat.Trip(t, e.cat.RouteAB, bangkok(13, 8, 0)) // another day
	if _, err := e.uc.AddHomeStation(ctx, e.admin.ID, e.staff.PublicID, e.cat.StationA.PublicID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.uc.AssignTrip(ctx, e.admin.ID, e.staff.PublicID, ba.PublicID); err != nil {
		t.Fatal(err)
	}

	got, err := e.uc.TripsForDay(ctx, "2026-12-12", e.staff.PublicID)
	if err != nil || len(got) != 3 {
		t.Fatalf("got %d trips, err %v; want 3", len(got), err)
	}
	by := map[string]PickerTripView{}
	for _, p := range got {
		by[p.Trip.PublicID] = p
	}
	if p := by[ab.PublicID]; !p.Assignable || p.Assigned || !p.CoveredByHomeStation {
		t.Fatalf("ab = %+v", p)
	}
	if p := by[ba.PublicID]; !p.Assignable || !p.Assigned || p.CoveredByHomeStation {
		t.Fatalf("ba = %+v", p)
	}
	if p := by[cx.PublicID]; p.Assignable || p.NotAssignableReason == nil || *p.NotAssignableReason != "cancelled" {
		t.Fatalf("cancelled = %+v", p)
	}

	noStaff, err := e.uc.TripsForDay(ctx, "2026-12-12", "")
	if err != nil || len(noStaff) != 3 {
		t.Fatalf("no staff: %d, %v", len(noStaff), err)
	}
	for _, p := range noStaff {
		if p.Assigned || p.CoveredByHomeStation {
			t.Fatalf("flags set without staff: %+v", p)
		}
	}
	past, err := e.uc.TripsForDay(ctx, "2026-12-09", "")
	if err != nil || len(past) != 0 {
		t.Fatalf("past day: %v, %v", past, err)
	}
	_, err = e.uc.TripsForDay(ctx, "2026-12-12", id.New())
	wantAppErr(t, err, apperror.ErrStaffNotFound)

	for _, bad := range []string{"12/12/2026", ""} {
		_, err = e.uc.TripsForDay(ctx, bad, "")
		wantAppErr(t, err, apperror.Validation())
	}
	_, err = e.uc.TripsForDay(ctx, "nope", "")
	ae := asAppError(t, err)
	if len(ae.Fields) != 1 || ae.Fields[0].Field != "date" || ae.Fields[0].Code != "INVALID_VALUE" {
		t.Fatalf("fields = %+v", ae.Fields)
	}
}

func TestStaffAdmin_SetPreset(t *testing.T) {
	e := newStaffEnv(t)
	ctx := t.Context()
	trip := e.cat.Trip(t, e.cat.RouteAB, bangkok(12, 8, 0))
	if _, err := e.uc.AddHomeStation(ctx, e.admin.ID, e.staff.PublicID, e.cat.StationA.PublicID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.uc.AssignTrip(ctx, e.admin.ID, e.staff.PublicID, trip.PublicID); err != nil {
		t.Fatal(err)
	}
	v, err := e.uc.SetPreset(ctx, e.staff.PublicID, enums.StaffPresetSupervisor)
	if err != nil || v.Preset != enums.StaffPresetSupervisor || len(v.HomeStations) != 1 || v.UpcomingTrips != 1 {
		t.Fatalf("view = %+v, %v", v, err)
	}
	got, err := e.uc.Get(ctx, e.staff.PublicID)
	if err != nil || got.Preset != enums.StaffPresetSupervisor || got.Email != "staff@example.com" {
		t.Fatalf("get = %+v, %v", got, err)
	}
	wantAppErr(t, func() error { _, err := e.uc.SetPreset(ctx, e.customer.PublicID, enums.StaffPresetChecker); return err }(), apperror.ErrStaffNotFound)
	_, err = e.uc.SetPreset(ctx, e.staff.PublicID, "bogus")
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
