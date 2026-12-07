package handler

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// KindAdminTripCancelPreview is the kind of the trip cancel preview.
const KindAdminTripCancelPreview = "admin.tripCancelPreview"

// TripOpsHandler maps the Admin trip page endpoints onto TripOpsUsecase.
// Routes behind it require the admin role, except SetStatus (Admin and Staff).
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

// SetStatus answers POST /api/v1/trips/:tripId/status for Admin and Staff.
func (h *TripOpsHandler) SetStatus(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.TripStatusRequest
	if !bind(c, &req) {
		return
	}
	to := enums.TripStatus(req.To)
	if to != enums.TripStatusDeparted && to != enums.TripStatusCompleted && to != enums.TripStatusScheduled {
		response.WriteError(c, apperror.Validation(apperror.InvalidValue("to")))
		return
	}
	v, err := h.uc.SetStatus(c.Request.Context(), p.User, c.Param("tripId"), to)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAdminTrip, Item: responseForm.NewTripOpsResponse(v)})
}

// SetBookingOpen answers POST /api/v1/admin/trips/:tripId/booking.
func (h *TripOpsHandler) SetBookingOpen(c *engine.Context) {
	var req requestForm.TripBookingRequest
	if !bind(c, &req) {
		return
	}
	if req.Open == nil {
		response.WriteError(c, apperror.Validation(apperror.InvalidValue("open")))
		return
	}
	v, err := h.uc.SetBookingOpen(c.Request.Context(), c.Param("tripId"), *req.Open)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAdminTrip, Item: responseForm.NewTripOpsResponse(v)})
}

// EditTrip answers PATCH /api/v1/admin/trips/:tripId.
func (h *TripOpsHandler) EditTrip(c *engine.Context) {
	var req requestForm.EditTripRequest
	if !bind(c, &req) {
		return
	}
	v, err := h.uc.EditTrip(c.Request.Context(), c.Param("tripId"), usecase.EditTripInput{
		RouteID: req.RouteID, BusID: req.BusID, DepartureAt: req.DepartureAt, ArrivalAt: req.ArrivalAt, Price: req.Price,
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAdminTrip, Item: responseForm.NewTripOpsResponse(v)})
}

// CancelPreview answers GET /api/v1/admin/trips/:tripId/cancel-preview.
func (h *TripOpsHandler) CancelPreview(c *engine.Context) {
	p, err := h.uc.CancelPreview(c.Request.Context(), c.Param("tripId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAdminTripCancelPreview, Item: responseForm.NewTripCancelPreviewResponse(p)})
}

// CancelTrip answers POST /api/v1/admin/trips/:tripId/cancel.
func (h *TripOpsHandler) CancelTrip(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	v, err := h.uc.CancelTrip(c.Request.Context(), p.User.ID, c.Param("tripId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAdminTrip, Item: responseForm.NewTripOpsResponse(v)})
}

// DeleteTrip answers DELETE /api/v1/admin/trips/:tripId.
func (h *TripOpsHandler) DeleteTrip(c *engine.Context) {
	if err := h.uc.DeleteTrip(c.Request.Context(), c.Param("tripId")); err != nil {
		response.WriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
