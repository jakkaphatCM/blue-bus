//go:build integration

package routers_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/httpserver"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/realtime"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/routers"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// frameWait bounds every wait for a stream frame (TECH-01: within 2 s).
const frameWait = 2 * time.Second

const (
	frameRetry  = "retry: 3000"
	frameReady  = "event: ready\ndata: {}"
	frameResync = "event: resync\ndata: {}"
	framePing   = ": ping"
)

// streamHarness serves the seat stream route on bluebus_test, fed by a real
// broker that tests publish to directly.
type streamHarness struct {
	t      *testing.T
	db     *repo.DB
	broker *realtime.Broker
	e      *engine.Engine
	h      *handler.SeatStreamHandler
	trip   *models.Trip
	other  *models.Trip
}

func newStreamHarness(t *testing.T) *streamHarness {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)
	cat := testsupport.NewCatalogue(t, db)
	dep := time.Now().Add(48 * time.Hour)

	broker := realtime.NewBroker()
	t.Cleanup(broker.Close)
	uc := usecase.NewSeatStreamUsecase(repository.NewTripRepository(db), broker, time.Now)
	e := httpserver.NewEngine(&config.Config{AppEnv: "development"}, zap.NewNop())
	h := handler.NewSeatStreamHandler(uc, e)
	routers.RegisterSeatStreamRoutes(e, h)

	return &streamHarness{
		t: t, db: db, broker: broker, e: e, h: h,
		trip:  cat.Trip(t, cat.RouteAB, dep),
		other: cat.Trip(t, cat.RouteBA, dep),
	}
}

// serve starts an HTTP server for the engine; configure may adjust it before
// it starts. Streams opened later are closed first at cleanup, so Close does
// not wait on them.
func (s *streamHarness) serve(configure func(*http.Server)) *httptest.Server {
	s.t.Helper()
	srv := httptest.NewUnstartedServer(s.e)
	if configure != nil {
		configure(srv.Config)
	}
	srv.Start()
	s.t.Cleanup(srv.Close)
	return srv
}

func streamPath(tripID string) string { return "/api/v1/trips/" + tripID + "/seats/stream" }

// sseStream reads an open stream frame by frame. A frame is the lines up to
// a blank line, joined by "\n".
type sseStream struct {
	t      *testing.T
	res    *http.Response
	frames chan string
}

func openStream(t *testing.T, url string) *sseStream {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		cancel()
		t.Fatalf("GET %s: %v", url, err)
	}
	st := &sseStream{t: t, res: res, frames: make(chan string)}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer close(st.frames)
		r := bufio.NewReader(res.Body)
		var lines []string
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimSuffix(line, "\n")
			if line != "" {
				lines = append(lines, line)
				continue
			}
			if lines == nil {
				continue
			}
			select {
			case st.frames <- strings.Join(lines, "\n"):
			case <-ctx.Done():
				return
			}
			lines = nil
		}
	}()
	t.Cleanup(func() {
		cancel()
		_ = res.Body.Close()
		<-done
	})
	return st
}

// next returns the next frame, failing if none arrives within frameWait or
// the stream ends.
func (st *sseStream) next() string {
	st.t.Helper()
	select {
	case f, ok := <-st.frames:
		if !ok {
			st.t.Fatal("stream ended, want a frame")
		}
		return f
	case <-time.After(frameWait):
		st.t.Fatalf("no frame within %s", frameWait)
	}
	return ""
}

// expect fails unless the next frame is want.
func (st *sseStream) expect(want string) {
	st.t.Helper()
	if got := st.next(); got != want {
		st.t.Fatalf("frame = %q, want %q", got, want)
	}
}

// waitFor reads frames until one equals want, skipping any frame in skip.
// Any other frame fails the test.
func (st *sseStream) waitFor(want string, skip ...string) {
	st.t.Helper()
	deadline := time.After(frameWait)
	for {
		select {
		case f, ok := <-st.frames:
			if !ok {
				st.t.Fatalf("stream ended before %q", want)
			}
			if f == want {
				return
			}
			skipped := false
			for _, s := range skip {
				skipped = skipped || f == s
			}
			if !skipped {
				st.t.Fatalf("frame = %q while waiting for %q", f, want)
			}
		case <-deadline:
			st.t.Fatalf("no %q within %s", want, frameWait)
		}
	}
}

// seatFrame is the exact wire form of a seat event (H15).
func seatFrame(seatNo, status string, version int) string {
	return fmt.Sprintf("event: seat\ndata: {\"seatNo\":%q,\"status\":%q,\"version\":%d}", seatNo, status, version)
}

