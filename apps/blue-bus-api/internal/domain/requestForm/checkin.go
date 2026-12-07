package requestForm

// CheckInVerifyRequest is the body of POST /api/v1/staff/trips/{tripId}/verify.
type CheckInVerifyRequest struct {
	Token string `json:"token" binding:"required" required:"true" description:"The ticket QR token as scanned" example:"BBT1.01JDX3M8Q5Z7K2V9W4Y6T1R0PC.ABCDEFGHIJKLMNOPQRSTUVWXYZ"`
}

// CheckInVerifyPath is the documented input of the verify route.
type CheckInVerifyPath struct {
	TripPath
	CheckInVerifyRequest
}

// CheckInLookupQuery is the query of GET /api/v1/staff/trips/{tripId}/lookup.
// The handler reads reference and the usecase validates it.
type CheckInLookupQuery struct {
	TripPath
	Reference string `query:"reference" required:"true" description:"Booking reference, trimmed and case-insensitive" example:"K7M2QX"`
}

// CheckInRequest is the body of POST /api/v1/staff/trips/{tripId}/check-ins.
type CheckInRequest struct {
	TicketIDs []string `json:"ticketIds" binding:"required" required:"true" description:"1 to 6 ticket public IDs of one booking"`
	Method    string   `json:"method" binding:"required" required:"true" enums:"qr,manual" example:"qr"`
}

// CheckInPath is the documented input of the check-in route.
type CheckInPath struct {
	TripPath
	CheckInRequest
}
