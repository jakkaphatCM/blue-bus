package ratelimit

import (
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

// A caller-controlled key (an email up to the 1 MiB body cap) must not be
// kept as is: every key costs a fixed-size digest.
func TestLimiter_StoresBoundedKeys(t *testing.T) {
	l := New(5, time.Hour)
	l.Hit(strings.Repeat("a", 1<<20)+"@example.com", t0)
	for k := range l.hits {
		if len(k) > 32 {
			t.Fatalf("stored key is %d bytes, want <= 32", len(k))
		}
	}
}

// At the key cap a new key is not recorded (fail open: failing closed would
// let a spray of random keys lock everyone out); existing keys still count.
func TestLimiter_FailsOpenAtKeyCap(t *testing.T) {
	l := New(1, time.Minute, WithMaxKeys(2))
	l.Hit("a", t0)
	l.Hit("b", t0)
	for i := range 3 {
		if _, ok := l.Allow("c", t0); !ok {
			t.Fatalf("Allow c #%d refused at the key cap, want fail open", i+1)
		}
	}
	if len(l.hits) != 2 {
		t.Fatalf("keys = %d, want 2", len(l.hits))
	}
	if _, blocked := l.Blocked("a", t0); !blocked {
		t.Fatal("existing key a no longer blocked")
	}
}

// The periodic sweep frees keys whose hits all expired, not only the key
// being hit.
func TestLimiter_SweepPrunesOtherKeys(t *testing.T) {
	l := New(5, time.Minute)
	l.Hit("a", t0)
	l.Hit("b", t0.Add(time.Minute))
	if len(l.hits) != 1 {
		t.Fatalf("keys after the sweep = %d, want 1 (a expired)", len(l.hits))
	}
}
