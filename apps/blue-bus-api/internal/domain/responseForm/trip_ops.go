package responseForm

import (
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// SeatCountsResponse is a trip's seats by state. pendingPayment seats are held
// for a booking awaiting payment, held ones for a customer still choosing;
// blocked seats appear only in capacity.
type SeatCountsResponse struct {
	Sold           int `json:"sold"`
	PendingPayment int `json:"pendingPayment"`
	Held           int `json:"held"`
	Free           int `json:"free"`
	Capacity       int `json:"capacity" example:"40"`
}

// EditLocksResponse says which fields an edit may not change.
type EditLocksResponse struct {
	Route    bool `json:"route"`
	Bus      bool `json:"bus"`
	Price    bool `json:"price"`
	DateMove bool `json:"dateMove"`
}

// CoverageResponse is a Checker who covers the trip.
type CoverageResponse struct {
	StaffID string `json:"staffId"`
	Name    string `json:"name"`
	Preset  string `json:"preset" enums:"checker,supervisor" example:"checker"`
	Via     string `json:"via" enums:"home_station,assigned" example:"home_station"`
}

// TripOpsResponse is GET /api/v1/admin/trips/{tripId}: the list item plus the
// rules at the moment of the read.
type TripOpsResponse struct {
	AdminTripListResponse
	Source           string             `json:"source" enums:"schedule,manual,override" example:"schedule"`
	Seats            SeatCountsResponse `json:"seats"`
	AllowedSteps     []string           `json:"allowedSteps" enums:"scheduled,departed,completed"`
	Locks            EditLocksResponse  `json:"locks"`
	Cancellable      bool               `json:"cancellable"`
	DeleteBlock      *string            `json:"deleteBlock" enums:"generated,has_bookings,held"`
	Coverage         []CoverageResponse `json:"coverage"`
	UnfinishedCancel int                `json:"unfinishedCancel"`
}

func NewTripOpsResponse(v *usecase.TripOpsView) TripOpsResponse {
	steps := make([]string, len(v.AllowedSteps))
	for i, s := range v.AllowedSteps {
		steps[i] = string(s)
	}
	coverage := make([]CoverageResponse, len(v.Coverage))
	for i, c := range v.Coverage {
		coverage[i] = CoverageResponse{StaffID: c.UserPublicID, Name: c.Name, Preset: string(c.Preset), Via: c.Via}
	}
	return TripOpsResponse{
		AdminTripListResponse: NewAdminTripListResponse(v.AdminTripListItem),
		Source:                v.Source,
		Seats: SeatCountsResponse{
			Sold: v.Seats.Sold, PendingPayment: v.Seats.PendingPayment, Held: v.Seats.Held, Free: v.Seats.Free, Capacity: v.Seats.Capacity,
		},
		AllowedSteps:     steps,
		Locks:            EditLocksResponse{Route: v.Locks.Route, Bus: v.Locks.Bus, Price: v.Locks.Price, DateMove: v.Locks.DateMove},
		Cancellable:      v.Cancellable,
		DeleteBlock:      v.DeleteBlock,
		Coverage:         coverage,
		UnfinishedCancel: v.UnfinishedCancel,
	}
}

type TripOpsData struct {
	Kind string          `json:"kind" example:"admin.trip"`
	Item TripOpsResponse `json:"item"`
}

type TripOpsEnvelope struct {
	APIVersion string      `json:"apiVersion" example:"1.0.0"`
	Data       TripOpsData `json:"data"`
}

// TripCancelPreviewResponse is GET /api/v1/admin/trips/{tripId}/cancel-preview:
// what cancelling the trip would touch now. Informational only: the cancel
// re-judges everything under its locks.
type TripCancelPreviewResponse struct {
	Paid            int  `json:"paid" description:"confirmed bookings to refund in full"`
	Pending         int  `json:"pending" description:"bookings awaiting payment, before their deadline"`
	LiveHolds       int  `json:"liveHolds" description:"seat holds still being filled in"`
	PendingRequests int  `json:"pendingRequests" description:"pending cancellation requests, approved by the cancel"`
	RoundTrips      int  `json:"roundTrips" description:"round-trip bookings among paid and pending, cancelled whole"`
	Emails          int  `json:"emails" description:"one email per paid or pending booking"`
	Overdue         bool `json:"overdue" description:"still scheduled at or after its departure time"`
}

func NewTripCancelPreviewResponse(p *usecase.CancelPreview) TripCancelPreviewResponse {
	return TripCancelPreviewResponse{
		Paid: p.Paid, Pending: p.Pending, LiveHolds: p.LiveHolds, PendingRequests: p.PendingRequests,
		RoundTrips: p.RoundTrips, Emails: p.Emails, Overdue: p.Overdue,
	}
}

type TripCancelPreviewData struct {
	Kind string                    `json:"kind" example:"admin.tripCancelPreview"`
	Item TripCancelPreviewResponse `json:"item"`
}

type TripCancelPreviewEnvelope struct {
	APIVersion string                `json:"apiVersion" example:"1.0.0"`
	Data       TripCancelPreviewData `json:"data"`
}

// StaffTripResponse is a trip in GET /api/v1/staff/trips: the list item plus
// the steps open now. carriedOver marks a trip of an earlier day that is still
// departed.
type StaffTripResponse struct {
	AdminTripListResponse
	Status       string   `json:"status" enums:"scheduled,departed,completed,cancelled" example:"scheduled"`
	AllowedSteps []string `json:"allowedSteps" enums:"scheduled,departed,completed"`
	CarriedOver  bool     `json:"carriedOver"`
}

func NewStaffTripResponse(v usecase.StaffTripView) StaffTripResponse {
	steps := make([]string, len(v.AllowedSteps))
	for i, s := range v.AllowedSteps {
		steps[i] = string(s)
	}
	return StaffTripResponse{
		AdminTripListResponse: NewAdminTripListResponse(v.AdminTripListItem),
		Status:                string(v.Status), AllowedSteps: steps, CarriedOver: v.CarriedOver,
	}
}

type StaffTripListData struct {
	Kind  string              `json:"kind" example:"staff.trip"`
	Items []StaffTripResponse `json:"items"`
}

type StaffTripListEnvelope struct {
	APIVersion string            `json:"apiVersion" example:"1.0.0"`
	Data       StaffTripListData `json:"data"`
}
