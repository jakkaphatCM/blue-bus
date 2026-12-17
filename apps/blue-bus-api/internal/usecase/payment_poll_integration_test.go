//go:build integration

package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// startOmise creates an Omise attempt answered by f.create and puts its
// created_at on the test clock (the column defaults to the database's now()).
func (e *payEnv) startOmise(t *testing.T, key string) *PaymentView {
	t.Helper()
	v, created, err := e.pay.CreatePayment(t.Context(), e.omiseIn(key))
	if err != nil || !created {
		t.Fatalf("CreatePayment: created=%v err=%v", created, err)
	}
	mustExecUC(t, e.db, "UPDATE payments SET created_at = ? WHERE public_id = ?", e.clk.Now(), v.PublicID)
	return v
}

func (e *payEnv) poll(t *testing.T, want int) {
	t.Helper()
	n, err := e.pay.PollOmise(t.Context())
	if err != nil || n != want {
		t.Fatalf("PollOmise = %d, %v; want %d settled", n, err, want)
	}
}

func pending3DS() func(ChargeRequest) (ChargeInfo, string, string, error) {
	return chargeAnswer(ChargeInfo{Status: "pending", Currency: "thb", Amount: 260000}, "chrg_test_3ds", omiseURI)
}

func retrieveAnswer(info ChargeInfo) func(string) (ChargeInfo, error) {
	return func(string) (ChargeInfo, error) { return info, nil }
}

func requireNoCallInTx(t *testing.T, f *fakeCharges) {
	t.Helper()
	for i, in := range f.callsInTx() {
		if in {
			t.Errorf("gateway call %d made inside a transaction", i)
		}
	}
}

func requireRescheduled(t *testing.T, row models.Payment, want time.Time) {
	t.Helper()
	if row.Status != enums.PaymentStatusPending || row.CallbackDeliveredAt != nil || !row.CallbackNextAt.Equal(want) {
		t.Errorf("row status %s delivered %v next %s, want pending, undelivered, next %s",
			row.Status, row.CallbackDeliveredAt, row.CallbackNextAt, want)
	}
}

func TestPollOmise_SuccessConfirms(t *testing.T) {
	f := &fakeCharges{create: pending3DS(), retrieve: retrieveAnswer(ChargeInfo{Status: "successful", Currency: "thb", Amount: 260000})}
	e := newOmisePayEnv(t, f)
	v := e.startOmise(t, "key-poll-ok01")

	e.clk.Advance(OmisePollFast)
	e.poll(t, 1)
	requireOrderConfirmed(t, e.holdEnv, e.order, v, e.clk.Now())
	if row := e.paymentRow(t, v.PublicID); row.CallbackDeliveredAt == nil {
		t.Error("callback_delivered_at not set")
	}
	if got := f.retrieveCalls(); !slices.Equal(got, []string{"chrg_test_3ds"}) {
		t.Errorf("retrieves = %v", got)
	}
	requireNoCallInTx(t, f)

	// A settled attempt is never claimed again.
	e.clk.Advance(time.Hour)
	e.poll(t, 0)
	if n := len(f.retrieveCalls()); n != 1 {
		t.Errorf("retrieves = %d after settle, want 1", n)
	}
}

func TestPollOmise_StillPendingReschedules(t *testing.T) {
	f := &fakeCharges{create: pending3DS(), retrieve: retrieveAnswer(ChargeInfo{Status: "pending", Currency: "thb", Amount: 260000})}
	e := newOmisePayEnv(t, f)
	v := e.startOmise(t, "key-poll-pend")

	e.clk.Advance(OmisePollFast)
	e.poll(t, 0)
	requireRescheduled(t, e.paymentRow(t, v.PublicID), e.clk.Now().Add(OmisePollFast))

	e.clk.Advance(16*time.Minute - OmisePollFast)
	e.poll(t, 0)
	requireRescheduled(t, e.paymentRow(t, v.PublicID), e.clk.Now().Add(OmisePollSlow))
}

