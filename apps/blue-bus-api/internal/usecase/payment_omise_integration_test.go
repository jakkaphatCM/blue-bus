//go:build integration

package usecase

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/omise"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

const (
	omiseClientURL = "http://client.test"
	omiseTestToken = "tokn_test_5xyz"
	omiseURI       = "https://pay.omise.test/3ds/chrg_test_3ds"
)

// newOmisePayEnv is newPayEnv (a 2600.00 round-trip order) paid through
// the omise gateway answered by f.
func newOmisePayEnv(t *testing.T, f *fakeCharges) *payEnv {
	t.Helper()
	e := newPayEnv(t)
	e.pay = newOmisePaymentUC(e.holdEnv, e.clk.Now, f)
	return e
}

// newOmisePaymentUC builds an omise PaymentUsecase whose transactions are
// counted, so f can tell whether a gateway call was made inside one. A nil
// f leaves Charges unset.
func newOmisePaymentUC(e *holdEnv, clk func() time.Time, f *fakeCharges) PaymentUsecase {
	open := &atomic.Int32{}
	d := PaymentDeps{
		Tx: countingTx{TxRunner: e.db, open: open}, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
		Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
		Orders:   repository.NewOrderRepository(e.db),
		Bookings: repository.NewBookingRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
		Tickets: repository.NewTicketRepository(e.db), PaymentRefunds: repository.NewPaymentRefundRepository(e.db),
		Clock: clk, CallbackDelay: payDelay,
		Gateway: enums.PaymentGatewayOmise, ClientURL: omiseClientURL, Log: zap.NewNop(),
	}
	if f != nil {
		f.openTx = open
		d.Charges = f
	}
	return NewPaymentUsecase(d)
}

func (e *payEnv) omiseIn(key string) CreatePaymentInput {
	return CreatePaymentInput{UserID: e.user.ID, OrderPublicID: e.order.PublicID, IdempotencyKey: key, CardToken: omiseTestToken}
}

func chargeAnswer(info ChargeInfo, id, uri string) func(ChargeRequest) (ChargeInfo, string, string, error) {
	return func(ChargeRequest) (ChargeInfo, string, string, error) { return info, id, uri, nil }
}

func chargeError(err error) func(ChargeRequest) (ChargeInfo, string, string, error) {
	return func(ChargeRequest) (ChargeInfo, string, string, error) { return ChargeInfo{}, "", "", err }
}

func TestCreatePayment_Omise_ImmediateSuccessConfirms(t *testing.T) {
	f := &fakeCharges{create: chargeAnswer(ChargeInfo{Status: "successful", Currency: "thb", Amount: 260000}, "chrg_test_ok", "")}
	e := newOmisePayEnv(t, f)
	v, created, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-ok1"))
	if err != nil || !created {
		t.Fatalf("CreatePayment: created=%v err=%v", created, err)
	}
	if v.Status != enums.PaymentStatusSucceeded || v.AuthorizeURI != nil || v.ResolvedAt == nil {
		t.Errorf("view = %+v, want succeeded without authorizeUri", v)
	}
	requireOrderConfirmed(t, e.holdEnv, e.order, v, e.clk.Now())

	row := e.paymentRow(t, v.PublicID)
	if row.Gateway != enums.PaymentGatewayOmise || row.Outcome != nil || row.GatewayChargeID == nil || *row.GatewayChargeID != "chrg_test_ok" {
		t.Errorf("row gateway %s outcome %v charge %v", row.Gateway, row.Outcome, row.GatewayChargeID)
	}
	calls := f.createCalls()
	if len(calls) != 1 {
		t.Fatalf("CreateCharge calls = %d, want 1", len(calls))
	}
	c := calls[0]
	if c.AmountSatang != 260000 || c.Token != omiseTestToken || c.ReturnURI != omiseClientURL+"/orders/"+e.order.PublicID ||
		c.PaymentPublicID != v.PublicID || c.OrderPublicID != e.order.PublicID {
		t.Errorf("charge request = %+v", c)
	}
}

