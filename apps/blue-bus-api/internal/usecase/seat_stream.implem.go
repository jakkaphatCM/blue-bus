package usecase

import (
	"context"
	"errors"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
)

func (u *seatStreamUsecase) Subscribe(ctx context.Context, tripPublicID string) (SeatSubscription, error) {
	row, err := u.trips.FindSummaryByPublicID(ctx, tripPublicID, u.now())
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, apperror.ErrTripNotFound
	case err != nil:
		return nil, apperror.Internal(err)
	}
	// Subscribe under the stored ID: the listener publishes with it.
	return u.source.Subscribe(row.PublicID), nil
}
