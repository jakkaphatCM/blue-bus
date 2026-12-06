package usecase

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// StaffView is one staff member as an Admin sees them. UpcomingTrips counts
// their extra assigned trips departing from the start of today, not cancelled.
type StaffView struct {
	PublicID      string
	Name          string
	Email         string
	Preset        enums.StaffPreset
	Status        enums.UserStatus
	HomeStations  []HomeStationView
	UpcomingTrips int
}

// HomeStationView is one home station of a staff member. AssignedByName is
// nil once the assigning user is deleted.
type HomeStationView struct {
	Station        StationRef
	AssignedAt     time.Time
	AssignedByName *string
}

// AdminTripView is a trip as the staff screens list it.
type AdminTripView struct {
	PublicID    string
	DepartureAt time.Time
	ArrivalAt   time.Time
	Status      enums.TripStatus
	Origin      StationRef
	Destination StationRef
	BusPlate    string
}

// TripAssignmentView is one extra trip assigned to a staff member.
type TripAssignmentView struct {
	Trip           AdminTripView
	AssignedAt     time.Time
	AssignedByName *string
}

// PickerTripView is a trip in the assignment picker. NotAssignableReason is
// set (cancelled, completed, past) exactly when Assignable is false.
// Assigned and CoveredByHomeStation are false when no staff member is given.
type PickerTripView struct {
	Trip                 AdminTripView
	Assignable           bool
	NotAssignableReason  *string
	Assigned             bool
	CoveredByHomeStation bool
}

// StaffAdminUsecase lets an Admin manage staff presets, home stations and
// extra trip assignments. Callers check the Admin role; adminID is the acting
// Admin's user ID and every other ID is a public ID.
type StaffAdminUsecase interface {
	// List returns one page of staff with the given status, and the total.
	List(ctx context.Context, status enums.UserStatus, page, perPage int) ([]StaffView, int64, error)
	// Get returns one staff member; a non-staff user is ErrStaffNotFound.
	Get(ctx context.Context, staffID string) (*StaffView, error)
	SetPreset(ctx context.Context, staffID string, preset enums.StaffPreset) (*StaffView, error)
	// AddHomeStation and AssignTrip are idempotent and refuse inactive staff.
	AddHomeStation(ctx context.Context, adminID uint, staffID, stationID string) (*HomeStationView, error)
	RemoveHomeStation(ctx context.Context, staffID, stationID string) error
	ListTrips(ctx context.Context, staffID string, scope enums.StaffTripScope, page, perPage int) ([]TripAssignmentView, int64, error)
	AssignTrip(ctx context.Context, adminID uint, staffID, tripID string) (*TripAssignmentView, error)
	UnassignTrip(ctx context.Context, staffID, tripID string) error
	// TripsForDay lists every trip departing on date (YYYY-MM-DD, Bangkok).
	// staffID is optional.
	TripsForDay(ctx context.Context, date string, staffID string) ([]PickerTripView, error)
}

// StaffAdminDeps are the staff admin usecase's collaborators.
type StaffAdminDeps struct {
	Tx       TxRunner
	Users    repository.UserRepository
	Access   repository.StaffAccessRepository
	Stations repository.StationRepository
	Trips    repository.TripRepository
	Clock    clock.Clock
}

func NewStaffAdminUsecase(d StaffAdminDeps) StaffAdminUsecase {
	return &staffAdminUsecase{d: d}
}
