package repository

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// StationRepository reads and writes stations. Names are unique within a
// province, ignoring case and surrounding spaces; a clash returns
// ErrStationNameTaken. Two provinces may share a name (e.g. "บขส. 2").
type StationRepository interface {
	Create(ctx context.Context, s *models.Station) error
	// FindByName matches province and name_th, each ignoring case and
	// surrounding spaces, and returns ErrNotFound when no station matches.
	FindByName(ctx context.Context, province, nameTH string) (*models.Station, error)
	// Rename sets name_th and name_en of s (and of its row); a clash returns
	// ErrStationNameTaken.
	Rename(ctx context.Context, s *models.Station, nameTH string, nameEN *string) error
	// ListActive returns the active stations ordered by name_th.
	ListActive(ctx context.Context) ([]models.Station, error)
	// FindByPublicID returns the station whatever its status, or ErrNotFound.
	FindByPublicID(ctx context.Context, publicID string) (*models.Station, error)
	// FindActiveByPublicID returns ErrNotFound when the station is missing or
	// inactive.
	FindActiveByPublicID(ctx context.Context, publicID string) (*models.Station, error)
}
