package worker

import (
	"context"
	"sync"
	"testing"
	"time"

	"go.uber.org/fx/fxtest"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

type fakeSchedules struct {
	usecase.TripScheduleUsecase

	mu      sync.Mutex
	calls   int
	horizon int
	called  chan struct{}
}

func (f *fakeSchedules) Generate(_ context.Context, _ time.Time, horizonDays int) (usecase.GenerateResult, error) {
	f.mu.Lock()
	f.calls++
	f.horizon = horizonDays
	f.mu.Unlock()
	select {
	case f.called <- struct{}{}:
	default:
	}
	return usecase.GenerateResult{}, nil
}

func TestTripGenerator_RunsOnStartAndStops(t *testing.T) {
	f := &fakeSchedules{called: make(chan struct{}, 1)}
	lc := fxtest.NewLifecycle(t)
	RunTripGenerator(lc, f, time.Now, zap.NewNop())
	lc.RequireStart()

	select {
	case <-f.called:
	case <-time.After(2 * time.Second):
		t.Fatal("Generate was not called on start")
	}

	stopped := make(chan struct{})
	go func() { lc.RequireStop(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("Stop did not return promptly")
	}

	f.mu.Lock()
	defer f.mu.Unlock()
	if f.calls != 1 {
		t.Errorf("Generate calls = %d, want 1", f.calls)
	}
	if f.horizon != repository.ScheduleHorizonDays {
		t.Errorf("horizon = %d, want %d", f.horizon, repository.ScheduleHorizonDays)
	}
}

func TestTripGenerator_TicksRepeat(t *testing.T) {
	f := &fakeSchedules{called: make(chan struct{}, 10)}
	lc := fxtest.NewLifecycle(t)
	runTripGenerator(lc, f, time.Now, 10*time.Millisecond, zap.NewNop())
	lc.RequireStart()
	defer lc.RequireStop()
	for range 3 {
		select {
		case <-f.called:
		case <-time.After(2 * time.Second):
			t.Fatal("Generate did not repeat on the ticker")
		}
	}
}
