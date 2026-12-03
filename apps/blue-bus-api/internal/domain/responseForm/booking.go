package responseForm

import "github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"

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
