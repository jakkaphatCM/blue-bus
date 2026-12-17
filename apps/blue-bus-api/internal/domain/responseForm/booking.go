package responseForm

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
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
	FailureReason *string `json:"failureReason" example:"card_declined" enums:"card_declined,insufficient_funds,bank_unavailable,expired_card,payment_cancelled"`
	CreatedAt     string  `json:"createdAt" example:"2026-12-02T18:31:00Z"`
	ResolvedAt    *string `json:"resolvedAt" example:"2026-12-02T18:31:02Z"`
	// AuthorizeURI is where the browser completes 3-D Secure while a gateway
	// attempt waits for it; null otherwise.
	AuthorizeURI *string `json:"authorizeUri" example:"https://api.omise.co/payments/paym_test_5xyz/authorize"`
}

// TicketResponse is one e-ticket, for one passenger on one leg.
type TicketResponse struct {
	ID                string `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PC"`
	Status            string `json:"status" example:"valid"`
	PassengerPosition int    `json:"passengerPosition" example:"1"`
	LegIndex          int    `json:"legIndex" example:"0"`
	SeatNo            string `json:"seatNo" example:"1A"`
	// QRToken is null for cancelled and expired tickets.
	QRToken *string `json:"qrToken" example:"BBT1.01JDX3M8Q5Z7K2V9W4Y6T1R0PC.ABCDEFGHIJKLMNOPQRSTUVWXYZ"`
	// CheckedInAt is when Staff checked the ticket in, null until then.
	CheckedInAt *string `json:"checkedInAt" example:"2026-12-03T00:40:00Z"`
}

// BookingRefundResponse is one booking's own refund: its total, returned from
// the order's payment.
type BookingRefundResponse struct {
	Amount     string `json:"amount" example:"1300.00"`
	RefundedAt string `json:"refundedAt" example:"2026-12-04T02:00:00Z"`
}

func newBookingRefundResponse(r *usecase.BookingRefundView) *BookingRefundResponse {
	if r == nil {
		return nil
	}
	return &BookingRefundResponse{Amount: r.Amount.StringFixed(2), RefundedAt: formatTime(r.RefundedAt)}
}

// PendingOrderBookingResponse is another booking of the same order.
type PendingOrderBookingResponse struct {
	Reference string `json:"reference" example:"P4R9TB"`
	Total     string `json:"total" example:"1300.00"`
}

// PendingOrderResponse is what one payment of the booking's order covers,
// present only while the order awaits payment: the order's total and its
// other bookings ([] for a one-way order).
type PendingOrderResponse struct {
	Total  string                        `json:"total" example:"2600.00"`
	Others []PendingOrderBookingResponse `json:"others"`
}

func newPendingOrderResponse(p *usecase.PendingOrderView) *PendingOrderResponse {
	if p == nil {
		return nil
	}
	others := make([]PendingOrderBookingResponse, len(p.Others))
	for i, o := range p.Others {
		others[i] = PendingOrderBookingResponse{Reference: o.Reference, Total: o.Total.StringFixed(2)}
	}
	return &PendingOrderResponse{Total: p.Total.StringFixed(2), Others: others}
}

func paymentStatusPtr(s *enums.PaymentStatus) *string {
	if s == nil {
		return nil
	}
	v := string(*s)
	return &v
}

