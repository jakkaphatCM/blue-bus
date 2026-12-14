package main

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

func newSeedCmd() *cobra.Command {
	var days int
	cmd := &cobra.Command{
		Use:           "seed",
		Short:         "Seed demo stations, routes, buses, timetable slots and trips (idempotent)",
		SilenceUsage:  true,
		SilenceErrors: false,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSeed(cmd, days)
		},
	}
	cmd.Flags().IntVar(&days, "days", 14, "number of days of trips to generate (0..60)")
	return cmd
}

func runSeed(cmd *cobra.Command, days int) error {
	var runErr error
	app := fx.New(
		fx.NopLogger,
		fx.WithLogger(func() fxevent.Logger { return fxevent.NopLogger }),
		coreProviders(),
		fx.Invoke(func(uc usecase.SeedUsecase, now clock.Clock) {
			res, err := uc.SeedCatalogue(cmd.Context(), usecase.SeedInput{Now: now(), Days: days})
			if err != nil {
				runErr = err
				return
			}
			fmt.Fprintf(cmd.OutOrStdout(), "seeded stations=%d (renamed %d) routes=%d buses=%d (renamed %d) slots=%d trips=%d (adopted %d, skipped %d) bus images=%d\n",
				res.StationsCreated, res.StationsRenamed, res.RoutesCreated, res.BusesCreated, res.BusesRenamed,
				res.SchedulesCreated, res.TripsCreated, res.TripsAdopted, res.TripsSkipped, res.BusImagesAdded)
		}),
	)
	if err := app.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := app.Start(ctx); err != nil {
		return err
	}
	if err := app.Stop(ctx); err != nil && runErr == nil {
		runErr = err
	}
	return runErr
}
