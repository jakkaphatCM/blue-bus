//go:build integration

package usecase

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// fakeRefunds is a scripted RefundGateway that records its calls.
type fakeRefunds struct {
	mu      sync.Mutex
	lists   []string
	creates []fakeRefundCall

	list   func(chargeID string) ([]GatewayRefund, error)
	create func(fakeRefundCall) (string, error)
}

type fakeRefundCall struct {
	ChargeID string
	Satang   int64
	Meta     map[string]string
}

func (f *fakeRefunds) ListRefunds(_ context.Context, chargeID string) ([]GatewayRefund, error) {
	f.mu.Lock()
	f.lists = append(f.lists, chargeID)
	f.mu.Unlock()
	if f.list == nil {
		return nil, nil
	}
	return f.list(chargeID)
}

func (f *fakeRefunds) CreateRefund(_ context.Context, chargeID string, satang int64, meta map[string]string) (string, error) {
	c := fakeRefundCall{ChargeID: chargeID, Satang: satang, Meta: meta}
	f.mu.Lock()
	f.creates = append(f.creates, c)
	f.mu.Unlock()
	if f.create == nil {
		return "rfnd_test_new", nil
	}
	return f.create(c)
}

const paidChargeID = "chrg_test_paid"

// paidAsOmise turns the order's succeeded simulator attempt into an Omise one.
func (e *holdEnv) paidAsOmise(t *testing.T) {
	t.Helper()
	mustExecUC(t, e.db, `UPDATE payments SET gateway = 'omise', outcome = NULL, gateway_charge_id = ? WHERE status = 'succeeded'`, paidChargeID)
}

func (e *holdEnv) refundJobs(t *testing.T) []models.PaymentRefund {
	t.Helper()
	var rs []models.PaymentRefund
	if err := e.db.Order("id").Find(&rs).Error; err != nil {
		t.Fatal(err)
	}
	return rs
}

// requireOneJob checks the only refund job: pending, due at, for paymentID.
func (e *holdEnv) requireOneJob(t *testing.T, paymentID uint, amount string, bookingRefundID *uint, at time.Time) models.PaymentRefund {
	t.Helper()
	rs := e.refundJobs(t)
	if len(rs) != 1 {
		t.Fatalf("refund jobs = %d, want 1", len(rs))
	}
	r := rs[0]
	if r.PaymentID != paymentID || r.Amount.StringFixed(2) != amount || r.Status != enums.RefundJobPending ||
		r.Attempts != 0 || r.LeasedUntil != nil || len(r.PublicID) != 26 || !sameMicros(r.NextAt, at) {
		t.Errorf("job = %+v, want pending %s on payment %d due %s", r, amount, paymentID, at)
	}
	switch {
	case bookingRefundID == nil && r.BookingRefundID != nil:
		t.Errorf("booking_refund_id = %d, want NULL", *r.BookingRefundID)
	case bookingRefundID != nil && (r.BookingRefundID == nil || *r.BookingRefundID != *bookingRefundID):
		t.Errorf("booking_refund_id = %v, want %d", r.BookingRefundID, *bookingRefundID)
	}
	return r
}

func (e *holdEnv) refundUC(f *fakeRefunds) PaymentRefundUsecase {
	return NewPaymentRefundUsecase(repository.NewPaymentRefundRepository(e.db), f, e.clk.Now, zap.NewNop())
}

// lateOmiseJob settles an Omise success after the order's deadline, which
// queues one whole-attempt refund of 2600.00.
func lateOmiseJob(t *testing.T) (*payEnv, models.PaymentRefund) {
	t.Helper()
	e := newPayEnv(t)
	p := e.omiseAttempt(t)
	e.clk.Advance(e.order.ExpiresAt.Add(time.Second).Sub(e.clk.Now()))
	got, err := e.pay.Settle(t.Context(), e.paymentID(t, p.PublicID), GatewayResult{Succeeded: true})
	if err != nil || got != string(enums.PaymentStatusRefundRequired) {
		t.Fatalf("Settle = %q, %v; want refund_required", got, err)
	}
	return e, e.requireOneJob(t, e.paymentID(t, p.PublicID), "2600.00", nil, e.clk.Now())
}

func TestSettle_LateOmiseSuccessEnqueuesRefund(t *testing.T) {
	lateOmiseJob(t)
}

