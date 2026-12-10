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

// CreateStaffRequest creates a staff account. Shape only: the usecase
// validates every value, so all bad fields come back at once.
type CreateStaffRequest struct {
	Name     string `json:"name" example:"Somchai Jaidee"`
	Email    string `json:"email" example:"somchai@bluebus.local"`
	Preset   string `json:"preset" example:"checker" enums:"checker,supervisor"`
	Password string `json:"password" description:"8 to 128 characters; never returned"`
}

// UpdateStaffRequest changes a staff member's name and/or preset. Send at
// least one. Shape only: the usecase validates the values.
type UpdateStaffRequest struct {
	StaffID string `json:"-" path:"staffId" description:"Staff user public ID"`

	Name   *string `json:"name,omitempty" example:"Somchai Jaidee"`
	Preset *string `json:"preset,omitempty" example:"supervisor" enums:"checker,supervisor"`
}

// SetStaffPasswordRequest sets a staff member's password.
type SetStaffPasswordRequest struct {
	StaffID string `json:"-" path:"staffId" description:"Staff user public ID"`

	Password string `json:"password" description:"8 to 128 characters; never returned"`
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
