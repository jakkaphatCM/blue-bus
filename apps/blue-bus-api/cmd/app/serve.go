package main

import (
	"github.com/spf13/cobra"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/database"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/httpserver"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/omise"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/realtime"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/worker"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/routers"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/google"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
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
				coreProviders(),
				fx.Provide(
					httpserver.NewEngine,

					// realtime seat events (serve only)
					realtime.NewBroker,
					realtime.NewListener,
					newSeatEventSource,

					// middlewares
					middlewares.NewAuthenticator,

					// handlers (one line per feature)
					handler.NewHealthHandler,
					handler.NewAuthHandler,
					handler.NewCatalogueHandler,
					handler.NewHoldHandler,
					handler.NewOrderHandler,
					handler.NewBookingHandler,
					handler.NewPaymentHandler,
					handler.NewTicketHandler,
					handler.NewSeatStreamHandler,
					handler.NewCancellationReviewHandler,
					handler.NewAdminBookingHandler,
					handler.NewAdminDashboardHandler,
					handler.NewStaffAdminHandler,
					handler.NewTripAdminHandler,
					handler.NewCatalogueAdminHandler,
					handler.NewTripOpsHandler,
					handler.NewCheckInHandler,
				),
				fx.Invoke(
					// routes (one line per feature)
					routers.RegisterHealthRoutes,
					routers.RegisterAuthRoutes,
					routers.RegisterCatalogueRoutes,
					routers.RegisterHoldRoutes,
					routers.RegisterOrderRoutes,
					routers.RegisterBookingRoutes,
					routers.RegisterPaymentRoutes,
					routers.RegisterTicketRoutes,
					routers.RegisterSeatStreamRoutes,
					routers.RegisterCancellationReviewRoutes,
					routers.RegisterAdminBookingRoutes,
					routers.RegisterAdminDashboardRoutes,
					routers.RegisterStaffAdminRoutes,
					routers.RegisterTripAdminRoutes,
					routers.RegisterCatalogueAdminRoutes,
					routers.RegisterTripOpsRoutes,
					routers.RegisterTripStatusRoutes,
					routers.RegisterStaffTripRoutes,
					routers.RegisterCheckInRoutes,

					// background workers (serve only, not the CLI commands)
					worker.RunHoldSweeper,
					worker.RunPaymentCallbacks,
					worker.RunPaymentGatewayPoll,
					worker.RunPaymentRefunds,
					worker.RunEmailOutbox,
					worker.RunObjectDeletions,
					worker.RunTripGenerator,
					realtime.RunListener,

					// must stay last: starts serving after every route is registered
					httpserver.Start,
				),
			)
			app.Run() // blocks until SIGINT/SIGTERM
			return app.Err()
		},
	}
}

// coreProviders is everything the usecases need (no HTTP layer), shared by
// serve and the CLI commands.
func coreProviders() fx.Option {
	return fx.Provide(
		// infrastructure
		config.Load,
		newLogger,
		database.New,
		clock.Real,
		newAccessJWT,
		newTxRunner,
		newTokenIssuer,
		newHoldDeps,
		newBookingDeps,
		newOmiseGateways,
		newPaymentDeps,
		objectstore.NewS3Store, // no network call at startup

		// third-party
		mailer.NewSMTPMailer,
		google.NewIDTokenVerifier,

		// repositories
		repository.NewUserRepository,
		repository.NewSessionRepository,
		repository.NewPasswordResetRepository,
		repository.NewStationRepository,
		repository.NewRouteRepository,
		repository.NewBusRepository,
		repository.NewBusImageRepository,
		repository.NewObjectDeletionRepository,
		repository.NewTripRepository,
		repository.NewTripSeatRepository,
		repository.NewTripScheduleRepository,
		repository.NewHoldRepository,
		repository.NewOrderRepository,
		repository.NewBookingRepository,
		repository.NewPaymentRepository,
		repository.NewPaymentRefundRepository,
		repository.NewEmailOutboxRepository,
		repository.NewTicketRepository,
		repository.NewCancellationRequestRepository,
		repository.NewStaffAccessRepository,
		repository.NewCheckInRepository,

		// usecases
		usecase.NewAuthUsecase,
		usecase.NewSeedUsecase,
		usecase.NewCatalogueUsecase,
		usecase.NewHoldUsecase,
		usecase.NewBookingUsecase,
		usecase.NewOrderUsecase,
		usecase.NewPaymentUsecase,
		newPaymentRefundUsecase,
		usecase.NewEmailOutboxUsecase,
		usecase.NewEmailEnqueuer,
		usecase.NewObjectDeletionUsecase,
		newTicketDeps,
		usecase.NewTicketUsecase,
		usecase.NewSeatStreamUsecase,
		usecase.NewCancellationReviewUsecase,
		usecase.NewAdminBookingUsecase,
		usecase.NewAdminDashboardUsecase,
		newStaffAdminDeps,
		usecase.NewStaffAdminUsecase,
		newTripScheduleDeps,
		usecase.NewTripScheduleUsecase,
		newTripAdminDeps,
		usecase.NewTripAdminUsecase,
		newCatalogueAdminDeps,
		usecase.NewCatalogueAdminUsecase,
		newTripOpsDeps,
		usecase.NewTripOpsUsecase,
		newCheckInDeps,
		usecase.NewCheckInUsecase,
	)
}

