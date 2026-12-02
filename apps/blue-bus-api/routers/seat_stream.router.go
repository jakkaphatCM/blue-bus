package routers

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
)

// RegisterSeatStreamRoutes mounts the public seat stream: a trip's live seat
// changes as server-sent events. It needs no session and carries no user
// data.
func RegisterSeatStreamRoutes(e *engine.Engine, h *handler.SeatStreamHandler) {
	g := e.Group("/api/v1")

	g.GET("/trips/:tripId/seats/stream", h.Stream).Doc(
		engine.Summary("Stream a trip's live seat changes"),
		engine.Description("A text/event-stream sent with Cache-Control: no-store and X-Accel-Buffering: no. An unknown trip is TRIP_NOT_FOUND as JSON, before any stream bytes. "+
			"The stream opens with `retry: 3000` and `event: ready` (data {}), then sends: "+
			"`event: seat` with data {\"seatNo\",\"status\",\"version\"} for every seat change (apply only a version newer than the one shown); "+
			"`event: resync` (data {}) when changes may have been missed, so the client reloads the seat map; "+
			"and a `: ping` comment every 15 s."),
		engine.Tags("catalogue"),
		engine.In[requestForm.TripPath](),
		engine.Out[any](http.StatusOK),
		engine.Out[engine.ErrorResponse](http.StatusNotFound),
	)
}
