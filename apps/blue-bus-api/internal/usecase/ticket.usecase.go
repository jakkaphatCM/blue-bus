package usecase

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/ticketpdf"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// TicketsPDFInput asks for the PDF of one booking's tickets.
type TicketsPDFInput struct {
	UserID          uint
	Role            enums.Role
	BookingPublicID string
	Lang            ticketpdf.Lang
}

// TicketsPDF is a rendered document and the file name to offer it under.
type TicketsPDF struct {
	Filename string
	Content  []byte
}

// TicketUsecase renders e-tickets.
type TicketUsecase interface {
	// TicketsPDF renders every ticket of the booking, one per page. A customer
	// gets only their own booking (another's is ErrBookingNotFound), an admin
	// any booking, staff ErrForbidden. A booking with no tickets is
	// ErrTicketsNotAvailable.
	TicketsPDF(ctx context.Context, in TicketsPDFInput) (*TicketsPDF, error)
}

// TicketDeps are the ticket usecase's dependencies.
type TicketDeps struct {
	Bookings BookingUsecase
	Clock    clock.Clock
}
