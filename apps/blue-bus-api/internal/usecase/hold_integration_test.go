//go:build integration

package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// holdNow is 08:00 on 10 Dec in Bangkok.
var holdNow = time.Date(2026, 12, 10, 8, 0, 0, 0, clock.Bangkok)

const holdTTL = 10 * time.Minute

// testClock is a fake clock that is safe to read from many goroutines.
type testClock struct{ ns atomic.Int64 }

func newTestClock(t time.Time) *testClock {
	c := &testClock{}
	c.ns.Store(t.UnixNano())
	return c
}

func (c *testClock) Now() time.Time          { return time.Unix(0, c.ns.Load()).In(clock.Bangkok) }
func (c *testClock) Advance(d time.Duration) { c.ns.Add(int64(d)) }

type holdEnv struct {
	db  *repo.DB
	cat *testsupport.Catalogue
	clk *testClock
	uc  HoldUsecase
	bk  BookingUsecase
	ord OrderUsecase
}

func newHoldEnv(t *testing.T) *holdEnv {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)
	clk := newTestClock(holdNow)
	users := repository.NewUserRepository(db)
	trips := repository.NewTripRepository(db)
	seats := repository.NewTripSeatRepository(db)
	holds := repository.NewHoldRepository(db)
	bookings := repository.NewBookingRepository(db)
	orders := repository.NewOrderRepository(db)
	uc := NewHoldUsecase(HoldDeps{
		Tx:       db,
		Users:    users,
		Trips:    trips,
		Seats:    seats,
		Holds:    holds,
		Orders:   orders,
		Bookings: bookings,
		Payments: repository.NewPaymentRepository(db),
		Clock:    clk.Now,
		TTL:      holdTTL,
	})
	deps := BookingDeps{
		Tx:                   db,
		Users:                users,
		Trips:                trips,
		Seats:                seats,
		Holds:                holds,
		Orders:               orders,
		Bookings:             bookings,
		Payments:             repository.NewPaymentRepository(db),
		Tickets:              repository.NewTicketRepository(db),
		CancellationRequests: repository.NewCancellationRequestRepository(db),
		CheckIns:             repository.NewCheckInRepository(db),
		Clock:                clk.Now,
	}
	return &holdEnv{
		db: db, cat: testsupport.NewCatalogue(t, db), clk: clk, uc: uc,
		bk: NewBookingUsecase(deps), ord: NewOrderUsecase(deps),
	}
}

func (e *holdEnv) customer(t *testing.T, email string) *models.User {
	t.Helper()
	u := &models.User{
		PublicID: id.New(), Name: "Customer", Email: email,
		Role: enums.RoleCustomer, Status: enums.UserStatusActive,
	}
	if err := repository.NewUserRepository(e.db).Create(t.Context(), u); err != nil {
		t.Fatalf("create customer %s: %v", email, err)
	}
	return u
}

func (e *holdEnv) customers(t *testing.T, n int) []*models.User {
	t.Helper()
	out := make([]*models.User, n)
	for i := range out {
		out[i] = e.customer(t, fmt.Sprintf("c%d@example.com", i))
	}
	return out
}

func leg(trip *models.Trip, seats ...string) HoldLegInput {
	return HoldLegInput{TripPublicID: trip.PublicID, SeatNos: seats}
}

func (e *holdEnv) hold(ctx context.Context, u *models.User, legs ...HoldLegInput) (*HoldView, error) {
	return e.uc.CreateHold(ctx, CreateHoldInput{UserID: u.ID, Legs: legs})
}

func (e *holdEnv) mustHold(t *testing.T, u *models.User, legs ...HoldLegInput) *HoldView {
	t.Helper()
	v, err := e.hold(t.Context(), u, legs...)
	if err != nil {
		t.Fatalf("CreateHold: %v", err)
	}
	return v
}

// sampleNationalID has a valid check digit; its IDLast4 is 4521.
const sampleNationalID = "1103701234521"

// orderInput books hold for u with one passenger per seat of the first
// leg: passenger i takes seat i of every leg (seats in the view's order).
// names default to "Passenger A", "Passenger B", ...
func orderInput(u *models.User, hold *HoldView, names ...string) CreateBookingInput {
	n := len(hold.Legs[0].SeatNos)
	ps := make([]BookingPassengerInput, n)
	for i := range ps {
		name := "Passenger " + string(rune('A'+i))
		if i < len(names) {
			name = names[i]
		}
		ps[i] = BookingPassengerInput{FullName: name, IDType: enums.IDDocNationalID, IDNumber: sampleNationalID}
		for _, l := range hold.Legs {
			ps[i].Seats = append(ps[i].Seats, BookingSeatInput{TripPublicID: l.Trip.PublicID, SeatNo: l.SeatNos[i]})
		}
	}
	return CreateBookingInput{
		UserID: u.ID, HoldPublicID: hold.PublicID,
		Phone: "0812345678", Email: "customer@example.com",
		Passengers: ps,
	}
}

func (e *holdEnv) mustBook(t *testing.T, u *models.User, hold *HoldView) *BookingView {
	t.Helper()
	v, created, err := e.bk.CreateBooking(t.Context(), orderInput(u, hold))
	if err != nil || !created {
		t.Fatalf("CreateBooking: created=%v err=%v", created, err)
	}
	return v
}

