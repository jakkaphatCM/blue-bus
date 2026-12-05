package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/ticketpdf"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// fakeBookingUC is a BookingUsecase that serves one view and records which
// read the ticket usecase chose.
type fakeBookingUC struct {
	BookingUsecase
	view     *BookingView
	err      error
	gotOwner uint
	gotAny   bool
	gotID    string
}

func (f *fakeBookingUC) GetBooking(_ context.Context, userID uint, id string) (*BookingView, error) {
	f.gotOwner, f.gotID = userID, id
	return f.view, f.err
}

func (f *fakeBookingUC) GetBookingAny(_ context.Context, id string) (*BookingView, error) {
	f.gotAny, f.gotID = true, id
	return f.view, f.err
}

func ticketView() *BookingView {
	en := "Mo Chit 2"
	ref := StationRef{NameTH: "หมอชิต 2", NameEN: &en, Province: "กรุงเทพมหานคร"}
	dst := StationRef{NameTH: "บขส. 2", Province: "เชียงใหม่"}
	dep := time.Date(2026, 12, 12, 13, 0, 0, 0, time.UTC)
	tok := "BBT1.X.Y"
	return &BookingView{
		PublicID: "b1", Reference: "BB-ABC123",
		Passengers: []BookingPassengerView{{Position: 1, FullName: "Ann"}, {Position: 2, FullName: "Bob"}},
		Legs: []BookingLegView{{Trip: TripSummary{
			DepartureAt: dep, ArrivalAt: dep.Add(9 * time.Hour), BusType: enums.BusType("vip"),
			Layout: enums.LayoutTemplate("2+2"), Origin: ref, Destination: dst,
		}}},
		Tickets: []TicketView{
			{PublicID: "t1", Status: enums.TicketStatusValid, PassengerPosition: 2, LegIndex: 0, SeatNo: "2B", QRToken: &tok},
			{PublicID: "t2", Status: enums.TicketStatusCancelled, PassengerPosition: 1, LegIndex: 0, SeatNo: "1A"},
		},
	}
}

func newTicketUC(f *fakeBookingUC, render func(ticketpdf.Document) ([]byte, error)) TicketUsecase {
	u := NewTicketUsecase(TicketDeps{Bookings: f, Clock: func() time.Time { return testNow }}).(*ticketUsecase)
	if render != nil {
		u.render = render
	}
	return u
}

func TestTicketsPDF_CustomerUsesOwnerRead(t *testing.T) {
	f := &fakeBookingUC{view: ticketView()}
	out, err := newTicketUC(f, nil).TicketsPDF(t.Context(), TicketsPDFInput{UserID: 7, Role: enums.RoleCustomer, BookingPublicID: "b1", Lang: ticketpdf.LangTH})
	if err != nil {
		t.Fatal(err)
	}
	if f.gotAny || f.gotOwner != 7 || f.gotID != "b1" {
		t.Errorf("owner read = %+v", f)
	}
	if out.Filename != "bluebus-BB-ABC123.pdf" || len(out.Content) < 4 || string(out.Content[:4]) != "%PDF" {
		t.Errorf("out = %q %d bytes", out.Filename, len(out.Content))
	}
}

func TestTicketsPDF_AdminUsesAnyRead(t *testing.T) {
	f := &fakeBookingUC{view: ticketView()}
	_, err := newTicketUC(f, nil).TicketsPDF(t.Context(), TicketsPDFInput{UserID: 1, Role: enums.RoleAdmin, BookingPublicID: "b1", Lang: ticketpdf.LangEN})
	if err != nil || !f.gotAny {
		t.Fatalf("err=%v gotAny=%v", err, f.gotAny)
	}
}

func TestTicketsPDF_StaffForbidden(t *testing.T) {
	f := &fakeBookingUC{view: ticketView()}
	_, err := newTicketUC(f, nil).TicketsPDF(t.Context(), TicketsPDFInput{Role: enums.RoleStaff, BookingPublicID: "b1"})
	if !errors.Is(err, apperror.ErrForbidden) || f.gotAny || f.gotID != "" {
		t.Errorf("err=%v read=%+v", err, f)
	}
}

func TestTicketsPDF_NoTickets(t *testing.T) {
	v := ticketView()
	v.Tickets = nil
	_, err := newTicketUC(&fakeBookingUC{view: v}, nil).TicketsPDF(t.Context(), TicketsPDFInput{Role: enums.RoleAdmin, BookingPublicID: "b1"})
	if !errors.Is(err, apperror.ErrTicketsNotAvailable) {
		t.Errorf("err = %v", err)
	}
}

func TestTicketsPDF_ReadErrorPassesThrough(t *testing.T) {
	_, err := newTicketUC(&fakeBookingUC{err: apperror.ErrBookingNotFound}, nil).TicketsPDF(t.Context(), TicketsPDFInput{Role: enums.RoleCustomer, BookingPublicID: "x"})
	if !errors.Is(err, apperror.ErrBookingNotFound) {
		t.Errorf("err = %v", err)
	}
}

func TestTicketsPDF_DocumentMapping(t *testing.T) {
	var got ticketpdf.Document
	render := func(d ticketpdf.Document) ([]byte, error) { got = d; return []byte("%PDF-x"), nil }
	_, err := newTicketUC(&fakeBookingUC{view: ticketView()}, render).TicketsPDF(t.Context(), TicketsPDFInput{Role: enums.RoleAdmin, BookingPublicID: "b1", Lang: ticketpdf.LangEN})
	if err != nil {
		t.Fatal(err)
	}
	if got.Lang != ticketpdf.LangEN || got.Reference != "BB-ABC123" || !got.IssuedAt.Equal(testNow) || len(got.Tickets) != 2 {
		t.Fatalf("doc = %+v", got)
	}
	a, b := got.Tickets[0], got.Tickets[1]
	if a.Seat != "2B" || a.Passenger != "Bob" || a.QRToken != "BBT1.X.Y" || a.Status != enums.TicketStatusValid {
		t.Errorf("first = %+v", a)
	}
	if b.Seat != "1A" || b.Passenger != "Ann" || b.QRToken != "" || b.Status != enums.TicketStatusCancelled {
		t.Errorf("second = %+v", b)
	}
	if a.Origin.NameTH != "หมอชิต 2" || a.Origin.NameEN == nil || a.Destination.Province != "เชียงใหม่" ||
		a.DepartureAt.IsZero() || a.ArrivalAt.IsZero() || a.BusType != "vip" || a.Layout != "2+2" {
		t.Errorf("trip facts = %+v", a)
	}
}

func TestTicketsPDF_RenderErrorIsInternal(t *testing.T) {
	render := func(ticketpdf.Document) ([]byte, error) { return nil, errors.New("boom") }
	_, err := newTicketUC(&fakeBookingUC{view: ticketView()}, render).TicketsPDF(t.Context(), TicketsPDFInput{Role: enums.RoleAdmin, BookingPublicID: "b1"})
	var ae *apperror.AppError
	if !errors.As(err, &ae) || ae.Status != 500 {
		t.Errorf("err = %v", err)
	}
}
