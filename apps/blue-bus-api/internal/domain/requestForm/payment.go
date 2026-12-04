package requestForm

// CreatePaymentRequest starts a simulated payment attempt on a booking.
// BookingID and IdempotencyKey come from the path and header, never the body
// (json:"-"); the usecase-level validator checks the rest.
type CreatePaymentRequest struct {
	BookingID      string `json:"-" path:"bookingId" description:"Booking public ID"`
	IdempotencyKey string `json:"-" header:"Idempotency-Key" required:"true" description:"8 to 100 characters, unique per caller; a repeat returns the existing attempt"`

	Outcome       string  `json:"outcome" example:"failure" enums:"success,failure"`
	FailureReason *string `json:"failureReason,omitempty" example:"card_declined" enums:"card_declined,insufficient_funds,bank_unavailable" description:"Required when outcome is failure, refused otherwise"`
	// DuplicateCallback makes the simulator deliver the callback twice.
	DuplicateCallback bool `json:"duplicateCallback,omitempty"`
	// LateCallback makes the simulator deliver the callback after the booking's deadline.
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
