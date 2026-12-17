package responseForm

import (
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// AdminBookingCustomerListResponse is the account on a list row.
type AdminBookingCustomerListResponse struct {
	Name  string `json:"name" example:"Somchai Jaidee"`
	Email string `json:"email" example:"somchai@example.com"`
}

// AdminBookingTripListResponse is the booking's trip on a list row.
type AdminBookingTripListResponse struct {
	ID          string             `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PB"`
	DepartureAt string             `json:"departureAt" example:"2026-12-05T01:00:00Z"`
	Origin      StationRefResponse `json:"origin"`
	Destination StationRefResponse `json:"destination"`
}

// AdminBookingListItemResponse is one row of the Admin booking list. Status
// is pending_payment, confirmed, travelled, cancelled or expired.
// MatchedPassenger is set only when a passenger name (not the account) matched
// the search.
type AdminBookingListItemResponse struct {
	ID                string                           `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	Reference         string                           `json:"reference" example:"K7M2QX"`
	Status            string                           `json:"status" example:"confirmed" enums:"pending_payment,confirmed,travelled,cancelled,expired"`
	PaymentStatus     string                           `json:"paymentStatus" example:"succeeded" enums:"pending,failed,succeeded,refund_required,refunded,expired"`
	Total             string                           `json:"total" example:"1300.00"`
	CreatedAt         string                           `json:"createdAt" example:"2026-12-02T18:30:00Z"`
	Customer          AdminBookingCustomerListResponse `json:"customer"`
	Trip              AdminBookingTripListResponse     `json:"trip"`
	MatchedPassenger  *string                          `json:"matchedPassenger" example:"Somying Jaidee"`
	HasPendingRequest bool                             `json:"hasPendingRequest" example:"false"`
}

func NewAdminBookingListItemResponse(v usecase.AdminBookingListItem) AdminBookingListItemResponse {
	return AdminBookingListItemResponse{
		ID: v.PublicID, Reference: v.Reference, Status: string(v.Status), PaymentStatus: string(v.PaymentStatus),
		Total: v.Total.StringFixed(2), CreatedAt: formatTime(v.CreatedAt),
		Customer: AdminBookingCustomerListResponse{Name: v.CustomerName, Email: v.CustomerEmail},
		Trip: AdminBookingTripListResponse{
			ID: v.Trip.TripPublicID, DepartureAt: formatTime(v.Trip.DepartureAt),
			Origin: newStationRefResponse(v.Trip.Origin), Destination: newStationRefResponse(v.Trip.Destination),
		},
		MatchedPassenger: v.MatchedPassenger, HasPendingRequest: v.HasPendingRequest,
	}
}

// AdminBookingCustomerResponse is the account behind a booking.
type AdminBookingCustomerResponse struct {
	ID    string `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PC"`
	Name  string `json:"name" example:"Somchai Jaidee"`
	Email string `json:"email" example:"somchai@example.com"`
}

// AdminAttemptResponse is one payment attempt of the booking's order, newest
// first. Status is the shown status.
type AdminAttemptResponse struct {
	ID            string  `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PD"`
	Status        string  `json:"status" example:"succeeded" enums:"pending,failed,succeeded,refund_required,refunded,expired"`
	Amount        string  `json:"amount" example:"1300.00"`
	FailureReason *string `json:"failureReason" example:"card_declined" enums:"card_declined,insufficient_funds,bank_unavailable,expired_card,payment_cancelled"`
	CreatedAt     string  `json:"createdAt" example:"2026-12-02T18:31:00Z"`
	ResolvedAt    *string `json:"resolvedAt" example:"2026-12-02T18:31:03Z"`
	Late          bool    `json:"late" example:"false"`
	// Gateway is simulator or omise; the other two are null for the simulator.
	Gateway            string  `json:"gateway" example:"omise" enums:"simulator,omise"`
	GatewayChargeID    *string `json:"gatewayChargeId" example:"chrg_test_5xyz"`
	GatewayFailureCode *string `json:"gatewayFailureCode" example:"insufficient_fund"`
}

// AdminGatewayRefundResponse is one refund job of the booking or of a
// whole-attempt refund of its order.
type AdminGatewayRefundResponse struct {
	ID              string  `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PG"`
	Amount          string  `json:"amount" example:"650.00"`
	Status          string  `json:"status" example:"pending" enums:"pending,succeeded,failed"`
	GatewayRefundID *string `json:"gatewayRefundId" example:"rfnd_test_5xyz"`
	LastError       *string `json:"lastError" example:"charge not found"`
	CreatedAt       string  `json:"createdAt" example:"2026-12-02T18:31:00Z"`
}

// AdminOrderOtherResponse is another booking of the same order.
type AdminOrderOtherResponse struct {
	ID        string `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PE"`
	Reference string `json:"reference" example:"RJ33ZR"`
	Total     string `json:"total" example:"650.00"`
}

// AdminOrderResponse is the booking's order with its other bookings.
type AdminOrderResponse struct {
	ID     string                    `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PF"`
	Total  string                    `json:"total" example:"1300.00"`
	Others []AdminOrderOtherResponse `json:"others"`
}

// AdminCancelResponse is whether the Admin may cancel now; Reason is
// not_confirmed, trip_cancelled, departed or checked_in when not.
type AdminCancelResponse struct {
	Allowed bool    `json:"allowed" example:"true"`
	Reason  *string `json:"reason" example:"departed" enums:"not_confirmed,trip_cancelled,departed,checked_in"`
}

// TimelineActorResponse is who is behind a timeline event or a cancel. Kind
// is person, system or unknown (a legacy cancel or a deleted user); Name and
// Role are empty unless the kind is person.
type TimelineActorResponse struct {
	Kind string `json:"kind" example:"person" enums:"person,system,unknown"`
	Name string `json:"name" example:"Admin Somsri"`
	Role string `json:"role" example:"admin"`
}

// TimelineEventResponse is one entry of the booking's timeline, oldest first.
// Data holds camelCase keys that depend on the kind.
type TimelineEventResponse struct {
	Kind  string                `json:"kind" example:"confirmed"`
	At    string                `json:"at" example:"2026-12-02T18:31:03Z"`
	Actor TimelineActorResponse `json:"actor"`
	Data  map[string]any        `json:"data"`
}

// AdminBookingResponse is the Admin booking detail: the booking as its owner
// sees it plus the Admin-only parts. CancelledBy and CancellationNote are null
// unless the booking was cancelled (the note only for reason admin).
type AdminBookingResponse struct {
	BookingResponse
	Customer         AdminBookingCustomerResponse `json:"customer"`
	Attempts         []AdminAttemptResponse       `json:"attempts"`
	GatewayRefunds   []AdminGatewayRefundResponse `json:"gatewayRefunds"`
	Order            AdminOrderResponse           `json:"order"`
	TripStatus       string                       `json:"tripStatus" example:"scheduled" enums:"scheduled,departed,completed,cancelled"`
	BusPlate         string                       `json:"busPlate" example:"11-1101 กรุงเทพมหานคร"`
	AdminCancel      AdminCancelResponse          `json:"adminCancel"`
	CancelledBy      *TimelineActorResponse       `json:"cancelledBy"`
	CancellationNote *string                      `json:"cancellationNote" example:"ลูกค้าแจ้งเปลี่ยนแผน"`
	Timeline         []TimelineEventResponse      `json:"timeline"`
}

func newTimelineActorResponse(a usecase.TimelineActor) TimelineActorResponse {
	return TimelineActorResponse{Kind: string(a.Kind), Name: a.Name, Role: string(a.Role)}
}

func NewAdminBookingResponse(v *usecase.AdminBookingView) AdminBookingResponse {
	attempts := make([]AdminAttemptResponse, len(v.Attempts))
	for i, a := range v.Attempts {
		attempts[i] = AdminAttemptResponse{
			ID: a.PublicID, Status: string(a.Status), Amount: a.Amount.StringFixed(2),
			FailureReason: nilIfEmpty(derefFailure(a.FailureReason)), CreatedAt: formatTime(a.CreatedAt),
			ResolvedAt: formatTimePtr(a.ResolvedAt), Late: a.Late,
			Gateway: string(a.Gateway), GatewayChargeID: a.GatewayChargeID, GatewayFailureCode: a.GatewayFailureCode,
		}
	}
	refunds := make([]AdminGatewayRefundResponse, len(v.GatewayRefunds))
	for i, r := range v.GatewayRefunds {
		refunds[i] = AdminGatewayRefundResponse{
			ID: r.PublicID, Amount: r.Amount.StringFixed(2), Status: string(r.Status),
			GatewayRefundID: r.GatewayRefundID, LastError: r.LastError, CreatedAt: formatTime(r.CreatedAt),
		}
	}
	others := make([]AdminOrderOtherResponse, len(v.Order.Others))
	for i, o := range v.Order.Others {
		others[i] = AdminOrderOtherResponse{ID: o.PublicID, Reference: o.Reference, Total: o.Total.StringFixed(2)}
	}
	timeline := make([]TimelineEventResponse, len(v.Timeline))
	for i, e := range v.Timeline {
		data := e.Data
		if data == nil {
			data = map[string]any{}
		}
		timeline[i] = TimelineEventResponse{Kind: string(e.Kind), At: formatTime(e.At), Actor: newTimelineActorResponse(e.Actor), Data: data}
	}
	var by *TimelineActorResponse
	if v.CancelledBy != nil {
		a := newTimelineActorResponse(*v.CancelledBy)
		by = &a
	}
	br := NewBookingResponse(&v.Booking)
	br.ServerTime = formatTime(v.ServerTime)
	return AdminBookingResponse{
		BookingResponse: br,
		Customer:        AdminBookingCustomerResponse{ID: v.Customer.PublicID, Name: v.Customer.Name, Email: v.Customer.Email},
		Attempts:        attempts,
		GatewayRefunds:  refunds,
		Order:           AdminOrderResponse{ID: v.Order.PublicID, Total: v.Order.Total.StringFixed(2), Others: others},
		TripStatus:      string(v.TripStatus), BusPlate: v.BusPlate,
		AdminCancel:      AdminCancelResponse{Allowed: v.AdminCancel.Allowed, Reason: adminBlockPtr(v.AdminCancel)},
		CancelledBy:      by,
		CancellationNote: v.CancellationNote,
		Timeline:         timeline,
	}
}

func adminBlockPtr(c usecase.AdminCancelView) *string {
	if c.Reason == nil {
		return nil
	}
	s := string(*c.Reason)
	return &s
}

type AdminBookingListData struct {
	Kind       string                         `json:"kind" example:"admin.booking"`
	Items      []AdminBookingListItemResponse `json:"items"`
	Pagination BookingListPagination          `json:"pagination"`
}

// AdminBookingListEnvelope documents GET /api/v1/admin/bookings.
type AdminBookingListEnvelope struct {
	APIVersion string               `json:"apiVersion" example:"1.0.0"`
	Data       AdminBookingListData `json:"data"`
}

type AdminBookingData struct {
	Kind string               `json:"kind" example:"admin.bookingDetail"`
	Item AdminBookingResponse `json:"item"`
}

// AdminBookingEnvelope documents the booking detail and the cancel.
type AdminBookingEnvelope struct {
	APIVersion string           `json:"apiVersion" example:"1.0.0"`
	Data       AdminBookingData `json:"data"`
}

func derefFailure(r *enums.PaymentFailureReason) enums.PaymentFailureReason {
	if r == nil {
		return ""
	}
	return *r
}

// AdminBookingStatusCounts is the booking count per shown status.
type AdminBookingStatusCounts struct {
	PendingPayment int64 `json:"pending_payment"`
	Confirmed      int64 `json:"confirmed"`
	Travelled      int64 `json:"travelled"`
	Cancelled      int64 `json:"cancelled"`
	Expired        int64 `json:"expired"`
}

// AdminBookingSummaryResponse is GET /api/v1/admin/bookings/summary.
type AdminBookingSummaryResponse struct {
	Total      int64                    `json:"total"`
	ByStatus   AdminBookingStatusCounts `json:"byStatus"`
	ServerTime string                   `json:"serverTime" example:"2026-12-11T03:00:00Z"`
}

// NewAdminBookingSummaryResponse maps the usecase view; every status is
// always present, zero when none.
func NewAdminBookingSummaryResponse(v *usecase.AdminBookingSummaryView) AdminBookingSummaryResponse {
	by := v.Summary.ByStatus
	return AdminBookingSummaryResponse{
		Total: v.Summary.Total,
		ByStatus: AdminBookingStatusCounts{
			PendingPayment: by[enums.AdminBookingStatusPendingPayment],
			Confirmed:      by[enums.AdminBookingStatusConfirmed],
			Travelled:      by[enums.AdminBookingStatusTravelled],
			Cancelled:      by[enums.AdminBookingStatusCancelled],
			Expired:        by[enums.AdminBookingStatusExpired],
		},
		ServerTime: formatTime(v.ServerTime),
	}
}

type AdminBookingSummaryData struct {
	Kind string                      `json:"kind" example:"admin.bookingSummary"`
	Item AdminBookingSummaryResponse `json:"item"`
}

// AdminBookingSummaryEnvelope documents GET /api/v1/admin/bookings/summary.
type AdminBookingSummaryEnvelope struct {
	APIVersion string                  `json:"apiVersion" example:"1.0.0"`
	Data       AdminBookingSummaryData `json:"data"`
}
