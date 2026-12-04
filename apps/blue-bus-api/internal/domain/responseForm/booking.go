package responseForm

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// formatTimePtr formats an optional time; nil stays nil (JSON null).
func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := formatTime(*t)
	return &s
}

type BookingContactResponse struct {
	Phone string `json:"phone" example:"0812345678"`
	Email string `json:"email" example:"somchai@example.com"`
}

// BookingPassengerResponse never carries the whole identity number.
type BookingPassengerResponse struct {
	Position int    `json:"position" example:"1"`
	FullName string `json:"fullName" example:"Somchai Jaidee"`
	IDType   string `json:"idType" example:"national_id" enums:"national_id,passport"`
	IDLast4  string `json:"idLast4" example:"4521"`
}

type BookingSeatResponse struct {
	SeatNo            string `json:"seatNo" example:"1A"`
	PassengerPosition int    `json:"passengerPosition" example:"1"`
	Price             string `json:"price" example:"650.00"`
}

// BookingLegResponse is one trip of a booking; Trip.Price and the seat prices
// are the amounts stored at booking time.
type BookingLegResponse struct {
	Trip     TripResponse          `json:"trip"`
	Seats    []BookingSeatResponse `json:"seats"`
	Subtotal string                `json:"subtotal" example:"1300.00"`
}

// PaymentAttemptResponse is one payment attempt; Status is the shown status.
type PaymentAttemptResponse struct {
	ID            string  `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PB"`
	Status        string  `json:"status" example:"failed" enums:"pending,succeeded,failed,expired,refund_required,refunded"`
	Amount        string  `json:"amount" example:"1300.00"`
	FailureReason *string `json:"failureReason" example:"card_declined" enums:"card_declined,insufficient_funds,bank_unavailable"`
	CreatedAt     string  `json:"createdAt" example:"2026-12-02T18:31:00Z"`
	ResolvedAt    *string `json:"resolvedAt" example:"2026-12-02T18:31:02Z"`
}

// TicketResponse is one e-ticket, for one passenger on one leg.
type TicketResponse struct {
	ID                string `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PC"`
	Status            string `json:"status" example:"valid"`
	PassengerPosition int    `json:"passengerPosition" example:"1"`
	LegIndex          int    `json:"legIndex" example:"0"`
	SeatNo            string `json:"seatNo" example:"1A"`
}

// BookingResponse is a customer's booking. Times are RFC 3339 in UTC;
// ServerTime is the now Status was judged against.
type BookingResponse struct {
	ID         string                     `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	Reference  string                     `json:"reference" example:"K7M2QX"`
	Status     string                     `json:"status" example:"pending_payment"`
	ExpiresAt  string                     `json:"expiresAt" example:"2026-12-02T18:40:00Z"`
	ServerTime string                     `json:"serverTime" example:"2026-12-02T18:30:00Z"`
	Contact    BookingContactResponse     `json:"contact"`
	Passengers []BookingPassengerResponse `json:"passengers"`
	Legs       []BookingLegResponse       `json:"legs"`
	Total      string                     `json:"total" example:"1300.00"`
	// Payments are newest first, [] when none. PaymentStatus summarizes them.
	Payments      []PaymentAttemptResponse `json:"payments"`
	PaymentStatus string                   `json:"paymentStatus" example:"pending" enums:"pending,succeeded,failed,expired,refund_required,refunded"`
	ConfirmedAt   *string                  `json:"confirmedAt" example:"2026-12-02T18:32:00Z"`
	Tickets       []TicketResponse         `json:"tickets"`
}

func NewBookingResponse(v *usecase.BookingView) BookingResponse {
	pax := make([]BookingPassengerResponse, len(v.Passengers))
	for i, p := range v.Passengers {
		pax[i] = BookingPassengerResponse{Position: p.Position, FullName: p.FullName, IDType: string(p.IDType), IDLast4: p.IDLast4}
	}
	legs := make([]BookingLegResponse, len(v.Legs))
	for i, l := range v.Legs {
		seats := make([]BookingSeatResponse, len(l.Seats))
		for j, s := range l.Seats {
			seats[j] = BookingSeatResponse{SeatNo: s.SeatNo, PassengerPosition: s.PassengerPosition, Price: s.Price.StringFixed(2)}
		}
		legs[i] = BookingLegResponse{Trip: NewTripResponse(l.Trip), Seats: seats, Subtotal: l.Subtotal.StringFixed(2)}
	}
	payments := make([]PaymentAttemptResponse, len(v.Payments))
	for i, p := range v.Payments {
		var reason *string
		if p.FailureReason != nil {
			r := string(*p.FailureReason)
			reason = &r
		}
		payments[i] = PaymentAttemptResponse{
			ID: p.PublicID, Status: string(p.Status), Amount: p.Amount.StringFixed(2),
			FailureReason: reason, CreatedAt: formatTime(p.CreatedAt), ResolvedAt: formatTimePtr(p.ResolvedAt),
		}
	}
	tickets := make([]TicketResponse, len(v.Tickets))
	for i, t := range v.Tickets {
		tickets[i] = TicketResponse{
			ID: t.PublicID, Status: string(t.Status), PassengerPosition: t.PassengerPosition,
			LegIndex: t.LegIndex, SeatNo: t.SeatNo,
		}
	}
	return BookingResponse{
		ID:         v.PublicID,
		Reference:  v.Reference,
		Status:     string(v.Status),
		ExpiresAt:  formatTime(v.ExpiresAt),
		ServerTime: formatTime(v.ServerTime),
		Contact:    BookingContactResponse{Phone: v.Phone, Email: v.Email},
		Passengers: pax,
		Legs:       legs,
		Total:      v.Total.StringFixed(2),

		Payments:      payments,
		PaymentStatus: string(v.PaymentStatus),
		ConfirmedAt:   formatTimePtr(v.ConfirmedAt),
		Tickets:       tickets,
	}
}

// CurrentBookingResponse wraps the caller's live booking; Booking is null when
// there is none.
type CurrentBookingResponse struct {
	Booking *BookingResponse `json:"booking"`
}

type BookingData struct {
	Kind string          `json:"kind" example:"booking"`
	Item BookingResponse `json:"item"`
}

// BookingEnvelope documents POST /api/v1/bookings and GET /api/v1/bookings/{bookingId}.
type BookingEnvelope struct {
	APIVersion string      `json:"apiVersion" example:"1.0.0"`
	Data       BookingData `json:"data"`
}

type CurrentBookingData struct {
	Kind string                 `json:"kind" example:"booking.current"`
	Item CurrentBookingResponse `json:"item"`
}

// CurrentBookingEnvelope documents GET /api/v1/bookings/current.
type CurrentBookingEnvelope struct {
	APIVersion string             `json:"apiVersion" example:"1.0.0"`
	Data       CurrentBookingData `json:"data"`
}
