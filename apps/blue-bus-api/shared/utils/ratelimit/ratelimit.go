// Package ratelimit is an in-memory sliding-window limiter (SEC-08). It keeps
// the hit times of each key and counts those younger than the window. The
// caller passes `now`, so usecases judge limits by their own clock.
//
// Keys are often caller-controlled (an email up to the request body cap), so
// each is stored as its SHA-256 digest, and the number of keys is capped:
// at the cap a new key is not recorded (fail open; failing closed would let a
// spray of random keys lock everyone out).
//
// State lives in this process: it resets on restart, and several API
// instances would each allow the full limit. A shared store (Postgres, Redis)
// can replace it behind the same methods.
package ratelimit

import (
	"crypto/sha256"
	"slices"
	"sync"
	"time"
)

// DefaultMaxKeys is how many keys a Limiter tracks at most.
const DefaultMaxKeys = 100_000

// Limiter allows at most limit hits per key within any window. Safe for
// concurrent use.
type Limiter struct {
	limit   int
	window  time.Duration
	maxKeys int

	mu        sync.Mutex
	hits      map[string][]time.Time
	lastSweep time.Time
}

// Option configures a Limiter.
type Option func(*Limiter)

// WithMaxKeys caps the number of tracked keys (default DefaultMaxKeys).
func WithMaxKeys(n int) Option { return func(l *Limiter) { l.maxKeys = n } }

// New returns a Limiter of limit hits per window.
func New(limit int, window time.Duration, opts ...Option) *Limiter {
	l := &Limiter{limit: limit, window: window, maxKeys: DefaultMaxKeys, hits: map[string][]time.Time{}}
	for _, o := range opts {
		o(l)
	}
	return l
}

// Blocked reports whether key already has limit hits younger than the
// window at now, and how long until fewer than limit remain.
func (l *Limiter) Blocked(key string, now time.Time) (retryAfter time.Duration, blocked bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.blockedLocked(digest(key), now)
}

// Hit records one attempt for key at now.
func (l *Limiter) Hit(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hitLocked(digest(key), now)
}

// Allow records an attempt for key unless it is blocked; a refused attempt
// is not recorded.
func (l *Limiter) Allow(key string, now time.Time) (retryAfter time.Duration, ok bool) {
	_, wait, ok := l.Acquire(key, now)
	return wait, ok
}

// Acquire is Allow that also returns the recorded hit, so a caller whose
// attempt turns out not to count can take it back with Release. Recording
// before the caller's slow work (a password verify) keeps a concurrent burst
// from slipping past the limit.
func (l *Limiter) Acquire(key string, now time.Time) (stamp time.Time, retryAfter time.Duration, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	k := digest(key)
	if wait, blocked := l.blockedLocked(k, now); blocked {
		return time.Time{}, wait, false
	}
	l.hitLocked(k, now)
	return now, 0, true
}

// Release removes one hit of key recorded at stamp, if it is still there.
func (l *Limiter) Release(key string, stamp time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	k := digest(key)
	hits := l.hits[k]
	i := slices.IndexFunc(hits, func(h time.Time) bool { return h.Equal(stamp) })
	if i < 0 {
		return
	}
	if hits = slices.Delete(hits, i, i+1); len(hits) == 0 {
		delete(l.hits, k)
	} else {
		l.hits[k] = hits
	}
}

// Reset forgets every hit of key.
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.hits, digest(key))
}

func digest(key string) string {
	sum := sha256.Sum256([]byte(key))
	return string(sum[:])
}

func (l *Limiter) blockedLocked(k string, now time.Time) (time.Duration, bool) {
	live := l.pruneLocked(k, now)
	if len(live) < l.limit {
		return 0, false
	}
	return live[len(live)-l.limit].Add(l.window).Sub(now), true
}

func (l *Limiter) hitLocked(k string, now time.Time) {
	if now.Sub(l.lastSweep) >= l.window {
		l.lastSweep = now
		for other := range l.hits {
			l.pruneLocked(other, now)
		}
	}
	hits := l.pruneLocked(k, now)
	if hits == nil && len(l.hits) >= l.maxKeys {
		return // fail open at the key cap
	}
	// Keep the hits sorted: concurrent callers read their clock before the
	// lock, so a hit can arrive slightly after a later one.
	i, _ := slices.BinarySearchFunc(hits, now, func(a, b time.Time) int { return a.Compare(b) })
	l.hits[k] = slices.Insert(hits, i, now)
}

// pruneLocked drops k's hits that are window or older at now (deleting the
// key once none is left) and returns the rest, oldest first.
func (l *Limiter) pruneLocked(k string, now time.Time) []time.Time {
	hits := l.hits[k]
	i := 0
	for i < len(hits) && now.Sub(hits[i]) >= l.window {
		i++
	}
	if i == len(hits) {
		delete(l.hits, k)
		return nil
	}
	if i > 0 {
		hits = append(hits[:0:0], hits[i:]...)
		l.hits[k] = hits
	}
	return hits
}
