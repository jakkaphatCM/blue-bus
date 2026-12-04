//go:build integration

package usecase

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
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
	pay := NewPaymentUsecase(PaymentDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
		Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
		Bookings: repository.NewBookingRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
		Tickets: repository.NewTicketRepository(e.db), Clock: e.clk.Now, CallbackDelay: payDelay,
	})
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

func TestCreatePayment_TripClosed(t *testing.T) {
	e := newPayEnv(t)
	mustExecUC(t, e.db, "UPDATE trips SET booking_open = false WHERE id = ?", e.trip.ID)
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
