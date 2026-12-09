//go:build integration

package realtime_test

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/realtime"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

const signalWait = 2 * time.Second

type listenerEnv struct {
	db     *repo.DB
	broker *realtime.Broker
	trip1  *models.Trip
	trip2  *models.Trip
	hold   *models.Hold
}

// newListenerEnv resets bluebus_test, builds two trips and an active hold,
// and runs a listener (fast backoff) until the test ends. It returns once
// the listener is LISTENing and has sent its first-connect resync, so
// subscriptions made afterwards see only later signals.
func newListenerEnv(t *testing.T) *listenerEnv {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)
	cat := testsupport.NewCatalogue(t, db)
	dep := time.Now().Add(48 * time.Hour)
	env := &listenerEnv{
		db:     db,
		broker: realtime.NewBroker(),
		trip1:  cat.Trip(t, cat.RouteAB, dep),
		trip2:  cat.Trip(t, cat.RouteBA, dep),
	}

	hash := "$argon2id$v=19$m=65536,t=3,p=2$c2FsdA$aGFzaA"
	u := &models.User{
		PublicID: id.New(), Name: "Listener", Email: "listener@example.com", PasswordHash: &hash,
		Role: enums.RoleCustomer, Status: enums.UserStatusActive,
	}
	if err := repository.NewUserRepository(db).Create(t.Context(), u); err != nil {
		t.Fatalf("create user: %v", err)
	}
	env.hold = &models.Hold{
		PublicID: id.New(), UserID: u.ID, ExpiresAt: time.Now().Add(10 * time.Minute), Status: enums.HoldStatusActive,
	}
	if err := db.Conn(t.Context()).Create(env.hold).Error; err != nil {
		t.Fatalf("create hold: %v", err)
	}

	// Every successful LISTEN, the first included, resyncs every subscriber.
	// A subscription taken before Run must get that resync; waiting for it
	// also keeps it away from the subscriptions the tests make afterwards.
	sentinel := env.broker.Subscribe("first-connect-sentinel")
	l := realtime.NewListener(testsupport.Config(t), env.broker, zap.NewNop()).WithBackoff(20*time.Millisecond, 100*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		l.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("listener Run did not return after cancel")
		}
		env.broker.Close()
	})
	if got := recv(t, sentinel); !got.Resync {
		t.Fatalf("first-connect signal = %+v, want resync", got)
	}
	sentinel.Close()
	env.listenerPID(t)
	return env
}

// listenerPID waits until the listener's backend has run LISTEN and is idle,
// and returns its pid.
func (e *listenerEnv) listenerPID(t *testing.T) int {
	t.Helper()
	return testsupport.SeatListenerPID(t, e.db, signalWait)
}

func (e *listenerEnv) holdSeat(t *testing.T, trip *models.Trip, seatNo string) {
	t.Helper()
	err := e.db.Exec("UPDATE trip_seats SET hold_id = ?, held_until = ? WHERE trip_id = ? AND seat_no = ?",
		e.hold.ID, e.hold.ExpiresAt, trip.ID, seatNo).Error
	if err != nil {
		t.Fatalf("hold seat %s: %v", seatNo, err)
	}
}

func (e *listenerEnv) notify(t *testing.T, payload string) {
	t.Helper()
	if err := e.db.Exec("SELECT pg_notify('trip_seat_changes', ?)", payload).Error; err != nil {
		t.Fatalf("pg_notify: %v", err)
	}
}

func recv(t *testing.T, sub usecase.SeatSubscription) usecase.SeatSignal {
	t.Helper()
	select {
	case s, ok := <-sub.C():
		if !ok {
			t.Fatal("subscription closed, want a signal")
		}
		return s
	case <-time.After(signalWait):
		t.Fatalf("no signal within %s", signalWait)
	}
	return usecase.SeatSignal{}
}

func seatSignal(seatNo string, status enums.SeatState, v int64) usecase.SeatSignal {
	return usecase.SeatSignal{Event: usecase.SeatEvent{SeatNo: seatNo, Status: status, Version: v}}
}

func TestListener_PublishesSeatChanges(t *testing.T) {
	env := newListenerEnv(t)
	s1 := env.broker.Subscribe(env.trip1.PublicID)
	s2 := env.broker.Subscribe(env.trip2.PublicID)

	env.holdSeat(t, env.trip1, "1A")
	if got, want := recv(t, s1), seatSignal("1A", enums.SeatStateHeld, 1); got != want {
		t.Fatalf("trip1 got %+v, want %+v", got, want)
	}

	// Notifications arrive in commit order on one connection, so if trip1's
	// event leaked to trip2 it would come before trip2's own.
	env.holdSeat(t, env.trip2, "2A")
	if got, want := recv(t, s2), seatSignal("2A", enums.SeatStateHeld, 1); got != want {
		t.Fatalf("trip2 got %+v, want only its own %+v", got, want)
	}
}

// A stream can subscribe after the HTTP server starts serving but before the
// first LISTEN lands, so the first connect resyncs too. newListenerEnv fails
// the test unless a subscription taken before Run gets that resync.
func TestListener_FirstConnectSendsResync(t *testing.T) {
	newListenerEnv(t)
}

