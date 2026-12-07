package handler

import (
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// TripOpsHandler maps the Admin trip page endpoints onto TripOpsUsecase.
// Routes behind it require the admin role.
type TripOpsHandler struct {
	uc usecase.TripOpsUsecase
}

func NewTripOpsHandler(uc usecase.TripOpsUsecase) *TripOpsHandler {
	return &TripOpsHandler{uc: uc}
}

// Detail answers GET /api/v1/admin/trips/:tripId.
func (h *TripOpsHandler) Detail(c *engine.Context) {
	v, err := h.uc.Detail(c.Request.Context(), c.Param("tripId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAdminTrip, Item: responseForm.NewTripOpsResponse(v)})
}
