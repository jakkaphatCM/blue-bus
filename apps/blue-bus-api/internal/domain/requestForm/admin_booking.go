package requestForm

// AdminBookingListQuery is the Admin booking list query. The handler parses
// it by hand so every bad field comes back in one VALIDATION_FAILED.
type AdminBookingListQuery struct {
	Q             string `query:"q" description:"Search: booking reference (exact), passenger name, account name or email, contact email. Trimmed, at most 100 code points (TOO_LONG)"`
	Status        string `query:"status" description:"Shown booking status" enums:"pending_payment,confirmed,travelled,cancelled,expired"`
	PaymentStatus string `query:"paymentStatus" description:"Shown payment status" enums:"pending,failed,succeeded,refund_required,refunded,expired"`
	TripID        string `query:"tripId" description:"Trip public ID; an unknown one matches nothing"`
	From          string `query:"from" description:"First travel date, YYYY-MM-DD (Asia/Bangkok), inclusive"`
	To            string `query:"to" description:"Last travel date, YYYY-MM-DD (Asia/Bangkok), inclusive; not before from"`
	Page          int    `query:"page" description:"1-based page, default 1"`
	PerPage       int    `query:"perPage" description:"1 to 100, default 20"`
}

// AdminBookingSummaryQuery is the summary query: the list's filters. status,
// page and perPage are ignored.
type AdminBookingSummaryQuery struct {
	Q             string `query:"q" description:"Search: booking reference (exact), passenger name, account name or email, contact email. Trimmed, at most 100 code points (TOO_LONG)"`
	PaymentStatus string `query:"paymentStatus" description:"Shown payment status" enums:"pending,failed,succeeded,refund_required,refunded,expired"`
	TripID        string `query:"tripId" description:"Trip public ID; an unknown one matches nothing"`
	From          string `query:"from" description:"First travel date, YYYY-MM-DD (Asia/Bangkok), inclusive"`
	To            string `query:"to" description:"Last travel date, YYYY-MM-DD (Asia/Bangkok), inclusive; not before from"`
}

// AdminBookingPath is a booking in a path.
type AdminBookingPath struct {
	BookingID string `path:"bookingId" description:"Booking public ID"`
}

// AdminCancelBookingRequest cancels a confirmed booking. Shape only: the
// usecase validates the note.
type AdminCancelBookingRequest struct {
	BookingID string `json:"-" path:"bookingId" description:"Booking public ID"`

	Note string `json:"note" example:"ลูกค้าแจ้งเปลี่ยนแผน" description:"Required. Trimmed; 1 to 500 characters. Shown to Admins only, never emailed"`
}
