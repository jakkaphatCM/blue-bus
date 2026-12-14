package usecase

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
)

// SeedInput selects the trip window: the Bangkok dates of Now through
// Now+Days, counting only departures strictly after Now.
type SeedInput struct {
	Now  time.Time
	Days int
}

// SeedResult counts what one run did. Existing rows are never overwritten,
// except that a station or bus still under a former fixture name or plate is
// renamed in place (StationsRenamed, BusesRenamed), and a station's changed
// name_en is refreshed. TripsAdopted counts old unlinked trips linked to a
// slot; TripsSkipped counts slot days the generator left empty (bus busy and
// so on).
type SeedResult struct {
	StationsCreated, StationsRenamed, RoutesCreated, BusesCreated, BusesRenamed,
	SchedulesCreated, TripsAdopted, TripsCreated, TripsSkipped, BusImagesAdded int
}

// SeedUsecase loads the demo catalogue and timetable slots, then generates
// the trips. The catalogue, slots and adoption are all-or-nothing; trip
// generation runs after that transaction commits, one transaction per trip.
type SeedUsecase interface {
	SeedCatalogue(ctx context.Context, in SeedInput) (SeedResult, error)
}

type seedUsecase struct {
	tx        TxRunner
	stations  repository.StationRepository
	routes    repository.RouteRepository
	buses     repository.BusRepository
	trips     repository.TripRepository
	schedules repository.TripScheduleRepository
	generator TripScheduleUsecase
	store     objectstore.Store
	images    repository.BusImageRepository
	deletions repository.ObjectDeletionRepository
	log       *zap.Logger
}

func NewSeedUsecase(tx TxRunner, stations repository.StationRepository, routes repository.RouteRepository,
	buses repository.BusRepository, trips repository.TripRepository, schedules repository.TripScheduleRepository,
	generator TripScheduleUsecase, store objectstore.Store, images repository.BusImageRepository,
	deletions repository.ObjectDeletionRepository, log *zap.Logger) SeedUsecase {
	return &seedUsecase{tx: tx, stations: stations, routes: routes, buses: buses, trips: trips,
		schedules: schedules, generator: generator, store: store, images: images, deletions: deletions, log: log}
}
