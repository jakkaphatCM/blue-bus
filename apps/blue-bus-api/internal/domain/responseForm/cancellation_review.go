package responseForm

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// CancellationQueueItemResponse is one row of the Admin cancellation queue.
// Request.Status is the shown status. FirstLeg is leg 0; RoundTrip is true
// when the booking has more than one leg. PreviousRequests counts the
// customer's requests created before this one, any status. DecidedByName is
// the deciding Admin's name, null for pending, withdrawn (decided by the
// customer) and lapsed requests. CancellationReason is the booking's, null
// while the booking is not cancelled (a request settled by a trip cancel is
// approved with trip_cancelled). ServerTime and PendingCount are the same on
// every item of a page, as serverTime is on the bookings list: the now the
// page was read at, and the pending tab's size whatever tab was asked for.
type CancellationQueueItemResponse struct {
	Request            CancellationRequestResponse `json:"request"`
	BookingID          string                      `json:"bookingId" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	Reference          string                      `json:"reference" example:"K7M2QX"`
	CustomerName       string                      `json:"customerName" example:"Somchai Jaidee"`
	CustomerEmail      string                      `json:"customerEmail" example:"somchai@example.com"`
	PassengerCount     int                         `json:"passengerCount" example:"2"`
	RoundTrip          bool                        `json:"roundTrip" example:"false"`
	FirstLeg           BookingSummaryLegResponse   `json:"firstLeg"`
	Total              string                      `json:"total" example:"1300.00"`
	PreviousRequests   int                         `json:"previousRequests" example:"0"`
	DecidedByName      *string                     `json:"decidedByName" example:"Admin Somsri"`
	CancellationReason *string                     `json:"cancellationReason" example:"request_approved" enums:"customer,replaced,request_approved,admin,trip_cancelled"`
	ServerTime         string                      `json:"serverTime" example:"2026-12-02T18:30:00Z"`
	PendingCount       int64                       `json:"pendingCount" example:"3"`
}

func NewCancellationQueueItemResponse(v usecase.CancellationQueueItem, serverTime time.Time, pendingCount int64) CancellationQueueItemResponse {
	return CancellationQueueItemResponse{
		Request:   newCancellationRequestResponse(v.Request),
		BookingID: v.BookingPublicID, Reference: v.Reference,
		CustomerName: v.CustomerName, CustomerEmail: v.CustomerEmail,
		PassengerCount: v.PassengerCount, RoundTrip: v.RoundTrip,
		FirstLeg: newBookingSummaryLegResponse(v.FirstLeg), Total: v.Total.StringFixed(2),
		PreviousRequests: v.PreviousRequests, DecidedByName: v.DecidedByName,
		CancellationReason: nilIfEmpty(derefReason(v.CancellationReason)),
		ServerTime:         formatTime(serverTime), PendingCount: pendingCount,
	}
}

// CancellationCountResponse is the number of requests waiting for a decision.
type CancellationCountResponse struct {
	Pending int64 `json:"pending" example:"3"`
}

// CancellationPreviousResponse counts a customer's earlier requests by shown
// status.
type CancellationPreviousResponse struct {
	Pending   int `json:"pending" example:"0"`
	Approved  int `json:"approved" example:"1"`
	Rejected  int `json:"rejected" example:"0"`
	Withdrawn int `json:"withdrawn" example:"0"`
	Lapsed    int `json:"lapsed" example:"0"`
}

// CancellationCustomerResponse is the customer behind a request. Previous
// counts their requests created before this one.
type CancellationCustomerResponse struct {
	Name         string                       `json:"name" example:"Somchai Jaidee"`
	Email        string                       `json:"email" example:"somchai@example.com"`
	MemberSince  string                       `json:"memberSince" example:"2025-06-01T03:00:00Z"`
	PaidBookings int                          `json:"paidBookings" example:"4"`
	Previous     CancellationPreviousResponse `json:"previous"`
}

// CancellationReviewRequestResponse is the reviewed request: the request as
// its owner sees it plus the deciding Admin's name (null for pending,
// withdrawn and lapsed requests, as decidedByName on queue items). The name
// is for Admins only: the customer's booking view never carries it.
type CancellationReviewRequestResponse struct {
	CancellationRequestResponse
	DecidedByName *string `json:"decidedByName" example:"Admin Somsri"`
}

// CancellationReviewResponse is one request as an Admin reviews it, with the
// full booking (as its owner sees it) and the customer.
type CancellationReviewResponse struct {
	Request  CancellationReviewRequestResponse `json:"request"`
	Booking  BookingResponse                   `json:"booking"`
	Customer CancellationCustomerResponse      `json:"customer"`
}

func NewCancellationReviewResponse(v *usecase.CancellationReviewView) CancellationReviewResponse {
	p := v.Customer.Previous
	return CancellationReviewResponse{
		Request: CancellationReviewRequestResponse{
			CancellationRequestResponse: newCancellationRequestResponse(v.Request),
			DecidedByName:               v.DecidedByName,
		},
		Booking: NewBookingResponse(v.Booking),
		Customer: CancellationCustomerResponse{
			Name: v.Customer.Name, Email: v.Customer.Email, MemberSince: formatTime(v.Customer.MemberSince),
			PaidBookings: v.Customer.PaidBookings,
			Previous: CancellationPreviousResponse{
				Pending:   p[enums.CancellationRequestStatusPending],
				Approved:  p[enums.CancellationRequestStatusApproved],
				Rejected:  p[enums.CancellationRequestStatusRejected],
				Withdrawn: p[enums.CancellationRequestStatusWithdrawn],
				Lapsed:    p[enums.CancellationRequestStatusLapsed],
			},
		},
	}
}

type CancellationQueueData struct {
	Kind       string                          `json:"kind" example:"cancellation.request"`
	Items      []CancellationQueueItemResponse `json:"items"`
	Pagination BookingListPagination           `json:"pagination"`
}

// CancellationQueueEnvelope documents GET /api/v1/admin/cancellation-requests.
type CancellationQueueEnvelope struct {
	APIVersion string                `json:"apiVersion" example:"1.0.0"`
	Data       CancellationQueueData `json:"data"`
}

type CancellationCountData struct {
	Kind string                    `json:"kind" example:"cancellation.count"`
	Item CancellationCountResponse `json:"item"`
}

// CancellationCountEnvelope documents GET /api/v1/admin/cancellation-requests/count.
type CancellationCountEnvelope struct {
	APIVersion string                `json:"apiVersion" example:"1.0.0"`
	Data       CancellationCountData `json:"data"`
}

type CancellationReviewData struct {
	Kind string                     `json:"kind" example:"cancellation.review"`
	Item CancellationReviewResponse `json:"item"`
}

// CancellationReviewEnvelope documents the request detail, approve and reject.
type CancellationReviewEnvelope struct {
	APIVersion string                 `json:"apiVersion" example:"1.0.0"`
	Data       CancellationReviewData `json:"data"`
}