// A charge whose amount differs from the order's total is not accepted.
func TestCreatePayment_Omise_AmountMismatchRefundRequired(t *testing.T) {
	f := &fakeCharges{create: chargeAnswer(ChargeInfo{Status: "successful", Currency: "thb", Amount: 100}, "chrg_test_odd", "")}
	e := newOmisePayEnv(t, f)
	v, _, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-odd"))
	if err != nil || v.Status != enums.PaymentStatusRefundRequired {
		t.Fatalf("view = %+v err = %v, want refund_required", v, err)
	}
	if or := e.orderRow(t, e.order.PublicID); or.Status != enums.OrderStatusPendingPayment {
		t.Errorf("order status = %s, want pending_payment", or.Status)
	}
}

func TestCreatePayment_Omise_3DSPendingReturnsAuthorizeURI(t *testing.T) {
	f := &fakeCharges{create: chargeAnswer(ChargeInfo{Status: "pending", Currency: "thb", Amount: 260000}, "chrg_test_3ds", omiseURI)}
	e := newOmisePayEnv(t, f)
	v, created, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-3ds"))
	if err != nil || !created {
		t.Fatalf("CreatePayment: created=%v err=%v", created, err)
	}
	if v.Status != enums.PaymentStatusPending || v.AuthorizeURI == nil || *v.AuthorizeURI != omiseURI {
		t.Fatalf("view = %+v, want pending with authorizeUri", v)
	}
	row := e.paymentRow(t, v.PublicID)
	if row.GatewayChargeID == nil || *row.GatewayChargeID != "chrg_test_3ds" || row.AuthorizeURI == nil || *row.AuthorizeURI != omiseURI {
		t.Errorf("row charge %v uri %v", row.GatewayChargeID, row.AuthorizeURI)
	}
	if want := e.clk.Now().Add(OmisePollFast); !row.CallbackNextAt.Equal(want) {
		t.Errorf("callback_next_at = %s, want %s", row.CallbackNextAt, want)
	}
	if bk := e.bookingRow(t, e.bk1.PublicID); bk.Status != enums.BookingStatusPendingPayment {
		t.Errorf("booking status = %s, want pending_payment", bk.Status)
	}

	// A replay answers the stored attempt, authorize URI included, with no new charge.
	again, created, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-3ds"))
	if err != nil || created || again.PublicID != v.PublicID || again.AuthorizeURI == nil || *again.AuthorizeURI != omiseURI {
		t.Fatalf("replay: created=%v err=%v view=%+v", created, err, again)
	}
	if n := len(f.createCalls()); n != 1 {
		t.Errorf("CreateCharge calls = %d, want 1", n)
	}
}

func TestCreatePayment_Omise_DefinitiveErrorFails(t *testing.T) {
	f := &fakeCharges{create: chargeError(&fakeAPIError{status: 400, code: "used_token"})}
	e := newOmisePayEnv(t, f)
	v, created, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-used"))
	if err != nil || !created {
		t.Fatalf("CreatePayment: created=%v err=%v", created, err)
	}
	if v.Status != enums.PaymentStatusFailed || v.FailureReason == nil || *v.FailureReason != enums.FailureCardDeclined {
		t.Fatalf("view = %+v, want failed card_declined", v)
	}
	row := e.paymentRow(t, v.PublicID)
	if row.GatewayFailureCode == nil || *row.GatewayFailureCode != "used_token" || row.GatewayChargeID != nil || row.ResolvedAt == nil {
		t.Errorf("row code %v charge %v resolved %v", row.GatewayFailureCode, row.GatewayChargeID, row.ResolvedAt)
	}

	// The customer may try again with a new token.
	f.create = nil
	second, created, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-again"))
	if err != nil || !created || second.PublicID == v.PublicID || second.Status != enums.PaymentStatusSucceeded {
		t.Fatalf("second: created=%v err=%v view=%+v", created, err, second)
	}
}

