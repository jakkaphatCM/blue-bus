package usecase

import (
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/omise"
)

func TestRefundLease_CoversFullBatch(t *testing.T) {
	if worst := RefundBatch * RefundCallsPerJob * RefundCallTimeout; RefundLease <= worst {
		t.Fatalf("lease %v must exceed batch*calls*timeout %v", RefundLease, worst)
	}
}

func TestRefundErrText_CutsOnRuneBoundary(t *testing.T) {
	// 199 ASCII bytes then a 3-byte Thai rune: a plain 200-byte cut splits it.
	msg := strings.Repeat("x", 199) + "ก" + "ข"
	got := refundErrText(errors.New(msg))
	if !utf8.ValidString(got) || got != strings.Repeat("x", 199) {
		t.Errorf("got %q (%d bytes), want the 199 ASCII bytes", got, len(got))
	}
	short := "ผิดพลาด"
	if got := refundErrText(errors.New(short)); got != short {
		t.Errorf("short = %q, want unchanged", got)
	}
	exact := strings.Repeat("ก", 66) + "xx" // 200 bytes
	if got := refundErrText(errors.New(exact)); got != exact {
		t.Errorf("exact = %q, want unchanged", got)
	}
}

// The charge call must give up well inside the server's 10s write window, so
// POST /orders/:id/payments still answers after its two transactions.
func TestOmiseCreateChargeTimeout_InsideWriteWindow(t *testing.T) {
	const serverWriteTimeout = 10 * time.Second // engine.ServerConfig default
	if OmiseCreateChargeTimeout <= 0 || OmiseCreateChargeTimeout > serverWriteTimeout*6/10 {
		t.Fatalf("OmiseCreateChargeTimeout %v must be at most 60%% of the %v write timeout", OmiseCreateChargeTimeout, serverWriteTimeout)
	}
	u := NewPaymentUsecase(PaymentDeps{}).(*paymentUsecase)
	if u.createChargeTimeout != OmiseCreateChargeTimeout {
		t.Errorf("createChargeTimeout = %v, want %v", u.createChargeTimeout, OmiseCreateChargeTimeout)
	}
}

// A poll claim makes up to two Omise calls per row (search, retrieve), each
// bounded by the client timeout; the lease must outlast the whole batch, or
// another instance re-claims a row still being handled.
func TestOmisePollLease_CoversFullBatch(t *testing.T) {
	if OmisePollLease <= CallbackBatch*2*omise.DefaultTimeout {
		t.Fatalf("lease %v must exceed batch*2*timeout %v", OmisePollLease, CallbackBatch*2*omise.DefaultTimeout)
	}
}
