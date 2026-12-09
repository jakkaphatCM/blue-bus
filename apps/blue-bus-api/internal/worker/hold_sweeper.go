// Package worker holds background loops that run alongside the HTTP server.
// Each one is started and stopped by the fx lifecycle.
package worker

import (
	"context"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// RunHoldSweeper expires due seat holds, then due unpaid orders (with their
// bookings), every SeatHoldSweepInterval, so their status is tidied and the
// trip_seats trigger broadcasts the freed seats.
// Each pass logs its own result, and one failing does not skip the other.
// A failed sweep is logged and retried on the next tick. Stop cancels the
// sweep in flight and waits for the loop to exit.
func RunHoldSweeper(lc fx.Lifecycle, holds usecase.HoldUsecase, orders usecase.OrderUsecase, cfg *config.Config, log *zap.Logger) {
	log = log.Named("hold-sweeper")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				sweepLoop(ctx, holds, orders, cfg.SeatHoldSweepInterval, log)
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

func sweepLoop(ctx context.Context, holds usecase.HoldUsecase, orders usecase.OrderUsecase, interval time.Duration, log *zap.Logger) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		n, err := holds.ExpireDueHolds(ctx)
		if ctx.Err() != nil {
			// Stopping: a sweep cut short is not a failure.
			return
		}
		logSweep(log, "holds", n, err)

		n, err = orders.ExpireDueOrders(ctx)
		if ctx.Err() != nil {
			return
		}
		logSweep(log, "orders", n, err)
	}
}

func logSweep(log *zap.Logger, what string, n int, err error) {
	switch {
	case err != nil:
		log.Error("sweep expired "+what, zap.Int("expired", n), zap.Error(err))
	case n > 0:
		log.Info("expired "+what, zap.Int("expired", n))
	}
}
