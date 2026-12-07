package enums

// CheckInMethod is how a ticket was checked in.
type CheckInMethod string

const (
	CheckInMethodQR     CheckInMethod = "qr"
	CheckInMethodManual CheckInMethod = "manual"
)

func (m CheckInMethod) Valid() bool {
	return m == CheckInMethodQR || m == CheckInMethodManual
}

// CheckInOutcome is the result of validating or checking in one ticket.
// CheckInCheckedIn appears only in a check-in response.
type CheckInOutcome string

const (
	CheckInValid            CheckInOutcome = "valid"
	CheckInCheckedIn        CheckInOutcome = "checked_in"
	CheckInAlreadyCheckedIn CheckInOutcome = "already_checked_in"
	CheckInTicketCancelled  CheckInOutcome = "ticket_cancelled"
	CheckInTripCancelled    CheckInOutcome = "trip_cancelled"
	CheckInNotPaid          CheckInOutcome = "not_paid"
	CheckInWrongTrip        CheckInOutcome = "wrong_trip"
	CheckInTooEarly         CheckInOutcome = "too_early"
	CheckInDeparted         CheckInOutcome = "departed"
	CheckInInvalidCode      CheckInOutcome = "invalid_code"
)
