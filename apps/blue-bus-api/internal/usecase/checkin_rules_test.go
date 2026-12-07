package usecase

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestJudgeTicket(t *testing.T) {
	dep := at(10, 0)
	base := TicketFacts{
		TicketTripID: 1, SelectedTripID: 1,
		TicketStatus:  enums.TicketStatusValid,
		BookingStatus: enums.BookingStatusConfirmed,
		TripStatus:    enums.TripStatusScheduled,
		DepartureAt:   dep,
	}
	with := func(fn func(*TicketFacts)) TicketFacts { f := base; fn(&f); return f }
	now := dep.Add(-time.Hour)

	for _, c := range []struct {
		name string
		f    TicketFacts
		now  time.Time
		want enums.CheckInOutcome
	}{
		{"base", base, now, enums.CheckInValid},
		{"other trip", with(func(f *TicketFacts) { f.TicketTripID = 2 }), now, enums.CheckInWrongTrip},
		{"other trip even when cancelled and checked in", with(func(f *TicketFacts) {
			f.TicketTripID = 2
			f.TicketStatus = enums.TicketStatusCancelled
			f.CheckedIn = true
		}), now, enums.CheckInWrongTrip},
		{"trip cancelled", with(func(f *TicketFacts) { f.TripStatus = enums.TripStatusCancelled }), now, enums.CheckInTripCancelled},
		{"trip cancelled and ticket cancelled", with(func(f *TicketFacts) {
			f.TripStatus = enums.TripStatusCancelled
			f.TicketStatus = enums.TicketStatusCancelled
		}), now, enums.CheckInTripCancelled},
		{"ticket cancelled", with(func(f *TicketFacts) { f.TicketStatus = enums.TicketStatusCancelled }), now, enums.CheckInTicketCancelled},
		{"ticket cancelled even when checked in", with(func(f *TicketFacts) {
			f.TicketStatus = enums.TicketStatusCancelled
			f.CheckedIn = true
		}), now, enums.CheckInTicketCancelled},
		{"ticket expired", with(func(f *TicketFacts) { f.TicketStatus = enums.TicketStatusExpired }), now, enums.CheckInTicketCancelled},
		{"booking cancelled", with(func(f *TicketFacts) { f.BookingStatus = enums.BookingStatusCancelled }), now, enums.CheckInTicketCancelled},
		{"booking expired", with(func(f *TicketFacts) { f.BookingStatus = enums.BookingStatusExpired }), now, enums.CheckInNotPaid},
		{"booking pending payment", with(func(f *TicketFacts) { f.BookingStatus = enums.BookingStatusPendingPayment }), now, enums.CheckInNotPaid},
		{"checked in", with(func(f *TicketFacts) {
			f.TicketStatus = enums.TicketStatusUsed
			f.CheckedIn = true
		}), now, enums.CheckInAlreadyCheckedIn},
		{"trip departed", with(func(f *TicketFacts) { f.TripStatus = enums.TripStatusDeparted }), now, enums.CheckInDeparted},
		{"trip completed", with(func(f *TicketFacts) { f.TripStatus = enums.TripStatusCompleted }), now, enums.CheckInDeparted},
		{"just before opening", base, dep.Add(-2*time.Hour - time.Nanosecond), enums.CheckInTooEarly},
		{"exactly at opening", base, dep.Add(-2 * time.Hour), enums.CheckInValid},
		{"overdue but still scheduled", base, dep.Add(30 * time.Minute), enums.CheckInValid},
		{"checked in and departed", with(func(f *TicketFacts) {
			f.CheckedIn = true
			f.TripStatus = enums.TripStatusDeparted
		}), now, enums.CheckInAlreadyCheckedIn},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := JudgeTicket(c.f, c.now); got != c.want {
				t.Fatalf("got %s, want %s", got, c.want)
			}
		})
	}
}
