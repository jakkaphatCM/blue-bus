package usecase

import (
	"fmt"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// isTHB reports whether a currency code a gateway returned is Thai baht.
// Omise answers "THB" in uppercase while requests send "thb", so every
// comparison against a gateway value goes through here.
func isTHB(currency string) bool { return strings.EqualFold(currency, "thb") }

// GatewayResult is one final result for a payment attempt, from the
// simulator callback or a gateway charge. A failure with a nil FailureReason
// and nil FailureCode keeps the reason the attempt already stores (simulator).
// AmountMismatch marks a success whose amount or currency does not match the
// attempt: it settles as refund_required, and the refund is for what the
// gateway actually charged (ChargeSatang in ChargeCurrency, set for every
// gateway success).
type GatewayResult struct {
	Succeeded      bool
	FailureReason  *enums.PaymentFailureReason
	FailureCode    *string
	AmountMismatch bool
	ChargeSatang   int64
	ChargeCurrency string
}

// ChargeInfo is the part of a gateway charge that settling needs.
type ChargeInfo struct {
	Status      string
	Currency    string
	Amount      int64
	FailureCode *string
}

// OmiseFailureReason maps an Omise failure code to a payment failure reason.
// It is the only definition (design D7).
func OmiseFailureReason(code string) enums.PaymentFailureReason {
	switch code {
	case "insufficient_fund", "insufficient_balance":
		return enums.FailureInsufficientFunds
	case "expired_card":
		return enums.FailureExpiredCard
	case "failed_processing", "timeout":
		return enums.FailureBankUnavailable
	case "payment_cancelled":
		return enums.FailurePaymentCancelled
	default:
		return enums.FailureCardDeclined
	}
}

// ResultFromCharge turns a charge into a result. final is false while the
// charge is still pending (or in a status we do not know).
func ResultFromCharge(c ChargeInfo, wantSatang int64) (r GatewayResult, final bool) {
	switch c.Status {
	case "successful":
		return GatewayResult{
			Succeeded: true, AmountMismatch: c.Amount != wantSatang || !isTHB(c.Currency),
			ChargeSatang: c.Amount, ChargeCurrency: c.Currency,
		}, true
	case "failed":
		code := ""
		if c.FailureCode != nil {
			code = *c.FailureCode
		}
		reason := OmiseFailureReason(code)
		return GatewayResult{FailureReason: &reason, FailureCode: c.FailureCode}, true
	case "expired", "reversed":
		reason := enums.FailurePaymentCancelled
		return GatewayResult{FailureReason: &reason}, true
	default:
		return GatewayResult{}, false
	}
}

// satangOf is total in satang (total x 100). A total with a fraction of a
// satang is an error; floats are never involved.
func satangOf(total decimal.Decimal) (int64, error) {
	s := total.Mul(decimal.NewFromInt(100))
	if !s.Equal(s.Truncate(0)) {
		return 0, fmt.Errorf("amount %s is not a whole number of satang", total.String())
	}
	return s.IntPart(), nil
}