// mustOrder converts hold into an order for u (orderInput's passengers).
func (e *holdEnv) mustOrder(t *testing.T, u *models.User, hold *HoldView) *OrderView {
	t.Helper()
	v, created, err := e.ord.CreateOrder(t.Context(), orderInput(u, hold))
	if err != nil || !created {
		t.Fatalf("CreateOrder: created=%v err=%v", created, err)
	}
	return v
}

// holdRow reads a hold by public ID.
func (e *holdEnv) holdRow(t *testing.T, publicID string) models.Hold {
	t.Helper()
	var h models.Hold
	if err := e.db.Where("public_id = ?", publicID).First(&h).Error; err != nil {
		t.Fatalf("read hold %s: %v", publicID, err)
	}
	return h
}

// seatsOf lists the seat numbers a hold owns on a trip, ordered by row and col.
func (e *holdEnv) seatsOf(t *testing.T, trip *models.Trip, holdID uint) []string {
	t.Helper()
	var out []string
	if err := e.db.Raw("SELECT seat_no FROM trip_seats WHERE trip_id = ? AND hold_id = ? ORDER BY row_no, col_no",
		trip.ID, holdID).Scan(&out).Error; err != nil {
		t.Fatal(err)
	}
	return out
}

// seatHolder returns the hold_id on a seat (0 when none).
func (e *holdEnv) seatHolder(t *testing.T, trip *models.Trip, seatNo string) uint {
	t.Helper()
	var h *uint
	if err := e.db.Raw("SELECT hold_id FROM trip_seats WHERE trip_id = ? AND seat_no = ?", trip.ID, seatNo).
		Scan(&h).Error; err != nil {
		t.Fatal(err)
	}
	if h == nil {
		return 0
	}
	return *h
}

func requireSeatsUnavailable(t *testing.T, err error) *apperror.AppError {
	t.Helper()
	if !errors.Is(err, apperror.ErrSeatsUnavailable) {
		t.Fatalf("err = %v, want SEATS_UNAVAILABLE", err)
	}
	ae := asAppError(t, err)
	if ae.Status != 409 {
		t.Fatalf("status = %d, want 409", ae.Status)
	}
	return ae
}

// requireField checks that ae has exactly one field error with field and code.
func requireField(t *testing.T, ae *apperror.AppError, field, code string) apperror.FieldError {
	t.Helper()
	if len(ae.Fields) != 1 || ae.Fields[0].Field != field || ae.Fields[0].Code != code {
		t.Fatalf("fields = %+v, want one %s:%s", ae.Fields, field, code)
	}
	return ae.Fields[0]
}

func paramSeats(t *testing.T, f apperror.FieldError) []string {
	t.Helper()
	s, ok := f.Params["seatNos"].([]string)
	if !ok {
		t.Fatalf("params.seatNos = %#v, want []string", f.Params["seatNos"])
	}
	return s
}

