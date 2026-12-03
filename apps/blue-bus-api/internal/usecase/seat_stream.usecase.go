package usecase

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// SeatStreamUsecase opens a trip's live seat event feed (the public SSE
// stream). The feed carries no user data.
type SeatStreamUsecase interface {
	// Subscribe returns ErrTripNotFound for an unknown trip. Otherwise it
	// returns a live subscription the caller must Close.
	Subscribe(ctx context.Context, tripPublicID string) (SeatSubscription, error)
}

type seatStreamUsecase struct {
	trips  repository.TripRepository
	source SeatEventSource
	now    clock.Clock
}

func NewSeatStreamUsecase(trips repository.TripRepository, source SeatEventSource, now clock.Clock) SeatStreamUsecase {
	return &seatStreamUsecase{trips: trips, source: source, now: now}
}
