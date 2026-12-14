//go:build integration

package repository_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func busImage(busID uint, pos int16, key string) *models.BusImage {
	return &models.BusImage{BusID: busID, Position: pos, ObjectKey: key, ContentType: "image/jpeg", SizeBytes: 1000}
}

func positions(imgs []models.BusImage) []int16 {
	out := make([]int16, len(imgs))
	for i, im := range imgs {
		out[i] = im.Position
	}
	return out
}

func TestBusImages_InsertListOrder(t *testing.T) {
	db, ctx := setup(t)
	buses := repository.NewBusRepository(db)
	imgs := repository.NewBusImageRepository(db)
	bus := createBus(t, buses, "11-1001", enums.BusTypeVIP, enums.CatalogueStatusActive)
	if err := imgs.Insert(ctx, busImage(bus.ID, 2, "k2")); err != nil {
		t.Fatal(err)
	}
	if err := imgs.Insert(ctx, busImage(bus.ID, 1, "k1")); err != nil {
		t.Fatal(err)
	}
	got, err := imgs.ListByBus(ctx, bus.ID)
	if err != nil || fmt.Sprint(positions(got)) != "[1 2]" || got[0].PublicID == "" {
		t.Fatalf("list = %+v, %v", got, err)
	}
	if n, _ := imgs.Count(ctx, bus.ID); n != 2 {
		t.Fatalf("count = %d", n)
	}
	if ok, _ := imgs.ExistsByKey(ctx, "k1"); !ok {
		t.Fatal("ExistsByKey k1 = false")
	}
	if ok, _ := imgs.ExistsByKey(ctx, "nope"); ok {
		t.Fatal("ExistsByKey nope = true")
	}
	keys, err := imgs.KeysByBus(ctx, bus.ID)
	if err != nil || fmt.Sprint(keys) != "[k1 k2]" {
		t.Fatalf("keys = %v, %v", keys, err)
	}
	f, err := imgs.FindForBus(ctx, bus.ID, got[1].PublicID)
	if err != nil || f.ObjectKey != "k2" {
		t.Fatalf("find = %+v, %v", f, err)
	}
	if _, err := imgs.FindForBus(ctx, bus.ID+1, got[1].PublicID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("find other bus err = %v", err)
	}
	f.ObjectKey, f.ContentType, f.SizeBytes = "k2b", "image/png", 2000
	if err := imgs.ReplaceObject(ctx, f); err != nil {
		t.Fatal(err)
	}
	again, _ := imgs.FindForBus(ctx, bus.ID, f.PublicID)
	if again.ObjectKey != "k2b" || again.ContentType != "image/png" || again.SizeBytes != 2000 || again.Position != 2 {
		t.Fatalf("after replace = %+v", again)
	}
}

func TestBusImages_KeyUnique(t *testing.T) {
	db, ctx := setup(t)
	bus := createBus(t, repository.NewBusRepository(db), "11-1001", enums.BusTypeVIP, enums.CatalogueStatusActive)
	imgs := repository.NewBusImageRepository(db)
	if err := imgs.Insert(ctx, busImage(bus.ID, 1, "same")); err != nil {
		t.Fatal(err)
	}
	if err := imgs.Insert(ctx, busImage(bus.ID, 2, "same")); !errors.Is(err, repository.ErrImageKeyTaken) {
		t.Fatalf("err = %v, want ErrImageKeyTaken", err)
	}
}

func TestBusImages_DeleteAndCompact(t *testing.T) {
	db, ctx := setup(t)
	bus := createBus(t, repository.NewBusRepository(db), "11-1001", enums.BusTypeVIP, enums.CatalogueStatusActive)
	imgs := repository.NewBusImageRepository(db)
	for i, k := range []string{"a", "b", "c"} {
		if err := imgs.Insert(ctx, busImage(bus.ID, int16(i+1), k)); err != nil {
			t.Fatal(err)
		}
	}
	all, _ := imgs.ListByBus(ctx, bus.ID)
	err := db.InTx(ctx, func(ctx context.Context) error { return imgs.DeleteAndCompact(ctx, &all[0]) })
	if err != nil {
		t.Fatal(err)
	}
	got, _ := imgs.ListByBus(ctx, bus.ID)
	if fmt.Sprint(positions(got)) != "[1 2]" || got[0].ID != all[1].ID || got[1].ID != all[2].ID {
		t.Fatalf("after delete = %+v", got)
	}
}