// BookingResponse is a customer's booking. Times are RFC 3339 in UTC;
// ServerTime is the now Status was judged against. The payment attempts live
// on the order (OrderID): PaymentStatus is this booking's summary (refunded
// once its own refund exists), LatestPaymentStatus the shown status of the
// order's newest attempt (null when none) and Refund this booking's refund
// (null when none). PendingOrder is null unless the order awaits payment.
type BookingResponse struct {
	ID         string                     `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	Reference  string                     `json:"reference" example:"K7M2QX"`
	OrderID    string                     `json:"orderId" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PE"`
	Status     string                     `json:"status" example:"pending_payment"`
	ExpiresAt  string                     `json:"expiresAt" example:"2026-12-02T18:40:00Z"`
	ServerTime string                     `json:"serverTime" example:"2026-12-02T18:30:00Z"`
	Contact    BookingContactResponse     `json:"contact"`
	Passengers []BookingPassengerResponse `json:"passengers"`
	Legs       []BookingLegResponse       `json:"legs"`
	Total      string                     `json:"total" example:"1300.00"`

	PaymentStatus       string                 `json:"paymentStatus" example:"pending" enums:"pending,succeeded,failed,expired,refund_required,refunded"`
	LatestPaymentStatus *string                `json:"latestPaymentStatus" example:"failed" enums:"pending,succeeded,failed,expired,refund_required,refunded"`
	Refund              *BookingRefundResponse `json:"refund"`
	PendingOrder        *PendingOrderResponse  `json:"pendingOrder"`
	ConfirmedAt         *string                `json:"confirmedAt" example:"2026-12-02T18:32:00Z"`
	Tickets             []TicketResponse       `json:"tickets"`

	CancelledAt        *string              `json:"cancelledAt" example:"2026-12-02T18:35:00Z"`
	CancellationReason *string              `json:"cancellationReason" example:"customer" enums:"customer,replaced,request_approved,admin,trip_cancelled"`
	Cancellation       CancellationResponse `json:"cancellation"`
	// TripCancelled is true when this booking's own trip is cancelled. A
	// booking cancelled with its pending order, because the other booking's
	// trip was cancelled, has cancellationReason trip_cancelled and
	// tripCancelled false.
	TripCancelled bool `json:"tripCancelled" example:"false"`
	// CancelledWith is the other booking of the order whose own trip the
	// operator cancelled; null unless this booking was cancelled with its order.
	CancelledWith *CancelledWithResponse `json:"cancelledWith"`
}

// CancellationRequestResponse is a booking's newest cancellation request;
// Status is the shown status.
type CancellationRequestResponse struct {
	ID           string  `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PD"`
	Status       string  `json:"status" example:"pending" enums:"pending,approved,rejected,withdrawn,lapsed"`
	Reason       string  `json:"reason" example:"change_of_plans" enums:"change_of_plans,illness_emergency,wrong_booking,other"`
	Note         *string `json:"note" example:"Family emergency"`
	CreatedAt    string  `json:"createdAt" example:"2026-12-02T18:30:00Z"`
	DecidedAt    *string `json:"decidedAt" example:"2026-12-02T19:00:00Z"`
	DecisionNote *string `json:"decisionNote" example:"Approved"`
}

// CancellationResponse is what the owner may do about cancelling now. Kind
// and Reason are null when not applicable (an unpaid booking has no action of
// its own: it is cancelled with its order); Deadline is set only while a
// request can still be sent; RequestDeadline is always first departure - 24h.
type CancellationResponse struct {
	Kind            *string                      `json:"kind" example:"request" enums:"request"`
	Allowed         bool                         `json:"allowed" example:"true"`
	Reason          *string                      `json:"reason" example:"past_cutoff" enums:"payment_in_progress,checked_in,departed,request_rejected,request_pending,past_cutoff,not_cancellable"`
	Deadline        *string                      `json:"deadline" example:"2026-12-02T01:00:00Z"`
	RequestDeadline string                       `json:"requestDeadline" example:"2026-12-02T01:00:00Z"`
	Request         *CancellationRequestResponse `json:"request"`
}

func nilIfEmpty[T ~string](s T) *string {
	if s == "" {
		return nil
	}
	v := string(s)
	return &v
}

func newCancellationResponse(c usecase.CancellationView) CancellationResponse {
	r := CancellationResponse{
		Kind: nilIfEmpty(c.Kind), Allowed: c.Allowed, Reason: nilIfEmpty(c.Reason),
		Deadline: formatTimePtr(c.Deadline), RequestDeadline: formatTime(c.RequestDeadline),
	}
	if q := c.Request; q != nil {
		rr := newCancellationRequestResponse(*q)
		r.Request = &rr
	}
	return r
}

