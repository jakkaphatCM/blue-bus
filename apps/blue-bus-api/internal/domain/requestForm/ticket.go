package requestForm

// TicketsPDFRequest documents GET /api/v1/bookings/{bookingId}/tickets.pdf.
// It is not bound: the handler validates lang with ticketpdf.ParseLang.
type TicketsPDFRequest struct {
	BookingID string `path:"bookingId" description:"Booking public ID"`
	Lang      string `query:"lang" description:"Ticket language: th (default) or en" example:"th"`
}
