package handler

import (
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// Kinds of the check-in responses.
const (
	KindTripManifest        = "trip.manifest"
	KindTripCheckIn         = "trip.checkIn"
	KindStaffCheckInVerdict = "staff.checkInVerdict"
	KindStaffCheckInLookup  = "staff.checkInLookup"
	KindStaffCheckInResult  = "staff.checkInResult"
)

// CheckInHandler maps the check-in endpoints onto CheckInUsecase. The router
// enforces the roles; the usecase applies trip access.
type CheckInHandler struct {
	uc usecase.CheckInUsecase
}

func NewCheckInHandler(uc usecase.CheckInUsecase) *CheckInHandler { return &CheckInHandler{uc: uc} }

// Manifest answers GET /api/v1/trips/:tripId/manifest.
func (h *CheckInHandler) Manifest(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	v, err := h.uc.Manifest(c.Request.Context(), p.User, c.Param("tripId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindTripManifest, Item: responseForm.NewManifestResponse(v)})
}

// History answers GET /api/v1/trips/:tripId/check-ins.
func (h *CheckInHandler) History(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	views, err := h.uc.History(c.Request.Context(), p.User, c.Param("tripId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := make([]responseForm.CheckInHistoryResponse, len(views))
	for i, v := range views {
		out[i] = responseForm.NewCheckInHistoryResponse(v)
	}
	c.OK(engine.Data{Kind: KindTripCheckIn, Items: out})
}

// Verify answers POST /api/v1/staff/trips/:tripId/verify.
func (h *CheckInHandler) Verify(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.CheckInVerifyRequest
	if !bind(c, &req) {
		return
	}
	v, err := h.uc.Verify(c.Request.Context(), p.User, c.Param("tripId"), req.Token)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindStaffCheckInVerdict, Item: responseForm.NewCheckInVerdictResponse(*v)})
}

// Lookup answers GET /api/v1/staff/trips/:tripId/lookup?reference=.
func (h *CheckInHandler) Lookup(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	v, err := h.uc.Lookup(c.Request.Context(), p.User, c.Param("tripId"), c.Query("reference"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindStaffCheckInLookup, Item: responseForm.NewCheckInLookupResponse(v)})
}

// CheckIn answers POST /api/v1/staff/trips/:tripId/check-ins.
func (h *CheckInHandler) CheckIn(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.CheckInRequest
	if !bind(c, &req) {
		return
	}
	views, err := h.uc.CheckIn(c.Request.Context(), p.User, c.Param("tripId"), usecase.CheckInInput{
		TicketIDs: req.TicketIDs, Method: enums.CheckInMethod(req.Method),
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := make([]responseForm.CheckInVerdictResponse, len(views))
	for i, v := range views {
		out[i] = responseForm.NewCheckInVerdictResponse(v)
	}
	c.OK(engine.Data{Kind: KindStaffCheckInResult, Items: out})
}
