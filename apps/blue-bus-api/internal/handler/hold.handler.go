package handler

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// Response kinds of the hold endpoints.
const (
	KindHold        = "hold"
	KindHoldCurrent = "hold.current"
)

// HoldHandler maps the customer seat-hold endpoints onto the hold usecase.
// Routes behind it require the customer role.
type HoldHandler struct {
	uc usecase.HoldUsecase
}

func NewHoldHandler(uc usecase.HoldUsecase) *HoldHandler {
	return &HoldHandler{uc: uc}
}

func (h *HoldHandler) Create(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.CreateHoldRequest
	if !bind(c, &req) {
		return
	}
	in := usecase.CreateHoldInput{UserID: p.User.ID, ReplaceBookingID: req.ReplaceBookingID, Legs: make([]usecase.HoldLegInput, len(req.Legs))}
	for i, l := range req.Legs {
		in.Legs[i] = usecase.HoldLegInput{TripPublicID: l.TripID, SeatNos: l.SeatNos}
	}
	v, err := h.uc.CreateHold(c.Request.Context(), in)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.Created(engine.Data{Kind: KindHold, Item: responseForm.NewHoldResponse(v)})
}

func (h *HoldHandler) Current(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	v, err := h.uc.CurrentHold(c.Request.Context(), p.User.ID)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := responseForm.CurrentHoldResponse{}
	if v != nil {
		hold := responseForm.NewHoldResponse(v)
		out.Hold = &hold
	}
	c.OK(engine.Data{Kind: KindHoldCurrent, Item: out})
}

func (h *HoldHandler) Release(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	if err := h.uc.ReleaseHold(c.Request.Context(), p.User.ID, c.Param("holdId")); err != nil {
		response.WriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
