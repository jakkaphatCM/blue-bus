package database

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// failingPool is a gorm.ConnPool whose every statement fails, so gorm logs
// the statement as an error without a real database.
type failingPool struct{}

var errPoolDown = errors.New("pool down")

func (failingPool) PrepareContext(context.Context, string) (*sql.Stmt, error) {
	return nil, errPoolDown
}

func (failingPool) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	return nil, errPoolDown
}

func (failingPool) QueryContext(context.Context, string, ...any) (*sql.Rows, error) {
	return nil, errPoolDown
}

func (failingPool) QueryRowContext(context.Context, string, ...any) *sql.Row {
	panic("not used")
}

func observedGorm(t *testing.T, level gormlogger.LogLevel) (*gorm.DB, *observer.ObservedLogs) {
	t.Helper()
	core, logs := observer.New(zap.DebugLevel)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: failingPool{}}), &gorm.Config{
		Logger: newGormLogger(zap.New(core), level),
	})
	if err != nil {
		t.Fatal(err)
	}
	return db, logs
}

// A failed statement is logged, but without its bound values: a duplicate
// email INSERT would otherwise write the email and the argon2 hash to the log.
func TestGormLogger_FailedQueryOmitsBoundValues(t *testing.T) {
	for _, level := range []gormlogger.LogLevel{gormlogger.Warn, gormlogger.Error} {
		db, logs := observedGorm(t, level)
		const hash, email = "$argon2id$v=19$SECRETHASH", "victim@example.com"
		err := db.Exec("UPDATE users SET password_hash = ? WHERE email = ?", hash, email).Error
		if !errors.Is(err, errPoolDown) {
			t.Fatalf("exec err = %v", err)
		}
		entries := logs.All()
		if len(entries) != 1 {
			t.Fatalf("level %d: log entries = %d, want 1", level, len(entries))
		}
		line := entries[0].Message
		if !strings.Contains(line, "UPDATE users SET password_hash") || !strings.Contains(line, "pool down") {
			t.Errorf("log line lacks the statement or the error: %q", line)
		}
		if strings.Contains(line, "SECRETHASH") || strings.Contains(line, email) {
			t.Errorf("log line leaks a bound value: %q", line)
		}
		if entries[0].Level != zap.WarnLevel {
			t.Errorf("level = %v, want warn", entries[0].Level)
		}
	}
}

// Record-not-found is a normal outcome (unknown email at login, unknown
// reset token) and must not be logged at all.
func TestGormLogger_IgnoresRecordNotFound(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	l := newGormLogger(zap.New(core), gormlogger.Warn)
	l.Trace(context.Background(), time.Now(), func() (string, int64) {
		return `SELECT * FROM users WHERE email = 'nobody@example.com'`, 0
	}, gorm.ErrRecordNotFound)
	if n := logs.Len(); n != 0 {
		t.Fatalf("log entries = %d, want 0: %v", n, logs.All())
	}
}
