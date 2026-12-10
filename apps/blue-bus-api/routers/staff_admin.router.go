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

// RegisterStaffAdminRoutes mounts the Admin staff management
// under /api/v1/admin. All of them need a session and the admin role; staff
// and customers get 403.
func RegisterStaffAdminRoutes(e *engine.Engine, h *handler.StaffAdminHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/admin", authn.Require(), middlewares.RequireRoles(enums.RoleAdmin))
	tags := engine.Tags("admin")
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.GET("/staff", h.List).Doc(
		engine.Summary("List staff"),
		engine.Description("Staff accounts with the given status (default active), by name. Each item carries the preset, home stations and upcomingTrips "+
			"(extra assigned trips departing from the start of today, not cancelled). A bad status, page or perPage is VALIDATION_FAILED with fields[]."),
		tags,
		engine.In[requestForm.StaffListQuery](),
		engine.Out[responseForm.StaffListEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	g.GET("/staff/:staffId", h.Get).Doc(
		engine.Summary("Get a staff member"),
		engine.Description("An unknown ID, or the ID of a user who is not staff, is STAFF_NOT_FOUND."),
		tags,
		engine.In[requestForm.StaffPath](),
		engine.Out[responseForm.StaffEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.POST("/staff", h.Create).Doc(
		engine.Summary("Create a staff account"),
		engine.Description("Creates an active staff account with the given preset (checker or supervisor) and password. "+
			"name, email, preset and password are all checked together: any bad ones are VALIDATION_FAILED with one fields[] entry each (REQUIRED, INVALID_EMAIL, TOO_LONG, TOO_SHORT, INVALID_VALUE on preset). "+
			"An email already in use is EMAIL_TAKEN (409). The password is never returned."),
		tags,
		engine.In[requestForm.CreateStaffRequest](),
		engine.Out[responseForm.StaffEnvelope](http.StatusCreated),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusConflict),
	)
	g.PATCH("/staff/:staffId", h.Update).Doc(
		engine.Summary("Edit a staff member"),
		engine.Description("Changes name and/or preset in one transaction. preset is checker (sees trips from their home stations and assigned trips) or supervisor (sees every trip). "+
			"Sending neither is VALIDATION_FAILED (REQUIRED on name); an empty name is REQUIRED, a name over 100 characters TOO_LONG, any other preset INVALID_VALUE. "+
			"An unknown ID or a user who is not staff is STAFF_NOT_FOUND."),
		tags,
		engine.In[requestForm.UpdateStaffRequest](),
		engine.Out[responseForm.StaffEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.POST("/staff/:staffId/deactivate", h.Deactivate).Doc(
		engine.Summary("Deactivate a staff account"),
		engine.Description("Sets the account inactive and revokes every session in one transaction, so an open session is refused on its next request and its refresh token stops working. "+
			"Idempotent. An unknown ID or a user who is not staff is STAFF_NOT_FOUND."),
		tags,
		engine.In[requestForm.StaffPath](),
		engine.Out[responseForm.StaffEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.POST("/staff/:staffId/activate", h.Activate).Doc(
		engine.Summary("Activate a staff account"),
		engine.Description("Sets the account active so the member can sign in again. Idempotent. An unknown ID or a user who is not staff is STAFF_NOT_FOUND."),
		tags,
		engine.In[requestForm.StaffPath](),
		engine.Out[responseForm.StaffEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.POST("/staff/:staffId/password", h.SetPassword).Doc(
		engine.Summary("Set a staff member's password"),
		engine.Description("Sets the password, invalidates unused reset links, revokes every session and clears the sign-in block. "+
			"A password outside 8 to 128 characters is VALIDATION_FAILED on password (REQUIRED, TOO_SHORT, TOO_LONG). "+
			"An unknown ID or a user who is not staff is STAFF_NOT_FOUND. The password is never returned."),
		tags,
		engine.In[requestForm.SetStaffPasswordRequest](),
		engine.Out[responseForm.StaffEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.PUT("/staff/:staffId/stations/:stationId", h.AddHomeStation).Doc(
		engine.Summary("Add a home station"),
		engine.Description("Idempotent: adding a station already there answers 200 with the existing assignment. "+
			"An unknown staff member is STAFF_NOT_FOUND, an inactive one STAFF_INACTIVE (409), an unknown station STATION_NOT_FOUND, an inactive station STATION_NOT_ASSIGNABLE (409)."),
		tags,
		engine.In[requestForm.StaffStationPath](),
		engine.Out[responseForm.HomeStationEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.DELETE("/staff/:staffId/stations/:stationId", h.RemoveHomeStation).Doc(
		engine.Summary("Remove a home station"),
		engine.Description("Answers 204, also when the station was not a home station. An unknown staff member (or a user who is not staff) is STAFF_NOT_FOUND (404); an unknown station is 204 too."),
		tags,
		engine.In[requestForm.StaffStationPath](),
		engine.Out[any](http.StatusNoContent),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.GET("/staff/:staffId/trips", h.ListTrips).Doc(
		engine.Summary("List a staff member's assigned trips"),
		engine.Description("Extra trips assigned to the staff member. scope=upcoming (default) holds trips departing at or after the start of today (Asia/Bangkok), any status including cancelled, soonest first; scope=past holds earlier ones, latest first. "+
			"A bad scope, page or perPage is VALIDATION_FAILED with fields[]."),
		tags,
		engine.In[requestForm.StaffTripsQuery](),
		engine.Out[responseForm.TripAssignmentListEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.PUT("/staff/:staffId/trips/:tripId", h.AssignTrip).Doc(
		engine.Summary("Assign a trip to a staff member"),
		engine.Description("Idempotent. An unknown staff member is STAFF_NOT_FOUND, an inactive one STAFF_INACTIVE (409), an unknown trip TRIP_NOT_FOUND. "+
			"A cancelled or completed trip, or one that departed before the start of today (Asia/Bangkok), is TRIP_NOT_ASSIGNABLE (409) with fields[0].params.reason cancelled, completed or past; a trip that departed earlier today is still assignable."),
		tags,
		engine.In[requestForm.StaffTripPath](),
		engine.Out[responseForm.TripAssignmentEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.DELETE("/staff/:staffId/trips/:tripId", h.UnassignTrip).Doc(
		engine.Summary("Unassign a trip from a staff member"),
		engine.Description("Answers 204, also when the trip was not assigned. An unknown staff member (or a user who is not staff) is STAFF_NOT_FOUND (404); an unknown trip is 204 too."),
		tags,
		engine.In[requestForm.StaffTripPath](),
		engine.Out[any](http.StatusNoContent),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
}