// startTogether runs fn(i) for i in [0,n) on n goroutines released at once
// by a start barrier, and waits for all of them.
func startTogether(n int, fn func(i int)) {
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	ready.Add(n)
	done.Add(n)
	for i := range n {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			fn(i)
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
}

func isDeadlock(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "40P01"
}

func TestCreateHold_Success(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")

	v := e.mustHold(t, u, leg(trip, "1B", "1A"))

	if v.PublicID == "" || !v.ExpiresAt.Equal(holdNow.Add(holdTTL)) || !v.ServerTime.Equal(holdNow) {
		t.Errorf("hold = %s expires %s server %s, want expires now+10m, server now", v.PublicID, v.ExpiresAt, v.ServerTime)
	}
	if len(v.Legs) != 1 {
		t.Fatalf("legs = %d, want 1", len(v.Legs))
	}
	l := v.Legs[0]
	if l.Trip.PublicID != trip.PublicID || !slices.Equal(l.SeatNos, []string{"1A", "1B"}) ||
		l.Price.StringFixed(2) != "650.00" || l.Subtotal.StringFixed(2) != "1300.00" ||
		l.Trip.Origin.PublicID != e.cat.StationA.PublicID {
		t.Errorf("leg = %+v", l)
	}
	if v.Total.StringFixed(2) != "1300.00" {
		t.Errorf("total = %s, want 1300.00", v.Total.StringFixed(2))
	}

	h := e.holdRow(t, v.PublicID)
	if h.UserID != u.ID || h.Status != enums.HoldStatusActive || !h.ExpiresAt.Equal(v.ExpiresAt) {
		t.Errorf("hold row = %+v", h)
	}
	if got := e.seatsOf(t, trip, h.ID); !slices.Equal(got, []string{"1A", "1B"}) {
		t.Errorf("seats held = %v, want [1A 1B]", got)
	}
	var n int64
	if err := e.db.Raw("SELECT count(*) FROM trip_seats WHERE hold_id = ? AND held_until = ?", h.ID, v.ExpiresAt).
		Scan(&n).Error; err != nil || n != 2 {
		t.Errorf("seats with held_until = expiresAt: %d (%v), want 2", n, err)
	}
}

func TestCreateHold_TwentyConcurrentOneSeat(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	users := e.customers(t, 20)

	views := make([]*HoldView, len(users))
	errs := make([]error, len(users))
	startTogether(len(users), func(i int) {
		views[i], errs[i] = e.hold(context.Background(), users[i], leg(trip, "1A"))
	})

	var winner *HoldView
	for i, err := range errs {
		switch {
		case err == nil:
			if winner != nil {
				t.Errorf("user %d also got the seat", i)
			}
			winner = views[i]
		case !errors.Is(err, apperror.ErrSeatsUnavailable):
			t.Errorf("user %d: err = %v, want SEATS_UNAVAILABLE", i, err)
		}
	}
	if winner == nil {
		t.Fatal("no user got the seat")
	}
	var active int64
	if err := e.db.Raw("SELECT count(*) FROM holds WHERE status = 'active'").Scan(&active).Error; err != nil || active != 1 {
		t.Errorf("active holds = %d (%v), want 1", active, err)
	}
	if got := e.seatHolder(t, trip, "1A"); got != e.holdRow(t, winner.PublicID).ID {
		t.Errorf("1A hold_id = %d, want the winner's hold", got)
	}
}

func TestCreateHold_OverlappingMultiSeat(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	users := e.customers(t, 10)

	var pool []string
	for r := 1; r <= 3; r++ {
		for _, c := range "ABCD" {
			pool = append(pool, fmt.Sprintf("%d%c", r, c))
		}
	}
	seed := uint64(time.Now().UnixNano())
	t.Logf("seed %d", seed)
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	asks := make([][]string, len(users))
	for i := range asks {
		p := slices.Clone(pool)
		rng.Shuffle(len(p), func(a, b int) { p[a], p[b] = p[b], p[a] })
		asks[i] = p[:2+rng.IntN(3)]
	}

	views := make([]*HoldView, len(users))
	errs := make([]error, len(users))
	startTogether(len(users), func(i int) {
		views[i], errs[i] = e.hold(context.Background(), users[i], leg(trip, asks[i]...))
	})

	owner := map[string]int{}
	successes := 0
	for i, err := range errs {
		if err != nil {
			if !errors.Is(err, apperror.ErrSeatsUnavailable) {
				t.Errorf("user %d: err = %v, want SEATS_UNAVAILABLE", i, err)
			}
			var n int64
			if qerr := e.db.Raw(`SELECT count(*) FROM trip_seats ts JOIN holds h ON h.id = ts.hold_id WHERE h.user_id = ?`,
				users[i].ID).Scan(&n).Error; qerr != nil || n != 0 {
				t.Errorf("failed user %d owns %d seats (%v)", i, n, qerr)
			}
			continue
		}
		successes++
		got := e.seatsOf(t, trip, e.holdRow(t, views[i].PublicID).ID)
		want := slices.Clone(views[i].Legs[0].SeatNos)
		if !slices.Equal(got, want) || len(want) != len(asks[i]) {
			t.Errorf("user %d asked %v, view %v, DB %v", i, asks[i], want, got)
		}
		for _, s := range got {
			if prev, ok := owner[s]; ok {
				t.Errorf("seat %s held by users %d and %d", s, prev, i)
			}
			owner[s] = i
		}
	}
	if successes == 0 {
		t.Fatal("no hold succeeded")
	}
}

func TestCreateHold_CrossSwapNoDeadlock(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")

	for iter := range 30 {
		mustExecUC(t, e.db, "UPDATE holds SET status = 'released' WHERE status = 'active'")
		mustExecUC(t, e.db, "UPDATE trip_seats SET hold_id = NULL WHERE trip_id = ?", trip.ID)
		ha := e.mustHold(t, a, leg(trip, "1A"))
		hb := e.mustHold(t, b, leg(trip, "5A"))

		var errA, errB error
		startTogether(2, func(i int) {
			if i == 0 {
				_, errA = e.hold(context.Background(), a, leg(trip, "5A", "1A"))
			} else {
				_, errB = e.hold(context.Background(), b, leg(trip, "1A", "5A"))
			}
		})
		for who, err := range map[string]error{"A": errA, "B": errB} {
			if isDeadlock(err) {
				t.Fatalf("iteration %d: %s deadlocked: %v", iter, who, err)
			}
			if !errors.Is(err, apperror.ErrSeatsUnavailable) {
				t.Fatalf("iteration %d: %s err = %v, want SEATS_UNAVAILABLE", iter, who, err)
			}
		}
		if e.holdRow(t, ha.PublicID).Status != enums.HoldStatusActive || e.holdRow(t, hb.PublicID).Status != enums.HoldStatusActive {
			t.Fatalf("iteration %d: an old hold was touched", iter)
		}
		if e.seatHolder(t, trip, "1A") != e.holdRow(t, ha.PublicID).ID || e.seatHolder(t, trip, "5A") != e.holdRow(t, hb.PublicID).ID {
			t.Fatalf("iteration %d: seats changed owner", iter)
		}
	}
}

func TestCreateHold_ExpiredHoldIsTakeable(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	ha := e.mustHold(t, a, leg(trip, "1A"))

	e.clk.Advance(holdTTL + time.Second)
	hb := e.mustHold(t, b, leg(trip, "1A"))

	if got := e.seatHolder(t, trip, "1A"); got != e.holdRow(t, hb.PublicID).ID {
		t.Errorf("1A hold_id = %d, want B's hold", got)
	}
	// No sweeper ran: A's hold row is still marked active.
	if s := e.holdRow(t, ha.PublicID).Status; s != enums.HoldStatusActive {
		t.Errorf("A's hold status = %s, want still active", s)
	}
}

func TestCreateHold_ExpiredBoundaryExact(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	e.mustHold(t, a, leg(trip, "1A"))

	e.clk.Advance(holdTTL - time.Second)
	_, err := e.hold(t.Context(), b, leg(trip, "1A"))
	requireSeatsUnavailable(t, err)

	e.clk.Advance(time.Second) // held_until == now counts as available
	hb := e.mustHold(t, b, leg(trip, "1A"))
	if got := e.seatHolder(t, trip, "1A"); got != e.holdRow(t, hb.PublicID).ID {
		t.Errorf("1A hold_id = %d, want B's hold", got)
	}
}

type seatChange struct {
	TripID  string `json:"tripId"`
	SeatNo  string `json:"seatNo"`
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

// listenSeatChanges opens a connection that LISTENs on trip_seat_changes.
func listenSeatChanges(t *testing.T) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect listener: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	if _, err := conn.Exec(t.Context(), "LISTEN trip_seat_changes"); err != nil {
		t.Fatalf("listen: %v", err)
	}
	return conn
}

// drainNotifications collects trip_seat_changes payloads until none arrives
// for a short while.
func drainNotifications(t *testing.T, conn *pgx.Conn) []seatChange {
	t.Helper()
	var out []seatChange
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		n, err := conn.WaitForNotification(ctx)
		cancel()
		if errors.Is(err, context.DeadlineExceeded) {
			return out
		}
		if err != nil {
			t.Fatalf("wait for notification: %v", err)
		}
		var c seatChange
		if err := json.Unmarshal([]byte(n.Payload), &c); err != nil {
			t.Fatalf("payload %q: %v", n.Payload, err)
		}
		out = append(out, c)
	}
}

