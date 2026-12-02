package routers

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
)

// RegisterCatalogueRoutes mounts the public catalogue endpoints: stations,
// one-way trip search and a trip's live seat map. None needs a session.
func RegisterCatalogueRoutes(e *engine.Engine, h *handler.CatalogueHandler) {
	g := e.Group("/api/v1")
	tags := engine.Tags("catalogue")
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.GET("/stations", h.ListStations).Doc(
		engine.Summary("List active stations"),
		engine.Description("Active stations ordered by Thai name, without pagination."),
		tags,
		engine.Out[responseForm.StationListEnvelope](http.StatusOK),
	)
	g.GET("/trips", h.SearchTrips).Doc(
		engine.Summary("Search bookable one-way trips"),
		engine.Description("Trips from one station to another departing on the given Bangkok date that are still open for booking, ordered by departure, without pagination. "+
			"Field errors come back as VALIDATION_FAILED with fields[]: REQUIRED, SAME_AS_ORIGIN (to), STATION_NOT_FOUND, INVALID_VALUE and DATE_IN_PAST (date)."),
		tags,
		engine.In[requestForm.SearchTripsQuery](),
		engine.Out[responseForm.TripListEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
	)
	g.GET("/trips/:tripId/seats", h.SeatMap).Doc(
		engine.Summary("Get a trip's live seat map"),
		engine.Description("Sent with Cache-Control: no-store. A trip that exists but cannot be booked now returns 200 with bookable false. An unknown trip is TRIP_NOT_FOUND."),
		tags,
		engine.In[requestForm.TripPath](),
		engine.Out[responseForm.SeatMapEnvelope](http.StatusOK),
		errorOut(http.StatusNotFound),
	)
}
