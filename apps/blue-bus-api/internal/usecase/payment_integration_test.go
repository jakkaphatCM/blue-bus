//go:build integration

package usecase

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

const payDelay = 2 * time.Second

type payEnv struct {
	*holdEnv
	pay  PaymentUsecase
	user *models.User
	bk1  *BookingView
	trip *models.Trip
}

// newPayEnv builds a live pending booking (1A, 1B) for one customer, one
// minute into its hold.
func newPayEnv(t *testing.T) *payEnv {
	t.Helper()
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "pay@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A", "1B"))
	e.clk.Advance(time.Minute)
	b, _, err := e.bk.CreateBooking(t.Context(), bookingInput(u, hold))
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	pay := newPaymentUC(e, e.clk.Now)
	return &payEnv{holdEnv: e, pay: pay, user: u, bk1: b, trip: trip}
}

func (e *payEnv) in(key string) CreatePaymentInput {
	return CreatePaymentInput{
		UserID: e.user.ID, BookingPublicID: e.bk1.PublicID, IdempotencyKey: key, Outcome: enums.PaymentOutcomeSuccess,
	}
}

func (e *payEnv) paymentRows(t *testing.T) []models.Payment {
	t.Helper()
	var ps []models.Payment
	if err := e.db.Order("id").Find(&ps).Error; err != nil {
		t.Fatal(err)
	}
	return ps
}

func TestCreatePayment_Success(t *testing.T) {
	e := newPayEnv(t)
	v, created, err := e.pay.CreatePayment(t.Context(), e.in("key-success-1"))
	if err != nil || !created {
		t.Fatalf("CreatePayment: created=%v err=%v", created, err)
	}
	if v.Status != enums.PaymentStatusPending || v.Amount.StringFixed(2) != "1300.00" || v.PublicID == "" || v.ResolvedAt != nil {
		t.Errorf("view = %+v", v)
	}
	rows := e.paymentRows(t)
	if len(rows) != 1 {
		t.Fatalf("payments = %d, want 1", len(rows))
	}
	p := rows[0]
	want := e.clk.Now().Add(payDelay)
	if !p.CallbackDueAt.Equal(want) || !p.CallbackNextAt.Equal(want) || p.CallbackAttempts != 0 || p.CallbackDeliveredAt != nil {
		t.Errorf("callback due %s next %s attempts %d, want %s / 0", p.CallbackDueAt, p.CallbackNextAt, p.CallbackAttempts, want)
	}
	if p.Status != enums.PaymentStatusPending || p.Outcome != enums.PaymentOutcomeSuccess || p.IdempotencyKey != "key-success-1" {
		t.Errorf("row = %+v", p)
	}
}

func TestCreatePayment_LateCallback(t *testing.T) {
	e := newPayEnv(t)
	in := e.in("key-late-001")
	in.LateCallback = true
	if _, _, err := e.pay.CreatePayment(t.Context(), in); err != nil {
		t.Fatal(err)
	}
	p := e.paymentRows(t)[0]
	want := e.bk1.ExpiresAt.Add(payDelay)
	if !p.CallbackDueAt.Equal(want) || !p.CallbackNextAt.Equal(want) || !p.LateCallback {
		t.Errorf("due %s next %s late %v, want %s", p.CallbackDueAt, p.CallbackNextAt, p.LateCallback, want)
	}
}

func TestCreatePayment_SameKeyReturnsSame(t *testing.T) {
	e := newPayEnv(t)
	first, created, err := e.pay.CreatePayment(t.Context(), e.in("key-same-001"))
	if err != nil || !created {
		t.Fatalf("first: created=%v err=%v", created, err)
	}
	again, created, err := e.pay.CreatePayment(t.Context(), e.in("key-same-001"))
	if err != nil || created || again.PublicID != first.PublicID {
		t.Fatalf("replay: created=%v err=%v id=%v want %s", created, err, again, first.PublicID)
	}
	if n := len(e.paymentRows(t)); n != 1 {
		t.Errorf("payments = %d, want 1", n)
	}

	// A replay still answers after the booking changed.
	e.clk.Advance(time.Hour)
	again, created, err = e.pay.CreatePayment(t.Context(), e.in("key-same-001"))
	if err != nil || created || again.PublicID != first.PublicID || again.Status != enums.PaymentStatusExpired {
		t.Fatalf("late replay: created=%v err=%v view=%+v", created, err, again)
	}
}

func TestCreatePayment_ParallelSameKey(t *testing.T) {
	e := newPayEnv(t)
	const n = 5
	ids := make([]string, n)
	createdN := make([]bool, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, c, err := e.pay.CreatePayment(t.Context(), e.in("key-parallel-1"))
			errs[i], createdN[i] = err, c
			if v != nil {
				ids[i] = v.PublicID
			}
		}()
	}
	wg.Wait()
	created := 0
	for i := range errs {
		if errs[i] != nil {
			t.Fatalf("call %d: %v", i, errs[i])
		}
		if ids[i] != ids[0] {
			t.Errorf("call %d id %s, want %s", i, ids[i], ids[0])
		}
		if createdN[i] {
			created++
		}
	}
	if created != 1 || len(e.paymentRows(t)) != 1 {
		t.Errorf("created = %d, rows = %d, want 1 / 1", created, len(e.paymentRows(t)))
	}
}