func TestCreatePayment_Omise_AmbiguousErrorStaysPending(t *testing.T) {
	for name, err := range map[string]error{
		"503":     &fakeAPIError{status: 503, code: "service_unavailable"},
		"429":     &fakeAPIError{status: 429, code: "too_many_requests"},
		"network": errors.New("dial tcp: i/o timeout"),
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeCharges{create: chargeError(err)}
			e := newOmisePayEnv(t, f)
			v, created, gotErr := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-503"))
			if gotErr != nil || !created {
				t.Fatalf("CreatePayment: created=%v err=%v", created, gotErr)
			}
			if v.Status != enums.PaymentStatusPending || v.AuthorizeURI != nil {
				t.Fatalf("view = %+v, want pending", v)
			}
			row := e.paymentRow(t, v.PublicID)
			now := e.clk.Now()
			if row.GatewayChargeID != nil || row.Status != enums.PaymentStatusPending ||
				!row.CallbackNextAt.Equal(now) || !row.CallbackDueAt.Equal(now) {
				t.Errorf("row charge %v status %s next %s due %s, want pending, no charge, due now", row.GatewayChargeID, row.Status, row.CallbackNextAt, row.CallbackDueAt)
			}
		})
	}
}

func TestCreatePayment_Omise_ReplayMakesOneCharge(t *testing.T) {
	f := &fakeCharges{create: chargeAnswer(ChargeInfo{Status: "pending", Currency: "thb", Amount: 260000}, "chrg_test_3ds", omiseURI)}
	e := newOmisePayEnv(t, f)
	const n = 5
	ids := make([]string, n)
	errs := make([]error, n)
	var createdN atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, c, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-rep"))
			errs[i] = err
			if v != nil {
				ids[i] = v.PublicID
			}
			if c {
				createdN.Add(1)
			}
		}()
	}
	wg.Wait()
	for i := range errs {
		if errs[i] != nil || ids[i] != ids[0] {
			t.Fatalf("call %d: id %s err %v, want %s", i, ids[i], errs[i], ids[0])
		}
	}
	if _, c, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-rep")); err != nil || c {
		t.Fatalf("sequential replay: created=%v err=%v", c, err)
	}
	if createdN.Load() != 1 || len(f.createCalls()) != 1 || len(e.paymentRows(t)) != 1 {
		t.Errorf("created %d, charges %d, rows %d, want 1 / 1 / 1", createdN.Load(), len(f.createCalls()), len(e.paymentRows(t)))
	}
}

func TestCreatePayment_Omise_NoCallInsideTx(t *testing.T) {
	// The counter itself sees an open transaction.
	open := &atomic.Int32{}
	ct := countingTx{TxRunner: newHoldEnv(t).db, open: open}
	_ = ct.InTx(t.Context(), func(context.Context) error {
		if open.Load() != 1 {
			t.Fatalf("open = %d inside InTx, want 1", open.Load())
		}
		return nil
	})

	for name, create := range map[string]func(ChargeRequest) (ChargeInfo, string, string, error){
		"success":    chargeAnswer(ChargeInfo{Status: "successful", Currency: "thb", Amount: 260000}, "chrg_test_ok", ""),
		"3ds":        chargeAnswer(ChargeInfo{Status: "pending", Currency: "thb", Amount: 260000}, "chrg_test_3ds", omiseURI),
		"definitive": chargeError(&fakeAPIError{status: 402, code: "failed_fraud_check"}),
		"ambiguous":  chargeError(&fakeAPIError{status: 500}),
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeCharges{create: create}
			e := newOmisePayEnv(t, f)
			if _, _, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-notx")); err != nil {
				t.Fatal(err)
			}
			calls := f.callsInTx()
			if len(calls) == 0 {
				t.Fatal("no gateway call recorded")
			}
			for i, in := range calls {
				if in {
					t.Errorf("gateway call %d made inside a transaction", i)
				}
			}
		})
	}
}

// Omise configured without a charge client is an internal error, not a panic.
func TestCreatePayment_Omise_NoGatewayClient(t *testing.T) {
	e := newPayEnv(t)
	e.pay = newOmisePaymentUC(e.holdEnv, e.clk.Now, nil)
	_, _, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-nil"))
	if ae := asAppError(t, err); ae.Status != 500 {
		t.Fatalf("err = %v, want 500", err)
	}
	if n := len(e.paymentRows(t)); n != 0 {
		t.Errorf("payments = %d, want 0", n)
	}
}

