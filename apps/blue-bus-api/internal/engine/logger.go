package engine

import (
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// NewLogger builds a zap logger. Production output is JSON with
// Cloud-Logging-friendly keys (severity, receiveTimestamp); development
// output is human-readable.
func NewLogger(production bool) (*zap.Logger, error) {
	if !production {
		return zap.NewDevelopment()
	}
	cfg := zap.NewProductionConfig()
	cfg.EncoderConfig.TimeKey = "receiveTimestamp"
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	cfg.EncoderConfig.StacktraceKey = ""
	cfg.EncoderConfig.LevelKey = "severity"
	return cfg.Build()
}

const loggerKey = "engine.logger"

// RequestLogger logs one line per request (method, path, status, latency,
// client IP, gin errors) and makes l available via c.Logger().
// Use it instead of gin's Logger middleware (engine.New(), not Default()).
func RequestLogger(l *zap.Logger) HandlerFunc {
	return func(c *Context) {
		start := time.Now()
		c.Set(loggerKey, l)
		c.Next()

		status := c.Writer.Status()
		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", status),
			zap.Duration("latency", time.Since(start)),
			zap.String("ip", c.ClientIP()),
		}
		if len(c.Errors) > 0 {
			fields = append(fields, zap.String("errors", c.Errors.String()))
		}
		switch {
		case status >= 500:
			l.Error("request", fields...)
		case status >= 400:
			l.Warn("request", fields...)
		default:
			l.Info("request", fields...)
		}
	}
}

// Logger returns the request logger set by RequestLogger, or zap.L().
func (c *Context) Logger() *zap.Logger {
	if v, ok := c.Get(loggerKey); ok {
		if l, ok := v.(*zap.Logger); ok {
			return l
		}
	}
	return zap.L()
}