func TestCreatePayment_SecondWhilePending(t *testing.T) {
	e := newPayEnv(t)
	if _, _, err := e.pay.CreatePayment(t.Context(), e.in("key-first-001")); err != nil {
		t.Fatal(err)
	}
	_, _, err := e.pay.CreatePayment(t.Context(), e.in("key-second-01"))
	if !errors.Is(err, apperror.ErrPaymentInProgress) || len(asAppError(t, err).Fields) != 0 {
		t.Fatalf("err = %v, want PAYMENT_IN_PROGRESS without params", err)
	}
	if n := len(e.paymentRows(t)); n != 1 {
		t.Errorf("payments = %d, want 1", n)
	}
}

func TestCreatePayment_AfterFailureAllowed(t *testing.T) {
	e := newPayEnv(t)
	first, _, err := e.pay.CreatePayment(t.Context(), e.in("key-first-001"))
	if err != nil {
		t.Fatal(err)
	}
	mustExecUC(t, e.db, "UPDATE payments SET status = 'failed', failure_reason = 'card_declined', resolved_at = now() WHERE public_id = ?", first.PublicID)
	second, created, err := e.pay.CreatePayment(t.Context(), e.in("key-second-01"))
	if err != nil || !created || second.PublicID == first.PublicID {
		t.Fatalf("second: created=%v err=%v", created, err)
	}
	if n := len(e.paymentRows(t)); n != 2 {
		t.Errorf("payments = %d, want 2", n)
	}
}

// A key the user already spent on another booking is refused, not replayed.
func TestCreatePayment_KeyFromOtherBooking(t *testing.T) {
	e := newPayEnv(t)
	first := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.callback(t, e.pay, successCallback(first), "succeeded")
	key := e.paymentRow(t, first.PublicID).IdempotencyKey

	b2 := e.mustBook(t, e.user, e.mustHold(t, e.user, leg(e.trip, "2A")))
	_, _, err := e.pay.CreatePayment(t.Context(), CreatePaymentInput{
		UserID: e.user.ID, BookingPublicID: b2.PublicID, IdempotencyKey: key, Outcome: enums.PaymentOutcomeSuccess,
	})
	ae := asAppError(t, err)
	if ae.Status != 400 || ae.Code != "VALIDATION_FAILED" {
		t.Fatalf("err = %v, want 400 VALIDATION_FAILED", err)
	}
	requireField(t, ae, "Idempotency-Key", "INVALID_VALUE")
	if n := len(e.paymentRows(t)); n != 1 {
		t.Errorf("payments = %d, want 1 (no attempt for the second booking)", n)
	}
}

func TestCreatePayment_NotPayable(t *testing.T) {
	t.Run("at deadline", func(t *testing.T) {
		e := newPayEnv(t)
		e.clk.Advance(e.bk1.ExpiresAt.Sub(e.clk.Now()))
		_, _, err := e.pay.CreatePayment(t.Context(), e.in("key-expired-1"))
		requireNotPayable(t, err, "expired")
		if n := len(e.paymentRows(t)); n != 0 {
			t.Errorf("payments = %d, want 0", n)
		}
	})
	t.Run("confirmed", func(t *testing.T) {
		e := newPayEnv(t)
		mustExecUC(t, e.db, "UPDATE bookings SET status = 'confirmed', confirmed_at = now() WHERE public_id = ?", e.bk1.PublicID)
		_, _, err := e.pay.CreatePayment(t.Context(), e.in("key-confirmed"))
		requireNotPayable(t, err, "confirmed")
	})
}

func requireNotPayable(t *testing.T, err error, status string) {
	t.Helper()
	if !errors.Is(err, apperror.ErrBookingNotPayable) {
		t.Fatalf("err = %v, want BOOKING_NOT_PAYABLE", err)
	}
	ae := asAppError(t, err)
	if ae.Status != 409 || len(ae.Fields) != 1 || ae.Fields[0].Params["status"] != status {
		t.Fatalf("error = %+v, want 409 with status %s", ae, status)
	}
}

func TestCreatePayment_TripCancelled(t *testing.T) {
	e := newPayEnv(t)
	mustExecUC(t, e.db, "UPDATE trips SET status = 'cancelled' WHERE id = ?", e.trip.ID)
	_, _, err := e.pay.CreatePayment(t.Context(), e.in("key-closed-01"))
	if !errors.Is(err, apperror.ErrTripNotBookable) {
		t.Fatalf("err = %v, want TRIP_NOT_BOOKABLE", err)
	}
	if n := len(e.paymentRows(t)); n != 0 {
		t.Errorf("payments = %d, want 0", n)
	}
}

