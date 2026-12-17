//go:build integration

package repository_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func newPayment(orderID, userID uint, key string, due time.Time) *models.Payment {
	return &models.Payment{
		PublicID:       id.New(),
		OrderID:        orderID,
		UserID:         userID,
		IdempotencyKey: key,
		Amount:         decimal.RequireFromString("650.00"),
		Status:         enums.PaymentStatusPending,
		Outcome:        outcomeOf(enums.PaymentOutcomeSuccess),
		CallbackDueAt:  due,
		CallbackNextAt: due,
	}
}

// persistedBooking inserts a cancelled booking on its own cancelled order.
// Cancelled keeps the one-pending-order-per-user index free for the next
// fixture; payment rows do not depend on the order's status.
func persistedBooking(t *testing.T, db *repo.DB, ctx context.Context, userID uint, ref string) *models.Booking {
	t.Helper()
	b := bookingFor(t, db, userID, "", enums.BookingStatusCancelled, time.Now().Add(time.Hour))
	if err := repository.NewBookingRepository(db).CreateWithReference(ctx, b, fixedRef(ref), 3); err != nil {
		t.Fatalf("booking: %v", err)
	}
	return b
}

func uniqueViolation(t *testing.T, err error, constraint string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" || pgErr.ConstraintName != constraint {
		t.Fatalf("err = %v, want 23505 %s", err, constraint)
	}
}

func TestPaymentRepo_IdempotencyUnique(t *testing.T) {
	db, ctx := setup(t)
	u1 := newUser(t, db, "a@example.com")
	u2 := newUser(t, db, "b@example.com")
	b1 := persistedBooking(t, db, ctx, u1.ID, "AAAAAA")
	b2 := persistedBooking(t, db, ctx, u2.ID, "BBBBBB")
	r := repository.NewPaymentRepository(db)
	now := time.Now()

	if err := r.Create(ctx, newPayment(b1.OrderID, u1.ID, "key-12345678", now)); err != nil {
		t.Fatalf("first: %v", err)
	}
	// Same user and key on another booking: the key constraint fires.
	b3 := persistedBooking(t, db, ctx, u1.ID, "CCCCCC")
	err := r.Create(ctx, newPayment(b3.OrderID, u1.ID, "key-12345678", now))
	uniqueViolation(t, err, "payments_user_idempotency_key")
	if err := r.Create(ctx, newPayment(b2.OrderID, u2.ID, "key-12345678", now)); err != nil {
		t.Fatalf("other user, same key: %v", err)
	}
	got, err := r.FindByIdempotencyKey(ctx, u1.ID, "key-12345678")
	if err != nil || got.OrderID != b1.OrderID {
		t.Fatalf("find = %+v, %v", got, err)
	}
	if _, err := r.FindByIdempotencyKey(ctx, u1.ID, "nope-12345678"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("missing key: err = %v", err)
	}
}