func TestSettle_TripCancelledOmiseEnqueuesRefund(t *testing.T) {
	e := newPayEnv(t)
	p := e.omiseAttempt(t)
	b := e.bookingRow(t, e.order.Bookings[1].PublicID)
	if err := repository.NewBookingRepository(e.db).MarkCancelled(t.Context(), b.ID, enums.CancellationReasonTripCancelled, nil, e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	got, err := e.pay.Settle(t.Context(), e.paymentID(t, p.PublicID), GatewayResult{Succeeded: true})
	if err != nil || got != string(enums.PaymentStatusRefunded) {
		t.Fatalf("Settle = %q, %v; want refunded", got, err)
	}
	e.requireOneJob(t, e.paymentID(t, p.PublicID), "2600.00", nil, e.clk.Now())
}

// Approving one booking of a paid Omise round trip queues that booking's
// refund, linked to its booking_refunds row; the job sends both IDs.
func TestApproveCancellation_OmiseEnqueuesBookingRefund(t *testing.T) {
	e, reqs := roundTripReviewEnv(t, retBooking)
	e.paidAsOmise(t)
	ret := e.retBooking()
	if _, err := e.rv.Approve(t.Context(), e.admin.ID, reqs[ret.PublicID]); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	brs := e.refundRows(t)
	if len(brs) != 1 || brs[0].ID == 0 {
		t.Fatalf("booking refunds = %+v", brs)
	}
	job := e.requireOneJob(t, brs[0].PaymentID, "1300.00", &brs[0].ID, e.clk.Now())

	f := &fakeRefunds{}
	if n, err := e.refundUC(f).RunDue(t.Context()); err != nil || n != 1 {
		t.Fatalf("RunDue = %d, %v", n, err)
	}
	if len(f.creates) != 1 {
		t.Fatalf("CreateRefund calls = %d", len(f.creates))
	}
	c := f.creates[0]
	if c.ChargeID != paidChargeID || c.Satang != 130000 || c.Meta[refundMetaKey] != job.PublicID ||
		c.Meta["booking_refund_id"] != strconv.FormatUint(uint64(brs[0].ID), 10) {
		t.Errorf("CreateRefund = %+v", c)
	}
}

func TestTripCancel_OmiseEnqueuesPerBooking(t *testing.T) {
	e := newPayEnv(t)
	e.payOrder(t)
	e.paidAsOmise(t)
	admin := e.admin(t, "Admin", "admin@example.com")
	if _, err := e.tripOps().CancelTrip(t.Context(), admin.ID, e.out.PublicID); err != nil {
		t.Fatalf("CancelTrip: %v", err)
	}
	brs := e.refundRows(t)
	if len(brs) != 1 {
		t.Fatalf("booking refunds = %+v", brs)
	}
	e.requireOneJob(t, brs[0].PaymentID, "1300.00", &brs[0].ID, e.clk.Now())
}

func TestAdminCancel_OmiseEnqueues(t *testing.T) {
	e := newPayEnv(t)
	e.confirmedFarOut(t)
	e.paidAsOmise(t)
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	if _, err := e.adminBookingUC().Cancel(t.Context(), admin.ID, e.bk1.PublicID, adminCancelNote); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	brs := e.refundRows(t)
	if len(brs) != 1 {
		t.Fatalf("booking refunds = %+v", brs)
	}
	e.requireOneJob(t, brs[0].PaymentID, "1300.00", &brs[0].ID, e.clk.Now())
}

// The simulator's refund paths queue nothing: its money never moved.
func TestSimulatorPayment_EnqueuesNoRefund(t *testing.T) {
	t.Run("late success", func(t *testing.T) {
		e := newPayEnv(t)
		p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
		e.clk.Advance(e.order.ExpiresAt.Add(payDelay).Sub(e.clk.Now()))
		e.callback(t, e.pay, successCallback(p), "refund_required")
		if n := e.count(t, "payment_refunds"); n != 0 {
			t.Errorf("refund jobs = %d, want 0", n)
		}
	})
	t.Run("trip cancelled before success", func(t *testing.T) {
		e := newPayEnv(t)
		p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
		b := e.bookingRow(t, e.order.Bookings[1].PublicID)
		if err := repository.NewBookingRepository(e.db).MarkCancelled(t.Context(), b.ID, enums.CancellationReasonTripCancelled, nil, e.clk.Now()); err != nil {
			t.Fatal(err)
		}
		e.callback(t, e.pay, successCallback(p), "refunded")
		if n := e.count(t, "payment_refunds"); n != 0 {
			t.Errorf("refund jobs = %d, want 0", n)
		}
	})
	t.Run("approved cancellation", func(t *testing.T) {
		e, reqs := roundTripReviewEnv(t, retBooking)
		if _, err := e.rv.Approve(t.Context(), e.admin.ID, reqs[e.retBooking().PublicID]); err != nil {
			t.Fatalf("Approve: %v", err)
		}
		if len(e.refundRows(t)) != 1 {
			t.Fatal("no booking refund")
		}
		if n := e.count(t, "payment_refunds"); n != 0 {
			t.Errorf("refund jobs = %d, want 0", n)
		}
	})
}

func TestRefundJob_Succeeds(t *testing.T) {
	e, job := lateOmiseJob(t)
	f := &fakeRefunds{create: func(fakeRefundCall) (string, error) { return "rfnd_test_ok", nil }}
	if n, err := e.refundUC(f).RunDue(t.Context()); err != nil || n != 1 {
		t.Fatalf("RunDue = %d, %v", n, err)
	}
	if len(f.lists) != 1 || f.lists[0] != "chrg_test_x" || len(f.creates) != 1 {
		t.Fatalf("lists %v creates %+v", f.lists, f.creates)
	}
	c := f.creates[0]
	if c.ChargeID != "chrg_test_x" || c.Satang != 260000 || c.Meta[refundMetaKey] != job.PublicID || len(c.Meta) != 1 {
		t.Errorf("CreateRefund = %+v", c)
	}
	r := e.refundJobs(t)[0]
	if r.Status != enums.RefundJobSucceeded || r.GatewayRefundID == nil || *r.GatewayRefundID != "rfnd_test_ok" ||
		r.Attempts != 1 || r.LeasedUntil != nil || r.LastError != nil {
		t.Errorf("job = %+v, want succeeded rfnd_test_ok", r)
	}
	// A succeeded job is never claimed again.
	e.clk.Advance(time.Hour)
	if n, err := e.refundUC(f).RunDue(t.Context()); err != nil || n != 0 || len(f.lists) != 1 {
		t.Errorf("second RunDue = %d, %v, lists %d", n, err, len(f.lists))
	}
}

// A job retried after a crash finds the refund it already made by its
// metadata and adopts it instead of refunding twice.
func TestRefundJob_AdoptsExistingGatewayRefund(t *testing.T) {
	e, job := lateOmiseJob(t)
	f := &fakeRefunds{list: func(string) ([]GatewayRefund, error) {
		return []GatewayRefund{
			{ID: "rfnd_test_other", Metadata: map[string]string{refundMetaKey: "01OTHERJOB0000000000000000"}},
			{ID: "rfnd_test_ours", Metadata: map[string]string{refundMetaKey: job.PublicID}},
		}, nil
	}}
	if n, err := e.refundUC(f).RunDue(t.Context()); err != nil || n != 1 {
		t.Fatalf("RunDue = %d, %v", n, err)
	}
	if len(f.creates) != 0 {
		t.Errorf("CreateRefund calls = %d, want 0", len(f.creates))
	}
	r := e.refundJobs(t)[0]
	if r.Status != enums.RefundJobSucceeded || r.GatewayRefundID == nil || *r.GatewayRefundID != "rfnd_test_ours" {
		t.Errorf("job = %+v, want succeeded rfnd_test_ours", r)
	}
}

func TestRefundJob_RetriesThenFails(t *testing.T) {
	e, _ := lateOmiseJob(t)
	calls := 0
	f := &fakeRefunds{create: func(fakeRefundCall) (string, error) {
		calls++
		return "", errors.New("fake gateway: 503 service_unavailable")
	}}
	uc := e.refundUC(f)
	waits := []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour, time.Hour, time.Hour, time.Hour, time.Hour, time.Hour}
	for i, wait := range waits {
		now := e.clk.Now()
		if n, err := uc.RunDue(t.Context()); err != nil || n != 0 {
			t.Fatalf("attempt %d: RunDue = %d, %v", i+1, n, err)
		}
		r := e.refundJobs(t)[0]
		if r.Status != enums.RefundJobPending || r.Attempts != i+1 || r.LeasedUntil != nil || !sameMicros(r.NextAt, now.Add(wait)) ||
			r.LastError == nil || *r.LastError != "fake gateway: 503 service_unavailable" {
			t.Fatalf("attempt %d: job = %+v, want pending, next_at +%s", i+1, r, wait)
		}
		// Not due yet: nothing is claimed.
		e.clk.Advance(wait - time.Second)
		if _, err := uc.RunDue(t.Context()); err != nil || calls != i+1 {
			t.Fatalf("attempt %d: claimed before due (calls %d)", i+1, calls)
		}
		e.clk.Advance(time.Second)
	}
	if _, err := uc.RunDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	r := e.refundJobs(t)[0]
	if r.Status != enums.RefundJobFailed || r.Attempts != RefundMaxAttempts || r.LastError == nil || r.LeasedUntil != nil {
		t.Fatalf("job = %+v, want failed after %d attempts", r, RefundMaxAttempts)
	}
	e.clk.Advance(24 * time.Hour)
	if _, err := uc.RunDue(t.Context()); err != nil || calls != RefundMaxAttempts {
		t.Errorf("failed job claimed again: calls = %d", calls)
	}
}