func TestCreatePayment_OtherUsersBooking(t *testing.T) {
	e := newPayEnv(t)
	other := e.customer(t, "other@example.com")
	in := e.in("key-other-001")
	in.UserID = other.ID
	_, _, err := e.pay.CreatePayment(t.Context(), in)
	if !errors.Is(err, apperror.ErrBookingNotFound) {
		t.Fatalf("err = %v, want BOOKING_NOT_FOUND", err)
	}
}

// newPaymentUC builds a PaymentUsecase over e's database reading now from clk.
func newPaymentUC(e *holdEnv, clk func() time.Time) PaymentUsecase {
	return NewPaymentUsecase(PaymentDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
		Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
		Bookings: repository.NewBookingRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
		Tickets: repository.NewTicketRepository(e.db), Clock: clk, CallbackDelay: payDelay,
		Log: zap.NewNop(),
	})
}

// startPayment creates a pending attempt on e.bk1 with the given outcome.
func (e *payEnv) startPayment(t *testing.T, outcome enums.PaymentOutcome, reason *enums.PaymentFailureReason) *PaymentView {
	t.Helper()
	in := e.in("key-" + id.New())
	in.Outcome, in.FailureReason = outcome, reason
	v, created, err := e.pay.CreatePayment(t.Context(), in)
	if err != nil || !created {
		t.Fatalf("CreatePayment: created=%v err=%v", created, err)
	}
	return v
}

func successCallback(p *PaymentView) PaymentCallback {
	return PaymentCallback{PaymentID: p.PublicID, Outcome: enums.PaymentOutcomeSuccess}
}

func (e *holdEnv) paymentRow(t *testing.T, publicID string) models.Payment {
	t.Helper()
	var p models.Payment
	if err := e.db.Where("public_id = ?", publicID).First(&p).Error; err != nil {
		t.Fatalf("read payment %s: %v", publicID, err)
	}
	return p
}

