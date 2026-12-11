package routers

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
)

// RegisterAdminDashboardRoutes mounts the Admin dashboard under
// /api/v1/admin/dashboard. It needs a session and the admin role; staff and
// customers get 403.
func RegisterAdminDashboardRoutes(e *engine.Engine, h *handler.AdminDashboardHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/admin/dashboard", authn.Require(), middlewares.RequireRoles(enums.RoleAdmin))
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.GET("", h.Get).Doc(
		engine.Summary("Admin dashboard figures"),
		engine.Description("One snapshot at serverTime. revenue is the total of confirmed and completed bookings by payment (confirmed_at) Bangkok date: today, the last 7 days including today, and all time, as money strings. "+
			"upcomingTrips are the next 10 scheduled trips departing after serverTime (booking open or closed), ordered by departure_at, id (never null), each with seatsSold (booked seats) and capacity. "+
			"checkInToday counts, over the non-cancelled trips departing today (Bangkok), the tickets checked in, the tickets expected and the number of trips."),
		engine.Tags("admin"),
		engine.Out[responseForm.AdminDashboardEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
}
