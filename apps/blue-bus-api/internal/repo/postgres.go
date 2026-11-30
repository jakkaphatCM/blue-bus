package repo

import (
	"net"
	"net/url"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// PostgresConfig holds connection settings, typically from env
// (DB_HOST, DB_PORT, DB_USERNAME, DB_PASSWORD, DB_NAME).
type PostgresConfig struct {
	Host     string
	Port     string // default "5432"
	User     string
	Password string
	DBName   string
	SSLMode  string // default "disable"
	TimeZone string // optional, e.g. "Asia/Bangkok"

	// Pool settings; zero keeps database/sql defaults.
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DSN returns a postgres:// URL with all parts escaped.
func (c PostgresConfig) DSN() string {
	port, ssl := c.Port, c.SSLMode
	if port == "" {
		port = "5432"
	}
	if ssl == "" {
		ssl = "disable"
	}
	q := url.Values{"sslmode": {ssl}}
	if c.TimeZone != "" {
		q.Set("TimeZone", c.TimeZone)
	}
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.User, c.Password),
		Host:     net.JoinHostPort(c.Host, port),
		Path:     "/" + c.DBName,
		RawQuery: q.Encode(),
	}
	return u.String()
}

// OpenPostgres opens a PostgreSQL database and applies pool settings.
func OpenPostgres(cfg PostgresConfig, opts ...gorm.Option) (*DB, error) {
	db, err := Open(postgres.Open(cfg.DSN()), opts...)
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB.DB()
	if err != nil {
		return nil, err
	}
	if cfg.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}
	return db, nil
}