func newLogger(cfg *config.Config, lc fx.Lifecycle) (*zap.Logger, error) {
	log, err := engine.NewLogger(cfg.IsProduction())
	if err != nil {
		return nil, err
	}
	lc.Append(fx.StopHook(func() { _ = log.Sync() }))
	return log, nil
}

// newAccessJWT signs and verifies access tokens.
func newAccessJWT(cfg *config.Config) *engine.JWT {
	return engine.NewJWT(cfg.JWTAccessSecret, cfg.AccessTokenTTL)
}

// newTxRunner exposes the database as the usecase's transaction port.
func newTxRunner(db *repo.DB) usecase.TxRunner { return db }

// newSeatEventSource exposes the broker as the usecase's seat event port.
func newSeatEventSource(b *realtime.Broker) usecase.SeatEventSource { return b }

// newTokenIssuer exposes the access JWT as the usecase's token port.
func newTokenIssuer(j *engine.JWT) usecase.TokenIssuer { return j }

// newHoldDeps builds the hold usecase's dependencies with the configured
// seat hold TTL.
func newHoldDeps(tx usecase.TxRunner, users repository.UserRepository, trips repository.TripRepository,
	seats repository.TripSeatRepository, holds repository.HoldRepository, orders repository.OrderRepository,
	bookings repository.BookingRepository, payments repository.PaymentRepository, c clock.Clock, cfg *config.Config) usecase.HoldDeps {
	return usecase.HoldDeps{
		Tx: tx, Users: users, Trips: trips, Seats: seats, Holds: holds, Orders: orders, Bookings: bookings, Payments: payments,
		Clock: c, TTL: cfg.SeatHoldTTL,
	}
}

// newBookingDeps builds the booking usecase's dependencies.
func newBookingDeps(tx usecase.TxRunner, users repository.UserRepository, trips repository.TripRepository,
	seats repository.TripSeatRepository, holds repository.HoldRepository, orders repository.OrderRepository,
	bookings repository.BookingRepository, payments repository.PaymentRepository, tickets repository.TicketRepository,
	cancellationRequests repository.CancellationRequestRepository, checkIns repository.CheckInRepository,
	refunds repository.PaymentRefundRepository, c clock.Clock, cfg *config.Config) usecase.BookingDeps {
	return usecase.BookingDeps{
		Tx: tx, Users: users, Trips: trips, Seats: seats, Holds: holds, Orders: orders, Bookings: bookings,
		Payments: payments, Tickets: tickets, CancellationRequests: cancellationRequests, CheckIns: checkIns,
		PaymentRefunds: refunds, Clock: c, QRSecret: []byte(cfg.TicketQRSecret),
	}
}

// newStaffAdminDeps builds the staff admin usecase's dependencies.
func newStaffAdminDeps(tx usecase.TxRunner, users repository.UserRepository, access repository.StaffAccessRepository,
	stations repository.StationRepository, trips repository.TripRepository, c clock.Clock, auth usecase.AuthUsecase) usecase.StaffAdminDeps {
	return usecase.StaffAdminDeps{Tx: tx, Users: users, Access: access, Stations: stations, Trips: trips, Clock: c, Auth: auth}
}

// newTripScheduleDeps builds the trip schedule usecase's dependencies.
func newTripScheduleDeps(tx usecase.TxRunner, schedules repository.TripScheduleRepository, trips repository.TripRepository,
	seats repository.TripSeatRepository, buses repository.BusRepository, routes repository.RouteRepository,
	c clock.Clock, log *zap.Logger) usecase.TripScheduleDeps {
	return usecase.TripScheduleDeps{
		Tx: tx, Schedules: schedules, Trips: trips, Seats: seats, Buses: buses, Routes: routes, Clock: c, Log: log,
	}
}

// newTripAdminDeps builds the trip admin usecase's dependencies.
func newTripAdminDeps(tx usecase.TxRunner, trips repository.TripRepository, buses repository.BusRepository,
	routes repository.RouteRepository, schedules repository.TripScheduleRepository,
	access repository.StaffAccessRepository, c clock.Clock) usecase.TripAdminDeps {
	return usecase.TripAdminDeps{Tx: tx, Trips: trips, Buses: buses, Routes: routes, Schedules: schedules, Access: access, Clock: c}
}

