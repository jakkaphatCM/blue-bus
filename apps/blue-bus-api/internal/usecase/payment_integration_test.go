//go:build integration

package usecase

import (
	"context"
	"errors"
	"slices"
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
	pay       PaymentUsecase
	user      *models.User
	order     *OrderView
	orderHold *HoldView
	// out and ret are the order's trips; ret is nil for a one-way order.
	out, ret *models.Trip
	// bk1 is the order's first booking and trip its trip (out), for the
	// tests that Tasks 6-8 port from the one-way booking harness.
	bk1  *OrderBookingView
	trip *models.Trip
}

// newPayEnv builds a live pending round-trip order for one customer, one
// minute into its hold: 1A, 1B on out and 2A, 2B on ret (roundTripHold),
// 2600.00 in all.
func newPayEnv(t *testing.T) *payEnv {
	t.Helper()
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "pay@example.com")
	return e.payEnvFor(t, u, e.roundTripHold(t, u, out, ret), out, ret)
}

// newOneWayPayEnv builds a live pending one-way order (1A, 1B on out,
// 1300.00) for one customer, one minute into its hold.
func newOneWayPayEnv(t *testing.T) *payEnv {
	t.Helper()
	e := newHoldEnv(t)
	out, _ := e.roundTripTrips(t)
	u := e.customer(t, "pay@example.com")
	return e.payEnvFor(t, u, e.mustHold(t, u, leg(out, "1A", "1B")), out, nil)
}

func (e *holdEnv) payEnvFor(t *testing.T, u *models.User, hold *HoldView, out, ret *models.Trip) *payEnv {
	t.Helper()
	e.clk.Advance(time.Minute)
	o := e.mustOrder(t, u, hold)
	return &payEnv{
		holdEnv: e, pay: newPaymentUC(e, e.clk.Now), user: u, order: o, orderHold: hold,
		out: out, ret: ret, bk1: &o.Bookings[0], trip: out,
	}
}

// trips are the order's trips in departure order.
func (e *payEnv) trips() []*models.Trip {
	if e.ret == nil {
		return []*models.Trip{e.out}
	}
	return []*models.Trip{e.out, e.ret}
}

// heldSeats are the seats the order's hold holds on each trip.
func (e *payEnv) heldSeats() map[*models.Trip][]string {
	m := map[*models.Trip][]string{e.out: {"1A", "1B"}}
	if e.ret != nil {
		m[e.ret] = []string{"2A", "2B"}
	}
	return m
}

