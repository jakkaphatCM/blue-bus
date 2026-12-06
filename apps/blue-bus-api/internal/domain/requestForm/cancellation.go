package requestForm

// CancellationRequestRequest asks to cancel a confirmed booking. Shape only:
// the usecase validates reason and note so errors carry one set of codes.
type CancellationRequestRequest struct {
	BookingID string `json:"-" path:"bookingId" description:"Booking public ID"`

	Reason string `json:"reason" example:"change_of_plans" enums:"change_of_plans,illness_emergency,wrong_booking,other"`
	Note   string `json:"note,omitempty" example:"ติดธุระด่วน" description:"Trimmed; blank is none. At most 500 characters; required when reason is other"`
}

// CancellationRequestPath is a cancellation request in a path.
type CancellationRequestPath struct {
	RequestID string `path:"requestId" description:"Cancellation request public ID"`
}

// RejectCancellationRequest rejects a pending cancellation request. Shape
// only: the usecase validates the note.
type RejectCancellationRequest struct {
	RequestID string `json:"-" path:"requestId" description:"Cancellation request public ID"`

	Note string `json:"note" example:"เกินกำหนดเงื่อนไขการยกเลิก" description:"Required. Trimmed; 1 to 500 characters. Shown to the customer"`
}

// CancellationQueueQuery is the query of GET /api/v1/admin/cancellation-requests.
// Documentation only: the handler parses and validates it so every bad value
// is a field error.
type CancellationQueueQuery struct {
	Tab     string `query:"tab" description:"pending (default): waiting for a decision, first departure still ahead; decided: everything else" enums:"pending,decided"`
	Page    int    `query:"page" description:"1-based page, default 1"`
	PerPage int    `query:"perPage" description:"1 to 50, default 10"`
}
