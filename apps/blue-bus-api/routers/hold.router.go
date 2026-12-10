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

// RegisterHoldRoutes mounts the seat-hold endpoints under /api/v1/holds. All
// of them need a session and the customer role.
func RegisterHoldRoutes(e *engine.Engine, h *handler.HoldHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/holds", authn.Require(), middlewares.RequireRoles(enums.RoleCustomer))
	tags := engine.Tags("holds")
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.POST("", h.Create).Doc(
		engine.Summary("Hold seats for one trip or a round trip"),
		engine.Description("Atomically holds every requested seat or none, for the hold TTL, and replaces the caller's previous hold. "+
			"Field errors come back as VALIDATION_FAILED with fields[] (legs, legs[i].tripId, legs[i].seatNos); a trip or seat that cannot be held is TRIP_NOT_FOUND, TRIP_NOT_BOOKABLE or SEATS_UNAVAILABLE (fields[].params.seatNos lists the seats). "+
			"A live pending order blocks a new hold with 409 PENDING_BOOKING_EXISTS (fields[0] is replaceOrderId, params carry orderId and references, its bookings' references in departure order); resend with replaceOrderId set to that ID to cancel it and hold. "+
			"An order whose payment attempt is still pending answers 409 PAYMENT_IN_PROGRESS (same field and params) even with consent. "+
			"More than 20 requests by one user within 10 minutes are RATE_LIMITED (429, Retry-After)."),
		tags,
		engine.In[requestForm.CreateHoldRequest](),
		engine.Out[responseForm.HoldEnvelope](http.StatusCreated),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusTooManyRequests),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.GET("/current", h.Current).Doc(
		engine.Summary("Get the caller's live hold"),
		engine.Description("item.hold is null when the caller has no live hold."),
		tags,
		engine.Out[responseForm.CurrentHoldEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	g.DELETE("/:holdId", h.Release).Doc(
		engine.Summary("Release a hold"),
		engine.Description("Frees the caller's hold and answers 204. Releasing a hold that is no longer active also answers 204. An unknown hold, or another customer's, is HOLD_NOT_FOUND."),
		tags,
		engine.In[requestForm.HoldPath](),
		engine.Out[any](http.StatusNoContent),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
}
