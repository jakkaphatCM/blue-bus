package repo

import (
	"context"
	"database/sql"

	"gorm.io/gorm"
)

// ErrNotFound is returned when a lookup matches no record.
// It is gorm.ErrRecordNotFound, so errors.Is works with either.
var ErrNotFound = gorm.ErrRecordNotFound

// DB wraps *gorm.DB. All GORM methods are available on the embedded field.
type DB struct {
	*gorm.DB
}

// Open opens a database with the given GORM dialector.
func Open(dialector gorm.Dialector, opts ...gorm.Option) (*DB, error) {
	g, err := gorm.Open(dialector, opts...)
	if err != nil {
		return nil, err
	}
	return &DB{DB: g}, nil
}

// FromGorm wraps an existing *gorm.DB.
func FromGorm(g *gorm.DB) *DB {
	return &DB{DB: g}
}

// Gorm returns the underlying *gorm.DB.
func (db *DB) Gorm() *gorm.DB { return db.DB }

// Ping verifies the database connection.
func (db *DB) Ping(ctx context.Context) error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// Close closes the underlying connection pool.
func (db *DB) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

type txKey struct{}

// InTx runs fn inside a transaction. The ctx passed to fn carries the
// transaction; Repository calls made with it join the transaction.
// Returning an error (or panicking) rolls back; nil commits.
// Nested InTx calls reuse the outer transaction.
func (db *DB) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return fn(ctx)
	}
	return db.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// InReadSnapshot runs fn inside a read-only REPEATABLE READ transaction, so
// every Repository call made with the ctx passed to fn reads the same
// committed snapshot (taken at its first statement). Use it for a read that
// spans several statements and must not mix states from before and after a
// concurrent commit. It takes no locks. Inside an existing transaction it
// reuses that transaction.
func (db *DB) InReadSnapshot(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return fn(ctx)
	}
	return db.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
}

// Conn returns the *gorm.DB to use for ctx: the active transaction if ctx
// carries one, otherwise the base DB bound to ctx.
func (db *DB) Conn(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx
	}
	return db.DB.WithContext(ctx)
}
