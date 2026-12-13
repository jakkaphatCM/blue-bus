package repository

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// ScheduleRow is a timetable slot with its route stations and bus.
type ScheduleRow struct {
	Schedule    models.TripSchedule
	Origin      models.Station
	Destination models.Station
	RouteStatus enums.CatalogueStatus
	Bus         models.Bus
}

// TripScheduleRepository reads and writes timetable slots.
type TripScheduleRepository interface {
	Create(ctx context.Context, s *models.TripSchedule) error
	// Save writes every column of the slot.
	Save(ctx context.Context, s *models.TripSchedule) error
	// Delete removes the slot row; trips must be detached first (the FK is
	// RESTRICT and returns ErrReferenced).
	Delete(ctx context.Context, id uint) error
	// FindByPublicID returns ErrNotFound for an unknown slot.
	FindByPublicID(ctx context.Context, id string) (*models.TripSchedule, error)
	// FindByIDForUpdate and FindByIDForShare lock the slot row. Call them
	// with a ctx from InTx.
	FindByIDForUpdate(ctx context.Context, id uint) (*models.TripSchedule, error)
	FindByIDForShare(ctx context.Context, id uint) (*models.TripSchedule, error)
	// ListActive returns every active slot ordered by id.
	ListActive(ctx context.Context) ([]models.TripSchedule, error)
	// ListActiveByBus returns the bus's active slots ordered by id.
	ListActiveByBus(ctx context.Context, busID uint) ([]models.TripSchedule, error)
	// ListAll returns every slot (optionally of one route) with route and
	// bus, ordered by origin province, origin name, destination name (Thai
	// dictionary order, ThaiCollate),
	// departure_time, id.
	ListAll(ctx context.Context, routeID *uint) ([]ScheduleRow, error)
}
