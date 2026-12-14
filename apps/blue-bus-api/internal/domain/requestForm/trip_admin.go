package requestForm

// ScheduleRequest is the body of POST and PUT /api/v1/admin/schedules. On PUT
// the route cannot change: routeId may be left out or repeat the slot's route.
// Shape only: the usecase validates the values.
type ScheduleRequest struct {
	RouteID         string `json:"routeId" description:"Route public ID. Required on POST" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	DepartureTime   string `json:"departureTime" description:"HH:MM, Asia/Bangkok wall-clock time" example:"08:00"`
	DurationMinutes int    `json:"durationMinutes" description:"1 to 1439" example:"150"`
	Weekdays        []int  `json:"weekdays" description:"ISO weekdays, 1 = Monday to 7 = Sunday" example:"[1,2,3,4,5]"`
	BusID           string `json:"busId" description:"Bus public ID" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	Price           string `json:"price" description:"Decimal string in THB, at most 2 decimals" example:"850.00"`
	Active          *bool  `json:"active" description:"Required"`
}

// SchedulePath is a slot in a path.
type SchedulePath struct {
	ScheduleID string `path:"scheduleId" description:"Slot public ID"`
}

// UpdateScheduleRequest documents PUT /api/v1/admin/schedules/{scheduleId}:
// the slot in the path plus the ScheduleRequest body.
type UpdateScheduleRequest struct {
	SchedulePath
	ScheduleRequest
}

// ScheduleListQuery is the query of GET /api/v1/admin/schedules.
type ScheduleListQuery struct {
	RouteID string `query:"routeId" description:"Optional route public ID"`
}

// AdminBusesQuery is the query of GET /api/v1/admin/buses. Documentation
// only: the handler parses it so every bad value is a field error. Give the
// slot parameters or the trip parameters, never both.
type AdminBusesQuery struct {
	Q                 string `query:"q" description:"Trimmed, at most 100 characters; matched anywhere in the plate, case-insensitively"`
	Status            string `query:"status" description:"Optional bus status filter" enums:"active,inactive"`
	Type              string `query:"type" description:"Optional bus type filter" enums:"standard,vip"`
	DepartureTime     string `query:"departureTime" description:"Slot mode: HH:MM (Asia/Bangkok)" example:"08:00"`
	DurationMinutes   int    `query:"durationMinutes" description:"Slot mode: 1 to 1439"`
	Weekdays          string `query:"weekdays" description:"Slot mode: comma-separated ISO weekdays" example:"1,2,3"`
	ExcludeScheduleID string `query:"excludeScheduleId" description:"Slot mode: the slot being edited, which never conflicts with itself"`
	DepartureAt       string `query:"departureAt" description:"Trip mode: RFC 3339" example:"2026-12-12T01:00:00Z"`
	ArrivalAt         string `query:"arrivalAt" description:"Trip mode: RFC 3339" example:"2026-12-12T03:00:00Z"`
	ExcludeTripID     string `query:"excludeTripId" description:"Trip mode: the trip being edited, which never conflicts with itself"`
}

// AdminTripListQuery is the query of GET /api/v1/admin/trips.
type AdminTripListQuery struct {
	Date           string `query:"date" description:"Required. YYYY-MM-DD in Asia/Bangkok" example:"2026-12-03"`
	OriginProvince string `query:"originProvince" description:"Optional exact match on the origin station's province"`
	RouteID        string `query:"routeId" description:"Optional route public ID"`
	Status         string `query:"status" description:"Optional trip status" enums:"scheduled,departed,completed,cancelled"`
	StaffID        string `query:"staffId" description:"Optional staff user public ID; fills assigned and coveredByHomeStation"`
	Page           int    `query:"page" description:"Optional 1-based page; without it the whole day is returned, unpaginated"`
	PerPage        int    `query:"perPage" description:"1 to 100, default 20; only used with page"`
}

// CreateTripRequest is the body of POST /api/v1/admin/trips (one-off trip).
type CreateTripRequest struct {
	RouteID     string `json:"routeId" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	BusID       string `json:"busId" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	DepartureAt string `json:"departureAt" description:"RFC 3339" example:"2026-12-12T01:00:00Z"`
	ArrivalAt   string `json:"arrivalAt" description:"RFC 3339" example:"2026-12-12T03:00:00Z"`
	Price       string `json:"price" description:"Decimal string in THB" example:"650.00"`
}
