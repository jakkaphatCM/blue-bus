package engine

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// ServerConfig configures Serve / RunGraceful. Zero durations use defaults.
type ServerConfig struct {
	Addr              string        // default ":8080"
	ReadHeaderTimeout time.Duration // default 5s
	ReadTimeout       time.Duration // default 10s
	WriteTimeout      time.Duration // default 10s
	IdleTimeout       time.Duration // default 60s
	ShutdownTimeout   time.Duration // default 5s
}

func (c ServerConfig) withDefaults() ServerConfig {
	def := func(d *time.Duration, v time.Duration) {
		if *d == 0 {
			*d = v
		}
	}
	if c.Addr == "" {
		c.Addr = ":8080"
	}
	def(&c.ReadHeaderTimeout, 5*time.Second)
	def(&c.ReadTimeout, 10*time.Second)
	def(&c.WriteTimeout, 10*time.Second)
	def(&c.IdleTimeout, 60*time.Second)
	def(&c.ShutdownTimeout, 5*time.Second)
	return c
}

// drainSignal is closed once, when the server starts shutting down.
type drainSignal struct {
	once sync.Once
	ch   chan struct{}
}

func (d *drainSignal) close() { d.once.Do(func() { close(d.ch) }) }

// Draining is closed when Serve begins a graceful shutdown. Long-lived
// responses (SSE streams) must return on it: Shutdown waits for every active
// request, so a stream that ignores it holds shutdown for ShutdownTimeout.
// It is safe to call before Serve.
func (e *Engine) Draining() <-chan struct{} { return e.drain.ch }

// Serve runs the HTTP server until ctx is done, then shuts down gracefully,
// waiting up to ShutdownTimeout for in-flight requests.
func (e *Engine) Serve(ctx context.Context, cfg ServerConfig) error {
	cfg = cfg.withDefaults()
	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	return e.serve(ctx, ln, cfg)
}

func (e *Engine) serve(ctx context.Context, ln net.Listener, cfg ServerConfig) error {
	srv := &http.Server{
		Handler:           e,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}
	srv.RegisterOnShutdown(e.drain.close)

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// RunGraceful is Serve that stops on SIGINT or SIGTERM.
//
//	if err := r.RunGraceful(engine.ServerConfig{Addr: ":" + cfg.Port}); err != nil {
//		log.Fatal(err)
//	}
func (e *Engine) RunGraceful(cfg ServerConfig) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return e.Serve(ctx, cfg)
}
