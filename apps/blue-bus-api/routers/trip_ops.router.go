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

// RegisterTripOpsRoutes mounts the Admin trip page endpoints under
// /api/v1/admin/trips. All of them need a session and the admin role; staff
// and customers get 403.
func RegisterTripOpsRoutes(e *engine.Engine, h *handler.TripOpsHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/admin", authn.Require(), middlewares.RequireRoles(enums.RoleAdmin))
	tags := engine.Tags("admin")
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.GET("/trips/:tripId", h.Detail).Doc(
		engine.Summary("Read one trip with its rules"),
		engine.Description("The list item (same fields as GET /trips) plus what the Admin trip page needs at this moment: source (schedule, manual or override), "+
			"seats (sold, pendingPayment for seats held by a booking awaiting payment, held for a hold still being filled in, free, capacity), overdue (still scheduled at or after departure), "+
			"allowedSteps (the status steps the trip may take now), locks (route, bus, price and dateMove fields an edit may not change), cancellable, deleteBlock "+
			"(generated, has_bookings or held; null when the trip can be deleted), coverage (active Checkers whose home station is the trip's origin or who are assigned to it; "+
			"Supervisors cover every trip and are not listed; via is home_station or assigned) and unfinishedCancel (live bookings still on a cancelled trip). "+
			"An unknown trip is TRIP_NOT_FOUND."),
		tags,
		engine.In[requestForm.TripPath](),
		engine.Out[responseForm.TripOpsEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)

	g.POST("/trips/:tripId/booking", h.SetBookingOpen).Doc(
		engine.Summary("Open or close online booking on a trip"),
		engine.Description("Body {open: bool}. Closing stops new seat holds only: holds and pending bookings already made still confirm and pay. "+
			"The trip must be scheduled, otherwise TRIP_NOT_EDITABLE (409). The trip is marked hand-edited so timetable sync leaves it alone. "+
			"Answers with the trip as GET /admin/trips/{tripId} does."),
		tags,
		engine.In[requestForm.TripBookingPath](),
		engine.Out[responseForm.TripOpsEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
}

// RegisterTripStatusRoutes mounts POST /api/v1/trips/:tripId/status for Admin
// and Staff. A Staff actor must cover the trip; the usecase answers 404 when not.
func RegisterTripStatusRoutes(e *engine.Engine, h *handler.TripOpsHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1", authn.Require(), middlewares.RequireRoles(enums.RoleAdmin, enums.RoleStaff))
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.POST("/trips/:tripId/status", h.SetStatus).Doc(
		engine.Summary("Move a trip one status step"),
		engine.Description("to is departed, completed or scheduled. Allowed steps: scheduled to departed from 5 minutes before departure, departed to completed, departed back to scheduled, completed back to departed; "+
			"cancelled is final. Any other step is TRIP_STATUS_INVALID (409) with fields[0].params.allowed listing the steps open now. "+
			"A Staff caller must be a Supervisor or a Checker covering the trip; otherwise TRIP_NOT_FOUND. Answers with the trip as GET /admin/trips/{tripId} does."),
		engine.Tags("trips"),
		engine.In[requestForm.TripStatusPath](),
		engine.Out[responseForm.TripOpsEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
}
