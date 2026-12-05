package usecase

import (
	"context"
	"errors"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/ticketpdf"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

var errBadTicketLeg = errors.New("ticket leg index out of range")

type ticketUsecase struct {
	bookings BookingUsecase
	now      clock.Clock
	render   func(ticketpdf.Document) ([]byte, error)
}

func NewTicketUsecase(d TicketDeps) TicketUsecase {
	return &ticketUsecase{bookings: d.Bookings, now: d.Clock, render: ticketpdf.Render}
}

func (u *ticketUsecase) TicketsPDF(ctx context.Context, in TicketsPDFInput) (*TicketsPDF, error) {
	var (
		v   *BookingView
		err error
	)
	switch in.Role {
	case enums.RoleCustomer:
		v, err = u.bookings.GetBooking(ctx, in.UserID, in.BookingPublicID)
	case enums.RoleAdmin:
		v, err = u.bookings.GetBookingAny(ctx, in.BookingPublicID)
	default:
		return nil, apperror.ErrForbidden
	}
	if err != nil {
		return nil, err
	}
	if len(v.Tickets) == 0 {
		return nil, apperror.ErrTicketsNotAvailable
	}

	names := make(map[int]string, len(v.Passengers))
	for _, p := range v.Passengers {
		names[p.Position] = p.FullName
	}
	doc := ticketpdf.Document{Lang: in.Lang, Reference: v.Reference, IssuedAt: u.now(), Tickets: make([]ticketpdf.Ticket, 0, len(v.Tickets))}
	for _, t := range v.Tickets {
		if t.LegIndex < 0 || t.LegIndex >= len(v.Legs) {
			return nil, apperror.Internal(errBadTicketLeg)
		}
		trip := v.Legs[t.LegIndex].Trip
		tk := ticketpdf.Ticket{
			Seat: t.SeatNo, Passenger: names[t.PassengerPosition], LegIndex: t.LegIndex, Status: t.Status,
			Origin: station(trip.Origin), Destination: station(trip.Destination),
			DepartureAt: trip.DepartureAt, ArrivalAt: trip.ArrivalAt, BusType: trip.BusType, Layout: trip.Layout,
		}
		if t.QRToken != nil {
			tk.QRToken = *t.QRToken
		}
		doc.Tickets = append(doc.Tickets, tk)
	}
	content, err := u.render(doc)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &TicketsPDF{Filename: "bluebus-" + v.Reference + ".pdf", Content: content}, nil
}

func station(s StationRef) ticketpdf.Station {
	return ticketpdf.Station{NameTH: s.NameTH, NameEN: s.NameEN, Province: s.Province}
}
