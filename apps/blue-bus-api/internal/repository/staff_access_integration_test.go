//go:build integration

package repository_test

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func newStaff(t *testing.T, db *repo.DB, email, name string, preset enums.StaffPreset) *models.User {
	t.Helper()
	u := &models.User{PublicID: id.New(), Name: name, Email: email, Role: enums.RoleStaff, Status: enums.UserStatusActive}
	if err := repository.NewUserRepository(db).Create(t.Context(), u); err != nil {
		t.Fatalf("create staff %s: %v", email, err)
	}
	if preset != enums.StaffPresetChecker {
		if err := repository.NewStaffAccessRepository(db).SetPreset(t.Context(), u.ID, preset); err != nil {
			t.Fatalf("set preset: %v", err)
		}
		u.StaffPreset = &preset
	}
	return u
}

func staffRowCount(t *testing.T, db *repo.DB, table string) int64 {
	t.Helper()
	var n int64
	if err := db.Table(table).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestStaffAccess_CanAccessTrip(t *testing.T) {
	cases := []struct {
		name     string
		preset   enums.StaffPreset
		role     string // "", "customer" or "admin" replaces the staff user
		homeA    bool
		assignBA bool
		trip     string // "AB" or "BA"
		want     bool
	}{
		{"supervisor nothing set", enums.StaffPresetSupervisor, "", false, false, "AB", true},
		{"checker nothing", enums.StaffPresetChecker, "", false, false, "AB", false},
		{"checker home A trip A to B", enums.StaffPresetChecker, "", true, false, "AB", true},
		{"checker home A trip B to A", enums.StaffPresetChecker, "", true, false, "BA", false},
		{"checker assigned B to A", enums.StaffPresetChecker, "", false, true, "BA", true},
		{"customer", enums.StaffPresetChecker, "customer", false, false, "AB", false},
		{"admin", enums.StaffPresetChecker, "admin", false, false, "AB", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, ctx := setup(t)
			cat := testsupport.NewCatalogue(t, db)
			access := repository.NewStaffAccessRepository(db)
			dep := time.Now().UTC().Add(48 * time.Hour)
			ab := cat.Trip(t, cat.RouteAB, dep)
			ba := cat.Trip(t, cat.RouteBA, dep.Add(3*time.Hour))
			// Extra trips so the scope is also checked against non-matching rows.
			cat.Trip(t, cat.RouteAB, dep.Add(6*time.Hour))
			cat.Trip(t, cat.RouteBA, dep.Add(9*time.Hour))

			user := newStaff(t, db, "s@example.com", "S", tc.preset)
			switch tc.role {
			case "customer":
				user = newUser(t, db, "c@example.com")
			case "admin":
				user = newUser(t, db, "a@example.com")
				mustExec(t, db, "UPDATE users SET role = 'admin' WHERE id = ?", user.ID)
				user.Role = enums.RoleAdmin
			}
			if tc.homeA && tc.role == "" {
				if err := access.AddHomeStation(ctx, user.ID, cat.StationA.ID, user.ID, dep); err != nil {
					t.Fatal(err)
				}
			}
			if tc.assignBA && tc.role == "" {
				if err := access.AssignTrip(ctx, user.ID, ba.ID, user.ID, dep); err != nil {
					t.Fatal(err)
				}
			}

			trip := ab
			if tc.trip == "BA" {
				trip = ba
			}
			got, err := access.CanAccessTrip(ctx, *user, trip.ID)
			if err != nil || got != tc.want {
				t.Fatalf("CanAccessTrip = %v, %v; want %v", got, err, tc.want)
			}

			// StaffTripScope must select exactly the trips CanAccessTrip allows.
			var all []models.Trip
			if err := db.Find(&all).Error; err != nil {
				t.Fatal(err)
			}
			var scoped []models.Trip
			if err := db.Model(&models.Trip{}).Scopes(repository.StaffTripScope(*user)).Find(&scoped).Error; err != nil {
				t.Fatal(err)
			}
			inScope := map[uint]bool{}
			for _, s := range scoped {
				inScope[s.ID] = true
			}
			for _, tr := range all {
				can, err := access.CanAccessTrip(ctx, *user, tr.ID)
				if err != nil || can != inScope[tr.ID] {
					t.Fatalf("trip %d: CanAccessTrip=%v (%v), in scope=%v", tr.ID, can, err, inScope[tr.ID])
				}
			}
		})
	}
}