func TestBusImages_PositionCheck(t *testing.T) {
	db, ctx := setup(t)
	bus := createBus(t, repository.NewBusRepository(db), "11-1001", enums.BusTypeVIP, enums.CatalogueStatusActive)
	imgs := repository.NewBusImageRepository(db)
	if err := imgs.Insert(ctx, busImage(bus.ID, 4, "x")); err == nil {
		t.Fatal("position 4 accepted")
	}
}

func TestBusImages_CascadeOnBusDelete(t *testing.T) {
	db, ctx := setup(t)
	buses := repository.NewBusRepository(db)
	bus := createBus(t, buses, "11-1001", enums.BusTypeVIP, enums.CatalogueStatusActive)
	imgs := repository.NewBusImageRepository(db)
	if err := imgs.Insert(ctx, busImage(bus.ID, 1, "x")); err != nil {
		t.Fatal(err)
	}
	if err := buses.Delete(ctx, bus.ID); err != nil {
		t.Fatal(err)
	}
	if n, _ := imgs.Count(ctx, bus.ID); n != 0 {
		t.Fatalf("images left = %d", n)
	}
}

func TestObjectDeletions_GuardKeepsEarliest(t *testing.T) {
	db, ctx := setup(t)
	r := repository.NewObjectDeletionRepository(db)
	now := time.Now().Truncate(time.Millisecond)
	if inserted, err := r.Guard(ctx, "k", now.Add(time.Hour)); err != nil || !inserted {
		t.Fatalf("first guard = %v, %v; want inserted", inserted, err)
	}
	if err := r.Enqueue(ctx, []string{"k"}, now); err != nil {
		t.Fatal(err)
	}
	if inserted, err := r.Guard(ctx, "k", now.Add(2*time.Hour)); err != nil || inserted {
		t.Fatalf("guard on a queued key = %v, %v; want not inserted", inserted, err)
	}
	var rows []models.ObjectDeletion
	if err := db.Conn(ctx).Find(&rows).Error; err != nil || len(rows) != 1 || !rows[0].NextAt.Equal(now) {
		t.Fatalf("rows = %+v, %v", rows, err)
	}
	if err := r.Cancel(ctx, "k"); err != nil {
		t.Fatal(err)
	}
	if err := r.Cancel(ctx, "k"); err != nil {
		t.Fatalf("cancel missing: %v", err)
	}
}

