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
}
