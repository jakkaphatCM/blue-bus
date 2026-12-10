package ratelimit_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ratelimit"
)

var t0 = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

func TestLimiter_BlocksAtLimit(t *testing.T) {
	l := ratelimit.New(3, time.Minute)
	for range 3 {
		l.Hit("k", t0)
	}
	if wait, blocked := l.Blocked("k", t0); !blocked || wait != time.Minute {
		t.Fatalf("Blocked = (%v, %v), want (1m, true)", wait, blocked)
	}
	if _, blocked := l.Blocked("other", t0); blocked {
		t.Fatal("other key blocked")
	}
}

func TestLimiter_WindowSlides(t *testing.T) {
	l := ratelimit.New(3, time.Minute)
	l.Hit("k", t0)
	l.Hit("k", t0.Add(10*time.Second))
	l.Hit("k", t0.Add(20*time.Second))
	if wait, blocked := l.Blocked("k", t0.Add(59*time.Second)); !blocked || wait != time.Second {
		t.Fatalf("at 59s = (%v, %v), want (1s, true)", wait, blocked)
	}
	if _, blocked := l.Blocked("k", t0.Add(time.Minute)); blocked {
		t.Fatal("at 60s still blocked; the t0 hit should have expired")
	}
}

func TestLimiter_AllowCountsOnlyAllowed(t *testing.T) {
	l := ratelimit.New(2, time.Minute)
	for i := range 2 {
		if _, ok := l.Allow("k", t0); !ok {
			t.Fatalf("Allow %d refused", i+1)
		}
	}
	if wait, ok := l.Allow("k", t0); ok || wait != time.Minute {
		t.Fatalf("3rd Allow = (%v, %v), want (1m, false)", wait, ok)
	}
	if _, ok := l.Allow("k", t0.Add(time.Minute)); !ok {
		t.Fatal("Allow after the window refused; the refused call must not be recorded")
	}
}

func TestLimiter_Reset(t *testing.T) {
	l := ratelimit.New(2, time.Minute)
	l.Hit("k", t0)
	l.Hit("k", t0)
	l.Reset("k")
	if _, blocked := l.Blocked("k", t0); blocked {
		t.Fatal("blocked after Reset")
	}
}

func TestLimiter_Concurrent(t *testing.T) {
	l := ratelimit.New(10, time.Minute)
	var ok atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if _, allowed := l.Allow("k", t0); allowed {
				ok.Add(1)
			}
		})
	}
	wg.Wait()
	if n := ok.Load(); n != 10 {
		t.Fatalf("allowed %d, want 10", n)
	}
}

// Concurrent callers read their clock before taking the lock, so hits can
// arrive slightly out of order; expiry must still follow the hit times.
func TestLimiter_OutOfOrderHits(t *testing.T) {
	l := ratelimit.New(2, time.Minute)
	l.Hit("k", t0.Add(10*time.Second))
	l.Hit("k", t0)
	if wait, blocked := l.Blocked("k", t0.Add(30*time.Second)); !blocked || wait != 30*time.Second {
		t.Fatalf("at 30s = (%v, %v), want (30s, true)", wait, blocked)
	}
	if _, blocked := l.Blocked("k", t0.Add(time.Minute)); blocked {
		t.Fatal("at 60s still blocked; the t0 hit should have expired")
	}
}

// Hit does not check the limit (concurrent failed logins can pass Blocked
// together), so a key can hold more hits than the limit; the block lasts
// until fewer than limit remain.
func TestLimiter_RetryAfterWithMoreHitsThanLimit(t *testing.T) {
	l := ratelimit.New(2, time.Minute)
	l.Hit("k", t0)
	l.Hit("k", t0.Add(10*time.Second))
	l.Hit("k", t0.Add(20*time.Second))
	if wait, blocked := l.Blocked("k", t0.Add(30*time.Second)); !blocked || wait != 40*time.Second {
		t.Fatalf("at 30s = (%v, %v), want (40s, true)", wait, blocked)
	}
}

// Acquire records the attempt atomically before the caller's slow work;
// Release takes back exactly that attempt.
func TestLimiter_AcquireRelease(t *testing.T) {
	l := ratelimit.New(2, time.Minute)
	first, _, ok1 := l.Acquire("k", t0)
	_, _, ok2 := l.Acquire("k", t0.Add(time.Second))
	if !ok1 || !ok2 {
		t.Fatal("first two Acquire refused")
	}
	if _, wait, ok := l.Acquire("k", t0.Add(2*time.Second)); ok || wait != 58*time.Second {
		t.Fatalf("3rd Acquire = (%v, %v), want (58s, false)", wait, ok)
	}
	l.Release("k", first)
	if _, _, ok := l.Acquire("k", t0.Add(2*time.Second)); !ok {
		t.Fatal("Acquire after Release refused")
	}
}