func TestCreateHold_ReplaceOverlapping(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a := e.customer(t, "a@example.com")

	conn := listenSeatChanges(t)

	h1 := e.mustHold(t, a, leg(trip, "3A"))
	drainNotifications(t, conn)

	h2 := e.mustHold(t, a, leg(trip, "3A", "3B"))
	changes := drainNotifications(t, conn)

	if s := e.holdRow(t, h1.PublicID).Status; s != enums.HoldStatusReleased {
		t.Errorf("old hold status = %s, want released", s)
	}
	newID := e.holdRow(t, h2.PublicID).ID
	if got := e.seatsOf(t, trip, newID); !slices.Equal(got, []string{"3A", "3B"}) {
		t.Errorf("new hold seats = %v, want [3A 3B]", got)
	}
	if got := e.seatsOf(t, trip, e.holdRow(t, h1.PublicID).ID); len(got) != 0 {
		t.Errorf("old hold still owns %v", got)
	}

	count := map[string]int{}
	for _, c := range changes {
		if c.TripID != trip.PublicID {
			t.Errorf("notification for another trip: %+v", c)
		}
		count[c.SeatNo]++
		if c.Status != "held" {
			t.Errorf("notification %+v, want status held", c)
		}
	}
	if count["3A"] != 1 || count["3B"] != 1 || len(changes) != 2 {
		t.Errorf("notifications = %+v, want exactly one for 3A and one for 3B", changes)
	}
}

func TestCreateHold_ReplaceFailsKeepsOld(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	ha := e.mustHold(t, a, leg(trip, "1A"))
	e.mustHold(t, b, leg(trip, "2A"))

	_, err := e.hold(t.Context(), a, leg(trip, "2A"))
	f := requireField(t, requireSeatsUnavailable(t, err), "legs[0].seatNos", "SEAT_UNAVAILABLE")
	if f.Params["tripId"] != trip.PublicID || !slices.Equal(paramSeats(t, f), []string{"2A"}) {
		t.Errorf("params = %+v", f.Params)
	}

	old := e.holdRow(t, ha.PublicID)
	if old.Status != enums.HoldStatusActive {
		t.Errorf("old hold status = %s, want active", old.Status)
	}
	if got := e.seatsOf(t, trip, old.ID); !slices.Equal(got, []string{"1A"}) {
		t.Errorf("old hold seats = %v, want [1A]", got)
	}
}

func TestCreateHold_ReportsAllUnavailable(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	e.mustHold(t, b, leg(trip, "1A", "1B"))
	mustExecUC(t, e.db, "UPDATE trip_seats SET status = 'booked' WHERE trip_id = ? AND seat_no = '1C'", trip.ID)

	_, err := e.hold(t.Context(), a, leg(trip, "1C", "1A", "1D", "1B"))
	f := requireField(t, requireSeatsUnavailable(t, err), "legs[0].seatNos", "SEAT_UNAVAILABLE")
	// Reported in request order.
	if got := paramSeats(t, f); !slices.Equal(got, []string{"1C", "1A", "1B"}) {
		t.Errorf("params.seatNos = %v, want [1C 1A 1B]", got)
	}
	if got := e.seatHolder(t, trip, "1D"); got != 0 {
		t.Errorf("1D held by %d after a failed hold", got)
	}
}

