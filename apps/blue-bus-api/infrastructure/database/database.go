// Package database opens the PostgreSQL connection and ties its lifetime
// to the fx application.
package database

import (
	"context"
	"fmt"

	"go.uber.org/fx"
	"go.uber.org/zap"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
)

// New opens the database, checks it on start and closes it on stop.
func New(lc fx.Lifecycle, cfg *config.Config, log *zap.Logger) (*repo.DB, error) {
	logLevel := gormlogger.Warn
	if cfg.IsProduction() {
		logLevel = gormlogger.Error
	}

	pg := PostgresConfig(cfg)
	pg.MaxOpenConns = cfg.DBMaxConns
	pg.MaxIdleConns = cfg.DBMaxConns
	db, err := repo.OpenPostgres(pg, &gorm.Config{Logger: newGormLogger(log, logLevel)})
	if err != nil {
		return nil, fmt.Errorf("database: open: %w", err)
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := db.Ping(ctx); err != nil {
				return fmt.Errorf("database: ping %s:%s: %w", cfg.DBHost, cfg.DBPort, err)
			}
			return nil
		},
		OnStop: func(context.Context) error { return db.Close() },
	})
	return db, nil
}

// PostgresConfig maps the DB_* settings onto connection parameters (no pool
// settings), for every connection the app opens.
//
// TimeZone is deliberately not set: repo.PostgresConfig.DSN() URL-encodes it
// (Asia/Bangkok -> Asia%2FBangkok) and the GORM postgres driver then fails
// with "unknown time zone". Store timestamps as timestamptz instead.
func PostgresConfig(cfg *config.Config) repo.PostgresConfig {
	return repo.PostgresConfig{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
		SSLMode:  cfg.DBSSLMode,
	}
}
