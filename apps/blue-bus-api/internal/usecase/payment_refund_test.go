package usecase

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRefundLease_CoversFullBatch(t *testing.T) {
	if RefundLease <= RefundBatch*2*RefundCallTimeout {
		t.Fatalf("lease %v must exceed batch*2*timeout %v", RefundLease, RefundBatch*2*RefundCallTimeout)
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
