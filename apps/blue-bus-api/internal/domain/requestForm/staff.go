package requestForm

// StaffListQuery is the query of GET /api/v1/admin/staff. Documentation only:
// the handler parses and validates it so every bad value is a field error.
type StaffListQuery struct {
	Status  string `query:"status" description:"active (default) or inactive" enums:"active,inactive"`
	Page    int    `query:"page" description:"1-based page, default 1"`
	PerPage int    `query:"perPage" description:"1 to 50, default 10"`
}

// StaffPath is a staff member in a path.
type StaffPath struct {
	StaffID string `path:"staffId" description:"Staff user public ID"`
}

// UpdateStaffRequest sets a staff member's preset. Shape only: the usecase
// validates the value.
type UpdateStaffRequest struct {
	StaffID string `json:"-" path:"staffId" description:"Staff user public ID"`

	Preset string `json:"preset" example:"supervisor" enums:"checker,supervisor"`
}

// StaffStationPath is a staff member's home station in a path.
type StaffStationPath struct {
	StaffID   string `path:"staffId" description:"Staff user public ID"`
	StationID string `path:"stationId" description:"Station public ID"`
}

// StaffTripsQuery is the query of GET /api/v1/admin/staff/{staffId}/trips.
type StaffTripsQuery struct {
	StaffID string `path:"staffId" description:"Staff user public ID"`

	Scope   string `query:"scope" description:"upcoming (default) or past" enums:"upcoming,past"`
	Page    int    `query:"page" description:"1-based page, default 1"`
	PerPage int    `query:"perPage" description:"1 to 50, default 10"`
}

// StaffTripPath is an assigned trip in a path.
type StaffTripPath struct {
	StaffID string `path:"staffId" description:"Staff user public ID"`
	TripID  string `path:"tripId" description:"Trip public ID"`
}

// AdminTripsQuery is the query of GET /api/v1/admin/trips.
type AdminTripsQuery struct {
	Date    string `query:"date" description:"Required. YYYY-MM-DD in Asia/Bangkok" example:"2026-12-03"`
	StaffID string `query:"staffId" description:"Optional staff user public ID; fills assigned and coveredByHomeStation"`
}