func TestCreateHold_RoundTripRollback(t *testing.T) {
	e := newHoldEnv(t)
	out := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	back := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(6*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	prior := e.mustHold(t, a, leg(out, "5A"))
	e.mustHold(t, b, leg(back, "2A"))

	_, err := e.hold(t.Context(), a, leg(out, "1A"), leg(back, "2A"))
	f := requireField(t, requireSeatsUnavailable(t, err), "legs[1].seatNos", "SEAT_UNAVAILABLE")
	if f.Params["tripId"] != back.PublicID || !slices.Equal(paramSeats(t, f), []string{"2A"}) {
		t.Errorf("params = %+v", f.Params)
	}
	if got := e.seatHolder(t, out, "1A"); got != 0 {
		t.Errorf("leg 1 seat 1A held by %d after rollback", got)
	}
	old := e.holdRow(t, prior.PublicID)
	if old.Status != enums.HoldStatusActive || !slices.Equal(e.seatsOf(t, out, old.ID), []string{"5A"}) {
		t.Errorf("prior hold changed: %+v", old)
	}
}

func TestCreateHold_RoundTripRules(t *testing.T) {
	e := newHoldEnv(t)
	out := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour)) // arrives +4h
	sameDir := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(6*time.Hour))
	tooEarly := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(3*time.Hour))
	back := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(4*time.Hour)) // departs exactly at arrival; 2-1 bus (A-C)
	a := e.customer(t, "a@example.com")

	for name, ret := range map[string]*models.Trip{"same direction": sameDir, "departs before arrival": tooEarly} {
		_, err := e.hold(t.Context(), a, leg(out, "1A"), leg(ret, "1A"))
		if got := fieldCodes(t, err); !slices.Equal(got, []string{"legs[1].tripId:INVALID_RETURN_TRIP"}) {
			t.Errorf("%s: fields = %v", name, got)
		}
	}
	if n := e.seatHolder(t, out, "1A"); n != 0 {
		t.Errorf("rejected round trip left 1A held by %d", n)
	}

	v := e.mustHold(t, a, leg(out, "2B", "2A"), leg(back, "7C", "7A"))
	if len(v.Legs) != 2 || v.Legs[0].Trip.PublicID != out.PublicID || v.Legs[1].Trip.PublicID != back.PublicID {
		t.Fatalf("legs = %+v, want [out back] by departure", v.Legs)
	}
	if !slices.Equal(v.Legs[0].SeatNos, []string{"2A", "2B"}) || !slices.Equal(v.Legs[1].SeatNos, []string{"7A", "7C"}) {
		t.Errorf("seat numbers = %v / %v", v.Legs[0].SeatNos, v.Legs[1].SeatNos)
	}
	if v.Legs[1].Subtotal.StringFixed(2) != "1300.00" || v.Total.StringFixed(2) != "2600.00" {
		t.Errorf("subtotal %s total %s, want 1300.00 / 2600.00", v.Legs[1].Subtotal.StringFixed(2), v.Total.StringFixed(2))
	}
	hid := e.holdRow(t, v.PublicID).ID
	if !slices.Equal(e.seatsOf(t, out, hid), []string{"2A", "2B"}) || !slices.Equal(e.seatsOf(t, back, hid), []string{"7A", "7C"}) {
		t.Errorf("seats in DB do not match the round trip hold")
	}
}

func TestCreateHold_TripNotFoundAndNotBookable(t *testing.T) {
	e := newHoldEnv(t)
	open := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	closed := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(6*time.Hour), func(tr *models.Trip) { tr.BookingOpen = false })
	a := e.customer(t, "a@example.com")

	_, err := e.hold(t.Context(), a, HoldLegInput{TripPublicID: id.New(), SeatNos: []string{"1A"}})
	if !errors.Is(err, apperror.ErrTripNotFound) || asAppError(t, err).Status != 404 {
		t.Fatalf("unknown trip: err = %v, want 404 TRIP_NOT_FOUND", err)
	}
	requireField(t, asAppError(t, err), "legs[0].tripId", "TRIP_NOT_FOUND")

	_, err = e.hold(t.Context(), a, leg(open, "1A"), HoldLegInput{TripPublicID: id.New(), SeatNos: []string{"1A"}})
	requireField(t, asAppError(t, err), "legs[1].tripId", "TRIP_NOT_FOUND")

	_, err = e.hold(t.Context(), a, leg(closed, "1A"))
	if !errors.Is(err, apperror.ErrTripNotBookable) || asAppError(t, err).Status != 409 {
		t.Fatalf("closed trip: err = %v, want 409 TRIP_NOT_BOOKABLE", err)
	}
	requireField(t, asAppError(t, err), "legs[0].tripId", "TRIP_NOT_BOOKABLE")

	if len(apperror.ErrTripNotFound.Fields) != 0 || len(apperror.ErrTripNotBookable.Fields) != 0 {
		t.Error("a sentinel was mutated")
	}
}

func TestCreateHold_TripAtCutoff(t *testing.T) {
	e := newHoldEnv(t)
	atCutoff := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(repository.BookingCutoff))
	after := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(repository.BookingCutoff+time.Minute))
	a := e.customer(t, "a@example.com")

	_, err := e.hold(t.Context(), a, leg(atCutoff, "1A"))
	if !errors.Is(err, apperror.ErrTripNotBookable) {
		t.Fatalf("departure == now+15m: err = %v, want TRIP_NOT_BOOKABLE", err)
	}
	e.mustHold(t, a, leg(after, "1A"))
}

func TestCreateHold_UnknownSeat(t *testing.T) {
	e := newHoldEnv(t)
	trip21 := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour), func(tr *models.Trip) { tr.BusID = e.cat.Buses[3].ID })
	a := e.customer(t, "a@example.com")

	_, err := e.hold(t.Context(), a, leg(trip21, "10D", "1A"))
	if got := fieldCodes(t, err); !slices.Equal(got, []string{"legs[0].seatNos:SEAT_NOT_FOUND"}) {
		t.Fatalf("fields = %v", got)
	}
	if got := paramSeats(t, asAppError(t, err).Fields[0]); !slices.Equal(got, []string{"10D"}) {
		t.Errorf("params.seatNos = %v, want [10D]", got)
	}
	if n := e.seatHolder(t, trip21, "1A"); n != 0 {
		t.Errorf("1A held by %d after SEAT_NOT_FOUND", n)
	}
}

