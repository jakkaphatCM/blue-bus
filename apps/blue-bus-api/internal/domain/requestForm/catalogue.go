package requestForm

// SearchTripsQuery documents the query of GET /api/v1/trips. It is not
// bound: the usecase validates the raw values so every field error is
// reported with the same codes.
type SearchTripsQuery struct {
	From string `query:"from" required:"true" description:"Origin station public ID"`
	To   string `query:"to" required:"true" description:"Destination station public ID; must differ from from"`
	Date string `query:"date" required:"true" description:"Departure date in Asia/Bangkok, YYYY-MM-DD, today or later" example:"2026-12-03"`
}

// TripPath documents the trip ID path parameter.
type TripPath struct {
	TripID string `path:"tripId" description:"Trip public ID"`
}

// TripStatusRequest is the body of POST /api/v1/trips/{tripId}/status.
type TripStatusRequest struct {
	To string `json:"to" description:"The status to move to" enums:"departed,completed,scheduled" example:"departed"`
}

// TripBookingRequest is the body of POST /api/v1/admin/trips/{tripId}/booking.
type TripBookingRequest struct {
	Open *bool `json:"open" description:"true opens online booking, false closes it" example:"false"`
}

// TripBookingPath documents the path and body of POST /api/v1/admin/trips/{tripId}/booking.
type TripBookingPath struct {
	TripPath
	TripBookingRequest
}

// TripStatusPath documents the path and body of POST /api/v1/trips/{tripId}/status.
type TripStatusPath struct {
	TripPath
	TripStatusRequest
}
