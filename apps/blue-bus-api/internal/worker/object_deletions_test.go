package worker

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/fx/fxtest"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

type countingDeleter struct{ calls atomic.Int32 }

func (c *countingDeleter) DeleteDue(context.Context) (int, error) {
	c.calls.Add(1)
	return 0, nil
}

func TestObjectDeletionLoop_TicksUntilCancelled(t *testing.T) {
	c := &countingDeleter{}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { objectDeletionLoop(ctx, c, 5*time.Millisecond, zap.NewNop()); close(done) }()
	deadline := time.After(time.Second)
	for c.calls.Load() < 2 {
		select {
		case <-deadline:
			t.Fatal("loop did not tick")
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("loop did not stop")
	}
}

func TestRunObjectDeletions_StopsOnStop(t *testing.T) {
	var uc usecase.ObjectDeletionUsecase = &countingDeleter{}
	lc := fxtest.NewLifecycle(t)
	RunObjectDeletions(lc, uc, zap.NewNop())
	lc.RequireStart()
	stopped := make(chan struct{})
	go func() { lc.RequireStop(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("Stop did not return within 1s")
	}
}
