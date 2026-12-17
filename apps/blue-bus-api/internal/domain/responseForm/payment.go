package responseForm

import "github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"

// NewPaymentAttemptResponse maps one payment attempt view, the same shape the
// order carries in payments[].
func NewPaymentAttemptResponse(p *usecase.PaymentView) PaymentAttemptResponse {
	var reason *string
	if p.FailureReason != nil {
		r := string(*p.FailureReason)
		reason = &r
	}
	return PaymentAttemptResponse{
		ID: p.PublicID, Status: string(p.Status), Amount: p.Amount.StringFixed(2),
		FailureReason: reason, CreatedAt: formatTime(p.CreatedAt), ResolvedAt: formatTimePtr(p.ResolvedAt),
		AuthorizeURI: p.AuthorizeURI,
	}
}

type PaymentData struct {
	Kind string                 `json:"kind" example:"payment"`
	Item PaymentAttemptResponse `json:"item"`
}

// PaymentEnvelope documents POST /api/v1/orders/{orderId}/payments.
type PaymentEnvelope struct {
	APIVersion string      `json:"apiVersion" example:"1.0.0"`
	Data       PaymentData `json:"data"`
}

// CallbackResultResponse is the payment's stored status after the callback,
// or "ignored" for an unknown payment or a mismatched payload.
type CallbackResultResponse struct {
	Status string `json:"status" example:"succeeded"`
}

type CallbackResultData struct {
	Kind string                 `json:"kind" example:"payment.callback"`
	Item CallbackResultResponse `json:"item"`
}

// CallbackResultEnvelope documents POST /api/v1/payments/callback.
type CallbackResultEnvelope struct {
	APIVersion string             `json:"apiVersion" example:"1.0.0"`
	Data       CallbackResultData `json:"data"`
}