func (e *holdEnv) ticketsOf(t *testing.T, bookingPublicID string) []models.Ticket {
	t.Helper()
	var ts []models.Ticket
	err := e.db.Raw(`SELECT tickets.* FROM tickets JOIN bookings ON bookings.id = tickets.booking_id
		WHERE bookings.public_id = ? ORDER BY tickets.booking_item_id`, bookingPublicID).Scan(&ts).Error
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func (e *holdEnv) itemsOf(t *testing.T, bookingPublicID string) []models.BookingItem {
	t.Helper()
	var items []models.BookingItem
	err := e.db.Raw(`SELECT booking_items.* FROM booking_items JOIN bookings ON bookings.id = booking_items.booking_id
		WHERE bookings.public_id = ? ORDER BY booking_items.id`, bookingPublicID).Scan(&items).Error
	if err != nil {
		t.Fatal(err)
	}
	return items
}

func (e *holdEnv) callback(t *testing.T, pay PaymentUsecase, cb PaymentCallback, want string) {
	t.Helper()
	got, err := pay.HandleCallback(t.Context(), cb)
	if err != nil || got != want {
		t.Fatalf("HandleCallback = %q, %v, want %q", got, err, want)
	}
}

// requireConfirmed checks the whole success outcome: booking confirmed,
// payment succeeded, every item's seat booked with no hold, one valid ticket
// per item, hold still converted.
func requireConfirmed(t *testing.T, e *holdEnv, b *BookingView, p *PaymentView, at time.Time) {
	t.Helper()
	bk := e.bookingRow(t, b.PublicID)
	if bk.Status != enums.BookingStatusConfirmed || bk.ConfirmedAt == nil || !sameMicros(*bk.ConfirmedAt, at) {
		t.Errorf("booking status %s confirmed_at %v, want confirmed at %s", bk.Status, bk.ConfirmedAt, at)
	}
	pr := e.paymentRow(t, p.PublicID)
	if pr.Status != enums.PaymentStatusSucceeded || pr.ResolvedAt == nil || !sameMicros(*pr.ResolvedAt, at) {
		t.Errorf("payment status %s resolved_at %v, want succeeded at %s", pr.Status, pr.ResolvedAt, at)
	}
	items := e.itemsOf(t, b.PublicID)
	for _, it := range items {
		var s models.TripSeat
		if err := e.db.First(&s, it.TripSeatID).Error; err != nil {
			t.Fatal(err)
		}
		if s.Status != enums.SeatStatusBooked || s.HoldID != nil || s.HeldUntil != nil {
			t.Errorf("seat %s status %s hold %v until %v, want booked with no hold", s.SeatNo, s.Status, s.HoldID, s.HeldUntil)
		}
	}
	tickets := e.ticketsOf(t, b.PublicID)
	if len(tickets) != len(items) {
		t.Fatalf("tickets = %d, want %d (one per item)", len(tickets), len(items))
	}
	itemIDs := map[uint]bool{}
	for _, it := range items {
		itemIDs[it.ID] = true
	}
	seenItem, seenID := map[uint]bool{}, map[string]bool{}
	for _, tk := range tickets {
		if tk.Status != enums.TicketStatusValid || tk.PublicID == "" || tk.BookingID != bk.ID {
			t.Errorf("ticket = %+v", tk)
		}
		if !itemIDs[tk.BookingItemID] || seenItem[tk.BookingItemID] || seenID[tk.PublicID] {
			t.Errorf("ticket %s maps to item %d: unknown or repeated", tk.PublicID, tk.BookingItemID)
		}
		seenItem[tk.BookingItemID], seenID[tk.PublicID] = true, true
	}
	if s := e.holdOfBooking(t, b.PublicID).Status; s != enums.HoldStatusConverted {
		t.Errorf("hold status = %s, want converted", s)
	}
}

// requireRefundExpired checks the late outcome: booking expired, its seats
// released, payment refund_required, no tickets.
func requireRefundExpired(t *testing.T, e *payEnv, p *PaymentView, seats ...string) {
	t.Helper()
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusExpired {
		t.Errorf("booking status = %s, want expired", s)
	}
	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusRefundRequired || pr.ResolvedAt == nil {
		t.Errorf("payment status %s resolved_at %v, want refund_required", pr.Status, pr.ResolvedAt)
	}
	old := e.holdOfBooking(t, e.bk1.PublicID)
	if got := e.seatsOf(t, e.trip, old.ID); len(got) != 0 {
		t.Errorf("old hold still owns %v", got)
	}
	for seat, st := range e.seatStates(t, e.trip, e.clk.Now(), seats...) {
		if st != enums.SeatStateAvailable {
			t.Errorf("seat %s = %s, want available", seat, st)
		}
	}
	if n := len(e.ticketsOf(t, e.bk1.PublicID)); n != 0 {
		t.Errorf("tickets = %d, want 0", n)
	}
}

func TestCallback_SuccessConfirms(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(payDelay)
	e.callback(t, e.pay, successCallback(p), "succeeded")
	requireConfirmed(t, e.holdEnv, e.bk1, p, e.clk.Now())
	if n := len(e.ticketsOf(t, e.bk1.PublicID)); n != 2 {
		t.Errorf("tickets = %d, want 2", n)
	}
}

func TestCallback_RoundTripTickets(t *testing.T) {
	e := newHoldEnv(t)
	out := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	back := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(5*time.Hour))
	u := e.customer(t, "round@example.com")
	b := e.mustBook(t, u, e.mustHold(t, u, leg(out, "2A", "2B"), leg(back, "7A", "7C")))
	pay := newPaymentUC(e, e.clk.Now)
	p, _, err := pay.CreatePayment(t.Context(), CreatePaymentInput{
		UserID: u.ID, BookingPublicID: b.PublicID, IdempotencyKey: "key-round-001", Outcome: enums.PaymentOutcomeSuccess,
	})
	if err != nil {
		t.Fatal(err)
	}
	e.callback(t, pay, successCallback(p), "succeeded")
	requireConfirmed(t, e, b, p, e.clk.Now())
	if n := len(e.ticketsOf(t, b.PublicID)); n != 4 {
		t.Errorf("tickets = %d, want 4", n)
	}
}

func TestCallback_ReplaySequential(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	at := e.clk.Now()
	for range 3 {
		e.callback(t, e.pay, successCallback(p), "succeeded")
		e.clk.Advance(time.Second)
	}
	requireConfirmed(t, e.holdEnv, e.bk1, p, at)
	if n := len(e.ticketsOf(t, e.bk1.PublicID)); n != 2 {
		t.Errorf("tickets = %d, want 2", n)
	}
}

func TestCallback_ReplayParallel(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	const n = 5
	got := make([]string, n)
	errs := make([]error, n)
	startTogether(n, func(i int) {
		got[i], errs[i] = e.pay.HandleCallback(t.Context(), successCallback(p))
	})
	for i := range n {
		if errs[i] != nil || got[i] != "succeeded" {
			t.Errorf("call %d = %q, %v, want succeeded", i, got[i], errs[i])
		}
	}
	requireConfirmed(t, e.holdEnv, e.bk1, p, e.clk.Now())
	if rows := e.paymentRows(t); len(rows) != 1 {
		t.Errorf("payments = %d, want 1", len(rows))
	}
}

