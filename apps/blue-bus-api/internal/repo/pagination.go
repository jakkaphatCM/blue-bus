package repo

import (
	"context"

	"gorm.io/gorm"
)

// Pagination defaults. Adjust to taste.
const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Page is one page of results.
type Page[T any] struct {
	Items      []T   `json:"items"`
	Page       int   `json:"page"`
	Size       int   `json:"size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// NormalizePage clamps page to >= 1 and size to [1, MaxPageSize],
// using DefaultPageSize when size < 1.
func NormalizePage(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	switch {
	case size < 1:
		size = DefaultPageSize
	case size > MaxPageSize:
		size = MaxPageSize
	}
	return page, size
}

// Paginate is a Scope applying LIMIT/OFFSET for a 1-based page.
func Paginate(page, size int) Scope {
	page, size = NormalizePage(page, size)
	return func(q *gorm.DB) *gorm.DB {
		return q.Offset((page - 1) * size).Limit(size)
	}
}

// FindPage returns one page of records matching scopes plus the total count.
// Put ordering in scopes for stable pages.
func (r *Repository[T]) FindPage(ctx context.Context, page, size int, scopes ...Scope) (*Page[T], error) {
	page, size = NormalizePage(page, size)

	total, err := r.Count(ctx, scopes...)
	if err != nil {
		return nil, err
	}

	items, err := r.Find(ctx, append(scopes, Paginate(page, size))...)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []T{}
	}

	return &Page[T]{
		Items:      items,
		Page:       page,
		Size:       size,
		Total:      total,
		TotalPages: int((total + int64(size) - 1) / int64(size)),
	}, nil
}
