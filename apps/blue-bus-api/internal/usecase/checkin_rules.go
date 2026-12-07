package usecase

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// CheckInOpensBefore is how long before departure_at check-in opens.
const CheckInOpensBefore = 2 * time.Hour

// CheckInOpensAt is the moment check-in opens for a trip departing at departureAt.
func CheckInOpensAt(departureAt time.Time) time.Time {
	return departureAt.Add(-CheckInOpensBefore)
}

// TicketFacts is one ticket as seen from the trip the Staff member selected.
type TicketFacts struct {
	TicketTripID, SelectedTripID uint
	TicketStatus                 enums.TicketStatus
	BookingStatus                enums.BookingStatus // shown status: models.Booking.StatusAt(now)
	TripStatus                   enums.TripStatus    // the selected trip
	DepartureAt                  time.Time           // the selected trip
	CheckedIn                    bool                // a ticket_check_ins row exists
}

// JudgeTicket is the only definition of a ticket's check-in verdict; the first
// matching rule wins. A trip still scheduled after departure_at stays open.
func JudgeTicket(f TicketFacts, now time.Time) enums.CheckInOutcome {
	switch {
	case f.TicketTripID != f.SelectedTripID:
		return enums.CheckInWrongTrip
	case f.TripStatus == enums.TripStatusCancelled:
		return enums.CheckInTripCancelled
	case (f.TicketStatus != enums.TicketStatusValid && f.TicketStatus != enums.TicketStatusUsed) || f.BookingStatus == enums.BookingStatusCancelled:
		return enums.CheckInTicketCancelled
	case f.BookingStatus != enums.BookingStatusConfirmed:
		return enums.CheckInNotPaid
	case f.CheckedIn:
		return enums.CheckInAlreadyCheckedIn
	case f.TripStatus == enums.TripStatusDeparted || f.TripStatus == enums.TripStatusCompleted:
		return enums.CheckInDeparted
	case now.Before(CheckInOpensAt(f.DepartureAt)):
		return enums.CheckInTooEarly
	}
	return enums.CheckInValid
}
