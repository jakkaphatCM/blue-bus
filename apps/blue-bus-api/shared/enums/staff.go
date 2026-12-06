package enums

// StaffPreset is a staff member's access level. Checker sees trips from their
// home stations and trips assigned to them; supervisor sees every trip.
type StaffPreset string

const (
	StaffPresetChecker    StaffPreset = "checker"
	StaffPresetSupervisor StaffPreset = "supervisor"
)

func (p StaffPreset) Valid() bool {
	return p == StaffPresetChecker || p == StaffPresetSupervisor
}

// StaffTripScope selects which of a staff member's extra trips to list.
type StaffTripScope string

const (
	StaffTripScopeUpcoming StaffTripScope = "upcoming"
	StaffTripScopePast     StaffTripScope = "past"
)

func (s StaffTripScope) Valid() bool {
	return s == StaffTripScopeUpcoming || s == StaffTripScopePast
}
