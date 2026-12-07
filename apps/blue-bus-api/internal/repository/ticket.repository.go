package repository

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// TicketContextRow is a ticket with its booking item, passenger, booking and
// the public ID of the trip it is for.
type TicketContextRow struct {
	Ticket       models.Ticket
	Item         models.BookingItem
	Passenger    models.BookingPassenger
	Booking      models.Booking
	TripPublicID string
}

// TicketRepository reads and writes e-tickets (one per booking item).
type TicketRepository interface {
	CreateMany(ctx context.Context, ts []models.Ticket) error
	// ListByBooking lists the booking's tickets ordered by booking_item_id.
	ListByBooking(ctx context.Context, bookingID uint) ([]models.Ticket, error)
	// CancelByBooking sets every non-cancelled ticket of the booking to
	// cancelled and returns how many it changed.
	CancelByBooking(ctx context.Context, bookingID uint) (int64, error)
	// ListByPublicIDs returns the tickets with the given public IDs (unknown
	// IDs are skipped, order unspecified).
	ListByPublicIDs(ctx context.Context, publicIDs []string) ([]models.Ticket, error)
	// MarkUsed sets the listed tickets that are still valid to used.
	MarkUsed(ctx context.Context, ids []uint) error
	// FindContext returns the ticket with its item, passenger, booking and
	// trip public ID, or ErrNotFound. No lock.
	FindContext(ctx context.Context, ticketID uint) (*TicketContextRow, error)
}
