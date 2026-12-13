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

	g.PATCH("/trips/:tripId", h.EditTrip).Doc(
		engine.Summary("Edit a trip"),
		engine.Description("Body {routeId, busId, departureAt, arrivalAt (RFC 3339), price}, every field required; send the current values for the fields that stay. "+
			"Only a scheduled trip can be edited, otherwise TRIP_NOT_EDITABLE (409). The checks of POST /admin/trips apply (field errors, ROUTE_NOT_FOUND, BUS_NOT_FOUND, TRIP_BUS_OVERLAP); the trip never overlaps itself. "+
			"ROUTE_INACTIVE applies whenever the new departure is in the future and the route (or one of its stations) is inactive; BUS_INACTIVE applies only when busId changes, so the times of a trip whose bus was deactivated later can still move. "+
			"With live business (a confirmed booking, a pending one before its deadline, or a live hold) only the times may change, within the same Asia/Bangkok service day; any booking at all locks the bus. "+
			"Refusals are VALIDATION_FAILED with fields: FIELD_LOCKED on routeId, busId or price; DATE_MOVE_LOCKED on departureAt; BEFORE_HOLD_DEADLINE on departureAt when it is less than 5 minutes after the latest live hold or pending booking deadline (params.deadline); "+
			"RETURN_ORDER on departureAt when a round-trip booking's outbound would no longer arrive by its return departure. "+
			"A bus change rebuilds the seat map from the new bus. When a time changes, each live booking's contact gets a time-change email. The trip is marked hand-edited so timetable sync leaves it alone. "+
			"Answers with the trip as GET /admin/trips/{tripId} does."),
		tags,
		engine.In[requestForm.EditTripPath](),
		engine.Out[responseForm.TripOpsEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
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

	g.GET("/trips/:tripId/cancel-preview", h.CancelPreview).Doc(
		engine.Summary("Count what cancelling a trip would touch"),
		engine.Description("paid (confirmed bookings, refunded in full), pending (bookings awaiting payment before their deadline), liveHolds, "+
			"pendingRequests (pending cancellation requests, approved by the cancel), "+
			"emails (one per booking cancelled: each paid or pending booking, plus the other bookings of the pending orders, which are cancelled whole) and overdue (still scheduled at or after departure: the bus may never have left). "+
			"The counts inform the confirmation only; the cancel re-judges everything under its locks. An unknown trip is TRIP_NOT_FOUND."),
		tags,
		engine.In[requestForm.TripPath](),
		engine.Out[responseForm.TripCancelPreviewEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)

	g.POST("/trips/:tripId/cancel", h.CancelTrip).Doc(
		engine.Summary("Cancel a trip"),
		engine.Description("Cancels a scheduled trip, also one past its departure time; departed and completed trips are TRIP_NOT_CANCELLABLE (409). "+
			"The trip becomes cancelled and hand-edited, and keeps its timetable day, so no trip is generated for that day. "+
			"Then every live booking on the trip is cancelled (reason trip_cancelled): a paid one alone, refunded its own total with its tickets cancelled and a pending cancellation request approved "+
			"(the other booking of its order stays); a pending one with its whole order, every booking of it, and their seats released on every trip "+
			"(a payment still in progress is refunded if it succeeds later). "+
			"Each cancelled booking's contact gets one email. Live seat holds are released. "+
			"A booking that fails is skipped and counted in unfinishedCancel; calling this again on the cancelled trip finishes the rest and never emails a booking twice. "+
			"Answers with the trip as GET /admin/trips/{tripId} does."),
		tags,
		engine.In[requestForm.TripPath](),
		engine.Out[responseForm.TripOpsEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)

	g.DELETE("/trips/:tripId", h.DeleteTrip).Doc(
		engine.Summary("Delete a one-off trip that was never booked"),
		engine.Description("Deletes the trip, its seat map and its staff assignments; answers 204 with no body. "+
			"A generated trip (it has a timetable day: cancel it instead), a trip with a booking of any status, or a trip with a live seat hold is TRIP_NOT_DELETABLE (409) "+
			"with fields[0].params.reason generated, has_bookings or held. An unknown trip is TRIP_NOT_FOUND."),
		tags,
		engine.In[requestForm.TripPath](),
		engine.Out[any](http.StatusNoContent),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)

	g.GET("/trips/:tripId/seats", h.SeatMap).Doc(
		engine.Summary("Read a trip's seat map for the Admin"),
		engine.Description("rows, aisleAfterCol (0-based column after which the aisle runs), serverTime and seats. Each seat has seatNo, row, col, "+
			"state (available, held, booked or blocked; a hold counts as held only until its deadline), version (as the seat stream sends it), "+
			"pendingPayment (a held seat whose booking awaits payment) and bookingReference (the booking that owns a booked or pending-payment seat, else null). "+
			"Readable for a trip of any status. An unknown trip is TRIP_NOT_FOUND."),
		tags,
		engine.In[requestForm.TripPath](),
		engine.Out[responseForm.AdminSeatMapEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)

	seatRules := "Body {seatNos}: 1 to 60 unique seat numbers such as 7A, otherwise VALIDATION_FAILED on seatNos (REQUIRED, TOO_LONG or INVALID_VALUE); " +
		"a number the trip does not have is VALIDATION_FAILED with UNKNOWN_SEAT on seatNos and fields[0].params.seatNos (sorted). " +
		"The trip must be scheduled, otherwise TRIP_NOT_EDITABLE (409). The request is all or nothing. " +
		"Customers' seat maps update live; the trip is not marked hand-edited. Answers with the map as GET /admin/trips/{tripId}/seats does."

	g.POST("/trips/:tripId/seats/block", h.BlockSeats).Doc(
		engine.Summary("Block trip seats"),
		engine.Description("Takes the seats out of sale. A seat held now or booked refuses the whole request with SEATS_UNAVAILABLE (409), "+
			"fields[0].params.seatNos naming those seats (sorted). An already blocked seat is left as it is; a seat whose hold has lapsed is blocked. "+seatRules),
		tags,
		engine.In[requestForm.TripSeatsPath](),
		engine.Out[responseForm.AdminSeatMapEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)

	g.POST("/trips/:tripId/seats/unblock", h.UnblockSeats).Doc(
		engine.Summary("Unblock trip seats"),
		engine.Description("Returns blocked seats to sale; any other seat is left as it is. "+seatRules),
		tags,
		engine.In[requestForm.TripSeatsPath](),
		engine.Out[responseForm.AdminSeatMapEnvelope](http.StatusOK),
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

// RegisterStaffTripRoutes mounts GET /api/v1/staff/trips for the Staff role
// only (Admin and Customer get 403).
func RegisterStaffTripRoutes(e *engine.Engine, h *handler.TripOpsHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/staff", authn.Require(), middlewares.RequireRoles(enums.RoleStaff))
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.GET("/trips", h.StaffTrips).Doc(
		engine.Summary("List the trips a Staff member covers for a day"),
		engine.Description("Query date=YYYY-MM-DD (Asia/Bangkok, default today; a malformed date is VALIDATION_FAILED with INVALID_VALUE on date). "+
			"A Supervisor sees every trip; a Checker sees trips departing from a home station or assigned to them; the scope is decided by the server. "+
			"Trips of earlier days that are still departed come first with carriedOver true, then the day's trips by departure time. "+
			"Each item carries status, allowedSteps (the steps open now), overdue (still scheduled at or after departure), checkedIn, passengers and checkInOpensAt."),
		engine.Tags("staff"),
		engine.In[requestForm.StaffDayTripsQuery](),
		engine.Out[responseForm.StaffTripListEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	g.GET("/trips/upcoming", h.StaffUpcomingTrips).Doc(
		engine.Summary("List the trips a Staff member covers from tomorrow"),
		engine.Description("Same scope as GET /staff/trips, for the next 7 Bangkok days after today (tomorrow 00:00 on), any status, ordered by departure. "+
			"Each item is a Staff trip row with checkedIn, passengers and checkInOpensAt."),
		engine.Tags("staff"),
		engine.Out[responseForm.StaffTripListEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
}