func newCancellationRequestResponse(q usecase.CancellationRequestView) CancellationRequestResponse {
	return CancellationRequestResponse{
		ID: q.PublicID, Status: string(q.Status), Reason: string(q.Reason), Note: q.Note,
		CreatedAt: formatTime(q.CreatedAt), DecidedAt: formatTimePtr(q.DecidedAt), DecisionNote: q.DecisionNote,
	}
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
	tickets := make([]TicketResponse, len(v.Tickets))
	for i, t := range v.Tickets {
		tickets[i] = TicketResponse{
			ID: t.PublicID, Status: string(t.Status), PassengerPosition: t.PassengerPosition,
			LegIndex: t.LegIndex, SeatNo: t.SeatNo, QRToken: t.QRToken, CheckedInAt: formatTimePtr(t.CheckedInAt),
		}
	}
	return BookingResponse{
		ID:         v.PublicID,
		Reference:  v.Reference,
		OrderID:    v.OrderID,
		Status:     string(v.Status),
		ExpiresAt:  formatTime(v.ExpiresAt),
		ServerTime: formatTime(v.ServerTime),
		Contact:    BookingContactResponse{Phone: v.Phone, Email: v.Email},
		Passengers: pax,
		Legs:       legs,
		Total:      v.Total.StringFixed(2),

		PaymentStatus:       string(v.PaymentStatus),
		LatestPaymentStatus: paymentStatusPtr(v.LatestPaymentStatus),
		Refund:              newBookingRefundResponse(v.Refund),
		PendingOrder:        newPendingOrderResponse(v.PendingOrder),
		ConfirmedAt:         formatTimePtr(v.ConfirmedAt),
		Tickets:             tickets,

		CancelledAt:        formatTimePtr(v.CancelledAt),
		CancellationReason: nilIfEmpty(derefReason(v.CancellationReason)),
		Cancellation:       newCancellationResponse(v.Cancellation),
		TripCancelled:      v.TripCancelled,
		CancelledWith:      newCancelledWithResponse(v.CancelledWith),
	}
}

func derefReason(r *enums.CancellationReason) enums.CancellationReason {
	if r == nil {
		return ""
	}
	return *r
}

type BookingData struct {
	Kind string          `json:"kind" example:"booking"`
	Item BookingResponse `json:"item"`
}

// BookingEnvelope documents GET /api/v1/bookings/{bookingId} and the
// cancellation-request routes.
type BookingEnvelope struct {
	APIVersion string      `json:"apiVersion" example:"1.0.0"`
	Data       BookingData `json:"data"`
}

// BookingSummaryTripResponse is a listed leg's trip: times and stations only.
type BookingSummaryTripResponse struct {
	ID          string             `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	DepartureAt string             `json:"departureAt" example:"2026-12-03T01:00:00Z"`
	ArrivalAt   string             `json:"arrivalAt" example:"2026-12-03T05:00:00Z"`
	Origin      StationRefResponse `json:"origin"`
	Destination StationRefResponse `json:"destination"`
}

type BookingSummaryLegResponse struct {
	LegIndex int                        `json:"legIndex" example:"0"`
	Trip     BookingSummaryTripResponse `json:"trip"`
}

// BookingSummaryResponse is one row of the caller's booking list. It carries
// no passengers, contact, seats or tickets. LatestPaymentStatus is the shown
// status of the order's newest attempt, null when there is none;
// PendingOrder is null unless the order awaits payment.
type BookingSummaryResponse struct {
	ID                  string                      `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	Reference           string                      `json:"reference" example:"K7M2QX"`
	OrderID             string                      `json:"orderId" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PE"`
	Status              string                      `json:"status" example:"pending_payment"`
	ExpiresAt           string                      `json:"expiresAt" example:"2026-12-02T18:40:00Z"`
	CreatedAt           string                      `json:"createdAt" example:"2026-12-02T18:30:00Z"`
	FirstDepartureAt    string                      `json:"firstDepartureAt" example:"2026-12-03T01:00:00Z"`
	LastArrivalAt       string                      `json:"lastArrivalAt" example:"2026-12-03T05:00:00Z"`
	ServerTime          string                      `json:"serverTime" example:"2026-12-02T18:30:00Z"`
	PassengerCount      int                         `json:"passengerCount" example:"2"`
	Total               string                      `json:"total" example:"1300.00"`
	PaymentStatus       string                      `json:"paymentStatus" example:"pending" enums:"pending,succeeded,failed,expired,refund_required,refunded"`
	LatestPaymentStatus *string                     `json:"latestPaymentStatus" example:"failed" enums:"pending,succeeded,failed,expired,refund_required,refunded"`
	PendingOrder        *PendingOrderResponse       `json:"pendingOrder"`
	Legs                []BookingSummaryLegResponse `json:"legs"`
	// CancellationRequestPending is true while a request is pending and the
	// first departure is still ahead.
	CancellationRequestPending bool `json:"cancellationRequestPending" example:"false"`
	// CancellationReason is null until the booking is cancelled.
	CancellationReason *string `json:"cancellationReason" example:"trip_cancelled" enums:"customer,replaced,request_approved,admin,trip_cancelled"`
	// TripCancelled is true when the booking's own trip is cancelled (see
	// BookingResponse).
	TripCancelled bool `json:"tripCancelled" example:"false"`
	// CancelledWith is as on BookingResponse.
	CancelledWith *CancelledWithResponse `json:"cancelledWith"`
}

