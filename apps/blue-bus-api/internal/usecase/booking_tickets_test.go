package usecase

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ticketqr"
)

func TestAddPaymentAndTickets_QRToken(t *testing.T) {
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
	addPaymentAndTickets(v, &models.Booking{}, &models.Order{}, nil, nil, ps, items, tickets, nil, secret, time.Now())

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

// The booking's payment part comes from its order: the order's newest
// attempt is the latest status, and the booking's own refund wins over the
// order's succeeded payment.
func TestAddPaymentAndTickets_PaymentFromOrder(t *testing.T) {
	now := time.Date(2026, 12, 9, 3, 0, 0, 0, time.UTC)
	paid := &models.Order{PublicID: "01ORDER", Status: enums.OrderStatusPaid, ExpiresAt: now.Add(-time.Minute)}
	pending := &models.Order{PublicID: "01ORDER", Status: enums.OrderStatusPendingPayment, ExpiresAt: now.Add(time.Minute)}
	succeeded := []models.Payment{{Status: enums.PaymentStatusSucceeded}, {Status: enums.PaymentStatusFailed}}
	refundedAt := now.Add(-time.Hour)
	refund := &models.BookingRefund{Amount: decimal.RequireFromString("1300.00"), CreatedAt: refundedAt}

	for _, tc := range []struct {
		name         string
		order        *models.Order
		ps           []models.Payment
		refund       *models.BookingRefund
		want, latest enums.PaymentStatus // latest "" means nil
	}{
		{"no attempt", pending, nil, nil, enums.PaymentStatusPending, ""},
		{"failed attempt", pending, []models.Payment{{Status: enums.PaymentStatusFailed}}, nil, enums.PaymentStatusFailed, enums.PaymentStatusFailed},
		{"pending attempt past the deadline", &models.Order{Status: enums.OrderStatusPendingPayment, ExpiresAt: now},
			[]models.Payment{{Status: enums.PaymentStatusPending}}, nil, enums.PaymentStatusExpired, enums.PaymentStatusExpired},
		{"paid", paid, succeeded, nil, enums.PaymentStatusSucceeded, enums.PaymentStatusSucceeded},
		{"paid, this booking refunded", paid, succeeded, refund, enums.PaymentStatusRefunded, enums.PaymentStatusSucceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := &BookingView{}
			addPaymentAndTickets(v, &models.Booking{}, tc.order, tc.ps, tc.refund, nil, nil, nil, nil, nil, now)
			if v.OrderID != tc.order.PublicID || v.PaymentStatus != tc.want {
				t.Errorf("order %q payment status %s, want %q %s", v.OrderID, v.PaymentStatus, tc.order.PublicID, tc.want)
			}
			switch {
			case tc.latest == "" && v.LatestPaymentStatus != nil:
				t.Errorf("latest = %s, want nil", *v.LatestPaymentStatus)
			case tc.latest != "" && (v.LatestPaymentStatus == nil || *v.LatestPaymentStatus != tc.latest):
				t.Errorf("latest = %v, want %s", v.LatestPaymentStatus, tc.latest)
			}
			if tc.refund == nil {
				if v.Refund != nil {
					t.Errorf("refund = %+v, want nil", v.Refund)
				}
			} else if v.Refund == nil || v.Refund.Amount.StringFixed(2) != "1300.00" || !v.Refund.RefundedAt.Equal(refundedAt) {
				t.Errorf("refund = %+v, want 1300.00 at %s", v.Refund, refundedAt)
			}
		})
	}
}
