package usecase

import "testing"

// A claimed callback row is leased until now + CallbackLease, and a worker
// delivers its batch one row after another. The lease must outlast the whole
// batch, or another instance claims a row still being delivered (a duplicate
// delivery and an inflated attempt count), as EmailLease does for mail.
func TestCallbackLease_CoversFullBatch(t *testing.T) {
	if worst := CallbackBatch * CallbackSendTimeout; CallbackLease <= worst {
		t.Fatalf("CallbackLease %s must exceed a full batch (%s)", CallbackLease, worst)
	}
}
