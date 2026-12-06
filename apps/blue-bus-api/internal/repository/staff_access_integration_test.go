//go:build integration

package repository_test

import (
	"strings"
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
		set      string // trips the scope must return: any of ab, ba, ab2, ba2
	}{
		{"supervisor nothing set", enums.StaffPresetSupervisor, "", false, false, "AB", true, "ab ba ab2 ba2"},
		{"checker nothing", enums.StaffPresetChecker, "", false, false, "AB", false, ""},
		{"checker home A trip A to B", enums.StaffPresetChecker, "", true, false, "AB", true, "ab ab2"},
		{"checker home A trip B to A", enums.StaffPresetChecker, "", true, false, "BA", false, "ab ab2"},
		{"checker assigned B to A", enums.StaffPresetChecker, "", false, true, "BA", true, "ba"},
		{"checker home A plus assigned B to A", enums.StaffPresetChecker, "", true, true, "BA", true, "ab ab2 ba"},
		{"customer", enums.StaffPresetChecker, "customer", false, false, "AB", false, ""},
		{"admin", enums.StaffPresetChecker, "admin", false, false, "AB", false, ""},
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
			ab2 := cat.Trip(t, cat.RouteAB, dep.Add(6*time.Hour))
			ba2 := cat.Trip(t, cat.RouteBA, dep.Add(9*time.Hour))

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

			// The scope must return exactly the expected trips.
			named := map[string]*models.Trip{"ab": ab, "ba": ba, "ab2": ab2, "ba2": ba2}
			wantIDs := map[uint]bool{}
			for _, n := range strings.Fields(tc.set) {
				wantIDs[named[n].ID] = true
			}
			var scoped []models.Trip
			if err := db.Model(&models.Trip{}).Scopes(repository.StaffTripScope(*user)).Find(&scoped).Error; err != nil {
				t.Fatal(err)
			}
			if len(scoped) != len(wantIDs) {
				t.Fatalf("scope returned %d trips, want %d (%s)", len(scoped), len(wantIDs), tc.set)
			}
			for _, s := range scoped {
				if !wantIDs[s.ID] {
					t.Fatalf("scope returned unexpected trip %d", s.ID)
				}
			}
			for name, tr := range named {
				can, err := access.CanAccessTrip(ctx, *user, tr.ID)
				if err != nil || can != wantIDs[tr.ID] {
					t.Fatalf("CanAccessTrip(%s) = %v, %v; want %v", name, can, err, wantIDs[tr.ID])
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

func TestStaffAccess_ScopeComposesWithBookableTrips(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	access := repository.NewStaffAccessRepository(db)
	now := time.Now().UTC()
	dep := now.Add(48 * time.Hour)
	open1 := cat.Trip(t, cat.RouteAB, dep)
	closed := cat.Trip(t, cat.RouteAB, dep.Add(3*time.Hour), func(tr *models.Trip) { tr.BookingOpen = false })
	open2 := cat.Trip(t, cat.RouteAB, dep.Add(6*time.Hour))
	cat.Trip(t, cat.RouteBA, dep.Add(9*time.Hour)) // bookable but not the checker's

	user := newStaff(t, db, "s@example.com", "S", enums.StaffPresetChecker)
	if err := access.AddHomeStation(ctx, user.ID, cat.StationA.ID, user.ID, now); err != nil {
		t.Fatal(err)
	}
	var got []models.Trip
	err := db.Model(&models.Trip{}).Scopes(repository.StaffTripScope(*user), repository.BookableTrips(now)).Find(&got).Error
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("composed query returned %d trips, want 2", len(got))
	}
	for _, tr := range got {
		if tr.ID != open1.ID && tr.ID != open2.ID {
			t.Fatalf("unexpected trip %d (closed trip is %d)", tr.ID, closed.ID)
		}
	}
}

func TestFindByPublicID_AnyStatus(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, time.Now().UTC().Add(48*time.Hour), func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })
	mustExec(t, db, "UPDATE stations SET status = 'inactive' WHERE id = ?", cat.StationA.ID)

	st, err := repository.NewStationRepository(db).FindByPublicID(ctx, cat.StationA.PublicID)
	if err != nil || st.ID != cat.StationA.ID {
		t.Fatalf("station = %v, %v; want inactive station found", st, err)
	}
	tr, err := repository.NewTripRepository(db).FindByPublicID(ctx, trip.PublicID)
	if err != nil || tr.ID != trip.ID || tr.Status != enums.TripStatusCancelled {
		t.Fatalf("trip = %v, %v; want cancelled trip found", tr, err)
	}
	if _, err := repository.NewStationRepository(db).FindByPublicID(ctx, id.New()); err != repository.ErrNotFound {
		t.Fatalf("unknown station err = %v, want ErrNotFound", err)
	}
	if _, err := repository.NewTripRepository(db).FindByPublicID(ctx, id.New()); err != repository.ErrNotFound {
		t.Fatalf("unknown trip err = %v, want ErrNotFound", err)
	}
}

// The principal's user comes from FindAuthContext (usecase Authenticate passes
// it through), so access decisions only work if it carries the staff preset.
func TestStaffAccess_AuthContextUserCarriesPresetAndGrantsAccess(t *testing.T) {
	cases := []struct {
		name     string
		preset   enums.StaffPreset
		homeA    bool
		wantAB   bool
		wantBA   bool
		wantNone bool
	}{
		{"checker home A", enums.StaffPresetChecker, true, true, false, false},
		{"supervisor", enums.StaffPresetSupervisor, false, true, true, false},
		{"checker nothing", enums.StaffPresetChecker, false, false, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, ctx := setup(t)
			cat := testsupport.NewCatalogue(t, db)
			access := repository.NewStaffAccessRepository(db)
			dep := time.Now().UTC().Add(48 * time.Hour)
			ab := cat.Trip(t, cat.RouteAB, dep)
			ba := cat.Trip(t, cat.RouteBA, dep.Add(3*time.Hour))

			staff := newStaff(t, db, "ctx-staff@example.com", "S", tc.preset)
			if tc.homeA {
				if err := access.AddHomeStation(ctx, staff.ID, cat.StationA.ID, staff.ID, dep); err != nil {
					t.Fatal(err)
				}
			}
			s := newSession(t, db, staff.ID, "staff-ctx", sessionOpts{})
			ac, err := repository.NewSessionRepository(db).FindAuthContext(ctx, s.PublicID, fixedNow)
			if err != nil {
				t.Fatal(err)
			}
			if ac.User.StaffPreset == nil || *ac.User.StaffPreset != tc.preset {
				t.Fatalf("auth context StaffPreset = %v, want %q", ac.User.StaffPreset, tc.preset)
			}
			gotAB, err := access.CanAccessTrip(ctx, ac.User, ab.ID)
			if err != nil || gotAB != tc.wantAB {
				t.Fatalf("CanAccessTrip(AB) = %v, %v; want %v", gotAB, err, tc.wantAB)
			}
			gotBA, err := access.CanAccessTrip(ctx, ac.User, ba.ID)
			if err != nil || gotBA != tc.wantBA {
				t.Fatalf("CanAccessTrip(BA) = %v, %v; want %v", gotBA, err, tc.wantBA)
			}
		})
	}
}
