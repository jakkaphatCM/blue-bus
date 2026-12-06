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

// RegisterBookingRoutes mounts the booking endpoints under /api/v1/bookings.
// All of them need a session and the customer role.
func RegisterBookingRoutes(e *engine.Engine, h *handler.BookingHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/bookings", authn.Require(), middlewares.RequireRoles(enums.RoleCustomer))
	tags := engine.Tags("bookings")
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.POST("", h.Create).Doc(
		engine.Summary("Create a booking from the caller's live hold"),
		engine.Description("Converts the hold into a pending_payment booking with a price snapshot per seat. Answers 201 when created and 200 with the existing booking when the hold was already converted. "+
			"Field errors come back as VALIDATION_FAILED with fields[]; a hold that is gone or expired is HOLD_NOT_FOUND or HOLD_EXPIRED. The full identity number is never returned, only idLast4."),
		tags,
		engine.In[requestForm.CreateBookingRequest](),
		engine.Out[responseForm.BookingEnvelope](http.StatusCreated),
		engine.Out[responseForm.BookingEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.GET("", h.List).Doc(
		engine.Summary("List the caller's bookings by tab"),
		engine.Description("tab=upcoming holds bookings that are pending payment inside their deadline, or confirmed with the last leg not yet arrived; tab=history holds the rest, newest first. "+
			"Each item is a summary with no passengers, contact, seats or tickets. A bad tab, page or perPage is VALIDATION_FAILED with fields[]."),
		tags,
		engine.In[requestForm.BookingListQuery](),
		engine.Out[responseForm.BookingListEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	// Registered before /:bookingId so "current" is not read as an ID (gin
	// would also accept either order; this keeps it obvious).
	g.GET("/current", h.Current).Doc(
		engine.Summary("Get the caller's live booking"),
		engine.Description("item.booking is the caller's pending booking inside its payment deadline, or null."),
		tags,
		engine.Out[responseForm.CurrentBookingEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	g.GET("/:bookingId", h.Get).Doc(
		engine.Summary("Get one of the caller's bookings"),
		engine.Description("An unknown booking, or another customer's, is BOOKING_NOT_FOUND."),
		tags,
		engine.In[requestForm.BookingPath](),
		engine.Out[responseForm.BookingEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.POST("/:bookingId/cancel", h.Cancel).Doc(
		engine.Summary("Cancel one of the caller's unpaid bookings"),
		engine.Description("Frees the seats and sets the booking cancelled with cancellationReason customer. Repeating it on a booking the customer already cancelled answers 200 with the booking. "+
			"A confirmed booking is CANCELLATION_REQUIRES_REQUEST; any other refusal is CANCELLATION_NOT_ALLOWED with fields[0] {field: booking, code: CANCELLATION_BLOCKED, params.reason} (e.g. payment_in_progress, not_cancellable). "+
			"An unknown booking, or another customer's, is BOOKING_NOT_FOUND."),
		tags,
		engine.In[requestForm.BookingPath](),
		engine.Out[responseForm.BookingEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.POST("/:bookingId/cancellation-request", h.RequestCancellation).Doc(
		engine.Summary("Ask to cancel one of the caller's confirmed bookings"),
		engine.Description("Files a pending cancellation request for an Admin to decide; allowed until 24 hours before the first departure. "+
			"reason is required (change_of_plans, illness_emergency, wrong_booking, other); note is trimmed, at most 500 characters and required for other. Field errors come back as VALIDATION_FAILED with fields[]. "+
			"A request already pending is CANCELLATION_REQUEST_EXISTS; any other refusal is CANCELLATION_NOT_ALLOWED with fields[0].params.reason (e.g. past_cutoff, request_rejected, departed, checked_in, not_cancellable). "+
			"An unknown booking, or another customer's, is BOOKING_NOT_FOUND."),
		tags,
		engine.In[requestForm.CancellationRequestRequest](),
		engine.Out[responseForm.BookingEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.DELETE("/:bookingId/cancellation-request", h.WithdrawCancellationRequest).Doc(
		engine.Summary("Withdraw the caller's pending cancellation request"),
		engine.Description("Allowed until the first departure, also after the request deadline. No pending request (none, already decided, or lapsed at departure) is CANCELLATION_REQUEST_NOT_PENDING. "+
			"An unknown booking, or another customer's, is BOOKING_NOT_FOUND."),
		tags,
		engine.In[requestForm.BookingPath](),
		engine.Out[responseForm.BookingEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
}
