package responseForm

import (
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// SeatCountsResponse is a trip's seats by state. pendingPayment seats are held
// for a booking awaiting payment, held ones for a customer still choosing;
// blocked seats are out of sale (ATR-07).
type SeatCountsResponse struct {
	Sold           int `json:"sold"`
	PendingPayment int `json:"pendingPayment"`
	Held           int `json:"held"`
	Free           int `json:"free"`
	Blocked        int `json:"blocked"`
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
			Sold: v.Seats.Sold, PendingPayment: v.Seats.PendingPayment, Held: v.Seats.Held, Free: v.Seats.Free,
			Blocked: v.Seats.Blocked, Capacity: v.Seats.Capacity,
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
	// CheckedIn of Passengers (the manifest size); CheckInOpensAt is 2 hours before departure.
	CheckedIn      int    `json:"checkedIn"`
	Passengers     int    `json:"passengers"`
	CheckInOpensAt string `json:"checkInOpensAt" example:"2026-12-03T00:00:00Z"`
}

func NewStaffTripResponse(v usecase.StaffTripView) StaffTripResponse {
	steps := make([]string, len(v.AllowedSteps))
	for i, s := range v.AllowedSteps {
		steps[i] = string(s)
	}
	return StaffTripResponse{
		AdminTripListResponse: NewAdminTripListResponse(v.AdminTripListItem),
		Status:                string(v.Status), AllowedSteps: steps, CarriedOver: v.CarriedOver,
		CheckedIn: v.CheckedIn, Passengers: v.Passengers, CheckInOpensAt: formatTime(v.CheckInOpensAt),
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

// AdminSeatResponse is one seat on the Admin seat page. state follows the
// public seat state; pendingPayment marks a held seat whose booking awaits
// payment; bookingReference is set for booked and pending-payment seats.
type AdminSeatResponse struct {
	SeatNo           string  `json:"seatNo" example:"1A"`
	Row              int     `json:"row" example:"1"`
	Col              int     `json:"col" example:"0"`
	State            string  `json:"state" enums:"available,held,booked,blocked" example:"available"`
	Version          int64   `json:"version" example:"0" description:"Increases on every change of the seat; drop SSE events older than this"`
	PendingPayment   bool    `json:"pendingPayment"`
	BookingReference *string `json:"bookingReference" example:"K7M2QX"`
}

// AdminSeatMapResponse is GET /api/v1/admin/trips/{tripId}/seats.
type AdminSeatMapResponse struct {
	Rows          int                 `json:"rows" example:"10"`
	AisleAfterCol int                 `json:"aisleAfterCol" example:"1" description:"0-based column after which the aisle runs"`
	ServerTime    string              `json:"serverTime" example:"2026-12-02T18:30:00Z"`
	Seats         []AdminSeatResponse `json:"seats"`
}

func NewAdminSeatMapResponse(v *usecase.AdminSeatMapView) AdminSeatMapResponse {
	seats := make([]AdminSeatResponse, len(v.Seats))
	for i, s := range v.Seats {
		seats[i] = AdminSeatResponse{
			SeatNo: s.SeatNo, Row: s.RowNo, Col: s.ColNo, State: string(s.State), Version: s.Version,
			PendingPayment: s.PendingPayment, BookingReference: s.BookingReference,
		}
	}
	return AdminSeatMapResponse{
		Rows: v.Rows, AisleAfterCol: v.AisleAfterCol, ServerTime: formatTime(v.ServerTime), Seats: seats,
	}
}

type AdminSeatMapData struct {
	Kind string               `json:"kind" example:"admin.tripSeats"`
	Item AdminSeatMapResponse `json:"item"`
}

// AdminSeatMapEnvelope documents the Admin seat map and its block and unblock routes.
type AdminSeatMapEnvelope struct {
	APIVersion string           `json:"apiVersion" example:"1.0.0"`
	Data       AdminSeatMapData `json:"data"`
}
