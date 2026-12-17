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

// RegisterCheckInRoutes mounts the check-in endpoints. The manifest and the
// check-in history are open to Admin and Staff; verify, lookup and check-in are
// Staff only. Staff reach a trip only when they cover it (else TRIP_NOT_FOUND).
func RegisterCheckInRoutes(e *engine.Engine, h *handler.CheckInHandler, authn *middlewares.Authenticator) {
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }
	tags := engine.Tags("checkin")

	read := e.Group("/api/v1/trips", authn.Require(), middlewares.RequireRoles(enums.RoleAdmin, enums.RoleStaff))
	read.GET("/:tripId/manifest", h.Manifest).Doc(
		engine.Summary("Read a trip's passenger manifest"),
		engine.Description("Passengers to board, in seat order: a valid or used ticket of a confirmed booking, or any ticket with a check-in (bookingCancelled marks a checked-in ticket whose booking was cancelled later). "+
			"checkedIn and total count the same rows; opensAt is when check-in opens (2 hours before departure); serverTime is the moment of the read. "+
			"layout is the bus seat layout read with the rows (rows, aisleAfterCol, every seat's seatNo, row and col; positions only, no state or passenger) for the Staff seat view. "+
			"Admin sees every trip; Staff only trips they cover, otherwise TRIP_NOT_FOUND."),
		tags,
		engine.In[requestForm.TripPath](),
		engine.Out[responseForm.ManifestEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	read.GET("/:tripId/check-ins", h.History).Doc(
		engine.Summary("List the check-ins made on a trip"),
		engine.Description("Newest first, each with the ticket, passenger, seat, booking reference, who checked it in (staffId, staffName), method (qr or manual) and time. "+
			"Admin sees every trip; Staff only trips they cover, otherwise TRIP_NOT_FOUND."),
		tags,
		engine.In[requestForm.TripPath](),
		engine.Out[responseForm.CheckInHistoryEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)

	staff := e.Group("/api/v1/staff/trips", authn.Require(), middlewares.RequireRoles(enums.RoleStaff))
	staff.POST("/:tripId/verify", h.Verify).Doc(
		engine.Summary("Judge a scanned QR token against a trip"),
		engine.Description("Body {token}. Changes nothing. outcome is one of valid, already_checked_in, ticket_cancelled, trip_cancelled, not_paid, wrong_trip (realTrip says where the ticket belongs), too_early (opensAt), departed or invalid_code "+
			"(a token we did not issue; every other field is empty). Ticket outcomes carry passengerName, seatNo, bookingReference, bookingStatus, paymentStatus and, when checked in, checkIn. "+
			"A trip the Staff member does not cover is TRIP_NOT_FOUND."),
		tags,
		engine.In[requestForm.CheckInVerifyPath](),
		engine.Out[responseForm.CheckInVerdictEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	staff.GET("/:tripId/lookup", h.Lookup).Doc(
		engine.Summary("Find a booking by its reference on a trip"),
		engine.Description("Query reference (required, trimmed, case-insensitive). Answers the booking and the verdict of each of its tickets on this trip, by seat. "+
			"outcome is set when the booking as a whole cannot board (not_paid, or ticket_cancelled for a cancelled booking without tickets) and tickets is then empty. "+
			"An unknown reference, or a booking with no leg on this trip, is BOOKING_NOT_FOUND; a missing reference is VALIDATION_FAILED with REQUIRED on reference."),
		tags,
		engine.In[requestForm.CheckInLookupQuery](),
		engine.Out[responseForm.CheckInLookupEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	staff.POST("/:tripId/check-ins", h.CheckIn).Doc(
		engine.Summary("Check in tickets of one booking"),
		engine.Description("Body {ticketIds (1 to 6, all of one booking with a leg on this trip), method (qr or manual)}. A bad method is INVALID_VALUE on method; unknown or foreign ticket IDs are INVALID_VALUE on ticketIds. "+
			"Answers one verdict per ticket in seat order: checked_in for each ticket checked in now, otherwise the reason it was not (already_checked_in, ticket_cancelled, trip_cancelled, not_paid, too_early, departed). "+
			"Re-sending is idempotent: an already checked-in ticket answers already_checked_in with the original checkIn. Check-in opens 2 hours before departure and closes when the trip is departed or completed."),
		tags,
		engine.In[requestForm.CheckInPath](),
		engine.Out[responseForm.CheckInResultEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
}
