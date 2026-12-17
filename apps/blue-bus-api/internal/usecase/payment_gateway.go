package usecase

import "github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"

// GatewayResult is one final result for a payment attempt, from the
// simulator callback or a gateway charge. A failure with a nil FailureReason
// and nil FailureCode keeps the reason the attempt already stores (simulator).
// AmountMismatch marks a success whose amount or currency does not match the
// attempt: it settles as refund_required.
type GatewayResult struct {
	Succeeded      bool
	FailureReason  *enums.PaymentFailureReason
	FailureCode    *string
	AmountMismatch bool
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
		return GatewayResult{Succeeded: true, AmountMismatch: c.Amount != wantSatang || c.Currency != "thb"}, true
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