func newBookingSummaryLegResponse(l usecase.BookingListLegView) BookingSummaryLegResponse {
	return BookingSummaryLegResponse{LegIndex: l.LegIndex, Trip: BookingSummaryTripResponse{
		ID: l.TripPublicID, DepartureAt: formatTime(l.DepartureAt), ArrivalAt: formatTime(l.ArrivalAt),
		Origin: newStationRefResponse(l.Origin), Destination: newStationRefResponse(l.Destination),
	}}
}

func NewBookingSummaryResponse(v usecase.BookingListItemView, serverTime time.Time) BookingSummaryResponse {
	legs := make([]BookingSummaryLegResponse, len(v.Legs))
	for i, l := range v.Legs {
		legs[i] = newBookingSummaryLegResponse(l)
	}
	return BookingSummaryResponse{
		ID: v.PublicID, Reference: v.Reference, OrderID: v.OrderID, Status: string(v.Status),
		ExpiresAt: formatTime(v.ExpiresAt), CreatedAt: formatTime(v.CreatedAt),
		FirstDepartureAt: formatTime(v.FirstDepartureAt), LastArrivalAt: formatTime(v.LastArrivalAt),
		ServerTime: formatTime(serverTime), PassengerCount: v.PassengerCount, Total: v.Total.StringFixed(2),
		PaymentStatus: string(v.PaymentStatus), LatestPaymentStatus: paymentStatusPtr(v.LatestPaymentStatus),
		PendingOrder: newPendingOrderResponse(v.PendingOrder), Legs: legs,
		CancellationRequestPending: v.CancellationRequestPending,
		CancellationReason:         nilIfEmpty(derefReason(v.CancellationReason)),
		TripCancelled:              v.TripCancelled,
		CancelledWith:              newCancelledWithResponse(v.CancelledWith),
	}
}

// CancelledWithResponse names the booking whose trip cancel cancelled this
// one's order: its id, reference and that trip.
type CancelledWithResponse struct {
	ID        string                     `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PB"`
	Reference string                     `json:"reference" example:"RJ33ZR"`
	Trip      BookingSummaryTripResponse `json:"trip"`
}

func newCancelledWithResponse(v *usecase.CancelledWithView) *CancelledWithResponse {
	if v == nil {
		return nil
	}
	return &CancelledWithResponse{ID: v.PublicID, Reference: v.Reference, Trip: newBookingSummaryLegResponse(v.Leg).Trip}
}

type BookingListPagination struct {
	Total        int64  `json:"total" example:"23"`
	CurrentPage  int64  `json:"currentPage" example:"1"`
	PerPage      int64  `json:"perPage" example:"10"`
	PreviousPage *int64 `json:"previousPage" example:"1"`
	NextPage     *int64 `json:"nextPage" example:"2"`
	LastPage     *int64 `json:"lastPage" example:"3"`
}

type BookingListData struct {
	Kind       string                   `json:"kind" example:"booking.summary"`
	Items      []BookingSummaryResponse `json:"items"`
	Pagination BookingListPagination    `json:"pagination"`
}

// BookingListEnvelope documents GET /api/v1/bookings.
type BookingListEnvelope struct {
	APIVersion string          `json:"apiVersion" example:"1.0.0"`
	Data       BookingListData `json:"data"`
}
