package worker

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/fx/fxtest"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/paysig"
)

const cbSecret = "worker-test-secret-32-bytes-long!!"

type fakePayments struct {
	usecase.PaymentUsecase

	mu     sync.Mutex
	jobs   []usecase.CallbackJob
	marked []uint
	claims int
}

func (f *fakePayments) ClaimDueCallbacks(context.Context) ([]usecase.CallbackJob, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.claims++
	out := f.jobs
	f.jobs = nil
	return out, nil
}

func (f *fakePayments) MarkCallbackDelivered(_ context.Context, id uint) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.marked = append(f.marked, id)
	return nil
}

func (f *fakePayments) markedIDs() []uint {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]uint(nil), f.marked...)
}

type seen struct {
	ts, sig string
	body    []byte
}

func job(id uint, attempt int, dup bool) usecase.CallbackJob {
	reason := enums.PaymentFailureReason("card_declined")
	return usecase.CallbackJob{PaymentID: id, Attempt: attempt, Duplicate: dup, Body: usecase.PaymentCallback{
		PaymentID: "01HPAYMENT", Outcome: "failure", FailureReason: &reason,
	}}
}

func TestDeliver_SignedBodyThenMarked(t *testing.T) {
	var mu sync.Mutex
	var got []seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got = append(got, seen{r.Header.Get(paysig.HeaderTimestamp), r.Header.Get(paysig.HeaderSignature), b})
		mu.Unlock()
	}))
	defer srv.Close()

	fp := &fakePayments{jobs: []usecase.CallbackJob{job(7, 1, false)}}
	now := time.Unix(1_800_000_000, 0)
	s := NewCallbackSender(srv.URL, []byte(cbSecret), func() time.Time { return now })
	if n := DeliverDueCallbacks(t.Context(), fp, s, zap.NewNop()); n != 1 {
		t.Fatalf("delivered = %d, want 1", n)
	}
	if len(got) != 1 {
		t.Fatalf("requests = %d, want 1", len(got))
	}
	want := `{"paymentId":"01HPAYMENT","outcome":"failure","failureReason":"card_declined"}`
	if string(got[0].body) != want {
		t.Fatalf("body = %s", got[0].body)
	}
	if got[0].ts != strconv.FormatInt(now.Unix(), 10) {
		t.Fatalf("ts = %s", got[0].ts)
	}
	if err := paysig.Verify([]byte(cbSecret), got[0].ts, got[0].sig, got[0].body, now); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if m := fp.markedIDs(); len(m) != 1 || m[0] != 7 {
		t.Fatalf("marked = %v", m)
	}
}

func TestDeliver_DuplicateInParallelMarkedOnce(t *testing.T) {
	var arrived sync.WaitGroup
	var timedOut atomic.Bool
	arrived.Add(2)
	var mu sync.Mutex
	var got []seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got = append(got, seen{r.Header.Get(paysig.HeaderTimestamp), r.Header.Get(paysig.HeaderSignature), b})
		mu.Unlock()
		arrived.Done()
		// Both requests must be in flight before either answers.
		done := make(chan struct{})
		go func() { arrived.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			timedOut.Store(true)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	fp := &fakePayments{jobs: []usecase.CallbackJob{job(9, 1, true)}}
	s := NewCallbackSender(srv.URL, []byte(cbSecret), time.Now)
	if n := DeliverDueCallbacks(t.Context(), fp, s, zap.NewNop()); n != 1 {
		t.Fatalf("delivered = %d, want 1", n)
	}
	if timedOut.Load() {
		t.Fatal("second request never arrived while the first was in flight: not sent in parallel")
	}
	if len(got) != 2 || got[0].sig != got[1].sig || got[0].ts != got[1].ts || string(got[0].body) != string(got[1].body) {
		t.Fatalf("requests = %+v, want two identical", got)
	}
	if m := fp.markedIDs(); len(m) != 1 {
		t.Fatalf("marked = %v, want once", m)
	}
}

func TestDeliver_ServerErrorLeavesJobUnmarked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	core, logs := observer.New(zapcore.WarnLevel)
	fp := &fakePayments{jobs: []usecase.CallbackJob{job(3, 2, false)}}
	s := NewCallbackSender(srv.URL, []byte(cbSecret), time.Now)
	if n := DeliverDueCallbacks(t.Context(), fp, s, zap.New(core)); n != 0 {
		t.Fatalf("delivered = %d, want 0", n)
	}
	if m := fp.markedIDs(); len(m) != 0 {
		t.Fatalf("marked = %v, want none", m)
	}
	if logs.FilterLevelExact(zapcore.WarnLevel).Len() != 1 || logs.FilterLevelExact(zapcore.ErrorLevel).Len() != 0 {
		t.Fatalf("logs = %v, want one warn", logs.All())
	}
}