func TestCallback_Failure(t *testing.T) {
	e := newPayEnv(t)
	reason := enums.FailureCardDeclined
	p := e.startPayment(t, enums.PaymentOutcomeFailure, &reason)
	e.clk.Advance(payDelay)
	at := e.clk.Now()
	cb := PaymentCallback{PaymentID: p.PublicID, Outcome: enums.PaymentOutcomeFailure, FailureReason: &reason}
	e.callback(t, e.pay, cb, "failed")

	check := func() {
		t.Helper()
		pr := e.paymentRow(t, p.PublicID)
		if pr.Status != enums.PaymentStatusFailed || pr.ResolvedAt == nil || !sameMicros(*pr.ResolvedAt, at) ||
			pr.FailureReason == nil || *pr.FailureReason != reason {
			t.Errorf("payment = %+v, want failed card_declined at %s", pr, at)
		}
		if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusPendingPayment {
			t.Errorf("booking status = %s, want pending_payment", s)
		}
		for seat, st := range e.seatStates(t, e.trip, e.clk.Now(), "1A", "1B") {
			if st != enums.SeatStateHeld {
				t.Errorf("seat %s = %s, want held", seat, st)
			}
		}
		if n := len(e.ticketsOf(t, e.bk1.PublicID)); n != 0 {
			t.Errorf("tickets = %d, want 0", n)
		}
	}
	check()
	e.clk.Advance(time.Second)
	e.callback(t, e.pay, cb, "failed")
	check()
}

func TestCallback_LateBeforeSweep(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(e.bk1.ExpiresAt.Add(payDelay).Sub(e.clk.Now()))
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusPendingPayment {
		t.Fatalf("booking written %s before the callback, want pending_payment", s)
	}
	e.callback(t, e.pay, successCallback(p), "refund_required")
	requireRefundExpired(t, e, p, "1A", "1B")
}

func TestCallback_LateAfterSweep(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(e.bk1.ExpiresAt.Sub(e.clk.Now()))
	if n, err := e.bk.ExpireDueBookings(t.Context()); err != nil || n != 1 {
		t.Fatalf("ExpireDueBookings = %d, %v, want 1", n, err)
	}
	e.callback(t, e.pay, successCallback(p), "refund_required")
	requireRefundExpired(t, e, p, "1A", "1B")
}

// Review Focus 5: the customer replaced the booking after its deadline (B6
// needs no consent then); the late success must not touch the new hold.
func TestCallback_AfterReplacement(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(e.bk1.ExpiresAt.Sub(e.clk.Now()))
	nh := e.mustHold(t, e.user, leg(e.trip, "1A"))

	e.callback(t, e.pay, successCallback(p), "refund_required")
	requireRefundExpired(t, e, p, "1B")
	newHold := e.holdRow(t, nh.PublicID)
	if newHold.Status != enums.HoldStatusActive {
		t.Errorf("new hold status = %s, want active", newHold.Status)
	}
	if got := e.seatsOf(t, e.trip, newHold.ID); len(got) != 1 || got[0] != "1A" {
		t.Errorf("new hold seats = %v, want [1A]", got)
	}
	if st := e.seatStates(t, e.trip, e.clk.Now(), "1A"); st["1A"] != enums.SeatStateHeld {
		t.Errorf("1A = %s, want held", st["1A"])
	}
}

// The success callback races the sweeper's booking pass. Each side has its
// own clock: the sweeper reads exactly expires_at (the booking is due), the
// callback reads 1µs before it (still live), so whichever takes the users
// lock first wins. Callback first ends Confirmed, and a sweeper that already
// listed the booking must skip it under the lock (sweep count 0); sweeper
// first ends Expired (count 1) and the callback refund_required. The sweeper
// pauses for a varying 0-4ms between ListDue and its locks so that "listed,
// then the callback confirms" is reached, not just "sweeper wins". Every
// fourth iteration both clocks read exactly expires_at: always Expired, by
// whichever side locks first (count 0 when the callback expired it). Each
// iteration must end in exactly one consistent state.
func TestCallback_RacesSweeper(t *testing.T) {
	confirmed, expired := 0, 0
	for i := range 20 {
		e := newPayEnv(t)
		p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
		e.clk.Advance(e.bk1.ExpiresAt.Sub(e.clk.Now())) // the sweeper's clock
		onDeadline := i%4 == 3
		payAt := e.bk1.ExpiresAt.Add(-time.Microsecond)
		if onDeadline {
			payAt = e.bk1.ExpiresAt
		}
		pay := newPaymentUC(e.holdEnv, newTestClock(payAt).Now)
		pause := time.Duration(i%5) * time.Millisecond
		bookings := &afterListDueBookings{
			BookingRepository: repository.NewBookingRepository(e.db),
			hook:              func() { time.Sleep(pause) },
		}
		sweeper := NewBookingUsecase(BookingDeps{
			Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
			Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
			Bookings: bookings, Clock: e.clk.Now,
		})

		// Open the pool's second connection now, so dialing it does not decide
		// the race.
		startTogether(2, func(int) {
			if err := e.db.Exec("SELECT pg_sleep(0.005)").Error; err != nil {
				t.Error(err)
			}
		})
		var status string
		var swept int
		var cbErr, sweepErr error
		startTogether(2, func(j int) {
			if j == 0 {
				status, cbErr = pay.HandleCallback(t.Context(), successCallback(p))
				return
			}
			swept, sweepErr = sweeper.ExpireDueBookings(t.Context())
		})
		if cbErr != nil || sweepErr != nil {
			t.Fatalf("iteration %d: callback err %v, sweep err %v", i, cbErr, sweepErr)
		}
		bk := e.bookingRow(t, e.bk1.PublicID)
		switch bk.Status {
		case enums.BookingStatusConfirmed:
			if status != "succeeded" || swept != 0 || onDeadline {
				t.Fatalf("iteration %d: confirmed with callback %q, swept %d (both on the deadline: %v)", i, status, swept, onDeadline)
			}
			requireConfirmed(t, e.holdEnv, e.bk1, p, payAt)
			confirmed++
		case enums.BookingStatusExpired:
			// Only a callback on the deadline expires the booking itself.
			if status != "refund_required" || swept > 1 || (swept == 0 && !onDeadline) {
				t.Fatalf("iteration %d: expired with callback %q, swept %d (both on the deadline: %v)", i, status, swept, onDeadline)
			}
			requireRefundExpired(t, e, p, "1A", "1B")
			expired++
		default:
			t.Fatalf("iteration %d: booking %s, callback %q", i, bk.Status, status)
		}
	}
	t.Logf("outcomes over 20 iterations: confirmed %d, expired %d", confirmed, expired)
}