// A charge call that does not answer within the bound is ambiguous: the
// attempt stays pending without a charge, for the poller, and the request
// answers within the bound (inside the server's write window).
func TestCreatePayment_Omise_SlowChargeBoundedAndAmbiguous(t *testing.T) {
	f := &fakeCharges{createCtx: func(ctx context.Context, _ ChargeRequest) (ChargeInfo, string, string, error) {
		select {
		case <-ctx.Done():
			return ChargeInfo{}, "", "", ctx.Err()
		case <-time.After(5 * time.Second):
			return ChargeInfo{Status: "successful", Currency: "thb", Amount: 260000}, "chrg_test_slow", "", nil
		}
	}}
	e := newOmisePayEnv(t, f)
	e.pay.(*paymentUsecase).createChargeTimeout = 100 * time.Millisecond

	start := time.Now()
	v, created, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-slow"))
	if err != nil || !created {
		t.Fatalf("CreatePayment: created=%v err=%v", created, err)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("CreatePayment took %s, want it bounded by the charge timeout", took)
	}
	if v.Status != enums.PaymentStatusPending || v.AuthorizeURI != nil {
		t.Fatalf("view = %+v, want pending", v)
	}
	if row := e.paymentRow(t, v.PublicID); row.GatewayChargeID != nil || row.Status != enums.PaymentStatusPending {
		t.Errorf("row charge %v status %s, want pending without a charge", row.GatewayChargeID, row.Status)
	}
}

// Omise refusing our key (401/403) is not the customer's card: the attempt
// fails bank_unavailable (nothing was charged) with the code kept, and it is
// logged at error naming the status, never the key.
func TestCreatePayment_Omise_RejectedKeyFailsBankUnavailable(t *testing.T) {
	for _, st := range []int{401, 403} {
		t.Run(strconv.Itoa(st), func(t *testing.T) {
			f := &fakeCharges{create: chargeError(&omise.APIError{Status: st, Code: "authentication_failure"})}
			e := newOmisePayEnv(t, f)
			core, logs := observer.New(zap.ErrorLevel)
			e.pay.(*paymentUsecase).log = zap.New(core)
			v, created, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-auth"))
			if err != nil || !created {
				t.Fatalf("CreatePayment: created=%v err=%v", created, err)
			}
			if v.Status != enums.PaymentStatusFailed || v.FailureReason == nil || *v.FailureReason != enums.FailureBankUnavailable {
				t.Fatalf("view = %+v, want failed bank_unavailable", v)
			}
			row := e.paymentRow(t, v.PublicID)
			if row.GatewayFailureCode == nil || *row.GatewayFailureCode != "authentication_failure" {
				t.Errorf("code = %v, want authentication_failure", row.GatewayFailureCode)
			}
			entries := logs.All()
			if len(entries) != 1 || entries[0].ContextMap()["status"] != int64(st) {
				t.Fatalf("error logs = %+v, want one naming status %d", entries, st)
			}
		})
	}
}

// Omise may answer an authorize_uri on a charge that is already final; it is
// stored only while the charge waits for 3-D Secure.
func TestCreatePayment_Omise_FinalChargeStoresNoAuthorizeURI(t *testing.T) {
	code := "insufficient_fund"
	for name, info := range map[string]ChargeInfo{
		"successful": {Status: "successful", Currency: "THB", Amount: 260000},
		"failed":     {Status: "failed", Currency: "THB", Amount: 260000, FailureCode: &code},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeCharges{create: chargeAnswer(info, "chrg_test_final", omiseURI)}
			e := newOmisePayEnv(t, f)
			v, _, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-fin"))
			if err != nil || v.AuthorizeURI != nil {
				t.Fatalf("view = %+v err = %v, want no authorizeUri", v, err)
			}
			if row := e.paymentRow(t, v.PublicID); row.AuthorizeURI != nil || row.GatewayChargeID == nil {
				t.Errorf("row uri %v charge %v, want NULL uri with the charge", row.AuthorizeURI, row.GatewayChargeID)
			}
		})
	}
}