func TestDeliver_LastAttemptLogsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	core, logs := observer.New(zapcore.WarnLevel)
	fp := &fakePayments{jobs: []usecase.CallbackJob{job(3, usecase.CallbackMaxAttempts, false)}}
	s := NewCallbackSender(srv.URL, []byte(cbSecret), time.Now)
	DeliverDueCallbacks(t.Context(), fp, s, zap.New(core))
	if logs.FilterLevelExact(zapcore.ErrorLevel).Len() != 1 {
		t.Fatalf("logs = %v, want one error", logs.All())
	}
	for _, e := range logs.All() {
		for _, f := range e.Context {
			if f.String == cbSecret {
				t.Fatal("secret logged")
			}
		}
	}
}

type failingClaim struct {
	usecase.PaymentUsecase
}

func (failingClaim) ClaimDueCallbacks(context.Context) ([]usecase.CallbackJob, error) {
	return nil, errors.New("db down")
}

func TestDeliver_ClaimErrorLogged(t *testing.T) {
	core, logs := observer.New(zapcore.ErrorLevel)
	s := NewCallbackSender("http://127.0.0.1:1", []byte(cbSecret), time.Now)
	if n := DeliverDueCallbacks(t.Context(), failingClaim{}, s, zap.New(core)); n != 0 || logs.Len() != 1 {
		t.Fatalf("n=%d logs=%d", n, logs.Len())
	}
}

func TestRunPaymentCallbacks_TicksUntilStopped(t *testing.T) {
	fp := &fakePayments{}
	lc := fxtest.NewLifecycle(t)
	RunPaymentCallbacks(lc, fp, &config.Config{
		PaymentGateway:        config.PaymentGatewaySimulator,
		PaymentCallbackSecret: cbSecret, PaymentCallbackURL: "http://127.0.0.1:1", PaymentCallbackPollInterval: 10 * time.Millisecond,
	}, zap.NewNop())
	lc.RequireStart()

	deadline := time.Now().Add(2 * time.Second)
	for {
		fp.mu.Lock()
		n := fp.claims
		fp.mu.Unlock()
		if n >= 3 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("worker did not claim three times within 2s")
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
	fp.mu.Lock()
	n := fp.claims
	fp.mu.Unlock()
	time.Sleep(50 * time.Millisecond)
	fp.mu.Lock()
	defer fp.mu.Unlock()
	if fp.claims != n {
		t.Errorf("claims after stop: %d, want %d", fp.claims, n)
	}
}

func TestDeliver_DuplicateOneFailsOneSucceedsMarkedOnce(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if n.Add(1) == 1 {
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	fp := &fakePayments{jobs: []usecase.CallbackJob{job(11, 1, true)}}
	s := NewCallbackSender(srv.URL, []byte(cbSecret), time.Now)
	if got := DeliverDueCallbacks(t.Context(), fp, s, zap.NewNop()); got != 1 {
		t.Fatalf("delivered = %d, want 1", got)
	}
	if n.Load() != 2 {
		t.Fatalf("requests = %d, want 2", n.Load())
	}
	if m := fp.markedIDs(); len(m) != 1 || m[0] != 11 {
		t.Fatalf("marked = %v, want [11]", m)
	}
}