func TestPaymentRepo_ClaimDue(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	r := repository.NewPaymentRepository(db)
	now := time.Now().Truncate(time.Millisecond)
	const lease, maxAttempts = 30 * time.Second, 3

	mk := func(ref, key string, next time.Time, mut func(*models.Payment)) *models.Payment {
		b := persistedBooking(t, db, ctx, u.ID, ref)
		p := newPayment(b.OrderID, u.ID, key, next)
		if mut != nil {
			mut(p)
		}
		if err := r.Create(ctx, p); err != nil {
			t.Fatalf("create %s: %v", key, err)
		}
		return p
	}
	due := mk("AAAAAA", "key-due-0001", now, nil)
	mk("BBBBBB", "key-future-01", now.Add(time.Minute), nil)
	mk("CCCCCC", "key-deliver-1", now, func(p *models.Payment) { d := now; p.CallbackDeliveredAt = &d })
	mk("DDDDDD", "key-maxed-001", now, func(p *models.Payment) { p.CallbackAttempts = maxAttempts })

	got, err := r.ClaimDueCallbacks(ctx, enums.PaymentGatewaySimulator, now, lease, maxAttempts, 20)
	if err != nil || len(got) != 1 || got[0].ID != due.ID {
		t.Fatalf("claim 1 = %+v, %v", got, err)
	}
	if got[0].CallbackAttempts != 1 || !got[0].CallbackNextAt.Equal(now.Add(lease)) {
		t.Fatalf("claimed row attempts %d next %v", got[0].CallbackAttempts, got[0].CallbackNextAt)
	}
	if got, err := r.ClaimDueCallbacks(ctx, enums.PaymentGatewaySimulator, now.Add(lease-time.Second), lease, maxAttempts, 20); err != nil || len(got) != 0 {
		t.Fatalf("claim before lease end = %+v, %v", got, err)
	}
	got, err = r.ClaimDueCallbacks(ctx, enums.PaymentGatewaySimulator, now.Add(lease), lease, maxAttempts, 20)
	if err != nil || len(got) != 1 || got[0].ID != due.ID || got[0].CallbackAttempts != 2 {
		t.Fatalf("claim after lease = %+v, %v", got, err)
	}
	if err := r.MarkCallbackDelivered(ctx, due.ID, now); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	if got, err := r.ClaimDueCallbacks(ctx, enums.PaymentGatewaySimulator, now.Add(45*time.Second), lease, maxAttempts, 20); err != nil || len(got) != 0 {
		t.Fatalf("claim after delivery = %+v, %v", got, err)
	}
}

// Each worker claims only its own gateway's rows, only while pending; the
// omise poll (maxAttempts 0) never runs out of attempts.
func TestClaimDueCallbacks_FiltersByGateway(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	r := repository.NewPaymentRepository(db)
	now := time.Now().Truncate(time.Millisecond)
	const lease = 30 * time.Second

	mk := func(ref, key string, mut func(*models.Payment)) *models.Payment {
		b := persistedBooking(t, db, ctx, u.ID, ref)
		p := newPayment(b.OrderID, u.ID, key, now)
		if mut != nil {
			mut(p)
		}
		if err := r.Create(ctx, p); err != nil {
			t.Fatalf("create %s: %v", key, err)
		}
		return p
	}
	omise := func(p *models.Payment) { p.Gateway, p.Outcome = enums.PaymentGatewayOmise, nil }
	sim := mk("AAAAAA", "key-sim-00001", nil)
	om := mk("BBBBBB", "key-omise-001", func(p *models.Payment) { omise(p); p.CallbackAttempts = 500 })
	mk("CCCCCC", "key-omise-002", func(p *models.Payment) { omise(p); p.Status = enums.PaymentStatusFailed })
	mk("DDDDDD", "key-sim-00002", func(p *models.Payment) { p.Status = enums.PaymentStatusSucceeded })

	got, err := r.ClaimDueCallbacks(ctx, enums.PaymentGatewayOmise, now, lease, 0, 20)
	if err != nil || len(got) != 1 || got[0].ID != om.ID || got[0].CallbackAttempts != 501 {
		t.Fatalf("omise claim = %+v, %v; want only the pending omise row", got, err)
	}
	got, err = r.ClaimDueCallbacks(ctx, enums.PaymentGatewaySimulator, now, lease, 10, 20)
	if err != nil || len(got) != 1 || got[0].ID != sim.ID {
		t.Fatalf("simulator claim = %+v, %v; want only the pending simulator row", got, err)
	}
	if err := r.Reschedule(ctx, om.ID, now.Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	got, err = r.ClaimDueCallbacks(ctx, enums.PaymentGatewayOmise, now, lease, 0, 20)
	if err != nil || len(got) != 1 || got[0].ID != om.ID {
		t.Fatalf("claim after reschedule = %+v, %v", got, err)
	}
}

func TestPaymentRepo_ClaimSkipLocked(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	b := persistedBooking(t, db, ctx, u.ID, "AAAAAA")
	r := repository.NewPaymentRepository(db)
	now := time.Now().Truncate(time.Millisecond)
	if err := r.Create(ctx, newPayment(b.OrderID, u.ID, "key-skip-0001", now)); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	counts := make([]int, 2)
	errs := make([]error, 2)
	for i := range counts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := r.ClaimDueCallbacks(ctx, enums.PaymentGatewaySimulator, now, 30*time.Second, 10, 1)
			counts[i], errs[i] = len(got), err
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("claim: %v", err)
		}
	}
	if counts[0]+counts[1] != 1 {
		t.Fatalf("claimed %v rows, want exactly 1 in total", counts)
	}
}