func TestStaffAccess_AddRemoveIdempotent(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	access := repository.NewStaffAccessRepository(db)
	staff := newStaff(t, db, "s@example.com", "S", enums.StaffPresetChecker)
	trip := cat.Trip(t, cat.RouteAB, time.Now().UTC().Add(48*time.Hour))
	now := time.Now().UTC()

	for range 2 {
		if err := access.AddHomeStation(ctx, staff.ID, cat.StationA.ID, staff.ID, now); err != nil {
			t.Fatal(err)
		}
		if err := access.AssignTrip(ctx, staff.ID, trip.ID, staff.ID, now); err != nil {
			t.Fatal(err)
		}
	}
	if n := staffRowCount(t, db, "staff_home_stations"); n != 1 {
		t.Fatalf("home stations = %d, want 1", n)
	}
	if n := staffRowCount(t, db, "trip_staff_assignments"); n != 1 {
		t.Fatalf("assignments = %d, want 1", n)
	}
	for range 2 {
		if err := access.RemoveHomeStation(ctx, staff.ID, cat.StationA.ID); err != nil {
			t.Fatalf("remove station: %v", err)
		}
		if err := access.UnassignTrip(ctx, staff.ID, trip.ID); err != nil {
			t.Fatalf("unassign: %v", err)
		}
	}
	if staffRowCount(t, db, "staff_home_stations") != 0 || staffRowCount(t, db, "trip_staff_assignments") != 0 {
		t.Fatal("rows remain after removal")
	}
}

func TestStaffAccess_ListStaffAndCounts(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	access := repository.NewStaffAccessRepository(db)
	from := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Microsecond)

	zed := newStaff(t, db, "z@example.com", "Zed", enums.StaffPresetChecker)
	amy := newStaff(t, db, "a@example.com", "Amy", enums.StaffPresetSupervisor)
	off := newStaff(t, db, "o@example.com", "Off", enums.StaffPresetChecker)
	mustExec(t, db, "UPDATE users SET status = 'inactive' WHERE id = ?", off.ID)
	cust := newUser(t, db, "c@example.com")
	adm := newUser(t, db, "adm@example.com")
	mustExec(t, db, "UPDATE users SET role = 'admin' WHERE id = ?", adm.ID)
	_ = cust

	atFrom := cat.Trip(t, cat.RouteAB, from)
	before := cat.Trip(t, cat.RouteBA, from.Add(-time.Microsecond)) // departs just before from
	cancelled := cat.Trip(t, cat.RouteAB, from.Add(5*time.Hour), func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })
	for _, tr := range []*models.Trip{atFrom, before, cancelled} {
		if err := access.AssignTrip(ctx, zed.ID, tr.ID, adm.ID, from); err != nil {
			t.Fatal(err)
		}
	}

	rows, total, err := access.ListStaff(ctx, enums.UserStatusActive, from, 0, 10)
	if err != nil || total != 2 || len(rows) != 2 {
		t.Fatalf("ListStaff = %d rows, total %d, %v", len(rows), total, err)
	}
	if rows[0].User.ID != amy.ID || rows[1].User.ID != zed.ID {
		t.Fatalf("order = %s, %s", rows[0].User.Name, rows[1].User.Name)
	}
	if rows[0].UpcomingTrips != 0 || rows[1].UpcomingTrips != 1 {
		t.Fatalf("upcoming = %d, %d; want 0, 1", rows[0].UpcomingTrips, rows[1].UpcomingTrips)
	}

	one, err := access.FindStaffByPublicID(ctx, zed.PublicID, from)
	if err != nil || one.UpcomingTrips != 1 {
		t.Fatalf("FindStaffByPublicID = %+v, %v", one, err)
	}
	if _, err := access.FindStaffByPublicID(ctx, cust.PublicID, from); err != repository.ErrNotFound {
		t.Fatalf("customer = %v, want ErrNotFound", err)
	}
	if _, err := access.FindStaffByPublicID(ctx, "missing", from); err != repository.ErrNotFound {
		t.Fatalf("missing = %v, want ErrNotFound", err)
	}
}

