package requestForm

// Shape only: the usecase validates every field so errors carry one set of codes.

// BookingContactRequest is who the e-ticket and notices go to.
type BookingContactRequest struct {
	Phone string `json:"phone" example:"0812345678"`
	Email string `json:"email" example:"somchai@example.com"`
}

// BookingSeatRequest is a seat a passenger occupies.
type BookingSeatRequest struct {
	TripID string `json:"tripId" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	SeatNo string `json:"seatNo" example:"1A"`
}

// BookingPassengerRequest is one passenger and the seats they occupy, one per
// leg of the hold.
type BookingPassengerRequest struct {
	FullName string               `json:"fullName" example:"Somchai Jaidee"`
	IDType   string               `json:"idType" example:"national_id" enums:"national_id,passport"`
	IDNumber string               `json:"idNumber" example:"1103701234521"`
	Seats    []BookingSeatRequest `json:"seats"`
}

// CreateBookingRequest turns the caller's live hold into a booking.
type CreateBookingRequest struct {
	HoldID     string                    `json:"holdId" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	Contact    BookingContactRequest     `json:"contact"`
	Passengers []BookingPassengerRequest `json:"passengers"`
}

// BookingPath is the booking in a path.
type BookingPath struct {
	BookingID string `path:"bookingId" description:"Booking public ID"`
}

// BookingListQuery is the query of GET /api/v1/bookings. Documentation only:
// the handler parses and validates it so every bad value is a field error.
type BookingListQuery struct {
	Tab     string `query:"tab" required:"true" description:"upcoming: trips ahead or a payment still open; history: everything else" enums:"upcoming,history"`
	Page    int    `query:"page" description:"1-based page, default 1"`
	PerPage int    `query:"perPage" description:"1 to 50, default 10"`
}
