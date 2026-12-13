package usecase

import "github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"

// The catalogue retirement rules are defined here and nowhere else. Each
// returns the first matching refusal reason and true, or ("", false) when the
// action is allowed.

// StationDeactivateBlock: no active route may use the station.
func StationDeactivateBlock(activeRoutes int) (enums.CatalogueBlockReason, bool) {
	if activeRoutes > 0 {
		return enums.HasActiveRoutes, true
	}
	return "", false
}

// StationDeleteBlock: no route (any status) and no staff home-station row.
func StationDeleteBlock(routes, homeStaff int) (enums.CatalogueBlockReason, bool) {
	if routes > 0 {
		return enums.HasRoutes, true
	}
	if homeStaff > 0 {
		return enums.HomeStation, true
	}
	return "", false
}

// RouteDeactivateBlock: no active slot and no upcoming trip.
func RouteDeactivateBlock(activeSchedules, upcomingTrips int) (enums.CatalogueBlockReason, bool) {
	if activeSchedules > 0 {
		return enums.HasActiveSchedules, true
	}
	if upcomingTrips > 0 {
		return enums.HasUpcomingTrips, true
	}
	return "", false
}

// RouteHistoryBlock guards route delete and route station change: no trip
// (any status) and no slot (any status).
func RouteHistoryBlock(trips, schedules int) (enums.CatalogueBlockReason, bool) {
	if trips > 0 {
		return enums.HasTrips, true
	}
	if schedules > 0 {
		return enums.HasSchedules, true
	}
	return "", false
}
