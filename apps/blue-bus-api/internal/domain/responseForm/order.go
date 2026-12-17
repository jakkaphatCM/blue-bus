package responseForm

import "github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"

// OrderBookingResponse is one booking of an order: one trip with its seats
// (bus order) and its own passengers. Trip.Price and the seat prices are the
// amounts stored at booking time; Total is this booking's share of the order.
// RequestDeadline is 24 hours before this booking's departure. Refund is
// null until this booking is refunded. CancellationReason is null until the
// booking is cancelled; TripCancelled is true when this booking's own trip is
// cancelled (see BookingResponse).
type OrderBookingResponse struct {
	ID              string                     `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	Reference       string                     `json:"reference" example:"K7M2QX"`
	Status          string                     `json:"status" example:"pending_payment" enums:"pending_payment,confirmed,expired,cancelled,completed"`
	Trip            TripResponse               `json:"trip"`
	Seats           []BookingSeatResponse      `json:"seats"`
	Passengers      []BookingPassengerResponse `json:"passengers"`
	Total           string                     `json:"total" example:"1300.00"`
	RequestDeadline string                     `json:"requestDeadline" example:"2026-12-02T01:00:00Z"`
	Refund          *BookingRefundResponse     `json:"refund"`

	CancellationReason *string `json:"cancellationReason" example:"trip_cancelled" enums:"customer,replaced,request_approved,admin,trip_cancelled"`
	TripCancelled      bool    `json:"tripCancelled" example:"false"`
}

// OrderCancellationResponse says whether the owner may cancel the unpaid
// order now. Reason is null when allowed.
type OrderCancellationResponse struct {
	Allowed bool    `json:"allowed" example:"true"`
	Reason  *string `json:"reason" example:"payment_in_progress" enums:"payment_in_progress,not_cancellable"`
}

// OrderResponse is a customer's order: one checkout (hold, deadline, total
// and payment attempts) with one booking per trip, in departure order. Times
// are RFC 3339 in UTC; CreatedAt is when the order was placed and ServerTime
// the now Status was judged against.
// Payments are the order's attempts, newest first, with their shown status;
// PaymentStatus is the order-level summary. PaymentGateway is the API's
// configured gateway, which decides the pay form and the payment request's
// fields.
type OrderResponse struct {
	ID         string                 `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PE"`
	Status     string                 `json:"status" example:"pending_payment" enums:"pending_payment,paid,expired,cancelled"`
	CreatedAt  string                 `json:"createdAt" example:"2026-12-02T18:30:00Z"`
	ExpiresAt  string                 `json:"expiresAt" example:"2026-12-02T18:40:00Z"`
	ServerTime string                 `json:"serverTime" example:"2026-12-02T18:30:00Z"`
	Contact    BookingContactResponse `json:"contact"`
	Total      string                 `json:"total" example:"2600.00"`

	PaidAt             *string                   `json:"paidAt" example:"2026-12-02T18:32:00Z"`
	CancelledAt        *string                   `json:"cancelledAt" example:"2026-12-02T18:35:00Z"`
	CancellationReason *string                   `json:"cancellationReason" example:"customer" enums:"customer,replaced,trip_cancelled"`
	Cancellation       OrderCancellationResponse `json:"cancellation"`

	Bookings       []OrderBookingResponse   `json:"bookings"`
	Payments       []PaymentAttemptResponse `json:"payments"`
	PaymentStatus  string                   `json:"paymentStatus" example:"pending" enums:"pending,succeeded,failed,expired,refund_required,refunded"`
	PaymentGateway string                   `json:"paymentGateway" example:"omise" enums:"simulator,omise"`
}

func newOrderBookingResponse(b usecase.OrderBookingView) OrderBookingResponse {
	seats := make([]BookingSeatResponse, len(b.Seats))
	for i, s := range b.Seats {
		seats[i] = BookingSeatResponse{SeatNo: s.SeatNo, PassengerPosition: s.PassengerPosition, Price: s.Price.StringFixed(2)}
	}
	pax := make([]BookingPassengerResponse, len(b.Passengers))
	for i, p := range b.Passengers {
		pax[i] = BookingPassengerResponse{Position: p.Position, FullName: p.FullName, IDType: string(p.IDType), IDLast4: p.IDLast4}
	}
	return OrderBookingResponse{
		ID: b.PublicID, Reference: b.Reference, Status: string(b.Status), Trip: NewTripResponse(b.Trip),
		Seats: seats, Passengers: pax, Total: b.Total.StringFixed(2),
		RequestDeadline: formatTime(b.RequestDeadline), Refund: newBookingRefundResponse(b.Refund),
		CancellationReason: nilIfEmpty(derefReason(b.CancellationReason)), TripCancelled: b.TripCancelled,
	}
}

// NewOrderResponse maps an order view; gateway is the configured payment
// gateway.
func NewOrderResponse(v *usecase.OrderView, gateway string) OrderResponse {
	bookings := make([]OrderBookingResponse, len(v.Bookings))
	for i, b := range v.Bookings {
		bookings[i] = newOrderBookingResponse(b)
	}
	payments := make([]PaymentAttemptResponse, len(v.Payments))
	for i := range v.Payments {
		payments[i] = NewPaymentAttemptResponse(&v.Payments[i])
	}
	return OrderResponse{
		ID:         v.PublicID,
		Status:     string(v.Status),
		CreatedAt:  formatTime(v.CreatedAt),
		ExpiresAt:  formatTime(v.ExpiresAt),
		ServerTime: formatTime(v.ServerTime),
		Contact:    BookingContactResponse{Phone: v.Phone, Email: v.Email},
		Total:      v.Total.StringFixed(2),

		PaidAt:             formatTimePtr(v.PaidAt),
		CancelledAt:        formatTimePtr(v.CancelledAt),
		CancellationReason: nilIfEmpty(derefReason(v.CancellationReason)),
		Cancellation:       OrderCancellationResponse{Allowed: v.Cancellation.Allowed, Reason: nilIfEmpty(v.Cancellation.Reason)},

		Bookings:       bookings,
		Payments:       payments,
		PaymentStatus:  string(v.PaymentStatus),
		PaymentGateway: gateway,
	}
}

type OrderData struct {
	Kind string        `json:"kind" example:"order"`
	Item OrderResponse `json:"item"`
}

// OrderEnvelope documents POST /api/v1/orders, GET /api/v1/orders/{orderId}
// and POST /api/v1/orders/{orderId}/cancel.
type OrderEnvelope struct {
	APIVersion string    `json:"apiVersion" example:"1.0.0"`
	Data       OrderData `json:"data"`
}

// CurrentOrderResponse wraps the caller's live order; Order is null when
// there is none.
type CurrentOrderResponse struct {
	Order *OrderResponse `json:"order"`
}

type CurrentOrderData struct {
	Kind string               `json:"kind" example:"order.current"`
	Item CurrentOrderResponse `json:"item"`
}

// CurrentOrderEnvelope documents GET /api/v1/orders/current.
type CurrentOrderEnvelope struct {
	APIVersion string           `json:"apiVersion" example:"1.0.0"`
	Data       CurrentOrderData `json:"data"`
}
