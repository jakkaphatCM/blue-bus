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

// ValidatePaymentRequest reports every field problem at once. A failure
// reason is required when the outcome is failure and refused otherwise.
func ValidatePaymentRequest(in CreatePaymentInput) []apperror.FieldError {
	var fields []apperror.FieldError
	switch n := utf8.RuneCountInString(in.IdempotencyKey); {
	case n == 0:
		fields = append(fields, apperror.Required(idempotencyKeyField))
	case n < idempotencyKeyMin || n > idempotencyKeyMax:
		fields = append(fields, apperror.InvalidValue(idempotencyKeyField))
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