// Review Focus 2: a dropped listener connection resyncs every subscriber and
// later changes still arrive.
func TestListener_ReconnectSendsResync(t *testing.T) {
	env := newListenerEnv(t)
	s1 := env.broker.Subscribe(env.trip1.PublicID)
	s2 := env.broker.Subscribe(env.trip2.PublicID)

	pid := env.listenerPID(t)
	var terminated bool
	if err := env.db.Raw("SELECT pg_terminate_backend(?)", pid).Scan(&terminated).Error; err != nil || !terminated {
		t.Fatalf("terminate listener backend %d: terminated=%v err=%v", pid, terminated, err)
	}

	for i, s := range []usecase.SeatSubscription{s1, s2} {
		if got := recv(t, s); !got.Resync {
			t.Fatalf("sub %d got %+v, want resync", i, got)
		}
	}
	if newPID := env.listenerPID(t); newPID == pid {
		t.Fatalf("listener backend pid unchanged (%d) after terminate", pid)
	}

	env.holdSeat(t, env.trip1, "1A")
	if got, want := recv(t, s1), seatSignal("1A", enums.SeatStateHeld, 1); got != want {
		t.Fatalf("after reconnect got %+v, want %+v", got, want)
	}
}

func TestListener_SkipsMalformedPayload(t *testing.T) {
	env := newListenerEnv(t)
	sub := env.broker.Subscribe(env.trip1.PublicID)

	env.notify(t, "not json")
	env.notify(t, `{"tripId":"`+env.trip1.PublicID+`","seatNo":"1A","status":"sold","version":7}`)
	env.notify(t, `{"tripId":"`+env.trip1.PublicID+`","status":"held","version":7}`)
	env.holdSeat(t, env.trip1, "1A")

	if got, want := recv(t, sub), seatSignal("1A", enums.SeatStateHeld, 1); got != want {
		t.Fatalf("got %+v, want only the real event %+v", got, want)
	}
}

// A bus change on edit replaces the trip's seat rows. The DELETE trigger
// notifies a resync for that trip only, and the rebuilt rows continue the
// old versions, so a client's cached versions never outrank later events.
func TestListener_BusChangeResyncsTrip(t *testing.T) {
	env := newListenerEnv(t)
	s1 := env.broker.Subscribe(env.trip1.PublicID)
	s2 := env.broker.Subscribe(env.trip2.PublicID)

	// Bump seat 1A to version 2 (held, then released) so the old rows carry
	// a version a client would have cached.
	env.holdSeat(t, env.trip1, "1A")
	recv(t, s1)
	if err := env.db.Exec("UPDATE trip_seats SET hold_id = NULL, held_until = NULL WHERE trip_id = ? AND seat_no = '1A'",
		env.trip1.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got := recv(t, s1); got.Event.Version != 2 {
		t.Fatalf("release = %+v, want version 2", got)
	}

	cfg := testsupport.Config(t)
	var bus models.Bus
	if err := env.db.Where("id NOT IN (?, ?)", env.trip1.BusID, env.trip2.BusID).Order("id").First(&bus).Error; err != nil {
		t.Fatal(err)
	}
	var route models.Route
	if err := env.db.Where("id = ?", env.trip1.RouteID).First(&route).Error; err != nil {
		t.Fatal(err)
	}
	ops := usecase.NewTripOpsUsecase(usecase.TripOpsDeps{
		Tx: env.db, Trips: repository.NewTripRepository(env.db), Routes: repository.NewRouteRepository(env.db),
		Buses: repository.NewBusRepository(env.db), Holds: repository.NewHoldRepository(env.db),
		Seats: repository.NewTripSeatRepository(env.db), Bookings: repository.NewBookingRepository(env.db),
		Orders: repository.NewOrderRepository(env.db),
		Access: repository.NewStaffAccessRepository(env.db), Clock: time.Now,
		Emails: usecase.NewEmailEnqueuer(repository.NewEmailOutboxRepository(env.db), time.Now, cfg),
	})
	if _, err := ops.EditTrip(t.Context(), env.trip1.PublicID, usecase.EditTripInput{
		RouteID: route.PublicID, BusID: bus.PublicID, Price: env.trip1.Price.StringFixed(2),
		DepartureAt: env.trip1.DepartureAt.Format(time.RFC3339), ArrivalAt: env.trip1.ArrivalAt.Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("edit bus: %v", err)
	}
	if got := recv(t, s1); !got.Resync {
		t.Fatalf("trip1 got %+v, want resync", got)
	}

	var minVersion int64
	if err := env.db.Raw("SELECT min(version) FROM trip_seats WHERE trip_id = ?", env.trip1.ID).Scan(&minVersion).Error; err != nil {
		t.Fatal(err)
	}
	if minVersion != 3 {
		t.Errorf("rebuilt rows start at version %d, want 3 (old max 2 + 1)", minVersion)
	}
	env.holdSeat(t, env.trip1, "1A")
	if got, want := recv(t, s1), seatSignal("1A", enums.SeatStateHeld, 4); got != want {
		t.Fatalf("after rebuild got %+v, want %+v", got, want)
	}

	// trip2's stream heard nothing: its own change is its first signal.
	env.holdSeat(t, env.trip2, "2A")
	if got, want := recv(t, s2), seatSignal("2A", enums.SeatStateHeld, 1); got != want {
		t.Fatalf("trip2 got %+v, want only its own %+v", got, want)
	}
}
