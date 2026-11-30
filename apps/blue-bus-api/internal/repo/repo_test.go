package repo

import (
	"context"
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type user struct {
	ID   uint
	Name string
	Age  int
}

func setup(t *testing.T) (*DB, *Repository[user]) {
	t.Helper()
	db, err := Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	// single conn so :memory: is shared across the pool
	sqlDB, _ := db.DB.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	if err := db.AutoMigrate(&user{}); err != nil {
		t.Fatal(err)
	}
	return db, New[user](db)
}

func TestCRUD(t *testing.T) {
	ctx := context.Background()
	db, users := setup(t)
	if err := db.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	u := &user{Name: "ann", Age: 30}
	if err := users.Create(ctx, u); err != nil || u.ID == 0 {
		t.Fatalf("create: %v id=%d", err, u.ID)
	}
	if err := users.CreateMany(ctx, []*user{{Name: "bob", Age: 20}, {Name: "cat", Age: 40}}); err != nil {
		t.Fatal(err)
	}

	got, err := users.FindByID(ctx, u.ID)
	if err != nil || got.Name != "ann" {
		t.Fatalf("find: %v %+v", err, got)
	}

	older := func(q *gorm.DB) *gorm.DB { return q.Where("age > ?", 25) }
	if n, _ := users.Count(ctx, older); n != 2 {
		t.Fatalf("count = %d", n)
	}
	list, _ := users.Find(ctx, older, func(q *gorm.DB) *gorm.DB { return q.Order("age desc") })
	if len(list) != 2 || list[0].Name != "cat" {
		t.Fatalf("find scoped: %+v", list)
	}

	if err := users.Updates(ctx, u, map[string]any{"age": 31}); err != nil {
		t.Fatal(err)
	}
	if got, _ := users.First(ctx, func(q *gorm.DB) *gorm.DB { return q.Where("name = ?", "ann") }); got.Age != 31 {
		t.Fatalf("updates: %+v", got)
	}

	if err := users.DeleteByID(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := users.FindByID(ctx, u.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err := users.DeleteByID(ctx, u.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete missing: want ErrNotFound, got %v", err)
	}
}

func TestInTxRollbackAndCommit(t *testing.T) {
	ctx := context.Background()
	db, users := setup(t)
	boom := errors.New("boom")

	err := db.InTx(ctx, func(ctx context.Context) error {
		if err := users.Create(ctx, &user{Name: "rolled"}); err != nil {
			return err
		}
		// nested call joins outer tx
		return db.InTx(ctx, func(ctx context.Context) error { return boom })
	})
	if !errors.Is(err, boom) {
		t.Fatalf("want boom, got %v", err)
	}
	if n, _ := users.Count(ctx); n != 0 {
		t.Fatalf("rollback failed, count = %d", n)
	}

	if err := db.InTx(ctx, func(ctx context.Context) error {
		return users.Create(ctx, &user{Name: "kept"})
	}); err != nil {
		t.Fatal(err)
	}
	if n, _ := users.Count(ctx); n != 1 {
		t.Fatalf("commit failed, count = %d", n)
	}
}