func TestPollOmise_ExpiredChargeFails(t *testing.T) {
	f := &fakeCharges{create: pending3DS(), retrieve: retrieveAnswer(ChargeInfo{Status: "expired", Currency: "thb", Amount: 260000})}
	e := newOmisePayEnv(t, f)
	v := e.startOmise(t, "key-poll-exp1")

	e.clk.Advance(OmisePollFast)
	e.poll(t, 1)
	row := e.paymentRow(t, v.PublicID)
	if row.Status != enums.PaymentStatusFailed || row.FailureReason == nil || *row.FailureReason != enums.FailurePaymentCancelled ||
		row.CallbackDeliveredAt == nil {
		t.Errorf("row status %s reason %v delivered %v, want failed payment_cancelled, delivered", row.Status, row.FailureReason, row.CallbackDeliveredAt)
	}
}

func TestPollOmise_ChargelessAdoptsFoundCharge(t *testing.T) {
	f := &fakeCharges{
		create: chargeError(&fakeAPIError{status: 503}),
		find: func(string) (*ChargeInfo, string, error) {
			return &ChargeInfo{Status: "pending", Currency: "thb", Amount: 260000}, "chrg_test_found", nil
		},
		retrieve: retrieveAnswer(ChargeInfo{Status: "successful", Currency: "thb", Amount: 260000}),
	}
	e := newOmisePayEnv(t, f)
	v := e.startOmise(t, "key-poll-find")

	e.poll(t, 1)
	row := e.paymentRow(t, v.PublicID)
	if row.GatewayChargeID == nil || *row.GatewayChargeID != "chrg_test_found" {
		t.Errorf("charge id = %v, want chrg_test_found", row.GatewayChargeID)
	}
	requireOrderConfirmed(t, e.holdEnv, e.order, v, e.clk.Now())
	if got := f.findCalls(); !slices.Equal(got, []string{v.PublicID}) {
		t.Errorf("finds = %v, want [%s]", got, v.PublicID)
	}
	if got := f.retrieveCalls(); !slices.Equal(got, []string{"chrg_test_found"}) {
		t.Errorf("retrieves = %v", got)
	}
	requireNoCallInTx(t, f)
}

func TestPollOmise_ChargelessFailsAfterTwoMinutes(t *testing.T) {
	t.Run("before", func(t *testing.T) {
		f := &fakeCharges{create: chargeError(&fakeAPIError{status: 503})}
		e := newOmisePayEnv(t, f)
		v := e.startOmise(t, "key-poll-none")
		e.clk.Advance(OmiseChargelessGiveUp - time.Second)
		e.poll(t, 0)
		row := e.paymentRow(t, v.PublicID)
		requireRescheduled(t, row, e.clk.Now().Add(OmisePollFast))
		if row.GatewayChargeID != nil {
			t.Errorf("charge id = %v, want none", *row.GatewayChargeID)
		}
	})
	t.Run("after", func(t *testing.T) {
		f := &fakeCharges{create: chargeError(&fakeAPIError{status: 503})}
		e := newOmisePayEnv(t, f)
		v := e.startOmise(t, "key-poll-none")
		e.clk.Advance(OmiseChargelessGiveUp + time.Second)
		e.poll(t, 1)
		row := e.paymentRow(t, v.PublicID)
		if row.Status != enums.PaymentStatusFailed || row.FailureReason == nil || *row.FailureReason != enums.FailureBankUnavailable ||
			row.GatewayFailureCode != nil || row.CallbackDeliveredAt == nil {
			t.Errorf("row status %s reason %v code %v delivered %v, want failed bank_unavailable, no code, delivered",
				row.Status, row.FailureReason, row.GatewayFailureCode, row.CallbackDeliveredAt)
		}
		if n := len(f.findCalls()); n != 1 {
			t.Errorf("finds = %d, want 1", n)
		}
	})
}

// A search that fails says nothing about whether a charge exists: the attempt
// waits, even past the two-minute give-up.
func TestPollOmise_FindErrorAtGiveUpReschedules(t *testing.T) {
	f := &fakeCharges{
		create: chargeError(&fakeAPIError{status: 503}),
		find:   func(string) (*ChargeInfo, string, error) { return nil, "", errors.New("dial tcp: i/o timeout") },
	}
	e := newOmisePayEnv(t, f)
	v := e.startOmise(t, "key-poll-ferr")
	e.clk.Advance(OmiseChargelessGiveUp + time.Second)
	e.poll(t, 0)
	requireRescheduled(t, e.paymentRow(t, v.PublicID), e.clk.Now().Add(OmisePollFast))
}

