package repository

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// StationRepository reads and writes stations. Names are unique ignoring case
// and surrounding spaces; a clash returns ErrStationNameTaken.
type StationRepository interface {
	Create(ctx context.Context, s *models.Station) error
	// FindByNameTH matches name_th ignoring case and surrounding spaces and
	// returns ErrNotFound when no station matches.
	FindByNameTH(ctx context.Context, name string) (*models.Station, error)
}