func TestCreateHold_BookedAndBlockedRejected(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a := e.customer(t, "a@example.com")
	mustExecUC(t, e.db, "UPDATE trip_seats SET status = 'booked' WHERE trip_id = ? AND seat_no = '1A'", trip.ID)
	mustExecUC(t, e.db, "UPDATE trip_seats SET status = 'blocked' WHERE trip_id = ? AND seat_no = '1B'", trip.ID)

	for _, seat := range []string{"1A", "1B"} {
		_, err := e.hold(t.Context(), a, leg(trip, seat, "1C"))
		f := requireField(t, requireSeatsUnavailable(t, err), "legs[0].seatNos", "SEAT_UNAVAILABLE")
		if got := paramSeats(t, f); !slices.Equal(got, []string{seat}) {
			t.Errorf("%s: params.seatNos = %v", seat, got)
		}
	}
	if n := e.seatHolder(t, trip, "1C"); n != 0 {
		t.Errorf("1C held by %d after rejected holds", n)
	}
}

func requireHoldNotFound(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, apperror.ErrHoldNotFound) {
		t.Fatalf("err = %v, want ErrHoldNotFound", err)
	}
}

func TestReleaseHold_FreesSeats(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	v := e.mustHold(t, u, leg(trip, "1A", "1B"))
	h := e.holdRow(t, v.PublicID)

	if err := e.uc.ReleaseHold(t.Context(), u.ID, v.PublicID); err != nil {
		t.Fatalf("ReleaseHold: %v", err)
	}
	if s := e.holdRow(t, v.PublicID).Status; s != enums.HoldStatusReleased {
		t.Errorf("status = %s, want released", s)
	}
	if got := e.seatsOf(t, trip, h.ID); len(got) != 0 {
		t.Errorf("seats still held: %v", got)
	}
	rows, err := repository.NewTripSeatRepository(e.db).SeatMap(t.Context(), trip.ID, holdNow)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if (r.SeatNo == "1A" || r.SeatNo == "1B") && r.State != enums.SeatStateAvailable {
			t.Errorf("seat %s state = %s, want available", r.SeatNo, r.State)
		}
	}
}

func TestReleaseHold_Idempotent(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	v := e.mustHold(t, u, leg(trip, "1A"))
	for i := range 2 {
		if err := e.uc.ReleaseHold(t.Context(), u.ID, v.PublicID); err != nil {
			t.Fatalf("release #%d: %v", i, err)
		}
	}

	v2 := e.mustHold(t, u, leg(trip, "2A"))
	e.clk.Advance(holdTTL + time.Second)
	if err := e.uc.ReleaseHold(t.Context(), u.ID, v2.PublicID); err != nil {
		t.Fatalf("release expired: %v", err)
	}
}

func TestReleaseHold_OtherUser404(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	v := e.mustHold(t, a, leg(trip, "1A"))

	requireHoldNotFound(t, e.uc.ReleaseHold(t.Context(), b.ID, v.PublicID))
	h := e.holdRow(t, v.PublicID)
	if h.Status != enums.HoldStatusActive || e.seatHolder(t, trip, "1A") != h.ID {
		t.Errorf("A's hold was touched: %+v", h)
	}
	requireHoldNotFound(t, e.uc.ReleaseHold(t.Context(), a.ID, id.New()))
}

func TestReleaseHold_StaleIDLeavesNewHold(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	h1 := e.mustHold(t, u, leg(trip, "1A"))
	h2 := e.mustHold(t, u, leg(trip, "1A", "1B"))

	if err := e.uc.ReleaseHold(t.Context(), u.ID, h1.PublicID); err != nil {
		t.Fatalf("stale release: %v", err)
	}
	row2 := e.holdRow(t, h2.PublicID)
	if row2.Status != enums.HoldStatusActive {
		t.Errorf("H2 status = %s, want active", row2.Status)
	}
	if got := e.seatsOf(t, trip, row2.ID); !slices.Equal(got, []string{"1A", "1B"}) {
		t.Errorf("H2 seats = %v, want [1A 1B]", got)
	}
}

func TestCurrentHold_LiveOnly(t *testing.T) {
	e := newHoldEnv(t)
	early := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	late := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(5*time.Hour))
	u := e.customer(t, "a@example.com")

	if v, err := e.uc.CurrentHold(t.Context(), u.ID); err != nil || v != nil {
		t.Fatalf("no hold: view=%v err=%v, want nil, nil", v, err)
	}
	// Round trip: outbound first, return second; seats given out of order.
	created := e.mustHold(t, u, leg(early, "1B", "1A"), leg(late, "7C", "7A"))
	e.clk.Advance(time.Minute)
	now := e.clk.Now()

	v, err := e.uc.CurrentHold(t.Context(), u.ID)
	if err != nil || v == nil {
		t.Fatalf("CurrentHold = %v, %v", v, err)
	}
	if v.PublicID != created.PublicID || !v.ServerTime.Equal(now) || !v.ExpiresAt.Equal(created.ExpiresAt) {
		t.Errorf("view = %s server %s expires %s", v.PublicID, v.ServerTime, v.ExpiresAt)
	}
	if len(v.Legs) != 2 || v.Legs[0].Trip.PublicID != early.PublicID || v.Legs[1].Trip.PublicID != late.PublicID ||
		!slices.Equal(v.Legs[1].SeatNos, []string{"7A", "7C"}) || !slices.Equal(v.Legs[0].SeatNos, []string{"1A", "1B"}) {
		t.Errorf("legs = %+v", v.Legs)
	}
	if !v.Total.Equal(created.Total) || v.Legs[1].Subtotal.StringFixed(2) != created.Legs[1].Subtotal.StringFixed(2) {
		t.Errorf("total = %s, want %s", v.Total, created.Total)
	}

	e.clk.Advance(holdTTL) // past the deadline
	if v, err := e.uc.CurrentHold(t.Context(), u.ID); err != nil || v != nil {
		t.Fatalf("expired: view=%v err=%v, want nil, nil", v, err)
	}
}

