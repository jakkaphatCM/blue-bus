// Package realtime fans the trip_seats trigger's notifications out to
// in-process subscribers (the seat SSE streams). Go code never originates
// seat events: the Listener relays what Postgres sends, the Broker routes it.
package realtime

import (
	"sync"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// subscriberBuffer is how many signals a subscriber may fall behind before
// its queue is replaced by a single resync.
const subscriberBuffer = 64

var resync = usecase.SeatSignal{Resync: true}

// Broker routes seat events to the subscribers of one trip. Publish never
// blocks: a subscriber whose buffer is full loses its queue and gets one
// resync instead, so a slow stream cannot stall the others.
type Broker struct {
	mu     sync.Mutex
	subs   map[string]map[*subscription]struct{}
	closed bool
}

// NewBroker returns an open broker with no subscribers.
func NewBroker() *Broker {
	return &Broker{subs: make(map[string]map[*subscription]struct{})}
}

// Subscribe registers a subscriber for the trip. After Close it returns a
// subscription whose channel is already closed.
func (b *Broker) Subscribe(tripPublicID string) usecase.SeatSubscription {
	s := &subscription{b: b, trip: tripPublicID, ch: make(chan usecase.SeatSignal, subscriberBuffer)}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		s.closed = true
		close(s.ch)
		return s
	}
	set := b.subs[tripPublicID]
	if set == nil {
		set = make(map[*subscription]struct{})
		b.subs[tripPublicID] = set
	}
	set[s] = struct{}{}
	return s
}

// Publish delivers e to the trip's subscribers only.
func (b *Broker) Publish(tripPublicID string, e usecase.SeatEvent) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for s := range b.subs[tripPublicID] {
		s.send(usecase.SeatSignal{Event: e})
	}
}

// Resync tells the trip's subscribers to reload their snapshot, e.g. after
// the database announced that the trip's seat rows were replaced.
func (b *Broker) Resync(tripPublicID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for s := range b.subs[tripPublicID] {
		s.send(resync)
	}
}

// ResyncAll tells every subscriber to reload its snapshot, e.g. after the
// listener reconnected and may have missed notifications.
func (b *Broker) ResyncAll() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, set := range b.subs {
		for s := range set {
			s.send(resync)
		}
	}
}

// Close closes every subscription channel. It is idempotent.
func (b *Broker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	for trip, set := range b.subs {
		for s := range set {
			s.closeLocked()
		}
		delete(b.subs, trip)
	}
}

// subscription is guarded by its broker's mutex: only the broker sends on
// ch and only under b.mu, so send can drain and refill without racing
// another sender, and ch is never sent on after it is closed.
type subscription struct {
	b      *Broker
	trip   string
	ch     chan usecase.SeatSignal
	closed bool
}

func (s *subscription) C() <-chan usecase.SeatSignal { return s.ch }

// Close unsubscribes and closes C. It is idempotent.
func (s *subscription) Close() {
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	if s.closed {
		return
	}
	if set := s.b.subs[s.trip]; set != nil {
		delete(set, s)
		if len(set) == 0 {
			delete(s.b.subs, s.trip)
		}
	}
	s.closeLocked()
}

func (s *subscription) closeLocked() {
	if !s.closed {
		s.closed = true
		close(s.ch)
	}
}

// send enqueues sig without blocking. On a full buffer it drops the queued
// signals and enqueues a single resync: the subscriber must reload anyway.
// Caller holds s.b.mu.
func (s *subscription) send(sig usecase.SeatSignal) {
	select {
	case s.ch <- sig:
		return
	default:
	}
	for drained := false; !drained; {
		select {
		case <-s.ch:
		default:
			drained = true
		}
	}
	// The buffer is empty and only we send, so this cannot block; the select
	// is belt and braces.
	select {
	case s.ch <- resync:
	default:
	}
}
