package requestForm

// Shape only: the usecase validates every field so errors carry one set of codes.

// CreateOrderRequest turns the caller's live hold into an order with one
// booking per trip of the hold. Each passenger names one seat per trip.
type CreateOrderRequest struct {
	HoldID     string                    `json:"holdId" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	Contact    BookingContactRequest     `json:"contact"`
	Passengers []BookingPassengerRequest `json:"passengers"`
}

// OrderPath is the order in a path.
type OrderPath struct {
	OrderID string `path:"orderId" description:"Order public ID"`
}
