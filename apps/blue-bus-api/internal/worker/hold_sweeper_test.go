package worker

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"go.uber.org/fx/fxtest"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// fakeHolds counts ExpireDueHolds calls. The first call expires one hold,
// the second fails, the rest expire nothing.
type fakeHolds struct {
	usecase.HoldUsecase

	mu    sync.Mutex
	calls int
	ctxs  []context.Context
}

func (f *fakeHolds) ExpireDueHolds(ctx context.Context) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.ctxs = append(f.ctxs, ctx)
	switch f.calls {
	case 1:
		return 1, nil
	case 2:
		return 0, errors.New("db down")
	}
	return 0, nil
}

func (f *fakeHolds) snapshot() (int, []context.Context) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls, append([]context.Context(nil), f.ctxs...)
}

func TestHoldSweeper_TicksUntilStopped(t *testing.T) {
	core, logs := observer.New(zapcore.InfoLevel)
	holds := &fakeHolds{}
	lc := fxtest.NewLifecycle(t)
	RunHoldSweeper(lc, holds, &fakeBookings{}, &config.Config{SeatHoldSweepInterval: 10 * time.Millisecond}, zap.New(core))
	lc.RequireStart()

	// Three calls prove the loop survives an error.
	deadline := time.Now().Add(2 * time.Second)
	for {
		if n, _ := holds.snapshot(); n >= 3 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("sweeper did not tick three times within 2s")
		}
		time.Sleep(5 * time.Millisecond)
	}

	stopped := make(chan struct{})
	go func() {
		lc.RequireStop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("Stop did not return within 1s")
	}

	calls, ctxs := holds.snapshot()
	for i, ctx := range ctxs {
		if ctx.Err() == nil {
			t.Errorf("call %d: context not cancelled after stop", i+1)
		}
	}
	time.Sleep(50 * time.Millisecond) // five intervals
	if n, _ := holds.snapshot(); n != calls {
		t.Errorf("calls after stop: %d, want %d", n, calls)
	}

	if n := logs.FilterLevelExact(zapcore.InfoLevel).FilterField(zap.Int("expired", 1)).Len(); n != 1 {
		t.Errorf("info logs with expired=1: %d, want 1", n)
	}
	if n := logs.FilterLevelExact(zapcore.ErrorLevel).Len(); n != 1 {
		t.Errorf("error logs: %d, want 1", n)
	}
	if n := logs.FilterLevelExact(zapcore.InfoLevel).Len(); n != 1 {
		t.Errorf("info logs: %d, want 1 (a zero count is not logged)", n)
	}
}

// fakeBookings counts ExpireDueBookings calls. The first call expires
// firstN bookings, the rest expire nothing.
type fakeBookings struct {
	usecase.BookingUsecase

	firstN int
	mu     sync.Mutex
	calls  int
}

func (f *fakeBookings) ExpireDueBookings(context.Context) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.calls == 1 {
		return f.firstN, nil
	}
	return 0, nil
}

func (f *fakeBookings) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

// The hold pass fails on its second tick; the booking pass must still run
// every tick and log its own count.
func TestRunHoldSweeper_SweepsBookings(t *testing.T) {
	core, logs := observer.New(zapcore.InfoLevel)
	holds, bookings := &fakeHolds{}, &fakeBookings{firstN: 2}
	lc := fxtest.NewLifecycle(t)
	RunHoldSweeper(lc, holds, bookings, &config.Config{SeatHoldSweepInterval: 10 * time.Millisecond}, zap.New(core))
	lc.RequireStart()

	deadline := time.Now().Add(2 * time.Second)
	for {
		if n, _ := holds.snapshot(); n >= 3 && bookings.count() >= 3 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("both passes did not run three times within 2s")
		}
		time.Sleep(5 * time.Millisecond)
	}
	lc.RequireStop()

	if n := logs.FilterLevelExact(zapcore.InfoLevel).FilterField(zap.Int("expired", 2)).Len(); n != 1 {
		t.Errorf("info logs with expired=2: %d, want 1", n)
	}
}
