package usecase

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// StationRef names a trip's origin or destination.
type StationRef struct {
	PublicID string
	NameTH   string
	NameEN   *string
	Province string
	// Address is where passengers board or leave the bus.
	Address string
}

// StationView is an active station as the search form lists it.
type StationView struct {
	PublicID string
	NameTH   string
	NameEN   *string
	Province string
}

// TripSummary is one trip as search results and the seat map show it.
// SeatsLeft counts the seats available at the time of the read.
type TripSummary struct {
	PublicID    string
	DepartureAt time.Time
	ArrivalAt   time.Time
	Price       decimal.Decimal
	BusType     enums.BusType
	Layout      enums.LayoutTemplate
	Origin      StationRef
	Destination StationRef
	SeatsLeft   int
	Capacity    int
}

// SeatMapView is a trip's live seat map. Bookable is false for a trip that
// exists but cannot be held now. AisleAfterCol is the 0-based column after
// which the aisle runs.
type SeatMapView struct {
	Trip          TripSummary
	Bookable      bool
	Layout        enums.LayoutTemplate
	Rows          int
	AisleAfterCol int
	Seats         []repository.SeatStateRow
	ServerTime    time.Time
	// BusImages are the bus photos in position order, never nil.
	BusImages []BusImageView
}

// SearchTripsInput is the raw one-way search: station public IDs and a
// Bangkok date as YYYY-MM-DD.
type SearchTripsInput struct {
	From, To, Date string
}

// CatalogueUsecase is the public, read-only side of the catalogue.
type CatalogueUsecase interface {
	ListStations(ctx context.Context) ([]StationView, error)
	// SearchTrips reports every invalid field at once as VALIDATION_FAILED.
	SearchTrips(ctx context.Context, in SearchTripsInput) ([]TripSummary, error)
	// SeatMap returns ErrTripNotFound for an unknown trip.
	SeatMap(ctx context.Context, tripPublicID string) (*SeatMapView, error)
}

type catalogueUsecase struct {
	stations repository.StationRepository
	trips    repository.TripRepository
	seats    repository.TripSeatRepository
	images   repository.BusImageRepository
	store    objectstore.Store
	now      clock.Clock
}

func NewCatalogueUsecase(stations repository.StationRepository, trips repository.TripRepository,
	seats repository.TripSeatRepository, images repository.BusImageRepository, store objectstore.Store, now clock.Clock) CatalogueUsecase {
	return &catalogueUsecase{stations: stations, trips: trips, seats: seats, images: images, store: store, now: now}
}
