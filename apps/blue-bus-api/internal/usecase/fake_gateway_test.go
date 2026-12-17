//go:build integration

package usecase

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
)

// fakeAPIError is a gateway answer with an HTTP status and an error code.
type fakeAPIError struct {
	status int
	code   string
}

func (e *fakeAPIError) Error() string { return fmt.Sprintf("fake gateway: %d %s", e.status, e.code) }

// fakeCharges is a scripted ChargeGateway. It records every CreateCharge
// request and whether a transaction was open (per openTx) at each call.
type fakeCharges struct {
	mu      sync.Mutex
	openTx  *atomic.Int32
	creates []ChargeRequest
	inTx    []bool
	// retrieves and finds are the charge IDs and payment public IDs asked for.
	retrieves []string
	finds     []string

	// create answers CreateCharge; nil answers a successful charge for the
	// requested amount.
	create func(ChargeRequest) (ChargeInfo, string, string, error)
	// createCtx, when set, answers CreateCharge in place of create and sees
	// the call's context (to test the call's time bound).
	createCtx func(context.Context, ChargeRequest) (ChargeInfo, string, string, error)
	retrieve  func(chargeID string) (ChargeInfo, error)
	find      func(paymentPublicID string) (*ChargeInfo, string, error)
}

func (f *fakeCharges) record(req *ChargeRequest) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if req != nil {
		f.creates = append(f.creates, *req)
	}
	f.inTx = append(f.inTx, f.openTx != nil && f.openTx.Load() > 0)
}

func (f *fakeCharges) CreateCharge(ctx context.Context, req ChargeRequest) (ChargeInfo, string, string, error) {
	f.record(&req)
	if f.createCtx != nil {
		return f.createCtx(ctx, req)
	}
	if f.create == nil {
		return ChargeInfo{Status: "successful", Currency: "THB", Amount: req.AmountSatang}, "chrg_test_fake", "", nil
	}
	return f.create(req)
}

func (f *fakeCharges) RetrieveCharge(_ context.Context, chargeID string) (ChargeInfo, error) {
	f.record(nil)
	f.mu.Lock()
	f.retrieves = append(f.retrieves, chargeID)
	f.mu.Unlock()
	if f.retrieve == nil {
		return ChargeInfo{}, fmt.Errorf("fake gateway: no charge %s", chargeID)
	}
	return f.retrieve(chargeID)
}

func (f *fakeCharges) FindCharge(_ context.Context, paymentPublicID string) (*ChargeInfo, string, error) {
	f.record(nil)
	f.mu.Lock()
	f.finds = append(f.finds, paymentPublicID)
	f.mu.Unlock()
	if f.find == nil {
		return nil, "", nil
	}
	return f.find(paymentPublicID)
}

func (f *fakeCharges) IsDefinitive(err error) (string, bool) {
	e, ok := err.(*fakeAPIError)
	if !ok || e.status < 400 || e.status > 499 || e.status == 408 || e.status == 429 {
		return "", false
	}
	return e.code, true
}

func (f *fakeCharges) createCalls() []ChargeRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]ChargeRequest(nil), f.creates...)
}

func (f *fakeCharges) retrieveCalls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.retrieves...)
}

func (f *fakeCharges) findCalls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.finds...)
}

func (f *fakeCharges) callsInTx() []bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]bool(nil), f.inTx...)
}

// countingTx counts the transactions open through it, so a fake can tell
// whether a call was made inside one.
type countingTx struct {
	TxRunner
	open *atomic.Int32
}

func (c countingTx) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	c.open.Add(1)
	defer c.open.Add(-1)
	return c.TxRunner.InTx(ctx, fn)
}

func (c countingTx) InReadSnapshot(ctx context.Context, fn func(ctx context.Context) error) error {
	c.open.Add(1)
	defer c.open.Add(-1)
	return c.TxRunner.InReadSnapshot(ctx, fn)
}
