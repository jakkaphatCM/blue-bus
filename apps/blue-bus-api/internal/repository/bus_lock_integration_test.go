//go:build integration

package repository_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
)

// Bus writes take FOR UPDATE while trip-placing paths take FOR KEY SHARE. The
// lock design relies on a KEY SHARE request being granted while a compatible
// NO KEY UPDATE holder exists, even with a FOR UPDATE request already waiting.
func TestBusLock_KeyShareNotQueuedBehindWaitingUpdate(t *testing.T) {
	db, ctx := setup(t)
	buses := repository.NewBusRepository(db)
	bus := newBus("11-9001 กรุงเทพมหานคร")
	seats, err := seatlayout.Generate(bus.LayoutTemplate, bus.RowCount)
	if err != nil {
		t.Fatalf("generate seats: %v", err)
	}
	if err := buses.CreateWithSeats(ctx, bus, seats); err != nil {
		t.Fatalf("create bus: %v", err)
	}

	aLocked := make(chan struct{})
	releaseA := make(chan struct{})
	releaseC := make(chan struct{})
	var releaseOnce sync.Once
	releaseAll := func() {
		releaseOnce.Do(func() {
			close(releaseA)
			close(releaseC)
		})
	}
	t.Cleanup(releaseAll)
	aDone := make(chan error, 1)
	go func() {
		aDone <- db.InTx(ctx, func(ctx context.Context) error {
			if err := buses.LockNoKeyUpdate(ctx, []uint{bus.ID}); err != nil {
				return err
			}
			close(aLocked)
			<-releaseA
			return nil
		})
	}()
	select {
	case <-aLocked:
	case err := <-aDone:
		t.Fatalf("tx A ended early: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("tx A never locked")
	}

	cStarted := make(chan struct{})
	cDone := make(chan error, 1)
	go func() {
		cDone <- db.InTx(ctx, func(ctx context.Context) error {
			close(cStarted)
			if _, err := buses.FindByPublicIDForUpdate(ctx, bus.PublicID); err != nil {
				return err
			}
			<-releaseC
			return nil
		})
	}()
	select {
	case <-cStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("tx C never started")
	}
	// Assert C is queued: another backend is waiting on a heavyweight lock
	// with a FOR UPDATE statement.
	queued := false
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		var n int64
		if err := db.Raw(`SELECT count(*) FROM pg_stat_activity
			WHERE wait_event_type = 'Lock' AND query ILIKE '%FOR UPDATE%'
			AND pid <> pg_backend_pid()`).Scan(&n).Error; err != nil {
			t.Fatalf("poll pg_stat_activity: %v", err)
		}
		if n > 0 {
			queued = true
			break
		}
		select {
		case err := <-cDone:
			t.Fatalf("tx C should be blocked behind A, ended with %v", err)
		default:
		}
	}
	if !queued {
		t.Fatal("tx C's FOR UPDATE never showed as waiting on a lock")
	}

	dErr := db.InTx(ctx, func(ctx context.Context) error {
		if err := db.Conn(ctx).Exec("SET LOCAL statement_timeout = '2s'").Error; err != nil {
			return err
		}
		got, err := buses.LockKeyShare(ctx, bus.ID)
		if err != nil {
			return err
		}
		if got.ID != bus.ID {
			t.Errorf("LockKeyShare returned bus %d, want %d", got.ID, bus.ID)
		}
		return nil
	})
	if dErr != nil {
		t.Fatalf("KEY SHARE queued behind the waiting FOR UPDATE: %v", dErr)
	}
	select {
	case err := <-cDone:
		t.Fatalf("tx C finished while A was still open: %v", err)
	default:
	}

	releaseAll()
	for name, ch := range map[string]chan error{"A": aDone, "C": cDone} {
		select {
		case err := <-ch:
			if err != nil {
				t.Errorf("tx %s: %v", name, err)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("tx %s did not finish", name)
		}
	}
}
