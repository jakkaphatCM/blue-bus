package worker

import (
	"context"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// tripGenerateInterval is how often the timetable is rolled forward.
const tripGenerateInterval = time.Hour

// RunTripGenerator generates the trips of every active timetable slot over
// the rolling horizon: once on start, then every tripGenerateInterval. A
// failed run is logged and retried on the next tick. Stop cancels the run in
// flight and waits for the loop to exit.
func RunTripGenerator(lc fx.Lifecycle, schedules usecase.TripScheduleUsecase, clk clock.Clock, log *zap.Logger) {
	runTripGenerator(lc, schedules, clk, tripGenerateInterval, log)
}

func runTripGenerator(lc fx.Lifecycle, schedules usecase.TripScheduleUsecase, clk clock.Clock, interval time.Duration, log *zap.Logger) {
	log = log.Named("trip-generator")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				generateLoop(ctx, schedules, clk, interval, log)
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

func generateLoop(ctx context.Context, schedules usecase.TripScheduleUsecase, clk clock.Clock, interval time.Duration, log *zap.Logger) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		res, err := schedules.Generate(ctx, clk(), repository.ScheduleHorizonDays)
		if ctx.Err() != nil {
			// Stopping: a run cut short is not a failure.
			return
		}
		if err != nil {
			log.Error("generate trips", zap.Error(err))
		} else {
			log.Info("generated trips",
				zap.Int("created", res.Created),
				zap.Int("failed", res.Failed),
				zap.Any("skipped", res.Skipped))
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
