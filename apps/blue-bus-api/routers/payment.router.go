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

// RegisterPaymentRoutes mounts the customer payment endpoint on an order
// (session + customer role) and the public, signature-authenticated callback.
func RegisterPaymentRoutes(e *engine.Engine, h *handler.PaymentHandler, authn *middlewares.Authenticator) {
	tags := engine.Tags("payments")
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	e.POST("/api/v1/orders/:orderId/payments", authn.Require(), middlewares.RequireRoles(enums.RoleCustomer), h.Create).Doc(
		engine.Summary("Start a simulated payment on the caller's order"),
		engine.Description("One payment covers the whole order (amount is the order's total, every booking of it). "+
			"Requires the Idempotency-Key header (8 to 100 characters, unique per caller): a repeated key returns the existing attempt with 200 whatever the order's state, a new one answers 201; a key already used on another order is VALIDATION_FAILED on Idempotency-Key. "+
			"The simulator later delivers a signed callback that settles the attempt and confirms every booking of the order or none. outcome is success or failure; failureReason is required for failure and refused otherwise. "+
			"An order that is not pending_payment is BOOKING_NOT_PAYABLE with fields[0] {field: orderId, params.status} (expired, cancelled or paid); a trip of the order that is no longer scheduled is TRIP_NOT_BOOKABLE; a second attempt while one is pending is PAYMENT_IN_PROGRESS. "+
			"An unknown order, or another customer's, is ORDER_NOT_FOUND."),
		tags,
		engine.In[requestForm.CreatePaymentRequest](),
		engine.Out[responseForm.PaymentEnvelope](http.StatusCreated),
		engine.Out[responseForm.PaymentEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	e.POST("/api/v1/payments/callback", h.Callback).Doc(
		engine.Summary("Receive the simulated gateway's signed payment callback"),
		engine.Description("Public, authenticated only by signature: X-Payment-Timestamp (unix seconds, within 5 minutes) and X-Payment-Signature, the lowercase hex HMAC-SHA256 of timestamp + \".\" + raw body keyed by PAYMENT_CALLBACK_SECRET. "+
			"A missing or wrong signature is INVALID_SIGNATURE. The callback is idempotent: item.status is the payment's stored status, or ignored for an unknown payment or a mismatched payload."),
		tags,
		engine.In[requestForm.PaymentCallbackRequest](),
		engine.Out[responseForm.CallbackResultEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
	)
}