func TestPayment_ClosedAfterBookingStillSucceeds(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	// ATR-05: closing booking leaves existing bookings unaffected.
	if err := repository.NewTripRepository(e.db).SetBookingOpen(t.Context(), e.trip.ID, false); err != nil {
		t.Fatalf("SetBookingOpen: %v", err)
	}
	e.callback(t, e.pay, successCallback(p), "succeeded")
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusConfirmed {
		t.Errorf("booking status = %s, want confirmed", s)
	}
	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusSucceeded {
		t.Errorf("payment status = %s, want succeeded", pr.Status)
	}
}

// A success that lands after the trip was cancelled but before the trip
// cancel's pass reached the booking: the money goes straight back
// (refunded), and the booking and its seats are left for that pass.
func TestPayment_CancelledTripRefunded(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	mustExecUC(t, e.db, "UPDATE trips SET status = 'cancelled' WHERE id = ?", e.trip.ID)
	e.callback(t, e.pay, successCallback(p), "refunded")
	e.callback(t, e.pay, successCallback(p), "refunded") // a replay stays put
	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusRefunded || pr.ResolvedAt == nil {
		t.Errorf("payment status %s resolved_at %v, want refunded", pr.Status, pr.ResolvedAt)
	}
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusPendingPayment {
		t.Errorf("booking status = %s, want pending_payment", s)
	}
	for seat, st := range e.seatStates(t, e.trip, e.clk.Now(), "1A", "1B") {
		if st != enums.SeatStateHeld {
			t.Errorf("seat %s = %s, want held", seat, st)
		}
	}
	if n := len(e.ticketsOf(t, e.bk1.PublicID)); n != 0 {
		t.Errorf("tickets = %d, want 0", n)
	}
}

