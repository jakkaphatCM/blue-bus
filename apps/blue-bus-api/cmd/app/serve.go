package main

import (
	"github.com/spf13/cobra"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/database"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/httpserver"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/routers"
)

func newServeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start the HTTP server",
		RunE: func(cmd *cobra.Command, args []string) error {
			app := fx.New(
				fx.WithLogger(func(log *zap.Logger) fxevent.Logger {
					return &fxevent.ZapLogger{Logger: log.Named("fx")}
				}),
				fx.Provide(
					// infrastructure
					config.Load,
					newLogger,
					database.New,
					httpserver.NewEngine,

					// handlers (one line per feature)
					handler.NewHealthHandler,
				),
				fx.Invoke(
					// routes (one line per feature)
					routers.RegisterHealthRoutes,

					// must stay last: starts serving after every route is registered
					httpserver.Start,
				),
			)
			app.Run() // blocks until SIGINT/SIGTERM
			return app.Err()
		},
	}
}

func newLogger(cfg *config.Config, lc fx.Lifecycle) (*zap.Logger, error) {
	log, err := engine.NewLogger(cfg.IsProduction())
	if err != nil {
		return nil, err
	}
	lc.Append(fx.StopHook(func() { _ = log.Sync() }))
	return log, nil
}
