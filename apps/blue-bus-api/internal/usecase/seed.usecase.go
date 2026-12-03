package usecase

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
)

// SeedInput selects the trip window: the Bangkok dates of Now through
// Now+Days, counting only departures strictly after Now.
type SeedInput struct {
	Now  time.Time
	Days int
}

// SeedResult counts what one run created. Existing rows are never touched,
// except that a station still under a former fixture name gets the current
// names (StationsRenamed).
type SeedResult struct {
	StationsCreated, StationsRenamed, RoutesCreated, BusesCreated, TripsCreated, TripsSkipped int
}

// SeedUsecase loads the demo catalogue. It is idempotent and all-or-nothing.
type SeedUsecase interface {
	SeedCatalogue(ctx context.Context, in SeedInput) (SeedResult, error)
}

type seedUsecase struct {
	tx       TxRunner
	stations repository.StationRepository
	routes   repository.RouteRepository
	buses    repository.BusRepository
	trips    repository.TripRepository
}

func NewSeedUsecase(tx TxRunner, stations repository.StationRepository, routes repository.RouteRepository,
	buses repository.BusRepository, trips repository.TripRepository) SeedUsecase {
	return &seedUsecase{tx: tx, stations: stations, routes: routes, buses: buses, trips: trips}
}
