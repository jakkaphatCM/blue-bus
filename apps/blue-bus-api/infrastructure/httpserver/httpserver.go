// Package httpserver builds the engine (Gin wrapper) with global middleware
// and runs it inside the fx lifecycle.
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
)

// DocsPath is the team-convention entry point for API docs. It redirects to
// the Scalar UI served by engine/plugin-docs (engine.ScalarPath).
const DocsPath = "/api/docs"

// maxRequestBodyBytes caps every request body (1 MiB). A read past it fails,
// so binding answers 400 instead of buffering an unbounded body.
const maxRequestBodyBytes = 1 << 20

var docsInfo = engine.DocsInfo{
	Title:       "Blue Bus API",
	Version:     "0.1.0",
	Description: "Bus ticket booking API.",
}

// NewEngine returns the engine with the trusted proxies, recovery, a request
// body limit, request logging, CORS and the standard 404/405 error envelopes. Feature routes are
// registered by routers/.
func NewEngine(cfg *config.Config, log *zap.Logger) *engine.Engine {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	e := engine.New()
	// Gin trusts every proxy by default, so any client could set its own IP
	// with X-Forwarded-For. Trust only the configured proxies (none by
	// default); config.Load has already validated them.
	if err := e.Engine.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		panic(fmt.Sprintf("httpserver: TRUSTED_PROXIES: %v", err))
	}
	e.UseDefaultErrors()
	e.Engine.Use(gin.Recovery())
	e.Engine.Use(limitRequestBody(maxRequestBodyBytes))
	e.Use(engine.RequestLogger(log))

	cors := engine.DefaultCORSConfig()
	cors.AllowOrigins = cfg.CORSAllowOrigins
	cors.AllowCredentials = true
	// The browser reads Retry-After from a 429 (the wait shown to the user).
	cors.ExposeHeaders = append(cors.ExposeHeaders, "Retry-After")
	e.Use(engine.CORS(cors))

	if cfg.DocsEnabled {
		// The spec is built on first request, so routes registered later
		// by routers/ are included.
		e.Scalar(docsInfo)
		e.Engine.GET(DocsPath, func(c *gin.Context) {
			c.Redirect(http.StatusFound, engine.ScalarPath)
		})
	}
	return e
}

// limitRequestBody makes reading more than limit bytes of a request body fail.
func limitRequestBody(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}

// Start serves HTTP once fx has started every component, and shuts down
// gracefully when fx stops (SIGINT/SIGTERM are handled by fx.App.Run).
func Start(lc fx.Lifecycle, sd fx.Shutdowner, e *engine.Engine, cfg *config.Config, log *zap.Logger) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				log.Info("http server listening", zap.String("addr", ":"+cfg.Port))
				err := e.Serve(ctx, engine.ServerConfig{Addr: ":" + cfg.Port})
				if err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Error("http server stopped", zap.Error(err))
					_ = sd.Shutdown(fx.ExitCode(1))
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
