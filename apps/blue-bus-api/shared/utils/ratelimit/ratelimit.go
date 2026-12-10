// Package ratelimit is an in-memory sliding-window limiter (SEC-08). It keeps
// the hit times of each key and counts those younger than the window. The
// caller passes `now`, so usecases judge limits by their own clock.
//
// State lives in this process: it resets on restart, and several API
// instances would each allow the full limit. A shared store (Postgres, Redis)
// can replace it behind the same methods.
package ratelimit

import (
	"slices"
	"sync"
	"time"
)

// Limiter allows at most limit hits per key within any window. Safe for
// concurrent use.
type Limiter struct {
	limit  int
	window time.Duration

	mu        sync.Mutex
	hits      map[string][]time.Time
	lastSweep time.Time
}

// New returns a Limiter of limit hits per window.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{limit: limit, window: window, hits: map[string][]time.Time{}}
}

// Blocked reports whether key already has limit hits younger than the
// window at now, and how long until fewer than limit remain.
func (l *Limiter) Blocked(key string, now time.Time) (retryAfter time.Duration, blocked bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.blockedLocked(key, now)
}

// Hit records one attempt for key at now.
func (l *Limiter) Hit(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hitLocked(key, now)
}

// Allow records an attempt for key unless it is blocked; a refused attempt
// is not recorded.
func (l *Limiter) Allow(key string, now time.Time) (retryAfter time.Duration, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if wait, blocked := l.blockedLocked(key, now); blocked {
		return wait, false
	}
	l.hitLocked(key, now)
	return 0, true
}

// Reset forgets every hit of key.
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.hits, key)
}

func (l *Limiter) blockedLocked(key string, now time.Time) (time.Duration, bool) {
	live := l.pruneLocked(key, now)
	if len(live) < l.limit {
		return 0, false
	}
	return live[len(live)-l.limit].Add(l.window).Sub(now), true
}

func (l *Limiter) hitLocked(key string, now time.Time) {
	hits := l.pruneLocked(key, now)
	// Keep the hits sorted: concurrent callers read their clock before the
	// lock, so a hit can arrive slightly after a later one.
	i, _ := slices.BinarySearchFunc(hits, now, func(a, b time.Time) int { return a.Compare(b) })
	l.hits[key] = slices.Insert(hits, i, now)
	if now.Sub(l.lastSweep) >= l.window {
		l.lastSweep = now
		for k := range l.hits {
			l.pruneLocked(k, now)
		}
	}
}

// pruneLocked drops key's hits that are window or older at now (deleting the
// key once none is left) and returns the rest, oldest first.
func (l *Limiter) pruneLocked(key string, now time.Time) []time.Time {
	hits := l.hits[key]
	i := 0
	for i < len(hits) && now.Sub(hits[i]) >= l.window {
		i++
	}
	if i == len(hits) {
		delete(l.hits, key)
		return nil
	}
	if i > 0 {
		hits = append(hits[:0:0], hits[i:]...)
		l.hits[key] = hits
	}
	return hits
}
