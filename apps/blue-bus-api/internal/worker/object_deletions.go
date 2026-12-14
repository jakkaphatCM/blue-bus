package worker

import (
	"context"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// RunObjectDeletions deletes queued stored objects every
// usecase.ObjectDeletionPoll. A failed cycle is logged and retried on the next
// tick. Stop cancels the cycle in flight and waits for the loop to exit.
func RunObjectDeletions(lc fx.Lifecycle, uc usecase.ObjectDeletionUsecase, log *zap.Logger) {
	log = log.Named("object-deletion")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				objectDeletionLoop(ctx, uc, usecase.ObjectDeletionPoll, log)
			}()
			return nil
		},
		OnStop: func(stopCtx context.Context) error {
			cancel()
			select {
			case <-done:
				return nil
			case <-stopCtx.Done():
				return stopCtx.Err()
			}
		},
	})
}

func objectDeletionLoop(ctx context.Context, uc usecase.ObjectDeletionUsecase, interval time.Duration, log *zap.Logger) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		n, err := uc.DeleteDue(ctx)
		if err != nil {
			if ctx.Err() == nil {
				log.Error("delete objects", zap.Error(err))
			}
			continue
		}
		if n > 0 {
			log.Info("objects deleted", zap.Int("deleted", n))
		}
	}
}
