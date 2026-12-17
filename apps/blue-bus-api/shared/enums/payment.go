package enums

// PaymentStatus is the state of one payment attempt. Expired is shown-only
// (see models.Payment.ShownStatus) and never stored.
type PaymentStatus string

const (
	PaymentStatusPending        PaymentStatus = "pending"
	PaymentStatusSucceeded      PaymentStatus = "succeeded"
	PaymentStatusFailed         PaymentStatus = "failed"
	PaymentStatusRefundRequired PaymentStatus = "refund_required"
	PaymentStatusRefunded       PaymentStatus = "refunded"
	PaymentStatusExpired        PaymentStatus = "expired"
)

// PaymentOutcome is what the simulator will report for an attempt.
type PaymentOutcome string

const (
	PaymentOutcomeSuccess PaymentOutcome = "success"
	PaymentOutcomeFailure PaymentOutcome = "failure"
)

func (o PaymentOutcome) Valid() bool {
	return o == PaymentOutcomeSuccess || o == PaymentOutcomeFailure
}

// PaymentFailureReason is the simulated reason a payment failed.
type PaymentFailureReason string

const (
	FailureCardDeclined      PaymentFailureReason = "card_declined"
	FailureInsufficientFunds PaymentFailureReason = "insufficient_funds"
	FailureBankUnavailable   PaymentFailureReason = "bank_unavailable"
	FailureExpiredCard       PaymentFailureReason = "expired_card"
	FailurePaymentCancelled  PaymentFailureReason = "payment_cancelled"
)

// Valid accepts every stored reason, gateway ones included.
func (r PaymentFailureReason) Valid() bool {
	switch r {
	case FailureCardDeclined, FailureInsufficientFunds, FailureBankUnavailable,
		FailureExpiredCard, FailurePaymentCancelled:
		return true
	}
	return false
}

// SimulatorValid accepts only the reasons the simulator request offers.
func (r PaymentFailureReason) SimulatorValid() bool {
	switch r {
	case FailureCardDeclined, FailureInsufficientFunds, FailureBankUnavailable:
		return true
	}
	return false
}

// PaymentGateway is which processor took a payment attempt.
type PaymentGateway string

const (
	PaymentGatewaySimulator PaymentGateway = "simulator"
	PaymentGatewayOmise     PaymentGateway = "omise"
)

// RefundJobStatus is the state of one payment_refunds job.
type RefundJobStatus string

const (
	RefundJobPending   RefundJobStatus = "pending"
	RefundJobSucceeded RefundJobStatus = "succeeded"
	RefundJobFailed    RefundJobStatus = "failed"
)

// TicketStatus is the state of an e-ticket.
type TicketStatus string

const (
	TicketStatusValid     TicketStatus = "valid"
	TicketStatusUsed      TicketStatus = "used"
	TicketStatusCancelled TicketStatus = "cancelled"
	TicketStatusExpired   TicketStatus = "expired"
)

// Valid reports whether s is one of the six shown payment statuses.
func (s PaymentStatus) Valid() bool {
	switch s {
	case PaymentStatusPending, PaymentStatusSucceeded, PaymentStatusFailed,
		PaymentStatusRefundRequired, PaymentStatusRefunded, PaymentStatusExpired:
		return true
	}
	return false
}