// A retrieve error keeps the attempt pending on the same cadence.
func TestPollOmise_RetrieveErrorReschedules(t *testing.T) {
	f := &fakeCharges{create: pending3DS(), retrieve: func(string) (ChargeInfo, error) { return ChargeInfo{}, &fakeAPIError{status: 500} }}
	e := newOmisePayEnv(t, f)
	v := e.startOmise(t, "key-poll-rerr")
	e.clk.Advance(OmisePollFast)
	e.poll(t, 0)
	requireRescheduled(t, e.paymentRow(t, v.PublicID), e.clk.Now().Add(OmisePollFast))
}

// Omise configured without a charge client is an error, not a panic, and
// claims nothing.
func TestPollOmise_NoGatewayClient(t *testing.T) {
	f := &fakeCharges{create: pending3DS()}
	e := newOmisePayEnv(t, f)
	v := e.startOmise(t, "key-poll-nil1")
	e.clk.Advance(OmisePollFast)
	before := e.paymentRow(t, v.PublicID)
	uc := newOmisePaymentUC(e.holdEnv, e.clk.Now, nil)
	if n, err := uc.PollOmise(t.Context()); err == nil || n != 0 {
		t.Fatalf("PollOmise = %d, %v; want an error", n, err)
	}
	if after := e.paymentRow(t, v.PublicID); after.CallbackAttempts != before.CallbackAttempts {
		t.Errorf("attempts %d -> %d, want unclaimed", before.CallbackAttempts, after.CallbackAttempts)
	}
}

// The create request stores its charge and 3-D Secure URI after the poll
// claimed the row chargeless: the poll's adopt must not erase the URI, and
// it handles the stored charge.
func TestPollOmise_AdoptKeepsStoredAuthorizeURI(t *testing.T) {
	f := &fakeCharges{create: chargeError(&fakeAPIError{status: 503})}
	e := newOmisePayEnv(t, f)
	v := e.startOmise(t, "key-poll-race")
	f.find = func(string) (*ChargeInfo, string, error) {
		mustExecUC(t, e.db, "UPDATE payments SET gateway_charge_id = ?, authorize_uri = ? WHERE public_id = ?",
			"chrg_test_3ds", omiseURI, v.PublicID)
		return &ChargeInfo{Status: "pending", Currency: "thb", Amount: 260000}, "chrg_test_3ds", nil
	}
	f.retrieve = retrieveAnswer(ChargeInfo{Status: "pending", Currency: "thb", Amount: 260000})

	e.poll(t, 0)
	row := e.paymentRow(t, v.PublicID)
	if row.AuthorizeURI == nil || *row.AuthorizeURI != omiseURI || row.GatewayChargeID == nil || *row.GatewayChargeID != "chrg_test_3ds" {
		t.Errorf("row charge %v uri %v, want the stored charge and URI kept", row.GatewayChargeID, row.AuthorizeURI)
	}
	if got := f.retrieveCalls(); !slices.Equal(got, []string{"chrg_test_3ds"}) {
		t.Errorf("retrieves = %v, want the stored charge checked", got)
	}
	requireRescheduled(t, row, e.clk.Now().Add(OmisePollFast))
}

// A poll claim leases its row for OmisePollLease while the row is handled.
func TestPollOmise_ClaimUsesPollLease(t *testing.T) {
	f := &fakeCharges{create: chargeError(&fakeAPIError{status: 503})}
	e := newOmisePayEnv(t, f)
	v := e.startOmise(t, "key-poll-lease")
	var leased time.Time
	f.find = func(string) (*ChargeInfo, string, error) {
		leased = e.paymentRow(t, v.PublicID).CallbackNextAt
		return nil, "", nil
	}
	e.poll(t, 0)
	if want := e.clk.Now().Add(OmisePollLease); !leased.Equal(want) {
		t.Errorf("leased until %s, want %s", leased, want)
	}
}

