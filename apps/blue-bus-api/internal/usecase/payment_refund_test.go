package usecase

import "testing"

func TestRefundLease_CoversFullBatch(t *testing.T) {
	if RefundLease <= RefundBatch*2*RefundCallTimeout {
		t.Fatalf("lease %v must exceed batch*2*timeout %v", RefundLease, RefundBatch*2*RefundCallTimeout)
	}
}
