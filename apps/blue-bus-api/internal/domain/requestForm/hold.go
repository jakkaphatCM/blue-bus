package requestForm

// Shape only: the usecase validates legs, trip IDs and seat numbers so every
// field error carries the same codes.

// HoldLegRequest is the seats wanted on one trip.
type HoldLegRequest struct {
	TripID  string   `json:"tripId" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	SeatNos []string `json:"seatNos" example:"[\"1A\",\"1B\"]"`
}

// CreateHoldRequest holds seats on one trip, or on both legs of a round trip.
type CreateHoldRequest struct {
	Legs []HoldLegRequest `json:"legs" description:"One leg, or two for a round trip"`
	// ReplaceOrderID consents to cancel the caller's live pending order.
	ReplaceOrderID string `json:"replaceOrderId,omitempty" description:"Public ID of the caller's pending order to cancel (with every booking of it)"`
}

// HoldPath is the hold in a path.
type HoldPath struct {
	HoldID string `path:"holdId" description:"Hold public ID"`
}
