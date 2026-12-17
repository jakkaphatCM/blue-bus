package usecase

import (
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestOmiseFailureReason(t *testing.T) {
	cases := map[string]enums.PaymentFailureReason{
		"insufficient_fund":         enums.FailureInsufficientFunds,
		"insufficient_balance":      enums.FailureInsufficientFunds,
		"expired_card":              enums.FailureExpiredCard,
		"failed_processing":         enums.FailureBankUnavailable,
		"timeout":                   enums.FailureBankUnavailable,
		"payment_cancelled":         enums.FailurePaymentCancelled,
		"stolen_or_lost_card":       enums.FailureCardDeclined,
		"payment_rejected":          enums.FailureCardDeclined,
		"failed_fraud_check":        enums.FailureCardDeclined,
		"invalid_account_number":    enums.FailureCardDeclined,
		"invalid_account":           enums.FailureCardDeclined,
		"confirmed_amount_mismatch": enums.FailureCardDeclined,
		"zzz":                       enums.FailureCardDeclined,
	}
	for code, want := range cases {
		if got := OmiseFailureReason(code); got != want {
			t.Errorf("OmiseFailureReason(%q) = %s, want %s", code, got, want)
		}
	}
}

func TestResultFromCharge(t *testing.T) {
	code := "expired_card"
	cases := []struct {
		name      string
		c         ChargeInfo
		wantFinal bool
		succeeded bool
		mismatch  bool
		reason    enums.PaymentFailureReason
	}{
		{"successful", ChargeInfo{Status: "successful", Currency: "thb", Amount: 130000}, true, true, false, ""},
		{"uppercase THB as Omise returns", ChargeInfo{Status: "successful", Currency: "THB", Amount: 130000}, true, true, false, ""},
		{"amount differs", ChargeInfo{Status: "successful", Currency: "thb", Amount: 130001}, true, true, true, ""},
		{"currency differs", ChargeInfo{Status: "successful", Currency: "usd", Amount: 130000}, true, true, true, ""},
		{"failed", ChargeInfo{Status: "failed", Currency: "thb", Amount: 130000, FailureCode: &code}, true, false, false, enums.FailureExpiredCard},
		{"failed no code", ChargeInfo{Status: "failed"}, true, false, false, enums.FailureCardDeclined},
		{"expired", ChargeInfo{Status: "expired"}, true, false, false, enums.FailurePaymentCancelled},
		{"reversed", ChargeInfo{Status: "reversed"}, true, false, false, enums.FailurePaymentCancelled},
		{"pending", ChargeInfo{Status: "pending"}, false, false, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, final := ResultFromCharge(tc.c, 130000)
			if final != tc.wantFinal {
				t.Fatalf("final = %v, want %v", final, tc.wantFinal)
			}
			if !final {
				return
			}
			if r.Succeeded != tc.succeeded || r.AmountMismatch != tc.mismatch {
				t.Errorf("result %+v, want succeeded=%v mismatch=%v", r, tc.succeeded, tc.mismatch)
			}
			if tc.succeeded && (r.ChargeSatang != tc.c.Amount || r.ChargeCurrency != tc.c.Currency) {
				t.Errorf("charge %d %s, want %d %s", r.ChargeSatang, r.ChargeCurrency, tc.c.Amount, tc.c.Currency)
			}
			if !tc.succeeded && (r.FailureReason == nil || *r.FailureReason != tc.reason) {
				t.Errorf("reason %v, want %s", r.FailureReason, tc.reason)
			}
		})
	}
}
