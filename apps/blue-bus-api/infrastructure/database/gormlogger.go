package database

import (
	"fmt"
	"time"

	"go.uber.org/zap"
	gormlogger "gorm.io/gorm/logger"
)

// slowQueryThreshold is the duration above which gorm logs a query as slow.
const slowQueryThreshold = 200 * time.Millisecond

// zapWriter sends gorm's log lines to zap at Warn.
type zapWriter struct{ log *zap.Logger }

func (w zapWriter) Printf(format string, args ...any) {
	w.log.Warn(fmt.Sprintf(format, args...))
}

// newGormLogger logs failed and slow statements through zap. Statements are
// logged with placeholders, never their bound values (emails, password
// hashes, token hashes), and record-not-found is not logged: it is a normal
// outcome of login, Google sign-in and password reset lookups.
func newGormLogger(log *zap.Logger, level gormlogger.LogLevel) gormlogger.Interface {
	return gormlogger.New(zapWriter{log: log.Named("gorm")}, gormlogger.Config{
		SlowThreshold:             slowQueryThreshold,
		IgnoreRecordNotFoundError: true,
		ParameterizedQueries:      true,
		LogLevel:                  level,
	})
}
