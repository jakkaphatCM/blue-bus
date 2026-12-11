package enums

// EmailKind is the kind of message an email_outbox row carries.
type EmailKind string

const (
	EmailKindTripCancelled   EmailKind = "trip_cancelled"
	EmailKindTripTimeChanged EmailKind = "trip_time_changed"
	// EmailKindBookingCancelledByAdmin tells the customer an Admin cancelled
	// their booking.
	EmailKindBookingCancelledByAdmin EmailKind = "booking_cancelled_by_admin"
)

func (k EmailKind) Valid() bool {
	switch k {
	case EmailKindTripCancelled, EmailKindTripTimeChanged, EmailKindBookingCancelledByAdmin:
		return true
	}
	return false
}
