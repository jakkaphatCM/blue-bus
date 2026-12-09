package usecase

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ticketqr"
)

func TestAddPaymentsAndTickets_QRToken(t *testing.T) {
	secret := []byte("unit-test-ticket-qr-secret-32-bytes!")
	statuses := []enums.TicketStatus{
		enums.TicketStatusValid, enums.TicketStatusUsed, enums.TicketStatusCancelled, enums.TicketStatusExpired,
	}
	ids := []string{
		"01JDX3M8Q5Z7K2V9W4Y6T1R0P1", "01JDX3M8Q5Z7K2V9W4Y6T1R0P2",
		"01JDX3M8Q5Z7K2V9W4Y6T1R0P3", "01JDX3M8Q5Z7K2V9W4Y6T1R0P4",
	}
	var ps []models.BookingPassenger
	var items []models.BookingItem
	var tickets []models.Ticket
	for i, st := range statuses {
		ps = append(ps, models.BookingPassenger{ID: uint(i + 1), Position: i + 1})
		items = append(items, models.BookingItem{ID: uint(i + 1), PassengerID: uint(i + 1), SeatNo: "1A"})
		tickets = append(tickets, models.Ticket{ID: uint(i + 1), PublicID: ids[i], BookingItemID: uint(i + 1), Status: st})
	}
	v := &BookingView{}
	addPaymentsAndTickets(v, &models.Booking{}, &models.Order{}, nil, ps, items, tickets, nil, secret, time.Now())

	if len(v.Tickets) != 4 {
		t.Fatalf("tickets = %d, want 4", len(v.Tickets))
	}
	for i, tk := range v.Tickets {
		if i < 2 {
			if tk.QRToken == nil {
				t.Fatalf("%s ticket has no token", statuses[i])
			}
			got, err := ticketqr.Verify(secret, *tk.QRToken)
			if err != nil || got != ids[i] {
				t.Errorf("%s token verifies to %q, %v; want %q", statuses[i], got, err, ids[i])
			}
		} else if tk.QRToken != nil {
			t.Errorf("%s ticket has token %q, want nil", statuses[i], *tk.QRToken)
		}
	}
}
