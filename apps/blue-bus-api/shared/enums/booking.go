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

// BookingTab picks a page of "my bookings": trips still ahead (and a payment
// still open), or everything else.
type BookingTab string

const (
	BookingTabUpcoming BookingTab = "upcoming"
	BookingTabHistory  BookingTab = "history"
)

func (t BookingTab) Valid() bool { return t == BookingTabUpcoming || t == BookingTabHistory }

// CancellationReason records how a cancelled booking got cancelled.
type CancellationReason string

const (
	CancellationReasonCustomer        CancellationReason = "customer"
	CancellationReasonReplaced        CancellationReason = "replaced"
	CancellationReasonRequestApproved CancellationReason = "request_approved"
	CancellationReasonAdmin           CancellationReason = "admin"
	CancellationReasonTripCancelled   CancellationReason = "trip_cancelled"
)

func (r CancellationReason) Valid() bool {
	switch r {
	case CancellationReasonCustomer, CancellationReasonReplaced,
		CancellationReasonRequestApproved, CancellationReasonAdmin, CancellationReasonTripCancelled:
		return true
	}
	return false
}

// CancellationRequestReason is the reason a customer gives for asking to
// cancel a confirmed booking.
type CancellationRequestReason string

const (
	CancellationRequestReasonChangeOfPlans    CancellationRequestReason = "change_of_plans"
	CancellationRequestReasonIllnessEmergency CancellationRequestReason = "illness_emergency"
	CancellationRequestReasonWrongBooking     CancellationRequestReason = "wrong_booking"
	CancellationRequestReasonOther            CancellationRequestReason = "other"
)

func (r CancellationRequestReason) Valid() bool {
	switch r {
	case CancellationRequestReasonChangeOfPlans, CancellationRequestReasonIllnessEmergency,
		CancellationRequestReasonWrongBooking, CancellationRequestReasonOther:
		return true
	}
	return false
}

// CancellationRequestStatus is a request's state. Lapsed is shown only, never
// stored (see models.CancellationRequest.ShownStatus).
type CancellationRequestStatus string

const (
	CancellationRequestStatusPending   CancellationRequestStatus = "pending"
	CancellationRequestStatusApproved  CancellationRequestStatus = "approved"
	CancellationRequestStatusRejected  CancellationRequestStatus = "rejected"
	CancellationRequestStatusWithdrawn CancellationRequestStatus = "withdrawn"
	CancellationRequestStatusLapsed    CancellationRequestStatus = "lapsed"
)

func (s CancellationRequestStatus) Valid() bool {
	return s.ValidStored() || s == CancellationRequestStatusLapsed
}

// ValidStored is Valid without the shown-only lapsed.
func (s CancellationRequestStatus) ValidStored() bool {
	switch s {
	case CancellationRequestStatusPending, CancellationRequestStatusApproved,
		CancellationRequestStatusRejected, CancellationRequestStatusWithdrawn:
		return true
	}
	return false
}

// CancellationKind is what a customer may do about a booking: send a request
// (confirmed). An unpaid booking is cancelled with its order, so it has no
// kind of its own.
type CancellationKind string

const CancellationKindRequest CancellationKind = "request"

func (k CancellationKind) Valid() bool {
	return k == CancellationKindRequest
}

// CancellationBlock is why a booking cannot be cancelled or a request sent.
type CancellationBlock string

const (
	CancellationBlockPaymentInProgress CancellationBlock = "payment_in_progress"
	CancellationBlockCheckedIn         CancellationBlock = "checked_in"
	CancellationBlockDeparted          CancellationBlock = "departed"
	CancellationBlockRequestRejected   CancellationBlock = "request_rejected"
	CancellationBlockRequestPending    CancellationBlock = "request_pending"
	CancellationBlockPastCutoff        CancellationBlock = "past_cutoff"
	CancellationBlockNotCancellable    CancellationBlock = "not_cancellable"
)

func (b CancellationBlock) Valid() bool {
	switch b {
	case CancellationBlockPaymentInProgress, CancellationBlockCheckedIn, CancellationBlockDeparted,
		CancellationBlockRequestRejected, CancellationBlockRequestPending,
		CancellationBlockPastCutoff, CancellationBlockNotCancellable:
		return true
	}
	return false
}

// CancellationQueueTab picks a page of the Admin cancellation queue: requests
// still waiting for a decision, or everything else.
type CancellationQueueTab string

const (
	CancellationQueueTabPending CancellationQueueTab = "pending"
	CancellationQueueTabDecided CancellationQueueTab = "decided"
)

func (t CancellationQueueTab) Valid() bool {
	return t == CancellationQueueTabPending || t == CancellationQueueTabDecided
}

// AdminBookingStatus is a booking's shown status as the Admin booking list
// filters it: models.Booking.StatusAt, with a confirmed booking whose last
// arrival is at or before now split off as travelled (the My Booking rule).
// The stored completed status is never written and is not offered.
type AdminBookingStatus string

const (
	AdminBookingStatusPendingPayment AdminBookingStatus = "pending_payment"
	AdminBookingStatusConfirmed      AdminBookingStatus = "confirmed"
	AdminBookingStatusTravelled      AdminBookingStatus = "travelled"
	AdminBookingStatusCancelled      AdminBookingStatus = "cancelled"
	AdminBookingStatusExpired        AdminBookingStatus = "expired"
)

func (s AdminBookingStatus) Valid() bool {
	switch s {
	case AdminBookingStatusPendingPayment, AdminBookingStatusConfirmed, AdminBookingStatusTravelled,
		AdminBookingStatusCancelled, AdminBookingStatusExpired:
		return true
	}
	return false
}
