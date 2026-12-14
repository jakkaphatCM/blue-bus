package responseForm

import (
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// AdminRouteRefResponse is a route with its stations. active means the route
// and both its stations are active.
type AdminRouteRefResponse struct {
	ID          string             `json:"id"`
	Origin      StationRefResponse `json:"origin"`
	Destination StationRefResponse `json:"destination"`
	Active      bool               `json:"active"`
}

func newAdminRouteRef(r usecase.RouteRef) AdminRouteRefResponse {
	return AdminRouteRefResponse{
		ID: r.PublicID, Origin: newStationRefResponse(r.Origin), Destination: newStationRefResponse(r.Destination), Active: r.Active,
	}
}

// AdminRouteResponse is a route in the Admin catalogue. status is the
// route's own status; usable also needs both stations active.
type AdminRouteResponse struct {
	ID          string             `json:"id"`
	Origin      StationRefResponse `json:"origin"`
	Destination StationRefResponse `json:"destination"`
	Status      string             `json:"status" enums:"active,inactive" example:"active"`
	Usable      bool               `json:"usable"`
}

func NewAdminRouteResponse(v usecase.AdminRouteView) AdminRouteResponse {
	return AdminRouteResponse{
		ID: v.PublicID, Origin: newStationRefResponse(v.Origin), Destination: newStationRefResponse(v.Destination),
		Status: string(v.Status), Usable: v.Usable,
	}
}

// BusRefResponse names a bus.
type BusRefResponse struct {
	ID       string `json:"id"`
	Plate    string `json:"plate" example:"11-1101 กรุงเทพมหานคร"`
	Type     string `json:"type" enums:"standard,vip" example:"standard"`
	Capacity int    `json:"capacity" example:"40"`
	Status   string `json:"status" enums:"active,inactive" example:"active"`
}

// GapResponse is a due day of an active slot that has no trip.
type GapResponse struct {
	Date   string `json:"date" example:"2026-12-12"`
	Reason string `json:"reason" enums:"bus_busy,bus_inactive,route_inactive,pending" example:"bus_busy"`
}

// OutdatedTripResponse is a future trip kept although it no longer matches
// its slot.
type OutdatedTripResponse struct {
	Date    string   `json:"date" example:"2026-12-12"`
	TripID  string   `json:"tripId"`
	Reasons []string `json:"reasons" enums:"bus,time,price,weekday,inactive"`
}

// ScheduleResponse is one timetable slot.
type ScheduleResponse struct {
	ID              string                 `json:"id"`
	Route           AdminRouteRefResponse  `json:"route"`
	DepartureTime   string                 `json:"departureTime" example:"08:00"`
	ArrivalTime     string                 `json:"arrivalTime" example:"10:30"`
	DurationMinutes int                    `json:"durationMinutes" example:"150"`
	ArrivesNextDay  bool                   `json:"arrivesNextDay"`
	Weekdays        []int                  `json:"weekdays" example:"[1,2,3,4,5]"`
	TripsPerWeek    int                    `json:"tripsPerWeek"`
	Bus             BusRefResponse         `json:"bus"`
	Price           string                 `json:"price" example:"850.00"`
	Active          bool                   `json:"active"`
	Gaps            []GapResponse          `json:"gaps"`
	OutdatedTrips   []OutdatedTripResponse `json:"outdatedTrips"`
}

func NewScheduleResponse(v usecase.ScheduleView) ScheduleResponse {
	gaps := make([]GapResponse, len(v.Gaps))
	for i, g := range v.Gaps {
		gaps[i] = GapResponse{Date: g.Date, Reason: string(g.Reason)}
	}
	outdated := make([]OutdatedTripResponse, len(v.OutdatedTrips))
	for i, o := range v.OutdatedTrips {
		reasons := make([]string, len(o.Reasons))
		for j, r := range o.Reasons {
			reasons[j] = string(r)
		}
		outdated[i] = OutdatedTripResponse{Date: o.Date, TripID: o.TripID, Reasons: reasons}
	}
	weekdays := v.Weekdays
	if weekdays == nil {
		weekdays = []int{}
	}
	return ScheduleResponse{
		ID: v.PublicID, Route: newAdminRouteRef(v.Route), DepartureTime: v.DepartureTime, ArrivalTime: v.ArrivalTime,
		DurationMinutes: v.DurationMinutes, ArrivesNextDay: v.ArrivesNextDay, Weekdays: weekdays, TripsPerWeek: v.TripsPerWeek,
		Bus: BusRefResponse{
			ID: v.Bus.PublicID, Plate: v.Bus.Plate, Type: string(v.Bus.Type), Capacity: v.Bus.Capacity, Status: string(v.Bus.Status),
		},
		Price: v.Price.StringFixed(2), Active: v.Active, Gaps: gaps, OutdatedTrips: outdated,
	}
}

// KeptTripResponse is a trip a slot write left in place because it has live
// bookings or holds.
type KeptTripResponse struct {
	TripID      string   `json:"tripId"`
	Date        string   `json:"date" example:"2026-12-12"`
	DepartureAt string   `json:"departureAt" example:"2026-12-12T01:00:00Z"`
	SeatsSold   int      `json:"seatsSold"`
	Reasons     []string `json:"reasons" enums:"bus,time,price,weekday,inactive"`
}

// UnassignedStaffResponse is a staff assignment left on a trip that a slot
// write cancelled.
type UnassignedStaffResponse struct {
	Date      string `json:"date" example:"2026-12-12"`
	TripID    string `json:"tripId"`
	StaffName string `json:"staffName"`
}

// SyncResponse is what a slot write did to the slot's trips. removed counts
// deleted plus cancelled-and-detached trips; skipped lists the slot's gaps
// after generation.
type SyncResponse struct {
	Created    int                       `json:"created"`
	Removed    int                       `json:"removed"`
	Repriced   int                       `json:"repriced"`
	Kept       []KeptTripResponse        `json:"kept"`
	Skipped    []GapResponse             `json:"skipped"`
	Unassigned []UnassignedStaffResponse `json:"unassigned"`
}

func NewSyncResponse(r *usecase.SyncReport) SyncResponse {
	kept := make([]KeptTripResponse, len(r.Kept))
	for i, k := range r.Kept {
		reasons := make([]string, len(k.Reasons))
		for j, x := range k.Reasons {
			reasons[j] = string(x)
		}
		kept[i] = KeptTripResponse{
			TripID: k.TripID, Date: k.Date, DepartureAt: formatTime(k.DepartureAt), SeatsSold: k.SeatsSold, Reasons: reasons,
		}
	}
	skipped := make([]GapResponse, len(r.Skipped))
	for i, g := range r.Skipped {
		skipped[i] = GapResponse{Date: g.Date, Reason: string(g.Reason)}
	}
	un := make([]UnassignedStaffResponse, len(r.Unassigned))
	for i, u := range r.Unassigned {
		un[i] = UnassignedStaffResponse{Date: u.Date, TripID: u.TripID, StaffName: u.StaffName}
	}
	return SyncResponse{
		Created: r.Created, Removed: r.Removed, Repriced: r.Repriced, Kept: kept, Skipped: skipped, Unassigned: un,
	}
}

// ScheduleSyncResponse is the item of POST and PUT /api/v1/admin/schedules.
type ScheduleSyncResponse struct {
	Schedule ScheduleResponse `json:"schedule"`
	Sync     SyncResponse     `json:"sync"`
}

// SyncOnlyResponse is the item of DELETE /api/v1/admin/schedules/{scheduleId}.
type SyncOnlyResponse struct {
	Sync SyncResponse `json:"sync"`
}

// SlotConflictResponse is an active slot of a bus that overlaps a probed slot.
type SlotConflictResponse struct {
	ScheduleID    string                `json:"scheduleId"`
	Route         AdminRouteRefResponse `json:"route"`
	DepartureTime string                `json:"departureTime" example:"08:00"`
	ArrivalTime   string                `json:"arrivalTime" example:"10:30"`
	Weekdays      []int                 `json:"weekdays"`
}

// TripConflictResponse is a non-cancelled trip of a bus that overlaps a
// probed time range.
type TripConflictResponse struct {
	TripID      string                `json:"tripId"`
	Route       AdminRouteRefResponse `json:"route"`
	DepartureAt string                `json:"departureAt" example:"2026-12-12T01:00:00Z"`
	ArrivalAt   string                `json:"arrivalAt" example:"2026-12-12T03:00:00Z"`
}

// AdminBusResponse is a bus in the Admin pickers. slotConflicts is present in
// slot mode and tripConflicts in trip mode, null otherwise.
type AdminBusResponse struct {
	ID       string `json:"id"`
	Plate    string `json:"plate" example:"10-1003 กรุงเทพมหานคร"`
	Type     string `json:"type" enums:"standard,vip" example:"standard"`
	Layout   string `json:"layout" enums:"2-2,2-1" example:"2-2"`
	RowCount int    `json:"rowCount" example:"10"`
	Capacity int    `json:"capacity" example:"40"`
	Status   string `json:"status" enums:"active,inactive" example:"active"`
	// ActiveScheduleCount and UpcomingTripCount are set by the bus list only.
	ActiveScheduleCount int                    `json:"activeScheduleCount"`
	UpcomingTripCount   int                    `json:"upcomingTripCount"`
	SlotConflicts       []SlotConflictResponse `json:"slotConflicts"`
	TripConflicts       []TripConflictResponse `json:"tripConflicts"`
}

func NewAdminBusResponse(v usecase.AdminBusView) AdminBusResponse {
	out := AdminBusResponse{
		ID: v.PublicID, Plate: v.Plate, Type: string(v.Type), Layout: string(v.Layout), RowCount: v.RowCount, Capacity: v.Capacity, Status: string(v.Status),
		ActiveScheduleCount: v.ActiveScheduleCount, UpcomingTripCount: v.UpcomingTripCount,
	}
	if v.SlotConflicts != nil {
		out.SlotConflicts = make([]SlotConflictResponse, len(v.SlotConflicts))
		for i, c := range v.SlotConflicts {
			wd := c.Weekdays
			if wd == nil {
				wd = []int{}
			}
			out.SlotConflicts[i] = SlotConflictResponse{
				ScheduleID: c.ScheduleID, Route: newAdminRouteRef(c.Route), DepartureTime: c.DepartureTime,
				ArrivalTime: c.ArrivalTime, Weekdays: wd,
			}
		}
	}
	if v.TripConflicts != nil {
		out.TripConflicts = make([]TripConflictResponse, len(v.TripConflicts))
		for i, c := range v.TripConflicts {
			out.TripConflicts[i] = TripConflictResponse{
				TripID: c.TripID, Route: newAdminRouteRef(c.Route), DepartureAt: formatTime(c.DepartureAt), ArrivalAt: formatTime(c.ArrivalAt),
			}
		}
	}
	return out
}

// BusSlotResponse is one slot (active or off) of a bus.
type BusSlotResponse struct {
	ID              string                `json:"id"`
	Route           AdminRouteRefResponse `json:"route"`
	DepartureTime   string                `json:"departureTime" example:"08:00"`
	DurationMinutes int                   `json:"durationMinutes"`
	Weekdays        []int                 `json:"weekdays"`
	Active          bool                  `json:"active"`
}

// BusUsageResponse is a bus with its weekly slots. tripsPerWeek counts active
// slots only.
type BusUsageResponse struct {
	Bus          AdminBusResponse  `json:"bus"`
	Slots        []BusSlotResponse `json:"slots"`
	TripsPerWeek int               `json:"tripsPerWeek"`
}

func NewBusUsageResponse(v usecase.BusUsageView) BusUsageResponse {
	slots := make([]BusSlotResponse, len(v.Slots))
	for i, s := range v.Slots {
		wd := s.Weekdays
		if wd == nil {
			wd = []int{}
		}
		slots[i] = BusSlotResponse{
			ID: s.ScheduleID, Route: newAdminRouteRef(s.Route), DepartureTime: s.DepartureTime,
			DurationMinutes: s.DurationMinutes, Weekdays: wd, Active: s.Active,
		}
	}
	return BusUsageResponse{Bus: NewAdminBusResponse(v.Bus), Slots: slots, TripsPerWeek: v.TripsPerWeek}
}

// AdminTripListResponse is a trip in GET /api/v1/admin/trips and the item of
// POST /api/v1/admin/trips: the picker's fields plus what the Admin trip list
// shows. scheduleId is null for a one-off trip.
type AdminTripListResponse struct {
	PickerTripResponse
	RouteID     string  `json:"routeId"`
	Price       string  `json:"price" example:"650.00"`
	BookingOpen bool    `json:"bookingOpen"`
	SeatsSold   int     `json:"seatsSold"`
	Capacity    int     `json:"capacity"`
	ScheduleID  *string `json:"scheduleId"`
	// ScheduleOverride is true for a hand-edited trip the timetable leaves alone.
	ScheduleOverride bool `json:"scheduleOverride"`
	// Overdue is true for a trip still scheduled at or after its departure.
	Overdue bool `json:"overdue"`
}

func NewAdminTripListResponse(v usecase.AdminTripListItem) AdminTripListResponse {
	return AdminTripListResponse{
		PickerTripResponse: NewPickerTripResponse(v.PickerTripView), RouteID: v.RouteID, Price: v.Price.StringFixed(2),
		BookingOpen: v.BookingOpen, SeatsSold: v.SeatsSold, Capacity: v.Capacity, ScheduleID: v.ScheduleID,
		ScheduleOverride: v.ScheduleOverride, Overdue: v.Overdue,
	}
}

// Envelopes for the OpenAPI document.

type ScheduleListData struct {
	Kind  string             `json:"kind" example:"admin.schedule"`
	Items []ScheduleResponse `json:"items"`
}

type ScheduleListEnvelope struct {
	APIVersion string           `json:"apiVersion" example:"1.0.0"`
	Data       ScheduleListData `json:"data"`
}

type ScheduleSyncData struct {
	Kind string               `json:"kind" example:"admin.scheduleSync"`
	Item ScheduleSyncResponse `json:"item"`
}

type ScheduleSyncEnvelope struct {
	APIVersion string           `json:"apiVersion" example:"1.0.0"`
	Data       ScheduleSyncData `json:"data"`
}

type SyncOnlyData struct {
	Kind string           `json:"kind" example:"admin.scheduleSync"`
	Item SyncOnlyResponse `json:"item"`
}

type SyncOnlyEnvelope struct {
	APIVersion string       `json:"apiVersion" example:"1.0.0"`
	Data       SyncOnlyData `json:"data"`
}

type AdminBusListData struct {
	Kind   string                  `json:"kind" example:"admin.bus"`
	Items  []AdminBusResponse      `json:"items"`
	Counts CatalogueCountsResponse `json:"counts"`
}

type AdminBusListEnvelope struct {
	APIVersion string           `json:"apiVersion" example:"1.0.0"`
	Data       AdminBusListData `json:"data"`
}

type BusUsageListData struct {
	Kind  string             `json:"kind" example:"admin.busUsage"`
	Items []BusUsageResponse `json:"items"`
}

type BusUsageListEnvelope struct {
	APIVersion string           `json:"apiVersion" example:"1.0.0"`
	Data       BusUsageListData `json:"data"`
}

type AdminTripListData struct {
	Kind  string                  `json:"kind" example:"admin.trip"`
	Items []AdminTripListResponse `json:"items"`
	// Pagination is present only when the request carried page.
	Pagination *BookingListPagination `json:"pagination,omitempty"`
}

type AdminTripListEnvelope struct {
	APIVersion string            `json:"apiVersion" example:"1.0.0"`
	Data       AdminTripListData `json:"data"`
}

type AdminTripData struct {
	Kind string                `json:"kind" example:"admin.trip"`
	Item AdminTripListResponse `json:"item"`
}

type AdminTripEnvelope struct {
	APIVersion string        `json:"apiVersion" example:"1.0.0"`
	Data       AdminTripData `json:"data"`
}
