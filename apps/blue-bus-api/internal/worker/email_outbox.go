package worker

import (
	"context"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// RunEmailOutbox delivers due outbox emails every EmailOutboxPollInterval.
// A failed cycle is logged and retried on the next tick. Stop cancels the
// cycle in flight and waits for the loop to exit.
func RunEmailOutbox(lc fx.Lifecycle, emails usecase.EmailOutboxUsecase, cfg *config.Config, log *zap.Logger) {
	log = log.Named("email-outbox")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				emailLoop(ctx, emails, cfg.EmailOutboxPollInterval, log)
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

func emailLoop(ctx context.Context, emails usecase.EmailOutboxUsecase, interval time.Duration, log *zap.Logger) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		n, err := emails.DeliverDue(ctx)
		if err != nil {
			if ctx.Err() == nil {
				log.Error("deliver emails", zap.Error(err))
			}
			continue
		}
		if n > 0 {
			log.Info("emails delivered", zap.Int("delivered", n))
		}
	}
}
