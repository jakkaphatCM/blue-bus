package requestForm

// CreatePaymentRequest starts a payment attempt on an order. Which fields
// apply depends on the API's configured gateway (GET /orders/{orderId} names
// it in paymentGateway): the simulator takes outcome and its options and
// refuses cardToken; Omise takes cardToken and refuses the simulator fields.
// OrderID and IdempotencyKey come from the path and header, never the body
// (json:"-"); the usecase-level validator checks the rest.
type CreatePaymentRequest struct {
	OrderID        string `json:"-" path:"orderId" description:"Order public ID"`
	IdempotencyKey string `json:"-" header:"Idempotency-Key" required:"true" description:"8 to 100 characters, unique per caller; a repeat returns the existing attempt"`

	// CardToken is the one-time Omise.js card token (gateway omise only).
	CardToken     string  `json:"cardToken,omitempty" example:"tokn_test_5xyz" description:"Omise only: required, the one-time card token; refused by the simulator"`
	Outcome       string  `json:"outcome,omitempty" example:"failure" enums:"success,failure" description:"Simulator only: required; refused with Omise"`
	FailureReason *string `json:"failureReason,omitempty" example:"card_declined" enums:"card_declined,insufficient_funds,bank_unavailable" description:"Simulator only: required when outcome is failure, refused otherwise"`
	// DuplicateCallback makes the simulator deliver the callback twice
	// (simulator only).
	DuplicateCallback bool `json:"duplicateCallback,omitempty"`
	// LateCallback makes the simulator deliver the callback after the
	// order's deadline (simulator only).
	LateCallback bool `json:"lateCallback,omitempty"`
}

// PaymentCallbackRequest documents the signed callback body.
type PaymentCallbackRequest struct {
	Timestamp string `json:"-" header:"X-Payment-Timestamp" required:"true" description:"Unix seconds, within 5 minutes of server time"`
	Signature string `json:"-" header:"X-Payment-Signature" required:"true" description:"Lowercase hex HMAC-SHA256 of timestamp + \".\" + raw body"`

	PaymentID     string  `json:"paymentId" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PB"`
	Outcome       string  `json:"outcome" example:"success" enums:"success,failure"`
	FailureReason *string `json:"failureReason,omitempty" example:"card_declined"`
}
