package routers

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
)

func RegisterHealthRoutes(e *engine.Engine, h *handler.HealthHandler) {
	e.GET("/health", h.Check).Doc(
		engine.Summary("Health check"),
		engine.Description("Reports whether the API and its database are reachable."),
		engine.Tags("system"),
		engine.Out[engine.SuccessResponse](http.StatusOK),
		engine.Out[engine.ErrorResponse](http.StatusServiceUnavailable),
	)
}