func TestStaffAccess_ListTripAssignments(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	access := repository.NewStaffAccessRepository(db)
	staff := newStaff(t, db, "s@example.com", "S", enums.StaffPresetChecker)
	admin := newUser(t, db, "adm@example.com")
	mustExec(t, db, "UPDATE users SET role = 'admin', name = 'Boss' WHERE id = ?", admin.ID)
	from := time.Now().UTC().Truncate(time.Microsecond)

	p1 := cat.Trip(t, cat.RouteAB, from.Add(-48*time.Hour))
	p2 := cat.Trip(t, cat.RouteBA, from.Add(-24*time.Hour))
	u1 := cat.Trip(t, cat.RouteAB, from.Add(24*time.Hour))
	u2 := cat.Trip(t, cat.RouteBA, from.Add(48*time.Hour), func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })
	for _, tr := range []*models.Trip{p1, p2, u1, u2} {
		if err := access.AssignTrip(ctx, staff.ID, tr.ID, admin.ID, from); err != nil {
			t.Fatal(err)
		}
	}

	ids := func(rows []repository.TripAssignmentRow) []uint {
		out := make([]uint, len(rows))
		for i, r := range rows {
			out[i] = r.Trip.Trip.ID
		}
		return out
	}
	eq := func(got []uint, want ...uint) bool {
		if len(got) != len(want) {
			return false
		}
		for i := range got {
			if got[i] != want[i] {
				return false
			}
		}
		return true
	}

	up, total, err := access.ListTripAssignments(ctx, staff.ID, enums.StaffTripScopeUpcoming, from, 0, 10)
	if err != nil || total != 2 || !eq(ids(up), u1.ID, u2.ID) {
		t.Fatalf("upcoming = %v total %d, %v", ids(up), total, err)
	}
	if up[0].AssignedByName == nil || *up[0].AssignedByName != "Boss" {
		t.Fatalf("assigned by = %v", up[0].AssignedByName)
	}
	if up[0].Trip.Origin.ID != cat.StationA.ID || up[0].Trip.Destination.ID != cat.StationB.ID || up[0].Trip.BusPlate == "" {
		t.Fatalf("detail = %+v", up[0].Trip)
	}
	past, total, err := access.ListTripAssignments(ctx, staff.ID, enums.StaffTripScopePast, from, 0, 10)
	if err != nil || total != 2 || !eq(ids(past), p2.ID, p1.ID) {
		t.Fatalf("past = %v total %d, %v", ids(past), total, err)
	}
	page, total, err := access.ListTripAssignments(ctx, staff.ID, enums.StaffTripScopeUpcoming, from, 1, 1)
	if err != nil || total != 2 || !eq(ids(page), u2.ID) {
		t.Fatalf("page = %v total %d, %v", ids(page), total, err)
	}

	one, err := access.FindTripAssignment(ctx, staff.ID, u1.ID)
	if err != nil || one.AssignedByName == nil {
		t.Fatalf("FindTripAssignment = %+v, %v", one, err)
	}
	if _, err := access.FindTripAssignment(ctx, admin.ID, u1.ID); err != repository.ErrNotFound {
		t.Fatalf("missing = %v, want ErrNotFound", err)
	}

	got, err := access.AssignedTripIDs(ctx, staff.ID, []uint{p1.ID, u1.ID, 999999})
	if err != nil || len(got) != 2 || !got[p1.ID] || !got[u1.ID] {
		t.Fatalf("AssignedTripIDs = %v, %v", got, err)
	}

	mustExec(t, db, "DELETE FROM users WHERE id = ?", admin.ID)
	one, err = access.FindTripAssignment(ctx, staff.ID, u1.ID)
	if err != nil || one.AssignedByName != nil {
		t.Fatalf("after assigner deleted = %+v, %v", one, err)
	}
}

func TestStaffAccess_HomeStations(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	access := repository.NewStaffAccessRepository(db)
	staff := newStaff(t, db, "s@example.com", "S", enums.StaffPresetChecker)
	other := newStaff(t, db, "o@example.com", "O", enums.StaffPresetChecker)
	now := time.Now().UTC()
	for _, s := range []*models.Station{cat.StationB, cat.StationA} {
		if err := access.AddHomeStation(ctx, staff.ID, s.ID, staff.ID, now); err != nil {
			t.Fatal(err)
		}
	}
	got, err := access.HomeStations(ctx, []uint{staff.ID, other.ID})
	if err != nil || len(got[staff.ID]) != 2 || len(got[other.ID]) != 0 {
		t.Fatalf("HomeStations = %v, %v", got, err)
	}
	if got[staff.ID][0].Station.ID != cat.StationA.ID || got[staff.ID][0].AssignedByName == nil {
		t.Fatalf("first = %+v", got[staff.ID][0])
	}
	idsSet, err := access.HomeStationIDs(ctx, staff.ID)
	if err != nil || len(idsSet) != 2 || !idsSet[cat.StationA.ID] {
		t.Fatalf("HomeStationIDs = %v, %v", idsSet, err)
	}
}

func TestStaffAccess_UserDeleteCascades(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	access := repository.NewStaffAccessRepository(db)
	staff := newStaff(t, db, "s@example.com", "S", enums.StaffPresetChecker)
	trip := cat.Trip(t, cat.RouteAB, time.Now().UTC().Add(48*time.Hour))
	now := time.Now().UTC()
	if err := access.AddHomeStation(ctx, staff.ID, cat.StationA.ID, staff.ID, now); err != nil {
		t.Fatal(err)
	}
	if err := access.AssignTrip(ctx, staff.ID, trip.ID, staff.ID, now); err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, "DELETE FROM users WHERE id = ?", staff.ID)
	if staffRowCount(t, db, "staff_home_stations") != 0 || staffRowCount(t, db, "trip_staff_assignments") != 0 {
		t.Fatal("rows remain after user delete")
	}
}

func TestTripRepo_ListDepartingBetween(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	from := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Hour)
	to := from.Add(24 * time.Hour)

	last := cat.Trip(t, cat.RouteBA, to.Add(-time.Microsecond))
	first := cat.Trip(t, cat.RouteAB, from)
	cancelled := cat.Trip(t, cat.RouteAB, from.Add(time.Hour), func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })
	cat.Trip(t, cat.RouteAB, to)

	rows, err := repository.NewTripRepository(db).ListDepartingBetween(ctx, from, to)
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows = %d, %v", len(rows), err)
	}
	for i, want := range []*models.Trip{first, cancelled, last} {
		if rows[i].Trip.ID != want.ID {
			t.Fatalf("row %d = trip %d, want %d", i, rows[i].Trip.ID, want.ID)
		}
	}
	if rows[0].Origin.ID != cat.StationA.ID || rows[0].Destination.ID != cat.StationB.ID || rows[0].BusPlate == "" {
		t.Fatalf("detail = %+v", rows[0])
	}
}
