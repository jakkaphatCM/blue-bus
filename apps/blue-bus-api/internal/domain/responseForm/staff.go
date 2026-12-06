package responseForm

import "github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"

// HomeStationResponse is one home station of a staff member. assignedBy is
// the assigning Admin's name, null once that user is deleted.
type HomeStationResponse struct {
	Station    StationRefResponse `json:"station"`
	AssignedAt string             `json:"assignedAt" example:"2026-12-03T01:00:00Z"`
	AssignedBy *string            `json:"assignedBy"`
}

func NewHomeStationResponse(v usecase.HomeStationView) HomeStationResponse {
	return HomeStationResponse{Station: newStationRefResponse(v.Station), AssignedAt: formatTime(v.AssignedAt), AssignedBy: v.AssignedByName}
}

// StaffResponse is one staff member. upcomingTrips counts extra assigned
// trips departing from the start of today, not cancelled.
type StaffResponse struct {
	ID            string                `json:"id"`
	Name          string                `json:"name"`
	Email         string                `json:"email"`
	Preset        string                `json:"preset" enums:"checker,supervisor" example:"checker"`
	Status        string                `json:"status" enums:"active,inactive" example:"active"`
	HomeStations  []HomeStationResponse `json:"homeStations"`
	UpcomingTrips int                   `json:"upcomingTrips"`
}

func NewStaffResponse(v *usecase.StaffView) StaffResponse {
	hs := make([]HomeStationResponse, len(v.HomeStations))
	for i, h := range v.HomeStations {
		hs[i] = NewHomeStationResponse(h)
	}
	return StaffResponse{
		ID: v.PublicID, Name: v.Name, Email: v.Email, Preset: string(v.Preset), Status: string(v.Status),
		HomeStations: hs, UpcomingTrips: v.UpcomingTrips,
	}
}

// AdminTripResponse is a trip as the staff screens list it.
type AdminTripResponse struct {
	ID          string             `json:"id"`
	DepartureAt string             `json:"departureAt" example:"2026-12-03T01:00:00Z"`
	ArrivalAt   string             `json:"arrivalAt" example:"2026-12-03T03:00:00Z"`
	Status      string             `json:"status" example:"scheduled"`
	Origin      StationRefResponse `json:"origin"`
	Destination StationRefResponse `json:"destination"`
	BusPlate    string             `json:"busPlate" example:"30-1234"`
}

func NewAdminTripResponse(v usecase.AdminTripView) AdminTripResponse {
	return AdminTripResponse{
		ID: v.PublicID, DepartureAt: formatTime(v.DepartureAt), ArrivalAt: formatTime(v.ArrivalAt), Status: string(v.Status),
		Origin: newStationRefResponse(v.Origin), Destination: newStationRefResponse(v.Destination), BusPlate: v.BusPlate,
	}
}

// TripAssignmentResponse is one extra trip assigned to a staff member.
type TripAssignmentResponse struct {
	Trip       AdminTripResponse `json:"trip"`
	AssignedAt string            `json:"assignedAt" example:"2026-12-03T01:00:00Z"`
	AssignedBy *string           `json:"assignedBy"`
}

func NewTripAssignmentResponse(v *usecase.TripAssignmentView) TripAssignmentResponse {
	return TripAssignmentResponse{Trip: NewAdminTripResponse(v.Trip), AssignedAt: formatTime(v.AssignedAt), AssignedBy: v.AssignedByName}
}

// PickerTripResponse is a trip in the assignment picker: the trip's fields
// plus whether it can be assigned. assigned and coveredByHomeStation are
// false when no staffId is given.
type PickerTripResponse struct {
	AdminTripResponse
	Assignable           bool    `json:"assignable"`
	NotAssignableReason  *string `json:"notAssignableReason" enums:"cancelled,completed,past"`
	Assigned             bool    `json:"assigned"`
	CoveredByHomeStation bool    `json:"coveredByHomeStation"`
}

func NewPickerTripResponse(v usecase.PickerTripView) PickerTripResponse {
	return PickerTripResponse{
		AdminTripResponse: NewAdminTripResponse(v.Trip), Assignable: v.Assignable, NotAssignableReason: v.NotAssignableReason,
		Assigned: v.Assigned, CoveredByHomeStation: v.CoveredByHomeStation,
	}
}

// Envelopes for the OpenAPI document.

type StaffData struct {
	Kind string        `json:"kind" example:"staff.member"`
	Item StaffResponse `json:"item"`
}

type StaffEnvelope struct {
	APIVersion string    `json:"apiVersion" example:"1.0.0"`
	Data       StaffData `json:"data"`
}

type StaffListData struct {
	Kind       string                `json:"kind" example:"staff.member"`
	Items      []StaffResponse       `json:"items"`
	Pagination BookingListPagination `json:"pagination"`
}

type StaffListEnvelope struct {
	APIVersion string        `json:"apiVersion" example:"1.0.0"`
	Data       StaffListData `json:"data"`
}

type HomeStationData struct {
	Kind string              `json:"kind" example:"staff.homeStation"`
	Item HomeStationResponse `json:"item"`
}

type HomeStationEnvelope struct {
	APIVersion string          `json:"apiVersion" example:"1.0.0"`
	Data       HomeStationData `json:"data"`
}

type TripAssignmentData struct {
	Kind string                 `json:"kind" example:"staff.tripAssignment"`
	Item TripAssignmentResponse `json:"item"`
}

type TripAssignmentEnvelope struct {
	APIVersion string             `json:"apiVersion" example:"1.0.0"`
	Data       TripAssignmentData `json:"data"`
}

type TripAssignmentListData struct {
	Kind       string                   `json:"kind" example:"staff.tripAssignment"`
	Items      []TripAssignmentResponse `json:"items"`
	Pagination BookingListPagination    `json:"pagination"`
}

type TripAssignmentListEnvelope struct {
	APIVersion string                 `json:"apiVersion" example:"1.0.0"`
	Data       TripAssignmentListData `json:"data"`
}

type PickerTripListData struct {
	Kind  string               `json:"kind" example:"admin.trip"`
	Items []PickerTripResponse `json:"items"`
}

type PickerTripListEnvelope struct {
	APIVersion string             `json:"apiVersion" example:"1.0.0"`
	Data       PickerTripListData `json:"data"`
}
