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

// RegisterOrderRoutes mounts the order endpoints under /api/v1/orders: an
// order is one checkout (hold, deadline, total and payment attempts) with one
// booking per trip. The payment route is RegisterPaymentRoutes'. All of them
// need a session and the customer role.
func RegisterOrderRoutes(e *engine.Engine, h *handler.OrderHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/orders", authn.Require(), middlewares.RequireRoles(enums.RoleCustomer))
	tags := engine.Tags("orders")
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.POST("", h.Create).Doc(
		engine.Summary("Create an order from the caller's live hold"),
		engine.Description("Converts the hold into a pending_payment order with one booking per trip of the hold (a round trip gives two bookings, each with its own reference), with a price snapshot per seat. "+
			"Each passenger names one seat per trip. Answers 201 when created and 200 with the existing order when the hold was already converted. "+
			"Field errors come back as VALIDATION_FAILED with fields[]; a hold that is gone or expired is HOLD_NOT_FOUND or HOLD_EXPIRED; a trip of the hold that is no longer scheduled is TRIP_NOT_BOOKABLE. The full identity number is never returned, only idLast4."),
		tags,
		engine.In[requestForm.CreateOrderRequest](),
		engine.Out[responseForm.OrderEnvelope](http.StatusCreated),
		engine.Out[responseForm.OrderEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	// Registered before /:orderId so "current" is not read as an ID (gin
	// would also accept either order; this keeps it obvious).
	g.GET("/current", h.Current).Doc(
		engine.Summary("Get the caller's live order"),
		engine.Description("item.order is the caller's pending order inside its payment deadline, or null."),
		tags,
		engine.Out[responseForm.CurrentOrderEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	g.GET("/:orderId", h.Get).Doc(
		engine.Summary("Get one of the caller's orders"),
		engine.Description("The order with its bookings in departure order, its payment attempts (newest first) and the order-level paymentStatus. "+
			"An unknown order, or another customer's, is ORDER_NOT_FOUND."),
		tags,
		engine.In[requestForm.OrderPath](),
		engine.Out[responseForm.OrderEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.POST("/:orderId/cancel", h.Cancel).Doc(
		engine.Summary("Cancel one of the caller's unpaid orders"),
		engine.Description("Cancels the order and every booking of it with cancellationReason customer and frees their seats on every trip. Repeating it on an order the customer already cancelled answers 200 with the order. "+
			"A paid order is CANCELLATION_REQUIRES_REQUEST (each booking then has its own cancellation request); any other refusal is CANCELLATION_NOT_ALLOWED with fields[0] {field: order, code: CANCELLATION_BLOCKED, params.reason} (payment_in_progress, not_cancellable). "+
			"An unknown order, or another customer's, is ORDER_NOT_FOUND."),
		tags,
		engine.In[requestForm.OrderPath](),
		engine.Out[responseForm.OrderEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
}
