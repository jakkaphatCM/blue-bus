package usecase

import (
	"unicode/utf8"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

const (
	idempotencyKeyMin = 8
	idempotencyKeyMax = 100

	idempotencyKeyField = "Idempotency-Key"
)

// ValidatePaymentRequest reports every field problem at once, by the
// configured gateway. Simulator: a failure reason is required when the
// outcome is failure and refused otherwise, and a card token is refused.
// Omise: a card token is required and every simulator field is refused.
func ValidatePaymentRequest(in CreatePaymentInput, gw enums.PaymentGateway) []apperror.FieldError {
	var fields []apperror.FieldError
	switch n := utf8.RuneCountInString(in.IdempotencyKey); {
	case n == 0:
		fields = append(fields, apperror.Required(idempotencyKeyField))
	case n < idempotencyKeyMin || n > idempotencyKeyMax:
		fields = append(fields, apperror.InvalidValue(idempotencyKeyField))
	}

	if gw == enums.PaymentGatewayOmise {
		if in.CardToken == "" {
			fields = append(fields, apperror.Required("cardToken"))
		}
		if in.Outcome != "" {
			fields = append(fields, apperror.InvalidValue("outcome"))
		}
		if in.FailureReason != nil {
			fields = append(fields, apperror.InvalidValue("failureReason"))
		}
		if in.DuplicateCallback {
			fields = append(fields, apperror.InvalidValue("duplicateCallback"))
		}
		if in.LateCallback {
			fields = append(fields, apperror.InvalidValue("lateCallback"))
		}
		return fields
	}

	if in.CardToken != "" {
		fields = append(fields, apperror.InvalidValue("cardToken"))
	}
	switch {
	case !in.Outcome.Valid():
		fields = append(fields, apperror.InvalidValue("outcome"))
	case in.Outcome == enums.PaymentOutcomeFailure:
		switch {
		case in.FailureReason == nil:
			fields = append(fields, apperror.Required("failureReason"))
		case !in.FailureReason.SimulatorValid():
			fields = append(fields, apperror.InvalidValue("failureReason"))
		}
	case in.FailureReason != nil:
		fields = append(fields, apperror.InvalidValue("failureReason"))
	}
	return fields
}