// A success for a booking the trip cancel already cancelled is refunded at
// once, and nothing else changes.
func TestPayment_TripCancelledBookingRefunded(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	b := e.bookingRow(t, e.bk1.PublicID)
	mustExecUC(t, e.db, `UPDATE trip_seats SET hold_id = NULL, held_until = NULL WHERE hold_id = ?`, b.HoldID)
	if err := repository.NewBookingRepository(e.db).MarkCancelled(t.Context(), b.ID, enums.CancellationReasonTripCancelled, e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	e.callback(t, e.pay, successCallback(p), "refunded")
	e.callback(t, e.pay, successCallback(p), "refunded")
	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusRefunded || pr.ResolvedAt == nil {
		t.Errorf("payment status %s resolved_at %v, want refunded", pr.Status, pr.ResolvedAt)
	}
	row := e.bookingRow(t, e.bk1.PublicID)
	if row.Status != enums.BookingStatusCancelled || row.ConfirmedAt != nil {
		t.Errorf("booking %s confirmed_at %v, want still cancelled", row.Status, row.ConfirmedAt)
	}
	for seat, st := range e.seatStates(t, e.trip, e.clk.Now(), "1A", "1B") {
		if st != enums.SeatStateAvailable {
			t.Errorf("seat %s = %s, want available", seat, st)
		}
	}
	if n := len(e.ticketsOf(t, e.bk1.PublicID)); n != 0 {
		t.Errorf("tickets = %d, want 0", n)
	}
}

func TestCallback_UnknownPayment(t *testing.T) {
	e := newPayEnv(t)
	e.callback(t, e.pay, PaymentCallback{PaymentID: id.New(), Outcome: enums.PaymentOutcomeSuccess}, "ignored")
}

func TestCallback_MismatchedPayload(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	reason := enums.FailureBankUnavailable
	e.callback(t, e.pay, PaymentCallback{PaymentID: p.PublicID, Outcome: enums.PaymentOutcomeFailure, FailureReason: &reason}, "ignored")
	// A success carrying a reason does not match either.
	e.callback(t, e.pay, PaymentCallback{PaymentID: p.PublicID, Outcome: enums.PaymentOutcomeSuccess, FailureReason: &reason}, "ignored")

	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusPending || pr.ResolvedAt != nil {
		t.Errorf("payment status %s resolved_at %v, want pending", pr.Status, pr.ResolvedAt)
	}
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusPendingPayment {
		t.Errorf("booking status = %s, want pending_payment", s)
	}
	for seat, st := range e.seatStates(t, e.trip, e.clk.Now(), "1A", "1B") {
		if st != enums.SeatStateHeld {
			t.Errorf("seat %s = %s, want held", seat, st)
		}
	}
}

func (e *holdEnv) holdOfBooking(t *testing.T, bookingPublicID string) models.Hold {
	t.Helper()
	var h models.Hold
	err := e.db.Raw(`SELECT holds.* FROM holds JOIN bookings ON bookings.hold_id = holds.id
		WHERE bookings.public_id = ?`, bookingPublicID).Scan(&h).Error
	if err != nil || h.ID == 0 {
		t.Fatalf("read hold of booking %s: %v", bookingPublicID, err)
	}
	return h
}

// sameMicros compares a time read back from timestamptz (microseconds) with
// the time that was written.
func sameMicros(got, want time.Time) bool {
	return got.Sub(want).Abs() < time.Microsecond
}

func TestGetBooking_PaymentFields(t *testing.T) {
	e := newPayEnv(t)
	get := func() *BookingView {
		t.Helper()
		v, err := e.bk.GetBooking(t.Context(), e.user.ID, e.bk1.PublicID)
		if err != nil {
			t.Fatalf("GetBooking: %v", err)
		}
		return v
	}

	v := get()
	if v.Payments == nil || len(v.Payments) != 0 || v.PaymentStatus != enums.PaymentStatusPending ||
		v.ConfirmedAt != nil || v.Tickets == nil || len(v.Tickets) != 0 {
		t.Errorf("fresh booking: payments=%v status=%s confirmedAt=%v tickets=%v", v.Payments, v.PaymentStatus, v.ConfirmedAt, v.Tickets)
	}

	reason := enums.FailureCardDeclined
	failed := e.startPayment(t, enums.PaymentOutcomeFailure, &reason)
	e.clk.Advance(payDelay)
	e.callback(t, e.pay, PaymentCallback{PaymentID: failed.PublicID, Outcome: enums.PaymentOutcomeFailure, FailureReason: &reason}, "failed")
	v = get()
	if len(v.Payments) != 1 || v.Payments[0].PublicID != failed.PublicID || v.Payments[0].Status != enums.PaymentStatusFailed ||
		v.Payments[0].FailureReason == nil || *v.Payments[0].FailureReason != reason || v.Payments[0].ResolvedAt == nil ||
		v.PaymentStatus != enums.PaymentStatusFailed || v.ConfirmedAt != nil || len(v.Tickets) != 0 {
		t.Errorf("after failure: %+v status=%s", v.Payments, v.PaymentStatus)
	}

	ok := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(payDelay)
	e.callback(t, e.pay, successCallback(ok), "succeeded")
	v = get()
	if v.Status != enums.BookingStatusConfirmed || v.PaymentStatus != enums.PaymentStatusSucceeded || v.ConfirmedAt == nil {
		t.Errorf("after success: status=%s payment=%s confirmedAt=%v", v.Status, v.PaymentStatus, v.ConfirmedAt)
	}
	if len(v.Payments) != 2 || v.Payments[0].PublicID != ok.PublicID || v.Payments[1].PublicID != failed.PublicID {
		t.Errorf("payments not newest first: %+v", v.Payments)
	}
	if v.Payments[0].Amount.StringFixed(2) != v.Total.StringFixed(2) {
		t.Errorf("amount = %s, want %s", v.Payments[0].Amount, v.Total)
	}
	want := []TicketView{{PassengerPosition: 1, SeatNo: "1A"}, {PassengerPosition: 2, SeatNo: "1B"}}
	if len(v.Tickets) != len(want) {
		t.Fatalf("tickets = %+v, want %d", v.Tickets, len(want))
	}
	for i, w := range want {
		g := v.Tickets[i]
		if g.PublicID == "" || g.Status != enums.TicketStatusValid || g.PassengerPosition != w.PassengerPosition ||
			g.LegIndex != 0 || g.SeatNo != w.SeatNo {
			t.Errorf("ticket %d = %+v, want %+v valid leg 0", i, g, w)
		}
	}
}

func TestGetBooking_TicketsByLegThenBusOrder(t *testing.T) {
	e := newHoldEnv(t)
	out := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	back := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(5*time.Hour))
	u := e.customer(t, "tix@example.com")
	b := e.mustBook(t, u, e.mustHold(t, u, leg(out, "2A", "2B"), leg(back, "7A", "7C")))
	pay := newPaymentUC(e, e.clk.Now)
	p, _, err := pay.CreatePayment(t.Context(), CreatePaymentInput{
		UserID: u.ID, BookingPublicID: b.PublicID, IdempotencyKey: "key-tix-0001", Outcome: enums.PaymentOutcomeSuccess,
	})
	if err != nil {
		t.Fatal(err)
	}
	e.callback(t, pay, successCallback(p), "succeeded")
	v, err := e.bk.GetBooking(t.Context(), u.ID, b.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	type tk struct {
		leg  int
		seat string
	}
	var got []tk
	for _, x := range v.Tickets {
		got = append(got, tk{x.LegIndex, x.SeatNo})
	}
	want := []tk{{0, "2A"}, {0, "2B"}, {1, "7A"}, {1, "7C"}}
	if len(got) != len(want) {
		t.Fatalf("tickets = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("tickets = %v, want %v", got, want)
			break
		}
	}
}

// afterBookingRead runs hook once, inside the first Details call (the read
// right after the booking row), before Details itself queries.
type afterBookingRead struct {
	repository.BookingRepository
	hook func()
}

func (r *afterBookingRead) Details(ctx context.Context, bookingID uint) ([]models.BookingPassenger, []models.BookingItem, error) {
	if r.hook != nil {
		h := r.hook
		r.hook = nil
		h()
	}
	return r.BookingRepository.Details(ctx, bookingID)
}

// A confirm that commits between the booking read and the payment read of
// GetBooking or CurrentBooking must not leak into the view: the whole view
// is the pre-confirm state.
func TestBookingReads_OneSnapshot(t *testing.T) {
	reads := map[string]func(BookingUsecase, *payEnv) (*BookingView, error){
		"GetBooking": func(uc BookingUsecase, e *payEnv) (*BookingView, error) {
			return uc.GetBooking(t.Context(), e.user.ID, e.bk1.PublicID)
		},
		"CurrentBooking": func(uc BookingUsecase, e *payEnv) (*BookingView, error) {
			return uc.CurrentBooking(t.Context(), e.user.ID)
		},
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) {
			e := newPayEnv(t)
			p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
			e.clk.Advance(payDelay)

			bookings := &afterBookingRead{BookingRepository: repository.NewBookingRepository(e.db)}
			bookings.hook = func() {
				e.callback(t, e.pay, successCallback(p), "succeeded")
			}
			reader := NewBookingUsecase(BookingDeps{
				Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
				Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
				Bookings: bookings, Payments: repository.NewPaymentRepository(e.db),
				Tickets: repository.NewTicketRepository(e.db), CancellationRequests: repository.NewCancellationRequestRepository(e.db), Clock: e.clk.Now,
			})

			v, err := read(reader, e)
			if err != nil || v == nil {
				t.Fatalf("%s = %v, %v", name, v, err)
			}
			if bookings.hook != nil {
				t.Fatal("hook did not run")
			}
			if v.Status != enums.BookingStatusPendingPayment || v.ConfirmedAt != nil ||
				len(v.Payments) != 1 || v.Payments[0].Status != enums.PaymentStatusPending ||
				v.PaymentStatus != enums.PaymentStatusPending || len(v.Tickets) != 0 {
				t.Errorf("mixed view: status=%s confirmedAt=%v payments=%+v paymentStatus=%s tickets=%d",
					v.Status, v.ConfirmedAt, v.Payments, v.PaymentStatus, len(v.Tickets))
			}
			requireConfirmed(t, e.holdEnv, e.bk1, p, e.clk.Now())

			// The next read sees the confirm in full.
			v, err = reader.GetBooking(t.Context(), e.user.ID, e.bk1.PublicID)
			if err != nil {
				t.Fatalf("GetBooking again: %v", err)
			}
			if v.Status != enums.BookingStatusConfirmed || v.Payments[0].Status != enums.PaymentStatusSucceeded || len(v.Tickets) != 2 {
				t.Errorf("after confirm: status=%s payments=%+v tickets=%d", v.Status, v.Payments, len(v.Tickets))
			}
		})
	}
}

func TestPayment_DepartedTripRefundRequired(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	mustExecUC(t, e.db, "UPDATE trips SET status = 'departed' WHERE id = ?", e.trip.ID)
	e.callback(t, e.pay, successCallback(p), "refund_required")
	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusRefundRequired {
		t.Errorf("payment status %s, want refund_required", pr.Status)
	}
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusPendingPayment {
		t.Errorf("booking status = %s, want pending_payment", s)
	}
	if n := len(e.ticketsOf(t, e.bk1.PublicID)); n != 0 {
		t.Errorf("tickets = %d, want 0", n)
	}
}
