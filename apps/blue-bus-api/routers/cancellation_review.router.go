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

// RegisterCancellationReviewRoutes mounts the Admin review of customers'
// cancellation requests under /api/v1/admin/cancellation-requests. All of
// them need a session and the admin role; staff and customers get 403.
func RegisterCancellationReviewRoutes(e *engine.Engine, h *handler.CancellationReviewHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/admin/cancellation-requests", authn.Require(), middlewares.RequireRoles(enums.RoleAdmin))
	tags := engine.Tags("admin")
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.GET("", h.List).Doc(
		engine.Summary("List cancellation requests by tab"),
		engine.Description("tab=pending (default) holds requests waiting for a decision whose booking's first departure is still ahead, nearest departure first; "+
			"tab=decided holds the rest (approved, rejected, withdrawn, and lapsed: still pending at departure), newest decision (or departure, for lapsed) first. "+
			"Every item carries serverTime and pendingCount (the pending tab's size). A bad tab, page or perPage is VALIDATION_FAILED with fields[]."),
		tags,
		engine.In[requestForm.CancellationQueueQuery](),
		engine.Out[responseForm.CancellationQueueEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	// Registered before /:requestId so "count" is not read as an ID.
	g.GET("/count", h.Count).Doc(
		engine.Summary("Count cancellation requests waiting for a decision"),
		engine.Description("item.pending is the size of the pending tab, for the nav badge."),
		tags,
		engine.Out[responseForm.CancellationCountEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	g.GET("/:requestId", h.Get).Doc(
		engine.Summary("Get a cancellation request for review"),
		engine.Description("The request (shown status), the full booking and the customer: member since, paid bookings, and their earlier requests by status. "+
			"An unknown request is CANCELLATION_REQUEST_NOT_FOUND."),
		tags,
		engine.In[requestForm.CancellationRequestPath](),
		engine.Out[responseForm.CancellationReviewEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.POST("/:requestId/approve", h.Approve).Doc(
		engine.Summary("Approve a cancellation request"),
		engine.Description("Cancels the booking (cancellationReason request_approved), frees its seats, cancels its tickets and marks its payment refunded (simulated: no money moves). "+
			"Allowed until the first departure, also after the customer's 24-hour request deadline. "+
			"A request no longer pending (decided, withdrawn, or lapsed at departure) is CANCELLATION_REQUEST_NOT_PENDING; a used ticket or a departed trip is CANCELLATION_NOT_ALLOWED with fields[0].params.reason checked_in or departed. "+
			"An unknown request is CANCELLATION_REQUEST_NOT_FOUND."),
		tags,
		engine.In[requestForm.CancellationRequestPath](),
		engine.Out[responseForm.CancellationReviewEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.POST("/:requestId/reject", h.Reject).Doc(
		engine.Summary("Reject a cancellation request"),
		engine.Description("note is required, trimmed, at most 500 characters, and shown to the customer, who cannot send another request for the booking. "+
			"Field errors come back as VALIDATION_FAILED with fields[] (note: REQUIRED or TOO_LONG with max 500). "+
			"A request no longer pending (decided, withdrawn, or lapsed at departure) is CANCELLATION_REQUEST_NOT_PENDING; an unknown request is CANCELLATION_REQUEST_NOT_FOUND."),
		tags,
		engine.In[requestForm.RejectCancellationRequest](),
		engine.Out[responseForm.CancellationReviewEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
}
