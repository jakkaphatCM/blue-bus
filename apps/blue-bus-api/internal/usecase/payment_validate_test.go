package usecase

import (
	"strings"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestValidatePaymentRequest(t *testing.T) {
	declined := enums.FailureCardDeclined
	unknown := enums.PaymentFailureReason("stolen")
	ok := strings.Repeat("k", 8)
	cases := []struct {
		name  string
		in    CreatePaymentInput
		field string
		code  string // empty: valid
	}{
		{"valid success", CreatePaymentInput{IdempotencyKey: ok, Outcome: enums.PaymentOutcomeSuccess}, "", ""},
		{"valid failure", CreatePaymentInput{IdempotencyKey: strings.Repeat("k", 100), Outcome: enums.PaymentOutcomeFailure, FailureReason: &declined}, "", ""},
		{"key too short", CreatePaymentInput{IdempotencyKey: strings.Repeat("k", 7), Outcome: enums.PaymentOutcomeSuccess}, "Idempotency-Key", "INVALID_VALUE"},
		{"key too long", CreatePaymentInput{IdempotencyKey: strings.Repeat("k", 101), Outcome: enums.PaymentOutcomeSuccess}, "Idempotency-Key", "INVALID_VALUE"},
		{"key empty", CreatePaymentInput{Outcome: enums.PaymentOutcomeSuccess}, "Idempotency-Key", "REQUIRED"},
		{"unknown outcome", CreatePaymentInput{IdempotencyKey: ok, Outcome: "maybe"}, "outcome", "INVALID_VALUE"},
		{"failure without reason", CreatePaymentInput{IdempotencyKey: ok, Outcome: enums.PaymentOutcomeFailure}, "failureReason", "REQUIRED"},
		{"success with reason", CreatePaymentInput{IdempotencyKey: ok, Outcome: enums.PaymentOutcomeSuccess, FailureReason: &declined}, "failureReason", "INVALID_VALUE"},
		{"unknown reason", CreatePaymentInput{IdempotencyKey: ok, Outcome: enums.PaymentOutcomeFailure, FailureReason: &unknown}, "failureReason", "INVALID_VALUE"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ValidatePaymentRequest(c.in)
			if c.code == "" {
				if len(got) != 0 {
					t.Fatalf("got %v, want none", got)
				}
				return
			}
			want := apperror.FieldError{Field: c.field, Code: c.code}
			if len(got) != 1 || got[0].Field != want.Field || got[0].Code != want.Code {
				t.Fatalf("got %v, want [%v]", got, want)
			}
		})
	}
}
