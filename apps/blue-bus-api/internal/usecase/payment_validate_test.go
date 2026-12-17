package usecase

import (
	"strings"
	"testing"

	"github.com/shopspring/decimal"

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
			got := ValidatePaymentRequest(c.in, enums.PaymentGatewaySimulator)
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

func TestValidatePaymentRequest_ByGateway(t *testing.T) {
	declined := enums.FailureCardDeclined
	key := strings.Repeat("k", 8)
	omise := func(mut func(*CreatePaymentInput)) CreatePaymentInput {
		in := CreatePaymentInput{IdempotencyKey: key, CardToken: "tokn_test_5abc"}
		mut(&in)
		return in
	}
	cases := []struct {
		name  string
		in    CreatePaymentInput
		gw    enums.PaymentGateway
		field string
		code  string // empty: valid
	}{
		{"omise valid", omise(func(*CreatePaymentInput) {}), enums.PaymentGatewayOmise, "", ""},
		{"omise without token", omise(func(in *CreatePaymentInput) { in.CardToken = "" }), enums.PaymentGatewayOmise, "cardToken", "REQUIRED"},
		{"omise with outcome", omise(func(in *CreatePaymentInput) { in.Outcome = enums.PaymentOutcomeSuccess }), enums.PaymentGatewayOmise, "outcome", "INVALID_VALUE"},
		{"omise with failure reason", omise(func(in *CreatePaymentInput) { in.FailureReason = &declined }), enums.PaymentGatewayOmise, "failureReason", "INVALID_VALUE"},
		{"omise with duplicate callback", omise(func(in *CreatePaymentInput) { in.DuplicateCallback = true }), enums.PaymentGatewayOmise, "duplicateCallback", "INVALID_VALUE"},
		{"omise with late callback", omise(func(in *CreatePaymentInput) { in.LateCallback = true }), enums.PaymentGatewayOmise, "lateCallback", "INVALID_VALUE"},
		{"simulator with token", CreatePaymentInput{IdempotencyKey: key, Outcome: enums.PaymentOutcomeSuccess, CardToken: "tokn_test_5abc"}, enums.PaymentGatewaySimulator, "cardToken", "INVALID_VALUE"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ValidatePaymentRequest(c.in, c.gw)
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

func TestSatangOf(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int64
		err  bool
	}{{"2600.00", 260000, false}, {"0.01", 1, false}, {"650.5", 65050, false}, {"1.005", 0, true}} {
		got, err := satangOf(decimal.RequireFromString(c.in))
		if (err != nil) != c.err || got != c.want {
			t.Errorf("satangOf(%s) = %d, %v; want %d, err=%v", c.in, got, err, c.want, c.err)
		}
	}
}
