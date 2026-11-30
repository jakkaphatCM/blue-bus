package repo

import (
	"context"

	"gorm.io/gorm"
)

// Scope modifies a query (filters, ordering, preloads, ...).
type Scope = func(*gorm.DB) *gorm.DB

// Repository provides generic CRUD for model T.
type Repository[T any] struct {
	db *DB
}

// New returns a Repository for model T.
func New[T any](db *DB) *Repository[T] {
	return &Repository[T]{db: db}
}

// DB returns the underlying DB.
func (r *Repository[T]) DB() *DB { return r.db }

// Query returns a *gorm.DB scoped to model T for ctx (transaction-aware),
// for queries the generic methods don't cover.
func (r *Repository[T]) Query(ctx context.Context) *gorm.DB {
	return r.db.Conn(ctx).Model(new(T))
}

// Create inserts entity.
func (r *Repository[T]) Create(ctx context.Context, entity *T) error {
	return r.db.Conn(ctx).Create(entity).Error
}

// CreateMany inserts entities in a single batch.
func (r *Repository[T]) CreateMany(ctx context.Context, entities []*T) error {
	if len(entities) == 0 {
		return nil
	}
	return r.db.Conn(ctx).Create(entities).Error
}

// FindByID returns the record with the given primary key, or ErrNotFound.
func (r *Repository[T]) FindByID(ctx context.Context, id any) (*T, error) {
	var out T
	if err := r.db.Conn(ctx).First(&out, id).Error; err != nil {
		return nil, err
	}
	return &out, nil
}

// First returns the first record matching scopes, or ErrNotFound.
func (r *Repository[T]) First(ctx context.Context, scopes ...Scope) (*T, error) {
	var out T
	if err := r.db.Conn(ctx).Scopes(scopes...).First(&out).Error; err != nil {
		return nil, err
	}
	return &out, nil
}

// Find returns all records matching scopes.
func (r *Repository[T]) Find(ctx context.Context, scopes ...Scope) ([]T, error) {
	var out []T
	if err := r.db.Conn(ctx).Scopes(scopes...).Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

// Count returns the number of records matching scopes.
func (r *Repository[T]) Count(ctx context.Context, scopes ...Scope) (int64, error) {
	var n int64
	err := r.Query(ctx).Scopes(scopes...).Count(&n).Error
	return n, err
}

// Save updates all fields of entity (inserts if the primary key is zero).
func (r *Repository[T]) Save(ctx context.Context, entity *T) error {
	return r.db.Conn(ctx).Save(entity).Error
}

// Updates applies non-zero fields from a struct or map to entity's record.
func (r *Repository[T]) Updates(ctx context.Context, entity *T, values any) error {
	return r.db.Conn(ctx).Model(entity).Updates(values).Error
}

// Delete removes entity (soft-deletes if T has gorm.DeletedAt).
func (r *Repository[T]) Delete(ctx context.Context, entity *T) error {
	return r.db.Conn(ctx).Delete(entity).Error
}

// DeleteByID removes the record with the given primary key.
// Returns ErrNotFound if no row was affected.
func (r *Repository[T]) DeleteByID(ctx context.Context, id any) error {
	res := r.db.Conn(ctx).Delete(new(T), id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
