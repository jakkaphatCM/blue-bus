package responseForm

import (
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/timetable"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// CatalogueCountsResponse is the tab totals of an Admin catalogue list: q
// applies, status does not.
type CatalogueCountsResponse struct {
	Active   int `json:"active"`
	Inactive int `json:"inactive"`
}

func NewCatalogueCounts(active, inactive int) CatalogueCountsResponse {
	return CatalogueCountsResponse{Active: active, Inactive: inactive}
}

func reasonString(r *enums.CatalogueBlockReason) *string {
	if r == nil {
		return nil
	}
	s := string(*r)
	return &s
}

// AdminStationResponse is a station in the Admin list. activeRouteCount
// counts the active routes using it as origin or destination.
type AdminStationResponse struct {
	ID               string  `json:"id"`
	NameTh           string  `json:"nameTh" example:"หมอชิต 2"`
	NameEn           *string `json:"nameEn" example:"Mo Chit 2"`
	Province         string  `json:"province" example:"กรุงเทพมหานคร"`
	ProvinceEn       *string `json:"provinceEn" example:"Bangkok"`
	Address          string  `json:"address" example:"999 ถนนกำแพงเพชร 2 แขวงจตุจักร เขตจตุจักร"`
	Status           string  `json:"status" enums:"active,inactive" example:"active"`
	ActiveRouteCount int     `json:"activeRouteCount" example:"2"`
}

func NewAdminStationResponse(v usecase.AdminStationView) AdminStationResponse {
	return AdminStationResponse{
		ID: v.PublicID, NameTh: v.NameTH, NameEn: v.NameEN, Province: v.Province, ProvinceEn: provinceEn(v.Province), Address: v.Address,
		Status: string(v.Status), ActiveRouteCount: v.ActiveRouteCount,
	}
}

// StationDeactivateResponse says whether the station can be deactivated now.
type StationDeactivateResponse struct {
	Allowed          bool    `json:"allowed"`
	Reason           *string `json:"reason" enums:"has_active_routes"`
	ActiveRouteCount int     `json:"activeRouteCount"`
}

// StaffNameResponse names a staff member.
type StaffNameResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// StationDeleteResponse says whether the station can be deleted now, with
// every route using it (any status) and the staff with it as a home station.
type StationDeleteResponse struct {
	Allowed    bool                `json:"allowed"`
	Reason     *string             `json:"reason" enums:"has_routes,home_station"`
	RouteCount int                 `json:"routeCount"`
	HomeStaff  []StaffNameResponse `json:"homeStaff"`
}

// AdminStationDetailResponse is a station with its routes and the verdicts
// for deactivate and delete.
type AdminStationDetailResponse struct {
	AdminStationResponse
	Routes     []AdminRouteResponse      `json:"routes"`
	Deactivate StationDeactivateResponse `json:"deactivate"`
	Delete     StationDeleteResponse     `json:"delete"`
}

func NewAdminStationDetailResponse(v usecase.AdminStationDetail) AdminStationDetailResponse {
	routes := make([]AdminRouteResponse, len(v.Routes))
	for i, r := range v.Routes {
		routes[i] = NewAdminRouteResponse(r)
	}
	staff := make([]StaffNameResponse, len(v.Delete.HomeStaff))
	for i, s := range v.Delete.HomeStaff {
		staff[i] = StaffNameResponse{ID: s.PublicID, Name: s.Name}
	}
	return AdminStationDetailResponse{
		AdminStationResponse: NewAdminStationResponse(v.AdminStationView),
		Routes:               routes,
		Deactivate: StationDeactivateResponse{
			Allowed: v.Deactivate.Allowed, Reason: reasonString(v.Deactivate.Reason), ActiveRouteCount: v.ActiveRouteCount,
		},
		Delete: StationDeleteResponse{
			Allowed: v.Delete.Allowed, Reason: reasonString(v.Delete.Reason), RouteCount: v.Delete.RouteCount, HomeStaff: staff,
		},
	}
}

// AdminRouteListItemResponse is a route in GET /api/v1/admin/routes.
type AdminRouteListItemResponse struct {
	AdminRouteResponse
	HasReverse          bool `json:"hasReverse"`
	ActiveScheduleCount int  `json:"activeScheduleCount"`
	UpcomingTripCount   int  `json:"upcomingTripCount"`
}

func NewAdminRouteListItemResponse(v usecase.AdminRouteListItem) AdminRouteListItemResponse {
	return AdminRouteListItemResponse{
		AdminRouteResponse: NewAdminRouteResponse(v.AdminRouteView), HasReverse: v.HasReverse,
		ActiveScheduleCount: v.ActiveScheduleCount, UpcomingTripCount: v.UpcomingTripCount,
	}
}

// RouteReverseResponse is the route in the opposite direction.
type RouteReverseResponse struct {
	ID     string `json:"id"`
	Status string `json:"status" enums:"active,inactive" example:"active"`
}

// RouteScheduleUsageResponse is an active slot on the route.
type RouteScheduleUsageResponse struct {
	ID            string `json:"id"`
	DepartureTime string `json:"departureTime" example:"08:00"`
	Weekdays      []int  `json:"weekdays" example:"[1,2,3,4,5]" description:"ISO weekday numbers, 1 (Monday) to 7"`
	BusPlate      string `json:"busPlate" example:"11-1101 กรุงเทพมหานคร"`
}

// RouteUpcomingTripResponse is an upcoming trip on the route; booked counts
// its booked seats.
type RouteUpcomingTripResponse struct {
	ID          string `json:"id"`
	DepartureAt string `json:"departureAt" example:"2026-12-03T01:00:00Z"`
	Booked      int    `json:"booked"`
}

// RouteDeactivateResponse lists every active slot and upcoming trip that
// blocks a deactivation.
type RouteDeactivateResponse struct {
	Allowed         bool                         `json:"allowed"`
	Reason          *string                      `json:"reason" enums:"has_active_schedules,has_upcoming_trips"`
	ActiveSchedules []RouteScheduleUsageResponse `json:"activeSchedules"`
	UpcomingTrips   []RouteUpcomingTripResponse  `json:"upcomingTrips"`
}

// RouteDeleteResponse counts the trips and slots (any status) that block a
// delete or a station change.
type RouteDeleteResponse struct {
	Allowed       bool    `json:"allowed"`
	Reason        *string `json:"reason" enums:"has_trips,has_schedules"`
	TripCount     int     `json:"tripCount"`
	ScheduleCount int     `json:"scheduleCount"`
}

// AdminRouteDetailResponse is a route with its reverse and the verdicts for
// station change, deactivate and delete.
type AdminRouteDetailResponse struct {
	AdminRouteResponse
	Reverse          *RouteReverseResponse   `json:"reverse"`
	StationsEditable bool                    `json:"stationsEditable"`
	Deactivate       RouteDeactivateResponse `json:"deactivate"`
	Delete           RouteDeleteResponse     `json:"delete"`
}

func NewAdminRouteDetailResponse(v usecase.AdminRouteDetail) AdminRouteDetailResponse {
	scheds := make([]RouteScheduleUsageResponse, len(v.Deactivate.ActiveSchedules))
	for i, s := range v.Deactivate.ActiveSchedules {
		scheds[i] = RouteScheduleUsageResponse{
			ID: s.PublicID, DepartureTime: s.DepartureTime, Weekdays: timetable.Weekdays(s.Weekdays).ISO(), BusPlate: s.BusPlate,
		}
	}
	trips := make([]RouteUpcomingTripResponse, len(v.Deactivate.UpcomingTrips))
	for i, t := range v.Deactivate.UpcomingTrips {
		trips[i] = RouteUpcomingTripResponse{ID: t.PublicID, DepartureAt: formatTime(t.DepartureAt), Booked: t.Booked}
	}
	var reverse *RouteReverseResponse
	if v.Reverse != nil {
		reverse = &RouteReverseResponse{ID: v.Reverse.PublicID, Status: string(v.Reverse.Status)}
	}
	return AdminRouteDetailResponse{
		AdminRouteResponse: NewAdminRouteResponse(v.AdminRouteView),
		Reverse:            reverse,
		StationsEditable:   v.StationsEditable,
		Deactivate: RouteDeactivateResponse{
			Allowed: v.Deactivate.Allowed, Reason: reasonString(v.Deactivate.Reason), ActiveSchedules: scheds, UpcomingTrips: trips,
		},
		Delete: RouteDeleteResponse{
			Allowed: v.Delete.Allowed, Reason: reasonString(v.Delete.Reason), TripCount: v.Delete.TripCount, ScheduleCount: v.Delete.ScheduleCount,
		},
	}
}

// RouteCreatedReverseResponse is the reverse route after a create: created
// says whether this call created it (false: it already existed).
type RouteCreatedReverseResponse struct {
	ID      string `json:"id"`
	Status  string `json:"status" enums:"active,inactive" example:"active"`
	Created bool   `json:"created"`
}

// AdminRouteCreatedResponse is the route detail with reverse widened by
// created. reverse is null when there is no reverse route.
type AdminRouteCreatedResponse struct {
	AdminRouteDetailResponse
	Reverse *RouteCreatedReverseResponse `json:"reverse"`
}

func NewAdminRouteCreatedResponse(v usecase.RouteCreated) AdminRouteCreatedResponse {
	out := AdminRouteCreatedResponse{AdminRouteDetailResponse: NewAdminRouteDetailResponse(v.Route)}
	if rv := out.AdminRouteDetailResponse.Reverse; rv != nil {
		out.Reverse = &RouteCreatedReverseResponse{ID: rv.ID, Status: rv.Status, Created: v.Reverse != nil && v.Reverse.Created}
	}
	return out
}

type AdminStationListData struct {
	Kind   string                  `json:"kind" example:"admin.station"`
	Items  []AdminStationResponse  `json:"items"`
	Counts CatalogueCountsResponse `json:"counts"`
}

type AdminStationListEnvelope struct {
	APIVersion string               `json:"apiVersion" example:"1.0.0"`
	Data       AdminStationListData `json:"data"`
}

type AdminStationData struct {
	Kind string                     `json:"kind" example:"admin.station"`
	Item AdminStationDetailResponse `json:"item"`
}

type AdminStationEnvelope struct {
	APIVersion string           `json:"apiVersion" example:"1.0.0"`
	Data       AdminStationData `json:"data"`
}

type AdminRouteListData struct {
	Kind   string                       `json:"kind" example:"admin.route"`
	Items  []AdminRouteListItemResponse `json:"items"`
	Counts CatalogueCountsResponse      `json:"counts"`
}

type AdminRouteListEnvelope struct {
	APIVersion string             `json:"apiVersion" example:"1.0.0"`
	Data       AdminRouteListData `json:"data"`
}

type AdminRouteData struct {
	Kind string                   `json:"kind" example:"admin.route"`
	Item AdminRouteDetailResponse `json:"item"`
}

type AdminRouteEnvelope struct {
	APIVersion string         `json:"apiVersion" example:"1.0.0"`
	Data       AdminRouteData `json:"data"`
}

type AdminRouteCreatedData struct {
	Kind string                    `json:"kind" example:"admin.route"`
	Item AdminRouteCreatedResponse `json:"item"`
}

type AdminRouteCreatedEnvelope struct {
	APIVersion string                `json:"apiVersion" example:"1.0.0"`
	Data       AdminRouteCreatedData `json:"data"`
}

// BusSeatResponse is one seat of a bus's layout.
type BusSeatResponse struct {
	SeatNo string `json:"seatNo" example:"1A"`
	Row    int    `json:"row"`
	Col    int    `json:"col"`
}

// BusScheduleResponse is an active slot that uses the bus.
type BusScheduleResponse struct {
	ID            string             `json:"id"`
	DepartureTime string             `json:"departureTime" example:"08:00"`
	Weekdays      []int              `json:"weekdays" example:"[1,2,3,4,5]" description:"ISO weekday numbers, 1 (Monday) to 7"`
	Origin        StationRefResponse `json:"origin"`
	Destination   StationRefResponse `json:"destination"`
}

// BusUpcomingTripResponse is an upcoming trip of the bus. movable means trip
// edit would accept a bus change now: the trip is scheduled with no booking
// row and no live seat hold.
type BusUpcomingTripResponse struct {
	ID          string             `json:"id"`
	DepartureAt string             `json:"departureAt" example:"2026-12-03T01:00:00Z"`
	Origin      StationRefResponse `json:"origin"`
	Destination StationRefResponse `json:"destination"`
	Booked      int                `json:"booked"`
	Movable     bool               `json:"movable"`
}

// BusLayoutVerdictResponse says whether layout or rowCount may change;
// tripCount counts every trip (any status) of the bus.
type BusLayoutVerdictResponse struct {
	Allowed   bool    `json:"allowed"`
	Reason    *string `json:"reason" enums:"has_trips"`
	TripCount int     `json:"tripCount"`
}

// BusDeleteVerdictResponse counts the trips and slots (any status) that block
// a delete.
type BusDeleteVerdictResponse struct {
	Allowed       bool    `json:"allowed"`
	Reason        *string `json:"reason" enums:"has_trips,has_schedules"`
	TripCount     int     `json:"tripCount"`
	ScheduleCount int     `json:"scheduleCount"`
}

// AdminBusDetailResponse is a bus with its seats, what uses it and the
// verdicts for a layout change and delete.
type AdminBusDetailResponse struct {
	ID              string                    `json:"id"`
	Plate           string                    `json:"plate" example:"11-1101 กรุงเทพมหานคร"`
	Type            string                    `json:"type" enums:"standard,vip" example:"vip"`
	Layout          string                    `json:"layout" enums:"2-2,2-1" example:"2-2"`
	RowCount        int                       `json:"rowCount" example:"10"`
	Capacity        int                       `json:"capacity" example:"40"`
	Status          string                    `json:"status" enums:"active,inactive" example:"active"`
	ShowImages      bool                      `json:"showImages" description:"Customers see the bus images only while on (default off)"`
	Seats           []BusSeatResponse         `json:"seats"`
	ActiveSchedules []BusScheduleResponse     `json:"activeSchedules"`
	UpcomingTrips   []BusUpcomingTripResponse `json:"upcomingTrips"`
	LayoutVerdict   BusLayoutVerdictResponse  `json:"layoutVerdict"`
	Delete          BusDeleteVerdictResponse  `json:"delete"`
	Images          []BusImageResponse        `json:"images" description:"Photos in position order (1 to 3); [] when none"`
}

// BusImageResponse is one bus photo: its anonymous URL and slot.
type BusImageResponse struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position" example:"1"`
}