// newCatalogueAdminDeps builds the station, route and bus admin usecase's
// dependencies. The trip schedule usecase generates a bus's slots after
// activation; it does not depend on the catalogue admin usecase.
func newCatalogueAdminDeps(tx usecase.TxRunner, stations repository.StationRepository, routes repository.RouteRepository,
	buses repository.BusRepository, schedules repository.TripScheduleRepository, trips repository.TripRepository,
	generator usecase.TripScheduleUsecase, images repository.BusImageRepository,
	deletions repository.ObjectDeletionRepository, store objectstore.Store, c clock.Clock, log *zap.Logger) usecase.CatalogueAdminDeps {
	return usecase.CatalogueAdminDeps{
		Tx: tx, Stations: stations, Routes: routes, Buses: buses, Schedules: schedules, Trips: trips, Generator: generator,
		Images: images, Deletions: deletions, Store: store, Clock: c, Log: log,
	}
}

// newCheckInDeps builds the check-in usecase's dependencies.
func newCheckInDeps(tx usecase.TxRunner, trips repository.TripRepository, bookings repository.BookingRepository,
	orders repository.OrderRepository, tickets repository.TicketRepository, payments repository.PaymentRepository,
	checkIns repository.CheckInRepository, access repository.StaffAccessRepository, c clock.Clock,
	cfg *config.Config) usecase.CheckInDeps {
	return usecase.CheckInDeps{
		Tx: tx, Trips: trips, Bookings: bookings, Orders: orders, Tickets: tickets, Payments: payments,
		CheckIns: checkIns, Access: access, QRSecret: []byte(cfg.TicketQRSecret), Clock: c,
	}
}

// newTripOpsDeps builds the trip operations usecase's dependencies.
func newTripOpsDeps(tx usecase.TxRunner, trips repository.TripRepository, routes repository.RouteRepository,
	buses repository.BusRepository, holds repository.HoldRepository, seats repository.TripSeatRepository,
	orders repository.OrderRepository, bookings repository.BookingRepository, access repository.StaffAccessRepository,
	users repository.UserRepository, payments repository.PaymentRepository, tickets repository.TicketRepository,
	cancellationRequests repository.CancellationRequestRepository, checkIns repository.CheckInRepository,
	refunds repository.PaymentRefundRepository, emails usecase.EmailEnqueuer, c clock.Clock, log *zap.Logger) usecase.TripOpsDeps {
	return usecase.TripOpsDeps{
		Tx: tx, Trips: trips, Routes: routes, Buses: buses, Holds: holds, Seats: seats, Orders: orders, Bookings: bookings,
		Access: access, Users: users, Payments: payments, Tickets: tickets, CancellationRequests: cancellationRequests,
		CheckIns: checkIns, PaymentRefunds: refunds, Emails: emails, Clock: c, Log: log,
	}
}

// newPaymentDeps builds the payment usecase's dependencies with the
// configured gateway and simulated callback delay. Charges is nil unless an
// Omise key is set.
func newPaymentDeps(tx usecase.TxRunner, users repository.UserRepository, trips repository.TripRepository,
	seats repository.TripSeatRepository, holds repository.HoldRepository, orders repository.OrderRepository,
	bookings repository.BookingRepository, payments repository.PaymentRepository, tickets repository.TicketRepository,
	refunds repository.PaymentRefundRepository, gws omiseGateways, c clock.Clock, cfg *config.Config, log *zap.Logger) usecase.PaymentDeps {
	return usecase.PaymentDeps{
		Tx: tx, Users: users, Trips: trips, Seats: seats, Holds: holds, Orders: orders, Bookings: bookings,
		Payments: payments, Tickets: tickets, PaymentRefunds: refunds, Clock: c, CallbackDelay: cfg.PaymentCallbackDelay, Log: log,
		Gateway: cfg.Gateway(), Charges: gws.charges, ClientURL: cfg.ClientURL,
	}
}

// omiseGateways are the Omise adapters; both stay nil unless an Omise key is
// set. They are built under the simulator too when a key is set, so the
// poller and refund worker finish Omise work started before a switch.
type omiseGateways struct {
	charges usecase.ChargeGateway
	refunds usecase.RefundGateway
}

// newOmiseGateways builds the one Omise client (key set only) and its adapters.
func newOmiseGateways(cfg *config.Config) omiseGateways {
	if !cfg.OmiseEnabled() {
		return omiseGateways{}
	}
	c := omise.New(cfg.OmiseAPIBase, cfg.OmiseSecretKey, nil)
	return omiseGateways{charges: usecase.NewOmiseGateway(c), refunds: usecase.NewOmiseRefundGateway(c)}
}

// newPaymentRefundUsecase builds the gateway refund outbox's usecase.
func newPaymentRefundUsecase(refunds repository.PaymentRefundRepository, gws omiseGateways, c clock.Clock, log *zap.Logger) usecase.PaymentRefundUsecase {
	return usecase.NewPaymentRefundUsecase(refunds, gws.refunds, c, log)
}

// newTicketDeps builds the ticket usecase's dependencies.
func newTicketDeps(bookings usecase.BookingUsecase, c clock.Clock) usecase.TicketDeps {
	return usecase.TicketDeps{Bookings: bookings, Clock: c}
}
