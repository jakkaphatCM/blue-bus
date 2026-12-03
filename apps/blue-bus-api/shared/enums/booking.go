package enums

// BookingStatus is the stored state of a booking. The shown status is derived
// from the deadline (see models.Booking.StatusAt).
type BookingStatus string

const (
	BookingStatusPendingPayment BookingStatus = "pending_payment"
	BookingStatusConfirmed      BookingStatus = "confirmed"
	BookingStatusExpired        BookingStatus = "expired"
	BookingStatusCancelled      BookingStatus = "cancelled"
	BookingStatusCompleted      BookingStatus = "completed"
)

func (s BookingStatus) Valid() bool {
	switch s {
	case BookingStatusPendingPayment, BookingStatusConfirmed, BookingStatusExpired,
		BookingStatusCancelled, BookingStatusCompleted:
		return true
	}
	return false
}

// IDDocType is the kind of identity document a passenger gives.
type IDDocType string

const (
	IDDocNationalID IDDocType = "national_id"
	IDDocPassport   IDDocType = "passport"
)

func (t IDDocType) Valid() bool { return t == IDDocNationalID || t == IDDocPassport }
