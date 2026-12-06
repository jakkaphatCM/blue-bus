package requestForm

// CancellationRequestRequest asks to cancel a confirmed booking. Shape only:
// the usecase validates reason and note so errors carry one set of codes.
type CancellationRequestRequest struct {
	BookingID string `json:"-" path:"bookingId" description:"Booking public ID"`

	Reason string `json:"reason" example:"change_of_plans" enums:"change_of_plans,illness_emergency,wrong_booking,other"`
	Note   string `json:"note,omitempty" example:"ติดธุระด่วน" description:"Trimmed; blank is none. At most 500 characters; required when reason is other"`
}