// BusImageUploadResponse is a signed upload: PUT the file to URL with Headers
// unchanged before ExpiresAt, then attach UploadID.
type BusImageUploadResponse struct {
	UploadID  string            `json:"uploadId"`
	URL       string            `json:"url"`
	Method    string            `json:"method" example:"PUT"`
	Headers   map[string]string `json:"headers"`
	ExpiresAt string            `json:"expiresAt" example:"2026-12-02T18:35:00Z"`
}

type BusImageUploadData struct {
	Kind string                 `json:"kind" example:"bus.imageUpload"`
	Item BusImageUploadResponse `json:"item"`
}

type BusImageUploadEnvelope struct {
	APIVersion string             `json:"apiVersion" example:"1.0.0"`
	Data       BusImageUploadData `json:"data"`
}

func NewBusImageUploadResponse(u usecase.BusImageUpload) BusImageUploadResponse {
	headers := u.Headers
	if headers == nil {
		headers = map[string]string{}
	}
	return BusImageUploadResponse{UploadID: u.UploadID, URL: u.URL, Method: "PUT", Headers: headers, ExpiresAt: formatTime(u.ExpiresAt)}
}

func NewAdminBusDetailResponse(v usecase.AdminBusDetail) AdminBusDetailResponse {
	seats := make([]BusSeatResponse, len(v.Seats))
	for i, s := range v.Seats {
		seats[i] = BusSeatResponse{SeatNo: s.SeatNo, Row: s.Row, Col: s.Col}
	}
	scheds := make([]BusScheduleResponse, len(v.ActiveSchedules))
	for i, s := range v.ActiveSchedules {
		scheds[i] = BusScheduleResponse{
			ID: s.PublicID, DepartureTime: s.DepartureTime, Weekdays: timetable.Weekdays(s.Weekdays).ISO(),
			Origin: newStationRefResponse(s.Origin), Destination: newStationRefResponse(s.Destination),
		}
	}
	trips := make([]BusUpcomingTripResponse, len(v.UpcomingTrips))
	for i, t := range v.UpcomingTrips {
		trips[i] = BusUpcomingTripResponse{
			ID: t.PublicID, DepartureAt: formatTime(t.DepartureAt),
			Origin: newStationRefResponse(t.Origin), Destination: newStationRefResponse(t.Destination),
			Booked: t.Booked, Movable: t.Movable,
		}
	}
	images := make([]BusImageResponse, len(v.Images))
	for i, im := range v.Images {
		images[i] = BusImageResponse{ID: im.PublicID, URL: im.URL, Position: im.Position}
	}
	return AdminBusDetailResponse{
		ID: v.PublicID, Plate: v.Plate, Type: string(v.Type), Layout: string(v.Layout), RowCount: v.RowCount,
		Capacity: v.Capacity, Status: string(v.Status), ShowImages: v.ShowImages, Seats: seats, ActiveSchedules: scheds, UpcomingTrips: trips,
		LayoutVerdict: BusLayoutVerdictResponse{
			Allowed: v.LayoutVerdict.Allowed, Reason: reasonString(v.LayoutVerdict.Reason), TripCount: v.LayoutVerdict.TripCount,
		},
		Delete: BusDeleteVerdictResponse{
			Allowed: v.Delete.Allowed, Reason: reasonString(v.Delete.Reason), TripCount: v.Delete.TripCount, ScheduleCount: v.Delete.ScheduleCount,
		},
		Images: images,
	}
}

type AdminBusData struct {
	Kind string                 `json:"kind" example:"admin.bus"`
	Item AdminBusDetailResponse `json:"item"`
}

type AdminBusEnvelope struct {
	APIVersion string       `json:"apiVersion" example:"1.0.0"`
	Data       AdminBusData `json:"data"`
}