// A list error counts as a failed attempt too.
func TestRefundJob_ListErrorRetries(t *testing.T) {
	e, _ := lateOmiseJob(t)
	f := &fakeRefunds{list: func(string) ([]GatewayRefund, error) { return nil, errors.New("fake gateway: timeout") }}
	if _, err := e.refundUC(f).RunDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(f.creates) != 0 {
		t.Errorf("CreateRefund calls = %d, want 0", len(f.creates))
	}
	if r := e.refundJobs(t)[0]; r.Status != enums.RefundJobPending || r.Attempts != 1 || !sameMicros(r.NextAt, e.clk.Now().Add(time.Minute)) {
		t.Errorf("job = %+v, want pending, next_at +1m", r)
	}
}

// A worker whose lease ran out and was re-claimed by another cannot finish
// or reschedule the job.
func TestRefundJob_StaleLeaseCannotFinish(t *testing.T) {
	e, _ := lateOmiseJob(t)
	repo := repository.NewPaymentRefundRepository(e.db)
	first, err := repo.ClaimDue(t.Context(), e.clk.Now(), RefundLease, RefundBatch)
	if err != nil || len(first) != 1 {
		t.Fatalf("first claim = %d, %v", len(first), err)
	}
	if again, err := repo.ClaimDue(t.Context(), e.clk.Now(), RefundLease, RefundBatch); err != nil || len(again) != 0 {
		t.Fatalf("claim under lease = %d, %v; want 0", len(again), err)
	}
	e.clk.Advance(RefundLease)
	second, err := repo.ClaimDue(t.Context(), e.clk.Now(), RefundLease, RefundBatch)
	if err != nil || len(second) != 1 || second[0].ChargeID != "chrg_test_x" {
		t.Fatalf("second claim = %+v, %v", second, err)
	}
	old := *first[0].LeasedUntil
	if err := repo.MarkSucceeded(t.Context(), first[0].ID, old, "rfnd_test_stale", e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	if err := repo.Retry(t.Context(), first[0].ID, old, e.clk.Now().Add(time.Hour), first[0].Attempts, "stale", true); err != nil {
		t.Fatal(err)
	}
	r := e.refundJobs(t)[0]
	if r.Status != enums.RefundJobPending || r.GatewayRefundID != nil || r.LastError != nil || r.Attempts != 2 ||
		r.LeasedUntil == nil || !sameMicros(*r.LeasedUntil, *second[0].LeasedUntil) {
		t.Fatalf("job = %+v, want untouched under the second lease", r)
	}
	if err := repo.MarkSucceeded(t.Context(), second[0].ID, *second[0].LeasedUntil, "rfnd_test_live", e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	if r := e.refundJobs(t)[0]; r.Status != enums.RefundJobSucceeded || r.GatewayRefundID == nil || *r.GatewayRefundID != "rfnd_test_live" {
		t.Errorf("job = %+v, want succeeded by the live lease", r)
	}
}

// A charge that does not match the attempt is refunded for what Omise
// actually charged, not for the attempt's amount.
func TestSettle_AmountMismatchRefundsChargedAmount(t *testing.T) {
	e := newPayEnv(t)
	p := e.omiseAttempt(t)
	got, err := e.pay.Settle(t.Context(), e.paymentID(t, p.PublicID),
		GatewayResult{Succeeded: true, AmountMismatch: true, ChargeSatang: 259900, ChargeCurrency: "thb"})
	if err != nil || got != string(enums.PaymentStatusRefundRequired) {
		t.Fatalf("Settle = %q, %v; want refund_required", got, err)
	}
	e.requireOneJob(t, e.paymentID(t, p.PublicID), "2599.00", nil, e.clk.Now())
}

// Omise answers the currency in uppercase; it must still be refunded.
func TestSettle_AmountMismatchUppercaseTHBRefundsChargedAmount(t *testing.T) {
	e := newPayEnv(t)
	p := e.omiseAttempt(t)
	got, err := e.pay.Settle(t.Context(), e.paymentID(t, p.PublicID),
		GatewayResult{Succeeded: true, AmountMismatch: true, ChargeSatang: 259900, ChargeCurrency: "THB"})
	if err != nil || got != string(enums.PaymentStatusRefundRequired) {
		t.Fatalf("Settle = %q, %v; want refund_required", got, err)
	}
	e.requireOneJob(t, e.paymentID(t, p.PublicID), "2599.00", nil, e.clk.Now())
}

// A charge in another currency is left for a manual refund.
func TestSettle_AmountMismatchOtherCurrencyNotQueued(t *testing.T) {
	e := newPayEnv(t)
	p := e.omiseAttempt(t)
	got, err := e.pay.Settle(t.Context(), e.paymentID(t, p.PublicID),
		GatewayResult{Succeeded: true, AmountMismatch: true, ChargeSatang: 260000, ChargeCurrency: "usd"})
	if err != nil || got != string(enums.PaymentStatusRefundRequired) {
		t.Fatalf("Settle = %q, %v; want refund_required", got, err)
	}
	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusRefundRequired {
		t.Errorf("payment = %s, want refund_required", pr.Status)
	}
	if n := e.count(t, "payment_refunds"); n != 0 {
		t.Errorf("refund jobs = %d, want 0", n)
	}
}

// The last attempt's create times out although Omise made the refund: one
// more list before failing finds it, so the job does not end failed (and get
// refunded again by hand).
func TestRefundJob_LastAttemptAdoptsRefundMadeDespiteError(t *testing.T) {
	e, job := lateOmiseJob(t)
	mustExecUC(t, e.db, "UPDATE payment_refunds SET attempts = ? WHERE id = ?", RefundMaxAttempts-1, job.ID)
	made := false
	f := &fakeRefunds{
		list: func(string) ([]GatewayRefund, error) {
			if !made {
				return nil, nil
			}
			return []GatewayRefund{{ID: "rfnd_test_late", Metadata: map[string]string{refundMetaKey: job.PublicID}}}, nil
		},
		create: func(fakeRefundCall) (string, error) {
			made = true
			return "", errors.New("fake gateway: timeout")
		},
	}
	if n, err := e.refundUC(f).RunDue(t.Context()); err != nil || n != 1 {
		t.Fatalf("RunDue = %d, %v; want the made refund adopted", n, err)
	}
	r := e.refundJobs(t)[0]
	if r.Status != enums.RefundJobSucceeded || r.GatewayRefundID == nil || *r.GatewayRefundID != "rfnd_test_late" {
		t.Errorf("job = %+v, want succeeded rfnd_test_late", r)
	}
	if len(f.lists) != 2 || len(f.creates) != 1 {
		t.Errorf("lists %d creates %d, want 2 / 1", len(f.lists), len(f.creates))
	}
}

// An earlier attempt does not list again: it retries on schedule.
func TestRefundJob_EarlierAttemptDoesNotRelist(t *testing.T) {
	e, _ := lateOmiseJob(t)
	f := &fakeRefunds{create: func(fakeRefundCall) (string, error) { return "", errors.New("fake gateway: timeout") }}
	if _, err := e.refundUC(f).RunDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(f.lists) != 1 {
		t.Errorf("lists = %d, want 1", len(f.lists))
	}
}
