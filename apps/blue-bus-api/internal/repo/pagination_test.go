package repo

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type pageItem struct {
	ID uint
	N  int
}

func TestFindPage(t *testing.T) {
	ctx := context.Background()
	db, err := Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	if err := db.AutoMigrate(&pageItem{}); err != nil {
		t.Fatal(err)
	}

	items := New[pageItem](db)
	for i := 1; i <= 25; i++ {
		if err := items.Create(ctx, &pageItem{N: i}); err != nil {
			t.Fatal(err)
		}
	}
	byN := func(q *gorm.DB) *gorm.DB { return q.Order("n") }

	p, err := items.FindPage(ctx, 3, 10, byN)
	if err != nil {
		t.Fatal(err)
	}
	if p.Total != 25 || p.TotalPages != 3 || len(p.Items) != 5 || p.Items[0].N != 21 {
		t.Fatalf("page 3: %+v", p)
	}

	p, _ = items.FindPage(ctx, 0, 0, byN)
	if p.Page != 1 || p.Size != DefaultPageSize || len(p.Items) != DefaultPageSize {
		t.Fatalf("defaults: page=%d size=%d len=%d", p.Page, p.Size, len(p.Items))
	}

	p, _ = items.FindPage(ctx, 9, 10, byN)
	if p.Items == nil || len(p.Items) != 0 {
		t.Fatalf("past end: want empty non-nil, got %#v", p.Items)
	}
}
