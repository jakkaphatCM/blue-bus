package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// StaffRow is a staff user with the number of upcoming extra trips assigned
// to them (departing at or after the `from` given to the query, not cancelled).
type StaffRow struct {
	User          models.User
	UpcomingTrips int
}

// HomeStationRow is one home station of a staff member. AssignedByName is nil
// once the assigning user is deleted.
type HomeStationRow struct {
	UserID         uint
	Station        models.Station
	AssignedAt     time.Time
	AssignedByName *string
}

// TripAssignmentRow is one extra trip assigned to a staff member.
type TripAssignmentRow struct {
	Trip           TripDetailRow
	AssignedAt     time.Time
	AssignedByName *string
}

// StaffAccessRepository reads and writes staff presets, home stations and trip
// assignments, and answers whether a user may work a trip. Lookups that match
// nothing return ErrNotFound.
type StaffAccessRepository interface {
	// ListStaff returns staff users (role staff only) with the given status,
	// ordered by name, id, and the total matching the filter.
	ListStaff(ctx context.Context, status enums.UserStatus, from time.Time, offset, limit int) ([]StaffRow, int64, error)
	// FindStaffByPublicID returns one staff user; a non-staff user is ErrNotFound.
	FindStaffByPublicID(ctx context.Context, publicID string, from time.Time) (*StaffRow, error)
	SetPreset(ctx context.Context, userID uint, preset enums.StaffPreset) error
	// HomeStations returns each user's home stations ordered by province, name_th (ThaiCollate), id.
	HomeStations(ctx context.Context, userIDs []uint) (map[uint][]HomeStationRow, error)
	// AddHomeStation and AssignTrip are idempotent.
	AddHomeStation(ctx context.Context, userID, stationID, by uint, at time.Time) error
	// RemoveHomeStation and UnassignTrip succeed when the row is already gone.
	RemoveHomeStation(ctx context.Context, userID, stationID uint) error
	AssignTrip(ctx context.Context, userID, tripID, by uint, at time.Time) error
	UnassignTrip(ctx context.Context, userID, tripID uint) error
	// DeleteTripAssignments removes every staff assignment of the trip (the
	// FK is RESTRICT); used when the trip itself is deleted.
	DeleteTripAssignments(ctx context.Context, tripID uint) error
	FindTripAssignment(ctx context.Context, userID, tripID uint) (*TripAssignmentRow, error)
	// ListTripAssignments lists a user's extra trips: upcoming (departure >=
	// from) ascending, past descending. Cancelled trips are included.
	ListTripAssignments(ctx context.Context, userID uint, scope enums.StaffTripScope, from time.Time, offset, limit int) ([]TripAssignmentRow, int64, error)
	// AssignedTripIDs returns which of tripIDs are assigned to the user.
	AssignedTripIDs(ctx context.Context, userID uint, tripIDs []uint) (map[uint]bool, error)
	HomeStationIDs(ctx context.Context, userID uint) (map[uint]bool, error)
	// CanAccessTrip reports whether StaffTripScope(user) selects the trip.
	CanAccessTrip(ctx context.Context, user models.User, tripID uint) (bool, error)
	// TripCoverage lists the active Checkers who cover the trip without an
	// Admin acting: those whose home station is the trip's origin ("home_station")
	// and those assigned to it ("assigned"), one row per user (home station
	// wins), ordered by name, id. Supervisors cover every trip and are not listed.
	TripCoverage(ctx context.Context, tripID uint) ([]CoverageRow, error)
}

// CoverageRow is one Checker who covers a trip. Via is "home_station" or "assigned".
type CoverageRow struct {
	UserPublicID string
	Name         string
	Preset       enums.StaffPreset
	Via          string
}

// StaffTripScope is the only definition of which trips a user may work: a
// supervisor sees every trip, a checker sees trips departing from a home
// station plus trips assigned to them, anyone else sees none. Columns are
// qualified with "trips.", under the same rules as BookableTrips.
//
// The trip picker's CoveredByHomeStation and Assigned hints in
// TripAdminUsecase.TripsForDay mirror this rule in Go and must be updated
// alongside it.
func StaffTripScope(user models.User) repo.Scope {
	return func(q *gorm.DB) *gorm.DB {
		if user.Role != enums.RoleStaff || user.StaffPreset == nil {
			return q.Where("false")
		}
		switch *user.StaffPreset {
		case enums.StaffPresetSupervisor:
			return q
		case enums.StaffPresetChecker:
			return q.Where(`(EXISTS (SELECT 1 FROM routes r JOIN staff_home_stations h ON h.station_id = r.origin_station_id
					WHERE r.id = trips.route_id AND h.user_id = ?)
				OR EXISTS (SELECT 1 FROM trip_staff_assignments a WHERE a.trip_id = trips.id AND a.user_id = ?))`,
				user.ID, user.ID)
		default:
			return q.Where("false")
		}
	}
}