func TestTripSeatRepo_BookByHold(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	trip := cat.Trip(t, cat.RouteAB, at(8))
	u := newUser(t, db, "u@example.com")
	hold, err := newHold(t, db, u.ID, enums.HoldStatusConverted)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, "UPDATE trip_seats SET hold_id = ?, held_until = ? WHERE trip_id = ? AND seat_no IN ('1A','1B')", hold.ID, hold.ExpiresAt, trip.ID)
	mustExec(t, db, "UPDATE trip_seats SET hold_id = NULL, held_until = NULL WHERE trip_id = ? AND seat_no = '1C'", trip.ID)

	r := repository.NewTripSeatRepository(db)
	var n int64
	err = db.InTx(ctx, func(ctx context.Context) error {
		if _, err := r.LockByHold(ctx, hold.ID); err != nil {
			return err
		}
		n, err = r.BookByHold(ctx, hold.ID)
		return err
	})
	if err != nil || n != 2 {
		t.Fatalf("BookByHold = %d, %v, want 2", n, err)
	}
	if c := countRows(t, db, "SELECT count(*) FROM trip_seats WHERE trip_id = ? AND seat_no IN ('1A','1B') AND status = 'booked' AND hold_id IS NULL AND held_until IS NULL AND version = 2", trip.ID); c != 2 {
		t.Fatalf("booked seats = %d, want 2", c)
	}
	if c := countRows(t, db, "SELECT count(*) FROM trip_seats WHERE trip_id = ? AND status = 'booked'", trip.ID); c != 2 {
		t.Fatalf("booked total = %d, want 2", c)
	}
}

func TestPaymentRepo_ListByOrders(t *testing.T) {
	db, _ := setup(t)
	u := newUser(t, db, "pay-many@example.com")
	now := fixedNow
	o1 := newOrder(t, db, u.ID, enums.OrderStatusExpired, now)
	o2 := newOrder(t, db, u.ID, enums.OrderStatusExpired, now)
	o3 := newOrder(t, db, u.ID, enums.OrderStatusExpired, now)
	mk := func(o *models.Order, key string, age time.Duration) uint {
		p := &models.Payment{
			PublicID: id.New(), OrderID: o.ID, UserID: u.ID, IdempotencyKey: key,
			Amount: decimal.RequireFromString("650.00"), Status: enums.PaymentStatusFailed, Outcome: outcomeOf(enums.PaymentOutcomeFailure),
			CallbackDueAt: now, CallbackNextAt: now, CreatedAt: now.Add(-age), UpdatedAt: now,
		}
		if err := db.Conn(t.Context()).Create(p).Error; err != nil {
			t.Fatalf("payment: %v", err)
		}
		return p.ID
	}
	old1, new1 := mk(o1, "k1", 2*time.Hour), mk(o1, "k2", time.Hour)
	old2, new2 := mk(o2, "k3", 2*time.Hour), mk(o2, "k4", time.Hour)
	mk(o3, "k5", time.Hour)
	want := []uint{new1, old1, new2, old2}

	got, err := repository.NewPaymentRepository(db).ListByOrders(t.Context(), []uint{o2.ID, o1.ID})
	if err != nil || len(got) != 4 {
		t.Fatalf("ListByOrders = %d rows, err %v", len(got), err)
	}
	ids := make([]uint, len(got))
	for i, p := range got {
		ids[i] = p.ID
	}
	if !eqIDs(ids, want) {
		t.Errorf("order = %v, want %v (by order, newest first)", ids, want)
	}
	if got, err := repository.NewPaymentRepository(db).ListByOrders(t.Context(), nil); err != nil || len(got) != 0 {
		t.Errorf("empty input = %v, %v", got, err)
	}
}

func outcomeOf(o enums.PaymentOutcome) *enums.PaymentOutcome { return &o }
