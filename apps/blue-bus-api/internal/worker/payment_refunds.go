package worker

import (
	"context"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// RunPaymentRefunds sends queued gateway refunds every usecase.RefundPoll
// (design D8). It runs whenever an Omise key is set (config.OmiseEnabled),
// whichever gateway takes new payments, so refunds queued before a switch to
// the simulator still go out; without a refund gateway it logs an error once
// and does not run. A failed cycle is logged and retried on the next tick.
// Stop cancels the cycle in flight and waits for the loop to exit.
func RunPaymentRefunds(lc fx.Lifecycle, uc usecase.PaymentRefundUsecase, cfg *config.Config, log *zap.Logger) {
	if !cfg.OmiseEnabled() {
		return
	}
	log = log.Named("payment-refund")
	if !uc.Enabled() {
		log.Error("no refund gateway configured; gateway refunds are not sent")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				paymentRefundLoop(ctx, uc, usecase.RefundPoll, log)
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

func paymentRefundLoop(ctx context.Context, uc usecase.PaymentRefundUsecase, interval time.Duration, log *zap.Logger) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		n, err := uc.RunDue(ctx)
		if err != nil {
			if ctx.Err() == nil {
				log.Error("send gateway refunds", zap.Error(err))
			}
			continue
		}
		if n > 0 {
			log.Info("gateway refunds sent", zap.Int("refunded", n))
		}
	}
}