// requireFailedWithRefund checks an attempt that failed bank_unavailable at
// the give-up and whose charge later turned out successful: it stays
// failed, keeps the charge, the order stays unpaid, and exactly one
// whole-attempt refund of the charged amount is queued.
func (e *payEnv) requireFailedWithRefund(t *testing.T, publicID, chargeID string) {
	t.Helper()
	row := e.paymentRow(t, publicID)
	if row.Status != enums.PaymentStatusFailed || row.FailureReason == nil || *row.FailureReason != enums.FailureBankUnavailable {
		t.Errorf("row status %s reason %v, want failed bank_unavailable", row.Status, row.FailureReason)
	}
	if row.GatewayChargeID == nil || *row.GatewayChargeID != chargeID {
		t.Errorf("charge id = %v, want %s", row.GatewayChargeID, chargeID)
	}
	if or := e.orderRow(t, e.order.PublicID); or.Status != enums.OrderStatusPendingPayment {
		t.Errorf("order status = %s, want pending_payment", or.Status)
	}
	e.requireOneJob(t, row.ID, "2600.00", nil, e.clk.Now())

	// The same success again queues nothing more and keeps the status.
	got, err := e.pay.Settle(t.Context(), row.ID, GatewayResult{Succeeded: true, ChargeSatang: 260000, ChargeCurrency: "THB"})
	if err != nil || got != string(enums.PaymentStatusFailed) {
		t.Fatalf("second Settle = %q, %v; want failed", got, err)
	}
	if n := len(e.refundJobs(t)); n != 1 {
		t.Errorf("refund jobs = %d after a repeat, want 1", n)
	}
}

// The poller gives up on a chargeless attempt while the create call is still
// out; the create then answers a successful charge. The money goes back.
func TestCreatePayment_Omise_ChargeAfterGiveUpRefunded(t *testing.T) {
	f := &fakeCharges{}
	e := newOmisePayEnv(t, f)
	f.createCtx = func(_ context.Context, req ChargeRequest) (ChargeInfo, string, string, error) {
		mustExecUC(t, e.db, "UPDATE payments SET created_at = ? WHERE public_id = ?", e.clk.Now(), req.PaymentPublicID)
		e.clk.Advance(OmiseChargelessGiveUp + time.Second)
		e.poll(t, 1) // search finds nothing: failed bank_unavailable
		return ChargeInfo{Status: "successful", Currency: "THB", Amount: 260000}, "chrg_test_late", "", nil
	}
	v, created, err := e.pay.CreatePayment(t.Context(), e.omiseIn("key-omise-late"))
	if err != nil || !created {
		t.Fatalf("CreatePayment: created=%v err=%v", created, err)
	}
	if v.Status != enums.PaymentStatusFailed {
		t.Errorf("view status = %s, want failed", v.Status)
	}
	e.requireFailedWithRefund(t, v.PublicID, "chrg_test_late")
	requireNoCallInTx(t, f)
}

// One poll is still searching when its lease runs out; another poll claims
// the row and gives up. The first poll then finds the charge, adopts it and
// sees it successful. The money goes back.
func TestPollOmise_ChargeFoundAfterGiveUpRefunded(t *testing.T) {
	f := &fakeCharges{create: chargeError(&fakeAPIError{status: 503})}
	e := newOmisePayEnv(t, f)
	v := e.startOmise(t, "key-poll-late")
	other := newOmisePaymentUC(e.holdEnv, e.clk.Now, &fakeCharges{})
	f.find = func(string) (*ChargeInfo, string, error) {
		e.clk.Advance(OmisePollLease + time.Second)
		if n, err := other.PollOmise(t.Context()); err != nil || n != 1 {
			t.Fatalf("other PollOmise = %d, %v; want the give-up", n, err)
		}
		return &ChargeInfo{Status: "successful", Currency: "THB", Amount: 260000}, "chrg_test_found", nil
	}
	f.retrieve = retrieveAnswer(ChargeInfo{Status: "successful", Currency: "THB", Amount: 260000})

	e.poll(t, 1)
	e.requireFailedWithRefund(t, v.PublicID, "chrg_test_found")
	requireNoCallInTx(t, f)
}
