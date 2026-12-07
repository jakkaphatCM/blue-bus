package realtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/database"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

const (
	// channel is the NOTIFY channel of the trip_seats trigger (migration 000010).
	channel = "trip_seat_changes"
	// applicationName tags the listener's backend in pg_stat_activity.
	applicationName = "bluebus-seat-listener"

	minBackoff = time.Second
	maxBackoff = 30 * time.Second

	closeTimeout = time.Second
)

// Listener holds one LISTEN connection per API instance and publishes every
// seat notification to the Broker. It reconnects with exponential backoff
// and, after every successful LISTEN (the first one included), tells every
// subscriber to resync, because notifications sent while it was not
// listening are lost. A stream that subscribed before the first LISTEN
// landed (the HTTP server may already be serving) would otherwise miss a
// change; at a true cold start the resync reaches no one.
type Listener struct {
	dsn        string
	broker     *Broker
	log        *zap.Logger
	minBackoff time.Duration
	maxBackoff time.Duration
}

// NewListener builds a listener for the configured database.
func NewListener(cfg *config.Config, broker *Broker, log *zap.Logger) *Listener {
	return &Listener{
		dsn:        database.PostgresConfig(cfg).DSN(),
		broker:     broker,
		log:        log.Named("seat-listener"),
		minBackoff: minBackoff,
		maxBackoff: maxBackoff,
	}
}

// WithBackoff overrides the reconnect backoff bounds (tests use short ones).
func (l *Listener) WithBackoff(minDelay, maxDelay time.Duration) *Listener {
	l.minBackoff, l.maxBackoff = minDelay, maxDelay
	return l
}

// Run listens until ctx is done. Every failure closes the connection and
// retries after a backoff that doubles up to the maximum and resets after a
// successful connect.
func (l *Listener) Run(ctx context.Context) {
	delay := l.minBackoff
	for {
		conn, err := l.connect(ctx)
		if err == nil {
			delay = l.minBackoff
			// Anything committed while we were not listening was missed.
			l.broker.ResyncAll()
			err = l.receive(ctx, conn)
			closeConn(conn)
		}
		if ctx.Err() != nil {
			return
		}
		l.log.Warn("seat listener disconnected, retrying", zap.Error(err), zap.Duration("retryIn", delay))

		t := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		delay = min(delay*2, l.maxBackoff)
	}
}

// connect opens a tagged connection and LISTENs on the seat channel.
func (l *Listener) connect(ctx context.Context) (*pgx.Conn, error) {
	cfg, err := pgx.ParseConfig(l.dsn)
	if err != nil {
		return nil, fmt.Errorf("parse dsn: %w", err)
	}
	cfg.RuntimeParams["application_name"] = applicationName
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	if _, err := conn.Exec(ctx, "LISTEN "+channel); err != nil {
		closeConn(conn)
		return nil, fmt.Errorf("listen: %w", err)
	}
	return conn, nil
}

// receive publishes notifications until the connection or ctx fails.
func (l *Listener) receive(ctx context.Context, conn *pgx.Conn) error {
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return fmt.Errorf("wait for notification: %w", err)
		}
		tripID, sig, err := decodePayload(n.Payload)
		if err != nil {
			l.log.Warn("skip malformed seat notification", zap.Error(err), zap.String("payload", n.Payload))
			continue
		}
		if sig.Resync {
			l.broker.Resync(tripID)
			continue
		}
		l.broker.Publish(tripID, sig.Event)
	}
}

// seatPayload is the JSON the trip_seats triggers send: one seat's change
// (trip_seats_notify_trg), or kind "resync" when the trip's seat rows were
// replaced (trip_seats_layout_notify_trg).
type seatPayload struct {
	TripID  string          `json:"tripId"`
	Kind    string          `json:"kind"`
	SeatNo  string          `json:"seatNo"`
	Status  enums.SeatState `json:"status"`
	Version int64           `json:"version"`
}

// payloadKindResync is the kind of a layout-change notification.
const payloadKindResync = "resync"

var errIncomplete = errors.New("missing tripId, seatNo or a valid status")

// decodePayload turns a notification into the trip and the signal its
// subscribers get: a seat event, or a resync.
func decodePayload(raw string) (string, usecase.SeatSignal, error) {
	var p seatPayload
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return "", usecase.SeatSignal{}, err
	}
	if p.TripID == "" {
		return "", usecase.SeatSignal{}, errIncomplete
	}
	if p.Kind == payloadKindResync {
		return p.TripID, usecase.SeatSignal{Resync: true}, nil
	}
	if p.SeatNo == "" || !p.Status.Valid() {
		return "", usecase.SeatSignal{}, errIncomplete
	}
	return p.TripID, usecase.SeatSignal{Event: usecase.SeatEvent{SeatNo: p.SeatNo, Status: p.Status, Version: p.Version}}, nil
}

func closeConn(conn *pgx.Conn) {
	ctx, cancel := context.WithTimeout(context.Background(), closeTimeout)
	defer cancel()
	_ = conn.Close(ctx)
}

// RunListener runs the listener for the app's lifetime. Stop cancels it,
// waits for Run to return, then closes every subscription so open streams
// end.
func RunListener(lc fx.Lifecycle, l *Listener, b *Broker) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				l.Run(ctx)
			}()
			return nil
		},
		OnStop: func(stopCtx context.Context) error {
			cancel()
			defer b.Close()
			select {
			case <-done:
				return nil
			case <-stopCtx.Done():
				return stopCtx.Err()
			}
		},
	})
}
