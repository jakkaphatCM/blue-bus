package handler

import (
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// Response kinds of the catalogue endpoints.
const (
	KindStationList = "station.list"
	KindTripList    = "trip.list"
	KindTripSeatMap = "trip.seatMap"
)

// CatalogueHandler maps the public catalogue endpoints onto the catalogue
// usecase.
type CatalogueHandler struct {
	uc usecase.CatalogueUsecase
}

func NewCatalogueHandler(uc usecase.CatalogueUsecase) *CatalogueHandler {
	return &CatalogueHandler{uc: uc}
}

func (h *CatalogueHandler) ListStations(c *engine.Context) {
	stations, err := h.uc.ListStations(c.Request.Context())
	if err != nil {
		response.WriteError(c, err)
		return
	}
	items := make([]responseForm.StationResponse, len(stations))
	for i, s := range stations {
		items[i] = responseForm.NewStationResponse(s)
	}
	c.OK(engine.Data{Kind: KindStationList, Items: items})
}

func (h *CatalogueHandler) SearchTrips(c *engine.Context) {
	trips, err := h.uc.SearchTrips(c.Request.Context(), usecase.SearchTripsInput{
		From: c.Query("from"),
		To:   c.Query("to"),
		Date: c.Query("date"),
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	items := make([]responseForm.TripResponse, len(trips))
	for i, t := range trips {
		items[i] = responseForm.NewTripResponse(t)
	}
	c.OK(engine.Data{Kind: KindTripList, Items: items})
}

// SeatMap is live state: no response, success or error, may be cached.
func (h *CatalogueHandler) SeatMap(c *engine.Context) {
	c.Header("Cache-Control", "no-store")
	v, err := h.uc.SeatMap(c.Request.Context(), c.Param("tripId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindTripSeatMap, Item: responseForm.NewSeatMapResponse(v)})
}