func TestCurrentHold_AfterPartialTakeover(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	e.mustHold(t, a, leg(trip, "1A", "1B"))
	e.clk.Advance(holdTTL + time.Second)
	e.mustHold(t, b, leg(trip, "1A"))

	if v, err := e.uc.CurrentHold(t.Context(), a.ID); err != nil || v != nil {
		t.Fatalf("view=%v err=%v, want nil, nil", v, err)
	}
}

// A hold replaced or released between FindLiveByUser and SeatsOfHold has no
// seats left; the view must be nil, not a hold with no legs.
func TestCurrentHold_SeatsGoneBetweenReads(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	v := e.mustHold(t, u, leg(trip, "1A", "1B"))
	h := e.holdRow(t, v.PublicID)
	if err := e.db.Exec("UPDATE trip_seats SET hold_id = NULL WHERE hold_id = ?", h.ID).Error; err != nil {
		t.Fatalf("clear seats: %v", err)
	}
	if got, err := e.uc.CurrentHold(t.Context(), u.ID); err != nil || got != nil {
		t.Fatalf("view=%v err=%v, want nil, nil", got, err)
	}
}

func TestExpireDueHolds_ReleasesSeatsAndMarksExpired(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a := e.customer(t, "a@example.com")
	v := e.mustHold(t, a, leg(trip, "1A", "1B"))
	h := e.holdRow(t, v.PublicID)

	conn := listenSeatChanges(t)

	e.clk.Advance(holdTTL)
	n, err := e.uc.ExpireDueHolds(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("ExpireDueHolds = %d, %v, want 1, nil", n, err)
	}

	if got := e.seatsOf(t, trip, h.ID); len(got) != 0 {
		t.Errorf("expired hold still owns %v", got)
	}
	if s := e.holdRow(t, v.PublicID).Status; s != enums.HoldStatusExpired {
		t.Errorf("hold status = %s, want expired", s)
	}
	changes := drainNotifications(t, conn)
	count := map[string]int{}
	for _, c := range changes {
		count[c.SeatNo]++
		if c.TripID != trip.PublicID || c.Status != "available" {
			t.Errorf("notification %+v, want status available on this trip", c)
		}
	}
	if count["1A"] != 1 || count["1B"] != 1 || len(changes) != 2 {
		t.Errorf("notifications = %+v, want exactly one for 1A and one for 1B", changes)
	}
}

func TestExpireDueHolds_LeavesLiveHolds(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a := e.customer(t, "a@example.com")
	v := e.mustHold(t, a, leg(trip, "1A", "1B"))

	e.clk.Advance(holdTTL - time.Second)
	n, err := e.uc.ExpireDueHolds(t.Context())
	if err != nil || n != 0 {
		t.Fatalf("ExpireDueHolds = %d, %v, want 0, nil", n, err)
	}
	h := e.holdRow(t, v.PublicID)
	if h.Status != enums.HoldStatusActive {
		t.Errorf("hold status = %s, want active", h.Status)
	}
	if got := e.seatsOf(t, trip, h.ID); !slices.Equal(got, []string{"1A", "1B"}) {
		t.Errorf("seats held = %v, want [1A 1B]", got)
	}
}

func TestExpireDueHolds_Idempotent(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a := e.customer(t, "a@example.com")
	e.mustHold(t, a, leg(trip, "1A"))

	e.clk.Advance(holdTTL)
	for i, want := range []int{1, 0} {
		n, err := e.uc.ExpireDueHolds(t.Context())
		if err != nil || n != want {
			t.Fatalf("run %d: ExpireDueHolds = %d, %v, want %d, nil", i+1, n, err, want)
		}
	}
}

