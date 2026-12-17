package worker

import (
	"context"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// RunPaymentGatewayPoll settles pending Omise attempts every
// PaymentCallbackPollInterval by reading their charges from Omise
// (PaymentUsecase.PollOmise, design D6). It runs only when Omise is the
// configured gateway. Stop cancels the cycle in flight and waits for the
// loop to exit.
func RunPaymentGatewayPoll(lc fx.Lifecycle, payments usecase.PaymentUsecase, cfg *config.Config, log *zap.Logger) {
	if cfg.PaymentGateway != config.PaymentGatewayOmise {
		return
	}
	log = log.Named("payment-gateway-poll")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				t := time.NewTicker(cfg.PaymentCallbackPollInterval)
				defer t.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-t.C:
					}
					if _, err := payments.PollOmise(ctx); err != nil && ctx.Err() == nil {
						log.Error("poll omise charges", zap.Error(err))
					}
				}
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