func TestObjectDeletions_ClaimSkipsLeasedAndFuture(t *testing.T) {
	db, ctx := setup(t)
	r := repository.NewObjectDeletionRepository(db)
	now := time.Now().Truncate(time.Millisecond)
	const lease = time.Minute
	if err := r.Enqueue(ctx, []string{"due"}, now); err != nil {
		t.Fatal(err)
	}
	if err := r.Enqueue(ctx, []string{"future"}, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	got, err := r.ClaimDue(ctx, now, lease, 10)
	if err != nil || len(got) != 1 || got[0].ObjectKey != "due" || got[0].Attempts != 1 || got[0].LeasedUntil == nil {
		t.Fatalf("claim 1 = %+v, %v", got, err)
	}
	if again, _ := r.ClaimDue(ctx, now.Add(time.Second), lease, 10); len(again) != 0 {
		t.Fatalf("leased row claimed: %+v", again)
	}
	after, _ := r.ClaimDue(ctx, now.Add(lease+time.Second), lease, 10)
	if len(after) != 1 || after[0].Attempts != 2 {
		t.Fatalf("after lease = %+v", after)
	}
	if err := r.Retry(ctx, after[0].ID, *after[0].LeasedUntil, now.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.ClaimDue(ctx, now.Add(30*time.Minute), lease, 10); len(got) != 0 {
		t.Fatalf("retried row claimed early: %+v", got)
	}
	if err := r.DueNow(ctx, "due", now.Add(45*time.Minute)); err != nil {
		t.Fatal(err)
	}
	got, _ = r.ClaimDue(ctx, now.Add(45*time.Minute), lease, 10)
	if len(got) != 1 {
		t.Fatalf("after DueNow = %+v", got)
	}
	if err := r.Done(ctx, got[0].ID, *got[0].LeasedUntil); err != nil {
		t.Fatal(err)
	}
	var n int64
	db.Conn(ctx).Model(&models.ObjectDeletion{}).Where("object_key = ?", "due").Count(&n)
	if n != 0 {
		t.Fatalf("done row remains")
	}
}

// OBJ-05: a row is never abandoned, whatever its attempts.
func TestObjectDeletions_ClaimHasNoAttemptCap(t *testing.T) {
	db, ctx := setup(t)
	r := repository.NewObjectDeletionRepository(db)
	now := time.Now().Truncate(time.Millisecond)
	if err := r.Enqueue(ctx, []string{"k"}, now); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 15; i++ {
		got, err := r.ClaimDue(ctx, now.Add(time.Duration(i)*time.Hour), time.Minute, 10)
		if err != nil || len(got) != 1 || got[0].Attempts != i {
			t.Fatalf("claim %d = %+v, %v", i, got, err)
		}
	}
}

// A row re-enqueued while a worker holds its claim (a stray guard on a
// linked key, then that image deleted) is reset, and the worker's Done and
// Retry on its old lease leave it alone, so it is claimed again and the
// object deleted.
func TestObjectDeletions_ReenqueueWhileClaimedSurvives(t *testing.T) {
	db, ctx := setup(t)
	r := repository.NewObjectDeletionRepository(db)
	now := time.Now().Truncate(time.Millisecond)
	if _, err := r.Guard(ctx, "k", now); err != nil {
		t.Fatal(err)
	}
	if err := r.Enqueue(ctx, []string{"r"}, now); err != nil {
		t.Fatal(err)
	}
	claimed, err := r.ClaimDue(ctx, now, time.Minute, 10)
	if err != nil || len(claimed) != 2 {
		t.Fatalf("claim = %+v, %v", claimed, err)
	}
	later := now.Add(time.Second)
	if err := r.Enqueue(ctx, []string{"k", "r"}, later); err != nil {
		t.Fatal(err)
	}
	var rows []models.ObjectDeletion
	if err := db.Conn(ctx).Order("object_key").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Attempts != 0 || row.LeasedUntil != nil || !row.NextAt.Equal(now) {
			t.Fatalf("re-enqueued row = %+v, want attempts 0, no lease, next_at kept at %v", row, now)
		}
	}
	byKey := map[string]models.ObjectDeletion{}
	for _, c := range claimed {
		byKey[c.ObjectKey] = c
	}
	if err := r.Done(ctx, byKey["k"].ID, *byKey["k"].LeasedUntil); err != nil {
		t.Fatal(err)
	}
	if err := r.Retry(ctx, byKey["r"].ID, *byKey["r"].LeasedUntil, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	again, err := r.ClaimDue(ctx, later, time.Minute, 10)
	if err != nil || len(again) != 2 {
		t.Fatalf("after a stale Done/Retry, claim = %+v, %v; want both rows due again", again, err)
	}
}

// CancelGuard drops only the guard row as written: a row an Enqueue merged
// into (the key's image deleted since) stays queued.
func TestObjectDeletions_CancelGuardKeepsMergedRow(t *testing.T) {
	db, ctx := setup(t)
	r := repository.NewObjectDeletionRepository(db)
	now := time.Now().Truncate(time.Microsecond)
	guard := now.Add(15 * time.Minute)
	for _, k := range []string{"plain", "merged"} {
		if inserted, err := r.Guard(ctx, k, guard); err != nil || !inserted {
			t.Fatalf("guard %s = %v, %v", k, inserted, err)
		}
	}
	if err := r.Enqueue(ctx, []string{"merged"}, now); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"plain", "merged", "missing"} {
		if err := r.CancelGuard(ctx, k, guard); err != nil {
			t.Fatalf("CancelGuard %s: %v", k, err)
		}
	}
	var keys []string
	if err := db.Conn(ctx).Model(&models.ObjectDeletion{}).Order("object_key").Pluck("object_key", &keys).Error; err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys[0] != "merged" {
		t.Fatalf("rows = %v, want only the merged row", keys)
	}
}
