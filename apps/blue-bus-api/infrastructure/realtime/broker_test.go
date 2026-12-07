package realtime

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func held(seat string, v int64) usecase.SeatEvent {
	return usecase.SeatEvent{SeatNo: seat, Status: enums.SeatStateHeld, Version: v}
}

// next reads one signal, failing the test if none arrives within a second
// or the channel is closed.
func next(t *testing.T, sub usecase.SeatSubscription) usecase.SeatSignal {
	t.Helper()
	select {
	case s, ok := <-sub.C():
		if !ok {
			t.Fatal("subscription closed, want a signal")
		}
		return s
	case <-time.After(time.Second):
		t.Fatal("no signal within 1s")
	}
	return usecase.SeatSignal{}
}

// assertEmpty fails if a signal is already queued.
func assertEmpty(t *testing.T, sub usecase.SeatSubscription) {
	t.Helper()
	select {
	case s, ok := <-sub.C():
		t.Fatalf("unexpected signal %+v (open=%v)", s, ok)
	default:
	}
}

// assertClosed fails unless C is closed with nothing left in it.
func assertClosed(t *testing.T, sub usecase.SeatSubscription) {
	t.Helper()
	select {
	case s, ok := <-sub.C():
		if ok {
			t.Fatalf("got signal %+v, want closed channel", s)
		}
	case <-time.After(time.Second):
		t.Fatal("channel not closed within 1s")
	}
}

func TestBroker_DeliversOnlyToThatTrip(t *testing.T) {
	b := NewBroker()
	t.Cleanup(b.Close)
	s1 := b.Subscribe("T1")
	s2 := b.Subscribe("T2")

	b.Publish("T1", held("1A", 1))

	if got := next(t, s1); got != (usecase.SeatSignal{Event: held("1A", 1)}) {
		t.Fatalf("T1 got %+v, want 1A held v1", got)
	}
	select {
	case s := <-s2.C():
		t.Fatalf("T2 got %+v, want nothing", s)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestBroker_OverflowBecomesResync(t *testing.T) {
	b := NewBroker()
	t.Cleanup(b.Close)
	sub := b.Subscribe("T1")

	for i := range subscriberBuffer + 1 {
		b.Publish("T1", held("1A", int64(i+1))) // must never block
	}

	if got := next(t, sub); !got.Resync {
		t.Fatalf("first signal = %+v, want resync", got)
	}
	assertEmpty(t, sub)

	// The subscriber recovers: later events flow again.
	b.Publish("T1", held("2B", 99))
	if got := next(t, sub); got != (usecase.SeatSignal{Event: held("2B", 99)}) {
		t.Fatalf("after resync got %+v, want 2B held v99", got)
	}
}

func TestBroker_ResyncAllAndClose(t *testing.T) {
	b := NewBroker()
	subs := []usecase.SeatSubscription{b.Subscribe("T1"), b.Subscribe("T1"), b.Subscribe("T2")}

	b.ResyncAll()
	for i, s := range subs {
		if got := next(t, s); !got.Resync {
			t.Fatalf("sub %d got %+v, want resync", i, got)
		}
	}

	b.Close()
	for _, s := range subs {
		assertClosed(t, s)
		s.Close() // idempotent after the broker closed it
	}
	b.Close() // idempotent

	late := b.Subscribe("T1")
	assertClosed(t, late)
	b.Publish("T1", held("1A", 1)) // no panic on a closed broker
	late.Close()
}

func TestBroker_CloseSubscriptionStopsDelivery(t *testing.T) {
	b := NewBroker()
	t.Cleanup(b.Close)
	gone := b.Subscribe("T1")
	stays := b.Subscribe("T1")

	gone.Close()
	gone.Close() // idempotent
	assertClosed(t, gone)

	b.Publish("T1", held("1A", 1))
	b.ResyncAll()
	if got := next(t, stays); got != (usecase.SeatSignal{Event: held("1A", 1)}) {
		t.Fatalf("remaining sub got %+v, want 1A held v1", got)
	}
	if got := next(t, stays); !got.Resync {
		t.Fatalf("remaining sub got %+v, want resync", got)
	}
}

func TestBroker_ResyncOneTrip(t *testing.T) {
	b := NewBroker()
	t.Cleanup(b.Close)
	s1a, s1b, s2 := b.Subscribe("T1"), b.Subscribe("T1"), b.Subscribe("T2")

	b.Resync("T1")
	for i, s := range []usecase.SeatSubscription{s1a, s1b} {
		if got := next(t, s); !got.Resync {
			t.Fatalf("T1 sub %d got %+v, want resync", i, got)
		}
	}
	assertEmpty(t, s2)
}

func TestDecodePayload_LayoutResync(t *testing.T) {
	trip, sig, err := decodePayload(`{"tripId":"T1","kind":"resync"}`)
	if err != nil || trip != "T1" || !sig.Resync {
		t.Fatalf("resync payload = %q %+v %v", trip, sig, err)
	}
	if _, _, err := decodePayload(`{"kind":"resync"}`); err == nil {
		t.Error("resync without tripId accepted")
	}
	trip, sig, err = decodePayload(`{"tripId":"T1","seatNo":"1A","status":"held","version":3}`)
	if err != nil || trip != "T1" || sig.Resync || sig.Event != held("1A", 3) {
		t.Fatalf("seat payload = %q %+v %v", trip, sig, err)
	}
}