func (e *payEnv) in(key string) CreatePaymentInput {
	return CreatePaymentInput{
		UserID: e.user.ID, OrderPublicID: e.order.PublicID, IdempotencyKey: key, Outcome: enums.PaymentOutcomeSuccess,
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

func TestCreatePayment_AmountIsOrderTotal(t *testing.T) {
	e := newPayEnv(t)
	v, created, err := e.pay.CreatePayment(t.Context(), e.in("key-success-1"))
	if err != nil || !created {
		t.Fatalf("CreatePayment: created=%v err=%v", created, err)
	}
	if v.Status != enums.PaymentStatusPending || v.Amount.StringFixed(2) != "2600.00" || v.PublicID == "" || v.ResolvedAt != nil {
		t.Errorf("view = %+v", v)
	}
	rows := e.paymentRows(t)
	if len(rows) != 1 {
		t.Fatalf("payments = %d, want 1", len(rows))
	}
	p := rows[0]
	if p.OrderID != e.orderRow(t, e.order.PublicID).ID || p.Amount.StringFixed(2) != "2600.00" || p.UserID != e.user.ID {
		t.Errorf("row order %d amount %s user %d", p.OrderID, p.Amount.StringFixed(2), p.UserID)
	}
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
	want := e.order.ExpiresAt.Add(payDelay)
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

	// A replay still answers after the order changed.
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

// A key the user already spent on another order is refused, not replayed.
func TestCreatePayment_KeyFromOtherOrder(t *testing.T) {
	e := newPayEnv(t)
	first := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.callback(t, e.pay, successCallback(first), "succeeded")
	key := e.paymentRow(t, first.PublicID).IdempotencyKey

	o2 := e.mustOrder(t, e.user, e.mustHold(t, e.user, leg(e.out, "3A")))
	_, _, err := e.pay.CreatePayment(t.Context(), CreatePaymentInput{
		UserID: e.user.ID, OrderPublicID: o2.PublicID, IdempotencyKey: key, Outcome: enums.PaymentOutcomeSuccess,
	})
	ae := asAppError(t, err)
	if ae.Status != 400 || ae.Code != "VALIDATION_FAILED" {
		t.Fatalf("err = %v, want 400 VALIDATION_FAILED", err)
	}
	requireField(t, ae, "Idempotency-Key", "INVALID_VALUE")
	if n := len(e.paymentRows(t)); n != 1 {
		t.Errorf("payments = %d, want 1 (no attempt for the second order)", n)
	}
}

func TestCreatePayment_NotPayable(t *testing.T) {
	t.Run("at deadline", func(t *testing.T) {
		e := newPayEnv(t)
		e.clk.Advance(e.order.ExpiresAt.Sub(e.clk.Now()))
		_, _, err := e.pay.CreatePayment(t.Context(), e.in("key-expired-1"))
		requireNotPayable(t, err, "expired")
		if n := len(e.paymentRows(t)); n != 0 {
			t.Errorf("payments = %d, want 0", n)
		}
	})
	t.Run("cancelled", func(t *testing.T) {
		e := newPayEnv(t)
		if _, err := e.ord.CancelOrder(t.Context(), e.user.ID, e.order.PublicID); err != nil {
			t.Fatalf("CancelOrder: %v", err)
		}
		_, _, err := e.pay.CreatePayment(t.Context(), e.in("key-cancelled"))
		requireNotPayable(t, err, "cancelled")
		if n := len(e.paymentRows(t)); n != 0 {
			t.Errorf("payments = %d, want 0", n)
		}
	})
	t.Run("paid", func(t *testing.T) {
		e := newPayEnv(t)
		p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
		e.callback(t, e.pay, successCallback(p), "succeeded")
		_, _, err := e.pay.CreatePayment(t.Context(), e.in("key-paid-0001"))
		requireNotPayable(t, err, "paid")
	})
}

func requireNotPayable(t *testing.T, err error, status string) {
	t.Helper()
	if !errors.Is(err, apperror.ErrBookingNotPayable) {
		t.Fatalf("err = %v, want BOOKING_NOT_PAYABLE", err)
	}
	ae := asAppError(t, err)
	if ae.Status != 409 || len(ae.Fields) != 1 || ae.Fields[0].Field != "orderId" ||
		ae.Fields[0].Code != "BOOKING_NOT_PAYABLE" || ae.Fields[0].Params["status"] != status {
		t.Fatalf("error = %+v, want 409 on orderId with status %s", ae, status)
	}
}

func TestCreatePayment_TripCancelled(t *testing.T) {
	for _, which := range []string{"out", "ret"} {
		t.Run(which, func(t *testing.T) {
			e := newPayEnv(t)
			trip := e.out
			if which == "ret" {
				trip = e.ret
			}
			mustExecUC(t, e.db, "UPDATE trips SET status = 'cancelled' WHERE id = ?", trip.ID)
			_, _, err := e.pay.CreatePayment(t.Context(), e.in("key-closed-01"))
			if !errors.Is(err, apperror.ErrTripNotBookable) {
				t.Fatalf("err = %v, want TRIP_NOT_BOOKABLE", err)
			}
			if n := len(e.paymentRows(t)); n != 0 {
				t.Errorf("payments = %d, want 0", n)
			}
		})
	}
}

func TestCreatePayment_OtherUsersOrder(t *testing.T) {
	e := newPayEnv(t)
	other := e.customer(t, "other@example.com")
	in := e.in("key-other-001")
	in.UserID = other.ID
	_, _, err := e.pay.CreatePayment(t.Context(), in)
	if !errors.Is(err, apperror.ErrOrderNotFound) {
		t.Fatalf("err = %v, want ORDER_NOT_FOUND", err)
	}
}

// newPaymentUC builds a PaymentUsecase over e's database reading now from clk.
func newPaymentUC(e *holdEnv, clk func() time.Time) PaymentUsecase {
	return NewPaymentUsecase(PaymentDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
		Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
		Orders:   repository.NewOrderRepository(e.db),
		Bookings: repository.NewBookingRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
		Tickets: repository.NewTicketRepository(e.db), Clock: clk, CallbackDelay: payDelay,
		Log: zap.NewNop(),
	})
}

// startPayment creates a pending attempt on e.order with the given outcome.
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

// requireOrderConfirmed checks the whole success outcome: order paid at at,
// payment succeeded, every booking confirmed at at, every item's seat booked
// with no hold, one valid ticket per item belonging to the item's own
// booking, and the hold still converted.
func requireOrderConfirmed(t *testing.T, e *holdEnv, o *OrderView, p *PaymentView, at time.Time) {
	t.Helper()
	or := e.orderRow(t, o.PublicID)
	if or.Status != enums.OrderStatusPaid || or.PaidAt == nil || !sameMicros(*or.PaidAt, at) {
		t.Errorf("order status %s paid_at %v, want paid at %s", or.Status, or.PaidAt, at)
	}
	pr := e.paymentRow(t, p.PublicID)
	if pr.Status != enums.PaymentStatusSucceeded || pr.ResolvedAt == nil || !sameMicros(*pr.ResolvedAt, at) {
		t.Errorf("payment status %s resolved_at %v, want succeeded at %s", pr.Status, pr.ResolvedAt, at)
	}
	seenID := map[string]bool{}
	for _, bv := range o.Bookings {
		bk := e.bookingRow(t, bv.PublicID)
		if bk.Status != enums.BookingStatusConfirmed || bk.ConfirmedAt == nil || !sameMicros(*bk.ConfirmedAt, at) {
			t.Errorf("booking %s status %s confirmed_at %v, want confirmed at %s", bk.Reference, bk.Status, bk.ConfirmedAt, at)
		}
		items := e.itemsOf(t, bv.PublicID)
		for _, it := range items {
			var s models.TripSeat
			if err := e.db.First(&s, it.TripSeatID).Error; err != nil {
				t.Fatal(err)
			}
			if s.Status != enums.SeatStatusBooked || s.HoldID != nil || s.HeldUntil != nil {
				t.Errorf("seat %s status %s hold %v until %v, want booked with no hold", s.SeatNo, s.Status, s.HoldID, s.HeldUntil)
			}
		}
		tickets := e.ticketsOf(t, bv.PublicID)
		if len(tickets) != len(items) {
			t.Fatalf("booking %s tickets = %d, want %d (one per item)", bk.Reference, len(tickets), len(items))
		}
		itemIDs := map[uint]bool{}
		for _, it := range items {
			itemIDs[it.ID] = true
		}
		seenItem := map[uint]bool{}
		for _, tk := range tickets {
			if tk.Status != enums.TicketStatusValid || tk.PublicID == "" || tk.BookingID != bk.ID {
				t.Errorf("ticket = %+v, want valid on booking %d", tk, bk.ID)
			}
			if !itemIDs[tk.BookingItemID] || seenItem[tk.BookingItemID] || seenID[tk.PublicID] {
				t.Errorf("ticket %s maps to item %d: unknown or repeated", tk.PublicID, tk.BookingItemID)
			}
			seenItem[tk.BookingItemID], seenID[tk.PublicID] = true, true
		}
	}
	if s := e.holdOfOrder(t, o.PublicID).Status; s != enums.HoldStatusConverted {
		t.Errorf("hold status = %s, want converted", s)
	}
}

// requireOrderUntouched checks a success that confirmed nothing: the payment
// ended want, the order and its bookings are still pending, the hold still
// holds every seat of the order and no ticket exists.
func requireOrderUntouched(t *testing.T, e *payEnv, p *PaymentView, want enums.PaymentStatus) {
	t.Helper()
	if pr := e.paymentRow(t, p.PublicID); pr.Status != want || pr.ResolvedAt == nil {
		t.Errorf("payment status %s resolved_at %v, want %s", pr.Status, pr.ResolvedAt, want)
	}
	requireOrderPending(t, e.holdEnv, e.order, e.orderHold, e.heldSeats())
	for _, b := range e.order.Bookings {
		if row := e.bookingRow(t, b.PublicID); row.ConfirmedAt != nil {
			t.Errorf("booking %s confirmed_at %v, want none", b.Reference, row.ConfirmedAt)
		}
		if n := len(e.ticketsOf(t, b.PublicID)); n != 0 {
			t.Errorf("booking %s tickets = %d, want 0", b.Reference, n)
		}
	}
	if or := e.orderRow(t, e.order.PublicID); or.PaidAt != nil {
		t.Errorf("order paid_at = %v, want none", or.PaidAt)
	}
	e.requireNoSeatBooked(t)
}

// requireNoSeatBooked checks no seat on the order's trips is booked.
func (e *payEnv) requireNoSeatBooked(t *testing.T) {
	t.Helper()
	var n int64
	if err := e.db.Raw("SELECT count(*) FROM trip_seats WHERE status = 'booked'").Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("booked seats = %d, want 0", n)
	}
}

// requireRefundExpired checks the late outcome: the order and every booking
// expired, the hold's seats released (the given seats available on every
// trip of the order), payment refund_required, no tickets.
func requireRefundExpired(t *testing.T, e *payEnv, p *PaymentView, seats map[*models.Trip][]string) {
	t.Helper()
	if s := e.orderRow(t, e.order.PublicID).Status; s != enums.OrderStatusExpired {
		t.Errorf("order status = %s, want expired", s)
	}
	for _, b := range e.orderBookings(t, e.order.PublicID) {
		if b.Status != enums.BookingStatusExpired || b.ConfirmedAt != nil {
			t.Errorf("booking %s status %s confirmed_at %v, want expired", b.Reference, b.Status, b.ConfirmedAt)
		}
	}
	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusRefundRequired || pr.ResolvedAt == nil {
		t.Errorf("payment status %s resolved_at %v, want refund_required", pr.Status, pr.ResolvedAt)
	}
	old := e.holdOfOrder(t, e.order.PublicID)
	for _, trip := range e.trips() {
		if got := e.seatsOf(t, trip, old.ID); len(got) != 0 {
			t.Errorf("old hold still owns %v on %s", got, trip.PublicID)
		}
	}
	for trip, nos := range seats {
		for seat, st := range e.seatStates(t, trip, e.clk.Now(), nos...) {
			if st != enums.SeatStateAvailable {
				t.Errorf("seat %s on %s = %s, want available", seat, trip.PublicID, st)
			}
		}
	}
	for _, b := range e.order.Bookings {
		if n := len(e.ticketsOf(t, b.PublicID)); n != 0 {
			t.Errorf("booking %s tickets = %d, want 0", b.Reference, n)
		}
	}
}

// Review Focus 1, the success path: one payment confirms both bookings.
func TestCallback_RoundTripConfirmsBothBookings(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(payDelay)
	e.callback(t, e.pay, successCallback(p), "succeeded")
	requireOrderConfirmed(t, e.holdEnv, e.order, p, e.clk.Now())

	if len(e.order.Bookings) != 2 {
		t.Fatalf("bookings = %d, want 2", len(e.order.Bookings))
	}
	for i, b := range e.order.Bookings {
		if n := len(e.ticketsOf(t, b.PublicID)); n != 2 {
			t.Errorf("booking %d tickets = %d, want 2", i, n)
		}
	}
	for trip, seats := range e.heldSeats() {
		for seat, st := range e.seatStates(t, trip, e.clk.Now(), seats...) {
			if st != enums.SeatStateBooked {
				t.Errorf("seat %s on %s = %s, want booked", seat, trip.PublicID, st)
			}
		}
	}
	v, err := e.ord.GetOrder(t.Context(), e.user.ID, e.order.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if v.Status != enums.OrderStatusPaid || v.PaymentStatus != enums.PaymentStatusSucceeded || v.PaidAt == nil ||
		len(v.Payments) != 1 || v.Payments[0].Status != enums.PaymentStatusSucceeded {
		t.Errorf("order view status %s payment %s paid %v payments %+v", v.Status, v.PaymentStatus, v.PaidAt, v.Payments)
	}
}

func TestCallback_OneWayConfirms(t *testing.T) {
	e := newOneWayPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	if p.Amount.StringFixed(2) != "1300.00" {
		t.Errorf("amount = %s, want 1300.00", p.Amount.StringFixed(2))
	}
	e.callback(t, e.pay, successCallback(p), "succeeded")
	requireOrderConfirmed(t, e.holdEnv, e.order, p, e.clk.Now())
	if n := len(e.ticketsOf(t, e.bk1.PublicID)); n != 2 {
		t.Errorf("tickets = %d, want 2", n)
	}
}

// Review Focus 1: the return trip departed before the success arrived, so
// neither booking is confirmed.
func TestCallback_RoundTripReturnDepartedConfirmsNeither(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	mustExecUC(t, e.db, "UPDATE trips SET status = 'departed' WHERE id = ?", e.ret.ID)
	e.callback(t, e.pay, successCallback(p), "refund_required")
	requireOrderUntouched(t, e, p, enums.PaymentStatusRefundRequired)
	e.callback(t, e.pay, successCallback(p), "refund_required") // a replay stays put
}

// Review Focus 1: the operator cancelled the return trip before its pass
// reached this order: the whole payment is refunded and nothing is booked.
// The trip cancel's pass, not the callback, cancels the order.
func TestCallback_RoundTripOneTripCancelledRefundsWhole(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	if err := repository.NewTripRepository(e.db).MarkCancelled(t.Context(), e.ret.ID); err != nil {
		t.Fatalf("MarkCancelled: %v", err)
	}
	e.callback(t, e.pay, successCallback(p), "refunded")
	requireOrderUntouched(t, e, p, enums.PaymentStatusRefunded)
	e.callback(t, e.pay, successCallback(p), "refunded")
}

// Review Focus 1: a seat of the return booking is no longer held by the
// order's hold: neither booking is confirmed.
func TestCallback_RoundTripSeatLostConfirmsNeither(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	mustExecUC(t, e.db, "UPDATE trip_seats SET hold_id = NULL, held_until = NULL WHERE trip_id = ? AND seat_no = '2B'", e.ret.ID)
	e.callback(t, e.pay, successCallback(p), "refund_required")
	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusRefundRequired {
		t.Errorf("payment status = %s, want refund_required", pr.Status)
	}
	if s := e.orderRow(t, e.order.PublicID).Status; s != enums.OrderStatusPendingPayment {
		t.Errorf("order status = %s, want pending_payment", s)
	}
	h := e.holdRow(t, e.orderHold.PublicID)
	if got := e.seatsOf(t, e.out, h.ID); !slices.Equal(got, []string{"1A", "1B"}) {
		t.Errorf("hold seats on out = %v, want [1A 1B]", got)
	}
	if got := e.seatsOf(t, e.ret, h.ID); !slices.Equal(got, []string{"2A"}) {
		t.Errorf("hold seats on ret = %v, want [2A]", got)
	}
	for _, b := range e.order.Bookings {
		if s := e.bookingRow(t, b.PublicID).Status; s != enums.BookingStatusPendingPayment {
			t.Errorf("booking %s = %s, want pending_payment", b.Reference, s)
		}
		if n := len(e.ticketsOf(t, b.PublicID)); n != 0 {
			t.Errorf("booking %s tickets = %d, want 0", b.Reference, n)
		}
	}
	e.requireNoSeatBooked(t)
}

func TestCallback_ReplaySequential(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	at := e.clk.Now()
	for range 3 {
		e.callback(t, e.pay, successCallback(p), "succeeded")
		e.clk.Advance(time.Second)
	}
	requireOrderConfirmed(t, e.holdEnv, e.order, p, at)
	if n := e.count(t, "tickets"); n != 4 {
		t.Errorf("tickets = %d, want 4", n)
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
	requireOrderConfirmed(t, e.holdEnv, e.order, p, e.clk.Now())
	if rows := e.paymentRows(t); len(rows) != 1 {
		t.Errorf("payments = %d, want 1", len(rows))
	}
	if n := e.count(t, "tickets"); n != 4 {
		t.Errorf("tickets = %d, want one set of 4", n)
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
		requireOrderPending(t, e.holdEnv, e.order, e.orderHold, e.heldSeats())
		for trip, seats := range e.heldSeats() {
			for seat, st := range e.seatStates(t, trip, e.clk.Now(), seats...) {
				if st != enums.SeatStateHeld {
					t.Errorf("seat %s on %s = %s, want held", seat, trip.PublicID, st)
				}
			}
		}
		if n := e.count(t, "tickets"); n != 0 {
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
	e.clk.Advance(e.order.ExpiresAt.Add(payDelay).Sub(e.clk.Now()))
	if s := e.orderRow(t, e.order.PublicID).Status; s != enums.OrderStatusPendingPayment {
		t.Fatalf("order written %s before the callback, want pending_payment", s)
	}
	e.callback(t, e.pay, successCallback(p), "refund_required")
	requireRefundExpired(t, e, p, e.heldSeats())
}

func TestCallback_LateAfterSweep(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(e.order.ExpiresAt.Sub(e.clk.Now()))
	if n, err := e.ord.ExpireDueOrders(t.Context()); err != nil || n != 1 {
		t.Fatalf("ExpireDueOrders = %d, %v, want 1", n, err)
	}
	e.callback(t, e.pay, successCallback(p), "refund_required")
	requireRefundExpired(t, e, p, e.heldSeats())
}

// Review Focus 5: the customer replaced the order after its deadline (B6
// needs no consent then); the late success must not touch the new hold.
func TestCallback_AfterReplacement(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(e.order.ExpiresAt.Sub(e.clk.Now()))
	nh := e.mustHold(t, e.user, leg(e.out, "1A"))

	e.callback(t, e.pay, successCallback(p), "refund_required")
	requireRefundExpired(t, e, p, map[*models.Trip][]string{e.out: {"1B"}, e.ret: {"2A", "2B"}})
	newHold := e.holdRow(t, nh.PublicID)
	if newHold.Status != enums.HoldStatusActive {
		t.Errorf("new hold status = %s, want active", newHold.Status)
	}
	if got := e.seatsOf(t, e.out, newHold.ID); len(got) != 1 || got[0] != "1A" {
		t.Errorf("new hold seats = %v, want [1A]", got)
	}
	if st := e.seatStates(t, e.out, e.clk.Now(), "1A"); st["1A"] != enums.SeatStateHeld {
		t.Errorf("1A = %s, want held", st["1A"])
	}
}

// The success callback races the sweeper's order pass. Each side has its own
// clock: the sweeper reads exactly expires_at (the order is due), the
// callback reads 1µs before it (still live), so whichever takes the users
// lock first wins. Callback first ends paid, and a sweeper that already
// listed the order must skip it under the lock (sweep count 0); sweeper first
// ends expired (count 1) and the callback refund_required. The sweeper
// pauses for a varying 0-4ms between ListDue and its locks so that "listed,
// then the callback confirms" is reached, not just "sweeper wins". Every
// fourth iteration both clocks read exactly expires_at: always expired, by
// whichever side locks first (count 0 when the callback expired it). Each
// iteration must end in exactly one consistent state.
func TestCallback_RacesSweeper(t *testing.T) {
	confirmed, expired := 0, 0
	for i := range 20 {
		e := newPayEnv(t)
		p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
		e.clk.Advance(e.order.ExpiresAt.Sub(e.clk.Now())) // the sweeper's clock
		onDeadline := i%4 == 3
		payAt := e.order.ExpiresAt.Add(-time.Microsecond)
		if onDeadline {
			payAt = e.order.ExpiresAt
		}
		pay := newPaymentUC(e.holdEnv, newTestClock(payAt).Now)
		pause := time.Duration(i%5) * time.Millisecond
		orders := &afterListDueOrders{
			OrderRepository: repository.NewOrderRepository(e.db),
			hook:            func() { time.Sleep(pause) },
		}
		sweeper := NewOrderUsecase(BookingDeps{
			Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
			Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
			Orders: orders, Bookings: repository.NewBookingRepository(e.db), Clock: e.clk.Now,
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
			swept, sweepErr = sweeper.ExpireDueOrders(t.Context())
		})
		if cbErr != nil || sweepErr != nil {
			t.Fatalf("iteration %d: callback err %v, sweep err %v", i, cbErr, sweepErr)
		}
		switch o := e.orderRow(t, e.order.PublicID); o.Status {
		case enums.OrderStatusPaid:
			if status != "succeeded" || swept != 0 || onDeadline {
				t.Fatalf("iteration %d: paid with callback %q, swept %d (both on the deadline: %v)", i, status, swept, onDeadline)
			}
			requireOrderConfirmed(t, e.holdEnv, e.order, p, payAt)
			confirmed++
		case enums.OrderStatusExpired:
			// Only a callback on the deadline expires the order itself.
			if status != "refund_required" || swept > 1 || (swept == 0 && !onDeadline) {
				t.Fatalf("iteration %d: expired with callback %q, swept %d (both on the deadline: %v)", i, status, swept, onDeadline)
			}
			requireRefundExpired(t, e, p, e.heldSeats())
			expired++
		default:
			t.Fatalf("iteration %d: order %s, callback %q", i, o.Status, status)
		}
	}
	t.Logf("outcomes over 20 iterations: confirmed %d, expired %d", confirmed, expired)
}

func TestPayment_ClosedAfterBookingStillSucceeds(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	// ATR-05: closing booking leaves existing bookings unaffected.
	trips := repository.NewTripRepository(e.db)
	for _, trip := range e.trips() {
		if err := trips.SetBookingOpen(t.Context(), trip.ID, false); err != nil {
			t.Fatalf("SetBookingOpen: %v", err)
		}
	}
	e.callback(t, e.pay, successCallback(p), "succeeded")
	requireOrderConfirmed(t, e.holdEnv, e.order, p, e.clk.Now())
}

// A success for an order the trip cancel already cancelled (or one of whose
// bookings it cancelled) is refunded at once, and nothing else changes.
func TestPayment_TripCancelledOrderRefunded(t *testing.T) {
	cases := []struct {
		name      string
		cancel    func(t *testing.T, e *payEnv, o models.Order)
		wantOrder enums.OrderStatus
	}{
		{"order", func(t *testing.T, e *payEnv, o models.Order) {
			mustExecUC(t, e.db, `UPDATE trip_seats SET hold_id = NULL, held_until = NULL WHERE hold_id = ?`, o.HoldID)
			if err := repository.NewOrderRepository(e.db).MarkCancelled(t.Context(), o.ID, enums.CancellationReasonTripCancelled, e.clk.Now()); err != nil {
				t.Fatal(err)
			}
			if err := repository.NewBookingRepository(e.db).MarkCancelledByOrder(t.Context(), o.ID, enums.CancellationReasonTripCancelled, e.clk.Now()); err != nil {
				t.Fatal(err)
			}
		}, enums.OrderStatusCancelled},
		// Only the return booking: the order is left for the trip cancel.
		{"one booking", func(t *testing.T, e *payEnv, _ models.Order) {
			b := e.bookingRow(t, e.order.Bookings[1].PublicID)
			if err := repository.NewBookingRepository(e.db).MarkCancelled(t.Context(), b.ID, enums.CancellationReasonTripCancelled, e.clk.Now()); err != nil {
				t.Fatal(err)
			}
		}, enums.OrderStatusPendingPayment},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newPayEnv(t)
			p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
			c.cancel(t, e, e.orderRow(t, e.order.PublicID))
			e.callback(t, e.pay, successCallback(p), "refunded")
			e.callback(t, e.pay, successCallback(p), "refunded") // a replay stays put
			if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusRefunded || pr.ResolvedAt == nil {
				t.Errorf("payment status %s resolved_at %v, want refunded", pr.Status, pr.ResolvedAt)
			}
			if o := e.orderRow(t, e.order.PublicID); o.Status != c.wantOrder || o.PaidAt != nil {
				t.Errorf("order status %s paid_at %v, want %s unpaid", o.Status, o.PaidAt, c.wantOrder)
			}
			for _, b := range e.orderBookings(t, e.order.PublicID) {
				if b.ConfirmedAt != nil || b.Status == enums.BookingStatusConfirmed {
					t.Errorf("booking %s = %s confirmed_at %v, want not confirmed", b.Reference, b.Status, b.ConfirmedAt)
				}
			}
			if n := e.count(t, "tickets"); n != 0 {
				t.Errorf("tickets = %d, want 0", n)
			}
			e.requireNoSeatBooked(t)
		})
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
	requireOrderPending(t, e.holdEnv, e.order, e.orderHold, e.heldSeats())
}

// holdOfOrder reads the hold the order was converted from.
func (e *holdEnv) holdOfOrder(t *testing.T, orderPublicID string) models.Hold {
	t.Helper()
	var h models.Hold
	err := e.db.Raw(`SELECT holds.* FROM holds JOIN orders ON orders.hold_id = holds.id
		WHERE orders.public_id = ?`, orderPublicID).Scan(&h).Error
	if err != nil || h.ID == 0 {
		t.Fatalf("read hold of order %s: %v", orderPublicID, err)
	}
	return h
}

// holdOfBooking reads the hold of the booking's order.
func (e *holdEnv) holdOfBooking(t *testing.T, bookingPublicID string) models.Hold {
	t.Helper()
	var h models.Hold
	err := e.db.Raw(`SELECT holds.* FROM holds JOIN orders ON orders.hold_id = holds.id
		JOIN bookings ON bookings.order_id = orders.id WHERE bookings.public_id = ?`, bookingPublicID).Scan(&h).Error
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

// The booking-read tests below are ported to the order harness by Task 6;
// until then they only compile against it.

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
				Orders: repository.NewOrderRepository(e.db), Bookings: bookings, Payments: repository.NewPaymentRepository(e.db),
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
			requireOrderConfirmed(t, e.holdEnv, e.order, p, e.clk.Now())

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
