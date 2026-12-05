package routers

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
)

// RegisterTicketRoutes mounts the ticket PDF download. Customers read their
// own bookings; admins read any. It is its own group because the booking
// routes are customer-only.
func RegisterTicketRoutes(e *engine.Engine, h *handler.TicketHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/bookings", authn.Require(), middlewares.RequireRoles(enums.RoleCustomer, enums.RoleAdmin))
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.GET("/:bookingId/tickets.pdf", h.PDF).Doc(
		engine.Summary("Download a booking's tickets as a PDF"),
		engine.Description("Success is not an envelope: the body is application/pdf, one ticket per A4 page, sent as an attachment named bluebus-<reference>.pdf with Cache-Control: no-store. "+
			"A customer reaches only their own booking (another's is BOOKING_NOT_FOUND); an admin reaches any. A booking without tickets is TICKETS_NOT_AVAILABLE. lang is th (default) or en; anything else is VALIDATION_FAILED on field lang."),
		engine.Tags("bookings"),
		engine.In[requestForm.TicketsPDFRequest](),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
}