func TestSeatStream_UnknownTrip404(t *testing.T) {
	s := newStreamHarness(t)
	srv := s.serve(nil)

	res, err := http.Get(srv.URL + streamPath(id.New()))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if res.StatusCode != http.StatusNotFound || body.Error.Code != "TRIP_NOT_FOUND" {
		t.Fatalf("unknown trip = %d %q, want 404 TRIP_NOT_FOUND", res.StatusCode, body.Error.Code)
	}
	if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
}

func TestSeatStream_StartsWithRetryAndReady(t *testing.T) {
	s := newStreamHarness(t)
	srv := s.serve(nil)

	st := openStream(t, srv.URL+streamPath(s.trip.PublicID))
	if st.res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", st.res.StatusCode)
	}
	for k, want := range map[string]string{
		"Content-Type":      "text/event-stream",
		"Cache-Control":     "no-store",
		"X-Accel-Buffering": "no",
	} {
		if got := st.res.Header.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	st.expect(frameRetry)
	st.expect(frameReady)
}

func TestSeatStream_ForwardsOnlyThisTrip(t *testing.T) {
	s := newStreamHarness(t)
	srv := s.serve(nil)
	st := openStream(t, srv.URL+streamPath(s.trip.PublicID))
	st.expect(frameRetry)
	st.expect(frameReady)

	s.broker.Publish(s.other.PublicID, usecase.SeatEvent{SeatNo: "2B", Status: enums.SeatStateBooked, Version: 9})
	s.broker.Publish(s.trip.PublicID, usecase.SeatEvent{SeatNo: "1A", Status: enums.SeatStateHeld, Version: 2})

	got := st.next()
	if want := "event: seat\n" + `data: {"seatNo":"1A","status":"held","version":2}`; got != want {
		t.Fatalf("frame = %q, want only this trip's %q", got, want)
	}
	if strings.Contains(got, "tripId") {
		t.Fatalf("frame %q carries tripId", got)
	}
}

func TestSeatStream_ResyncAndHeartbeat(t *testing.T) {
	s := newStreamHarness(t)
	s.h.Heartbeat = 50 * time.Millisecond
	srv := s.serve(nil)
	st := openStream(t, srv.URL+streamPath(s.trip.PublicID))
	st.expect(frameRetry)
	st.expect(frameReady)

	st.waitFor(framePing)
	s.broker.ResyncAll()
	st.waitFor(frameResync, framePing)
}

// Review Focus 3: a stream open longer than the server's WriteTimeout keeps
// receiving events.
func TestSeatStream_OutlivesWriteTimeout(t *testing.T) {
	s := newStreamHarness(t)
	const writeTimeout = 200 * time.Millisecond
	srv := s.serve(func(c *http.Server) { c.WriteTimeout = writeTimeout })
	st := openStream(t, srv.URL+streamPath(s.trip.PublicID))
	st.expect(frameRetry)
	st.expect(frameReady)

	// Waiting out the timeout is the point of the test; there is no event
	// to wait on instead.
	time.Sleep(2 * writeTimeout)
	s.broker.Publish(s.trip.PublicID, usecase.SeatEvent{SeatNo: "1A", Status: enums.SeatStateHeld, Version: 2})
	st.expect(seatFrame("1A", "held", 2))
}

// TECH-01: a trip_seats change in the database reaches an open stream
// through the trigger, the listener and the broker.
func TestSeatStream_EndToEndFromDatabase(t *testing.T) {
	s := newStreamHarness(t)
	// The listener resyncs every subscriber after its first LISTEN; wait for
	// that on a sentinel so it cannot reach the stream opened below.
	sentinel := s.broker.Subscribe("first-connect-sentinel")
	l := realtime.NewListener(testsupport.Config(t), s.broker, zap.NewNop()).WithBackoff(20*time.Millisecond, 100*time.Millisecond)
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
	})
	select {
	case sig := <-sentinel.C():
		if !sig.Resync {
			t.Fatalf("first-connect signal = %+v, want resync", sig)
		}
	case <-time.After(frameWait):
		t.Fatalf("no first-connect resync within %s", frameWait)
	}
	sentinel.Close()
	testsupport.SeatListenerPID(t, s.db, frameWait)

	srv := s.serve(nil)
	st := openStream(t, srv.URL+streamPath(s.trip.PublicID))
	st.expect(frameRetry)
	st.expect(frameReady)

	if err := s.db.Exec("UPDATE trip_seats SET status = 'blocked' WHERE trip_id = ? AND seat_no = '1A'", s.trip.ID).Error; err != nil {
		t.Fatalf("block seat 1A: %v", err)
	}
	st.expect(seatFrame("1A", "blocked", 1))
}
