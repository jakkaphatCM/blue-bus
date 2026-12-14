//go:build integration

package repository_test

import (
	"context"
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
	releaseC := make(chan struct{})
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
	<-cStarted
	select {
	case err := <-cDone:
		t.Fatalf("tx C should be blocked behind A, ended with %v", err)
	case <-time.After(300 * time.Millisecond):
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
		close(releaseA)
		close(releaseC)
		t.Fatalf("KEY SHARE queued behind the waiting FOR UPDATE: %v", dErr)
	}
	select {
	case err := <-cDone:
		t.Fatalf("tx C finished while A was still open: %v", err)
	default:
	}

	close(releaseA)
	close(releaseC)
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
