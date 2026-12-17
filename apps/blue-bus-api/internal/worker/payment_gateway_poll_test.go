package worker

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/fx/fxtest"
	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

type fakePoller struct {
	usecase.PaymentUsecase
	polls  atomic.Int32
	claims atomic.Int32
}

func (f *fakePoller) PollOmise(context.Context) (int, error) {
	f.polls.Add(1)
	return 0, nil
}

func (f *fakePoller) ClaimDueCallbacks(context.Context) ([]usecase.CallbackJob, error) {
	f.claims.Add(1)
	return nil, nil
}

func TestRunPaymentGatewayPoll_TicksUntilStopped(t *testing.T) {
	fp := &fakePoller{}
	lc := fxtest.NewLifecycle(t)
	RunPaymentGatewayPoll(lc, fp, &config.Config{
		PaymentGateway: config.PaymentGatewayOmise, OmiseSecretKey: "skey_test_x", PaymentCallbackPollInterval: 10 * time.Millisecond,
	}, zap.NewNop())
	lc.RequireStart()

	deadline := time.Now().Add(2 * time.Second)
	for fp.polls.Load() < 3 {
		if time.Now().After(deadline) {
			t.Fatal("worker did not poll three times within 2s")
		}
		time.Sleep(5 * time.Millisecond)
	}
	stopped := make(chan struct{})
	go func() { lc.RequireStop(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("Stop did not return within 1s")
	}
	n := fp.polls.Load()
	time.Sleep(50 * time.Millisecond)
	if got := fp.polls.Load(); got != n {
		t.Errorf("polls after stop: %d, want %d", got, n)
	}
}

// The simulator callback worker always runs (it claims only simulator rows);
// the Omise poller runs whenever an Omise key is set, whichever gateway takes
// new payments, so a switch never strands the other gateway's attempts.
func TestPaymentWorkers_RunByKeyNotGateway(t *testing.T) {
	for _, tc := range []struct {
		gw, key   string
		wantPolls bool
	}{
		{config.PaymentGatewaySimulator, "", false},
		{config.PaymentGatewaySimulator, "skey_test_x", true},
		{config.PaymentGatewayOmise, "skey_test_x", true},
	} {
		t.Run(tc.gw+"/key="+tc.key, func(t *testing.T) {
			fp := &fakePoller{}
			lc := fxtest.NewLifecycle(t)
			cfg := &config.Config{
				PaymentGateway: tc.gw, OmiseSecretKey: tc.key,
				PaymentCallbackSecret: cbSecret, PaymentCallbackURL: "http://127.0.0.1:1",
				PaymentCallbackPollInterval: 5 * time.Millisecond,
			}
			RunPaymentCallbacks(lc, fp, cfg, zap.NewNop())
			RunPaymentGatewayPoll(lc, fp, cfg, zap.NewNop())
			lc.RequireStart()
			time.Sleep(60 * time.Millisecond)
			lc.RequireStop()
			polls, claims := fp.polls.Load(), fp.claims.Load()
			if claims == 0 {
				t.Errorf("claims = 0, want the simulator callbacks delivered")
			}
			if (polls > 0) != tc.wantPolls {
				t.Errorf("polls = %d, want polling %v", polls, tc.wantPolls)
			}
		})
	}
}
