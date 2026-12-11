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

// RegisterAdminBookingRoutes mounts the Admin's booking list, detail and
// cancel under /api/v1/admin/bookings. All of them need a session and the
// admin role; staff and customers get 403.
func RegisterAdminBookingRoutes(e *engine.Engine, h *handler.AdminBookingHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/admin/bookings", authn.Require(), middlewares.RequireRoles(enums.RoleAdmin))
	tags := engine.Tags("admin")
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.GET("", h.List).Doc(
		engine.Summary("List all bookings"),
		engine.Description("Newest first (createdAt, then id). q matches the reference exactly (any case) and passenger names, the account's name and email and the contact email as substrings. "+
			"status is pending_payment, confirmed, travelled (confirmed and arrived), cancelled or expired; paymentStatus is pending, failed, succeeded, refund_required, refunded or expired. "+
			"from and to are Bangkok travel dates (YYYY-MM-DD, inclusive); tripId is a trip public ID. "+
			"A bad status, paymentStatus, from, to (also to before from), page or perPage (1..100, default 20) is VALIDATION_FAILED with one INVALID_VALUE entry in fields[] per bad field."),
		tags,
		engine.In[requestForm.AdminBookingListQuery](),
		engine.Out[responseForm.AdminBookingListEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	// Registered before /:bookingId; the static segment wins in gin's tree anyway.
	g.GET("/summary", h.Summary).Doc(
		engine.Summary("Count bookings per shown status"),
		engine.Description("The booking list's filters (q, paymentStatus, tripId, from, to) counted per shown status at one moment (serverTime): total and byStatus with all of "+
			"pending_payment, confirmed, travelled, cancelled and expired, zero when none. Each count equals the list's total for that status. "+
			"status, page and perPage are ignored. A bad paymentStatus, from, to (also to before from) or too long q is VALIDATION_FAILED with fields[]."),
		tags,
		engine.In[requestForm.AdminBookingSummaryQuery](),
		engine.Out[responseForm.AdminBookingSummaryEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	g.GET("/:bookingId", h.Get).Doc(
		engine.Summary("Get a booking for the Admin"),
		engine.Description("The booking as its owner sees it plus the customer, every payment attempt of its order, the order with its other bookings, trip status, bus plate, "+
			"adminCancel (allowed, or the reason: not_confirmed, trip_cancelled, departed, checked_in), cancelledBy, cancellationNote (admin cancel only) and the timeline. "+
			"An unknown booking is BOOKING_NOT_FOUND."),
		tags,
		engine.In[requestForm.AdminBookingPath](),
		engine.Out[responseForm.AdminBookingEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.POST("/:bookingId/cancel", h.Cancel).Doc(
		engine.Summary("Cancel a paid booking"),
		engine.Description("Cancels a confirmed booking (cancellationReason admin), frees its seats, cancels its tickets, refunds its total in full (simulated) and emails the customer; "+
			"the note is shown to Admins only and is not in the email. A pending cancellation request is settled in the same transaction. "+
			"note is required, trimmed, at most 500 characters: VALIDATION_FAILED with fields[] (note: REQUIRED or TOO_LONG with max 500). "+
			"A booking that may not be cancelled is CANCELLATION_NOT_ALLOWED with fields[0].params.reason not_confirmed, trip_cancelled, departed or checked_in. "+
			"An unknown booking is BOOKING_NOT_FOUND."),
		tags,
		engine.In[requestForm.AdminCancelBookingRequest](),
		engine.Out[responseForm.AdminBookingEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
}
