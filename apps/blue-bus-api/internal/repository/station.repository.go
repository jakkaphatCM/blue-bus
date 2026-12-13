package repository

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// ThaiCollate sorts a text key in Thai dictionary order (a leading vowel
// เ แ โ ใ ไ is skipped, so เชียงราย sorts under ช). The database's own
// collation sorts by code point and puts those names last. The ICU
// collation ships with the postgres image (built with ICU).
const ThaiCollate = `COLLATE "th-TH-x-icu"`

// StationRepository reads and writes stations. Names are unique within a
// province, ignoring case and surrounding spaces; a clash returns
// ErrStationNameTHTaken or ErrStationNameENTaken, by the violated index. Two provinces may share a name (e.g. "บขส. 2").
type StationRepository interface {
	Create(ctx context.Context, s *models.Station) error
	// FindByName matches province and name_th, each ignoring case and
	// surrounding spaces, and returns ErrNotFound when no station matches.
	FindByName(ctx context.Context, province, nameTH string) (*models.Station, error)
	// Rename sets name_th and name_en of s (and of its row); a clash returns
	// ErrStationNameTHTaken or ErrStationNameENTaken.
	Rename(ctx context.Context, s *models.Station, nameTH string, nameEN *string) error
	// ListActive returns the active stations ordered by name_th (ThaiCollate), id.
	ListActive(ctx context.Context) ([]models.Station, error)
	// FindByPublicID returns the station whatever its status, or ErrNotFound.
	FindByPublicID(ctx context.Context, publicID string) (*models.Station, error)
	// FindActiveByPublicID returns ErrNotFound when the station is missing or
	// inactive.
	FindActiveByPublicID(ctx context.Context, publicID string) (*models.Station, error)

	// ListAdmin lists stations ordered by province, name_th (ThaiCollate), id, with the
	// tab counts (q applies to them, the status filter does not).
	ListAdmin(ctx context.Context, q CatalogueQuery) ([]StationListRow, StatusCounts, error)
	// Usage returns the routes using the station in either direction (in
	// loadRouteRows order) and the staff with it as a home station (by name).
	Usage(ctx context.Context, stationID uint) (StationUsage, error)
	// FindByPublicIDForUpdate locks the station row FOR UPDATE, or returns
	// ErrNotFound.
	FindByPublicIDForUpdate(ctx context.Context, publicID string) (*models.Station, error)
	// LockForShare locks the stations FOR SHARE in id order and returns those
	// found, ordered by id.
	LockForShare(ctx context.Context, ids []uint) ([]models.Station, error)
	// Update saves name_th, name_en, province, address and status of s and
	// sets updated_at; a name clash returns ErrStationNameTHTaken or
	// ErrStationNameENTaken.
	Update(ctx context.Context, s *models.Station) error
	// Delete removes the station: ErrReferenced when a route or a home
	// station still uses it, ErrNotFound when it is missing.
	Delete(ctx context.Context, id uint) error
}

// StationListRow is a station in the admin list with the number of active
// routes using it as origin or destination.
type StationListRow struct {
	Station          models.Station
	ActiveRouteCount int
}

// StationUsage is what refers to a station.
type StationUsage struct {
	Routes       []RouteRow
	ActiveRoutes int
	AllRoutes    int
	HomeStaff    []StaffRef
}

// StaffRef names a staff user.
type StaffRef struct {
	PublicID string
	Name     string
}