// Review Focus 4: the sweeper racing the same user replacing a due hold
// never errors, never deadlocks and never touches the new hold's seats.
func TestExpireDueHolds_ConcurrentReplace(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a := e.customer(t, "a@example.com")

	for iter := range 20 {
		mustExecUC(t, e.db, "UPDATE holds SET status = 'released' WHERE status = 'active'")
		mustExecUC(t, e.db, "UPDATE trip_seats SET hold_id = NULL WHERE trip_id = ?", trip.ID)
		e.clk.ns.Store(holdNow.UnixNano())
		old := e.mustHold(t, a, leg(trip, "1A", "1B"))
		e.clk.Advance(holdTTL)

		var sweepErr, holdErr error
		var fresh *HoldView
		startTogether(2, func(i int) {
			if i == 0 {
				_, sweepErr = e.uc.ExpireDueHolds(context.Background())
			} else {
				fresh, holdErr = e.hold(context.Background(), a, leg(trip, "1B", "2A"))
			}
		})
		for who, err := range map[string]error{"sweeper": sweepErr, "CreateHold": holdErr} {
			if isDeadlock(err) {
				t.Fatalf("iteration %d: %s deadlocked: %v", iter, who, err)
			}
			if err != nil {
				t.Fatalf("iteration %d: %s err = %v", iter, who, err)
			}
		}
		if s := e.holdRow(t, old.PublicID).Status; s != enums.HoldStatusExpired {
			t.Fatalf("iteration %d: old hold status = %s, want expired", iter, s)
		}
		h := e.holdRow(t, fresh.PublicID)
		if h.Status != enums.HoldStatusActive {
			t.Fatalf("iteration %d: new hold status = %s, want active", iter, h.Status)
		}
		if got := e.seatsOf(t, trip, h.ID); !slices.Equal(got, []string{"1B", "2A"}) {
			t.Fatalf("iteration %d: new hold seats = %v, want [1B 2A]", iter, got)
		}
		if got := e.seatHolder(t, trip, "1A"); got != 0 {
			t.Fatalf("iteration %d: 1A hold_id = %d, want none", iter, got)
		}
	}
}

// poisonHolds fails FindByIDForUpdate for one hold id, as a hold that can
// never be expired would.
type poisonHolds struct {
	repository.HoldRepository
	poison uint
}

func (p poisonHolds) FindByIDForUpdate(ctx context.Context, id uint) (*models.Hold, error) {
	if id == p.poison {
		return nil, errors.New("poisoned hold")
	}
	return p.HoldRepository.FindByIDForUpdate(ctx, id)
}

// A hold that keeps failing does not block the expiry of the holds after it.
func TestExpireDueHolds_KeepsGoingPastAFailingHold(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a := e.customer(t, "a@example.com")
	b := e.customer(t, "b@example.com")
	first := e.holdRow(t, e.mustHold(t, a, leg(trip, "1A")).PublicID)
	e.clk.Advance(time.Second)
	second := e.holdRow(t, e.mustHold(t, b, leg(trip, "1B")).PublicID)

	uc := NewHoldUsecase(HoldDeps{
		Tx:    e.db,
		Users: repository.NewUserRepository(e.db),
		Trips: repository.NewTripRepository(e.db),
		Seats: repository.NewTripSeatRepository(e.db),
		Holds: poisonHolds{HoldRepository: repository.NewHoldRepository(e.db), poison: first.ID},
		Clock: e.clk.Now,
		TTL:   holdTTL,
	})
	e.clk.Advance(holdTTL)
	n, err := uc.ExpireDueHolds(t.Context())
	if n != 1 {
		t.Errorf("expired = %d, want 1", n)
	}
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != "INTERNAL_SERVER_ERROR" {
		t.Fatalf("err = %v, want an internal apperror", err)
	}
	if !strings.Contains(err.Error(), "poisoned hold") {
		t.Errorf("err = %v, want it to carry the poisoned hold's failure", err)
	}
	if s := e.holdRow(t, first.PublicID).Status; s != enums.HoldStatusActive {
		t.Errorf("poisoned hold status = %s, want active", s)
	}
	if s := e.holdRow(t, second.PublicID).Status; s != enums.HoldStatusExpired {
		t.Errorf("later hold status = %s, want expired", s)
	}
	if got := e.seatHolder(t, trip, "1B"); got != 0 {
		t.Errorf("1B hold_id = %d, want none", got)
	}
}

// A trip cancelled while CreateHold waits on the seat lock must not gain a
// hold: the bookability check is repeated after the lock.
func TestCreateHold_RecheckAfterLock(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a := e.customer(t, "a@example.com")

	locked, release := make(chan struct{}), make(chan struct{})
	txDone := make(chan error, 1)
	go func() {
		txDone <- e.db.InTx(t.Context(), func(ctx context.Context) error {
			tx := e.db.Conn(ctx)
			if err := tx.Exec("SELECT 1 FROM trip_seats WHERE trip_id = ? FOR UPDATE", trip.ID).Error; err != nil {
				return err
			}
			if err := tx.Exec("UPDATE trips SET status = 'cancelled' WHERE id = ?", trip.ID).Error; err != nil {
				return err
			}
			close(locked)
			<-release
			return nil
		})
	}()
	<-locked

	holdErr := make(chan error, 1)
	go func() {
		_, err := e.hold(t.Context(), a, leg(trip, "1A"))
		holdErr <- err
	}()
	// Wait until CreateHold is blocked on a lock.
	deadline := time.Now().Add(5 * time.Second)
	for {
		var n int
		if err := e.db.Raw("SELECT count(*) FROM pg_stat_activity WHERE wait_event_type = 'Lock' AND datname = current_database() AND pid <> pg_backend_pid()").Scan(&n).Error; err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("CreateHold never blocked on the seat lock")
		}
		time.Sleep(10 * time.Millisecond)
	}
	close(release)
	if err := <-txDone; err != nil {
		t.Fatalf("cancel tx: %v", err)
	}

	err := <-holdErr
	if !errors.Is(err, apperror.ErrTripNotBookable) {
		t.Fatalf("err = %v, want TRIP_NOT_BOOKABLE", err)
	}
	requireField(t, asAppError(t, err), "legs[0].tripId", "TRIP_NOT_BOOKABLE")
	if got := e.seatHolder(t, trip, "1A"); got != 0 {
		t.Errorf("1A held by %d after the trip was cancelled", got)
	}
}
