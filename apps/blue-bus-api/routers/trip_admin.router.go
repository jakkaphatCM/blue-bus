package routers

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
)

// RegisterTripAdminRoutes mounts the Admin timetable, bus and trip endpoints
// under /api/v1/admin (routes are in RegisterCatalogueAdminRoutes). All of
// them need a session and the admin role; staff and customers get 403.
func RegisterTripAdminRoutes(e *engine.Engine, h *handler.TripAdminHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/admin", authn.Require(), middlewares.RequireRoles(enums.RoleAdmin))
	tags := engine.Tags("admin")
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	const slotRules = "A slot repeats weekly: departureTime is HH:MM (Asia/Bangkok), durationMinutes 1 to 1439, weekdays a non-empty unique list of ISO numbers 1 (Monday) to 7, " +
		"price a decimal string above 0 with at most 2 decimals, active required. A bad value is VALIDATION_FAILED with fields[]. " +
		"An unknown route is ROUTE_NOT_FOUND and an unknown bus BUS_NOT_FOUND (404). While the slot is active, an inactive route (or station) is ROUTE_INACTIVE, " +
		"an inactive bus BUS_INACTIVE and an overlap with another active slot of the bus SCHEDULE_BUS_CONFLICT (409, fields[0].params names the other slot). " +
		"sync reports what the write did to the slot's trips: created, removed (deleted plus cancelled-and-detached), repriced, kept (trips with live bookings or holds left in place), " +
		"skipped (due days that got no trip) and unassigned (staff assignments left on a cancelled trip)."

	g.GET("/schedules", h.ListSchedules).Doc(
		engine.Summary("List timetable slots"),
		engine.Description("Every slot, not paginated, ordered by route then departure time; routeId limits it to one route (unknown is ROUTE_NOT_FOUND). "+
			"gaps are due days of an active slot with no trip, outdatedTrips future trips kept although they no longer match the slot."),
		tags,
		engine.In[requestForm.ScheduleListQuery](),
		engine.Out[responseForm.ScheduleListEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.POST("/schedules", h.CreateSchedule).Doc(
		engine.Summary("Create a timetable slot"),
		engine.Description("Saves the slot, then generates its trips. "+slotRules),
		tags,
		engine.In[requestForm.ScheduleRequest](),
		engine.Out[responseForm.ScheduleSyncEnvelope](http.StatusCreated),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.PUT("/schedules/:scheduleId", h.UpdateSchedule).Doc(
		engine.Summary("Replace a timetable slot"),
		engine.Description("Replaces everything but the route, reconciles the slot's future trips, then generates. routeId may be left out; one that differs is VALIDATION_FAILED. "+
			"The on/off toggle sends the full body with active flipped. An unknown slot is SCHEDULE_NOT_FOUND. "+slotRules),
		tags,
		engine.In[requestForm.UpdateScheduleRequest](),
		engine.Out[responseForm.ScheduleSyncEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.DELETE("/schedules/:scheduleId", h.DeleteSchedule).Doc(
		engine.Summary("Delete a timetable slot"),
		engine.Description("Reconciles as a disable, detaches the trips that remain and removes the slot. Answers 200 with the sync report, not 204, because the report matters. "+
			"An unknown slot is SCHEDULE_NOT_FOUND."),
		tags,
		engine.In[requestForm.SchedulePath](),
		engine.Out[responseForm.SyncOnlyEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.GET("/buses", h.Buses).Doc(
		engine.Summary("List buses, optionally with availability"),
		engine.Description("Buses ordered by plate. q is normalized like a plate (trimmed, whitespace runs, NBSP included, collapsed to one space), at most 100 characters (TOO_LONG on q) and matched anywhere in the plate, case-insensitively; status filters active or inactive and type standard or vip (INVALID_VALUE on an unknown value). "+
			"Each bus carries rowCount, activeScheduleCount (active timetable slots) and upcomingTripCount; counts {active, inactive} applies q and type but not status, for the tabs. Two optional availability probes reuse the save-time rules, so the picker and the save never disagree. "+
			"Slot mode (departureTime, durationMinutes, weekdays as comma-separated ISO numbers, optional excludeScheduleId) adds slotConflicts[]: the bus's other active slots that overlap, by the SCHEDULE_BUS_CONFLICT rule. "+
			"Trip mode (departureAt and arrivalAt, RFC 3339, optional excludeTripId) adds tripConflicts[]: non-cancelled trips overlapping [departureAt, arrivalAt), by the trips_bus_no_overlap rule; the excluded trip (the one being edited) is never listed. "+
			"A malformed or partial probe, or both probes at once, is VALIDATION_FAILED with fields[]."),
		tags,
		engine.In[requestForm.AdminBusesQuery](),
		engine.Out[responseForm.AdminBusListEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	g.GET("/buses/usage", h.BusUsage).Doc(
		engine.Summary("Bus usage"),
		engine.Description("Every bus, inactive included, with all its slots (active and off) and tripsPerWeek, which counts active slots only. Not paginated."),
		tags,
		engine.Out[responseForm.BusUsageListEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	g.GET("/trips", h.Trips).Doc(
		engine.Summary("List the trips of a day"),
		engine.Description("The trips departing on date (YYYY-MM-DD, Asia/Bangkok), any status, ordered by departureAt then id. Without page the whole day is returned and the response has no pagination (the staff picker's mode); "+
			"with page (1-based, optional perPage 1 to 100, default 20) one page is returned with the pagination envelope, total being the count after the filters. A bad page or perPage is INVALID_VALUE (VALIDATION_FAILED). Optional filters: originProvince (exact match on the origin station's province), routeId, status. "+
			"Each item carries the staff picker's fields (assignable is false with notAssignableReason cancelled, completed or past) plus routeId, price, bookingOpen, seatsSold, capacity and scheduleId (null for a one-off trip). "+
			"With staffId, assigned and coveredByHomeStation say how that staff member already reaches the trip; without it both are false. "+
			"A missing date is REQUIRED and a malformed date or status INVALID_VALUE (VALIDATION_FAILED); an unknown staffId is STAFF_NOT_FOUND and an unknown routeId ROUTE_NOT_FOUND."),
		tags,
		engine.In[requestForm.AdminTripListQuery](),
		engine.Out[responseForm.AdminTripListEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.POST("/trips", h.CreateTrip).Doc(
		engine.Summary("Create a one-off trip"),
		engine.Description("Creates a trip outside the timetable (scheduleId null, booking open) with its seats. departureAt must be in the future (DATE_IN_PAST on departureAt), arrivalAt after departureAt, "+
			"price above 0. An unknown route is ROUTE_NOT_FOUND, an inactive one ROUTE_INACTIVE, an unknown bus BUS_NOT_FOUND, an inactive one BUS_INACTIVE (409), "+
			"and a bus with another non-cancelled trip overlapping the time range TRIP_BUS_OVERLAP (409)."),
		tags,
		engine.In[requestForm.CreateTripRequest](),
		engine.Out[responseForm.AdminTripEnvelope](http.StatusCreated),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
}
