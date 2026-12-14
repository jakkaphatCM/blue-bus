package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

type objectDeletionUsecase struct {
	repo   repository.ObjectDeletionRepository
	images repository.BusImageRepository
	store  objectstore.Store
	clock  clock.Clock
	log    *zap.Logger
}

// NewObjectDeletionUsecase returns the object deletion queue worker's usecase.
func NewObjectDeletionUsecase(r repository.ObjectDeletionRepository, images repository.BusImageRepository, store objectstore.Store, c clock.Clock, log *zap.Logger) ObjectDeletionUsecase {
	return &objectDeletionUsecase{repo: r, images: images, store: store, clock: c, log: log.Named("object-deletion")}
}

func (u *objectDeletionUsecase) DeleteDue(ctx context.Context) (int, error) {
	rows, err := u.repo.ClaimDue(ctx, u.clock(), ObjectDeletionLease, ObjectDeletionMaxAttempts, ObjectDeletionBatch)
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, row := range rows {
		if ctx.Err() != nil {
			return removed, nil
		}
		// An attach can leave a guard row on a key that is linked by now:
		// keep the object and drop the row.
		linked, err := u.images.ExistsByKey(ctx, row.ObjectKey)
		if err == nil && !linked {
			err = u.deleteObject(ctx, row.ObjectKey)
		}
		if err != nil {
			if ctx.Err() != nil {
				return removed, nil
			}
			fields := []zap.Field{zap.String("key", row.ObjectKey), zap.Int("attempt", row.Attempts), zap.Error(err)}
			if row.Attempts >= ObjectDeletionMaxAttempts {
				u.log.Error("object deletion given up", fields...)
			} else {
				u.log.Warn("object deletion failed", fields...)
			}
			idx := min(row.Attempts-1, len(ObjectDeletionBackoff)-1)
			idx = max(idx, 0)
			if rerr := u.repo.Retry(ctx, row.ID, u.clock().Add(ObjectDeletionBackoff[idx])); rerr != nil && ctx.Err() == nil {
				u.log.Error("reschedule object deletion", zap.String("key", row.ObjectKey), zap.Error(rerr))
			}
			continue
		}
		if err := u.repo.Done(ctx, row.ID); err != nil {
			if ctx.Err() == nil {
				u.log.Error("drop object deletion row", zap.String("key", row.ObjectKey), zap.Error(err))
			}
			continue
		}
		removed++
	}
	return removed, nil
}

func (u *objectDeletionUsecase) deleteObject(ctx context.Context, key string) error {
	dctx, cancel := context.WithTimeout(ctx, ObjectDeleteTimeout)
	defer cancel()
	return u.store.Delete(dctx, key)
}
