package worker

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/fx/fxtest"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
)

type countingRefunder struct {
	enabled bool
	calls   atomic.Int32
}

func (c *countingRefunder) Enabled() bool { return c.enabled }

func (c *countingRefunder) RunDue(context.Context) (int, error) {
	c.calls.Add(1)
	return 0, nil
}

func TestPaymentRefundLoop_TicksUntilCancelled(t *testing.T) {
	c := &countingRefunder{enabled: true}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { paymentRefundLoop(ctx, c, 5*time.Millisecond, zap.NewNop()); close(done) }()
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

func TestRunPaymentRefunds_SimulatorDoesNotRun(t *testing.T) {
	lc := fxtest.NewLifecycle(t)
	RunPaymentRefunds(lc, &countingRefunder{enabled: true}, &config.Config{PaymentGateway: config.PaymentGatewaySimulator}, zap.NewNop())
	lc.RequireStart().RequireStop()
}

func TestRunPaymentRefunds_NoGatewayLogsOnce(t *testing.T) {
	core, logs := observer.New(zap.ErrorLevel)
	lc := fxtest.NewLifecycle(t)
	c := &countingRefunder{}
	RunPaymentRefunds(lc, c, &config.Config{PaymentGateway: config.PaymentGatewayOmise}, zap.New(core))
	lc.RequireStart().RequireStop()
	if logs.Len() != 1 {
		t.Errorf("error logs = %d, want 1", logs.Len())
	}
	if c.calls.Load() != 0 {
		t.Errorf("RunDue calls = %d, want 0", c.calls.Load())
	}
}

func TestRunPaymentRefunds_StopsOnStop(t *testing.T) {
	lc := fxtest.NewLifecycle(t)
	RunPaymentRefunds(lc, &countingRefunder{enabled: true}, &config.Config{PaymentGateway: config.PaymentGatewayOmise}, zap.NewNop())
	lc.RequireStart()
	stopped := make(chan struct{})
	go func() { lc.RequireStop(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("Stop did not return within 1s")
	}
}
