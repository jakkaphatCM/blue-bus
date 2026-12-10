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

// Response kinds of the Admin staff endpoints.
const (
	KindStaffMember         = "staff.member"
	KindStaffHomeStation    = "staff.homeStation"
	KindStaffTripAssignment = "staff.tripAssignment"
	KindAdminTrip           = "admin.trip"
)

// StaffAdminHandler maps the Admin staff endpoints onto the staff admin
// usecase. Routes behind it require the admin role.
type StaffAdminHandler struct {
	uc usecase.StaffAdminUsecase
}

func NewStaffAdminHandler(uc usecase.StaffAdminUsecase) *StaffAdminHandler {
	return &StaffAdminHandler{uc: uc}
}

// parsePaging validates page and perPage, appending one field error per bad one.
func parsePaging(page, perPage string, errs []apperror.FieldError) (int, int, []apperror.FieldError) {
	pg, bad := parseIntIn(page, 1, 1, maxBookingPage)
	if bad {
		errs = append(errs, apperror.InvalidValue("page"))
	}
	pp, bad := parseIntIn(perPage, defaultBookingPerPage, 1, maxBookingPerPage)
	if bad {
		errs = append(errs, apperror.InvalidValue("perPage"))
	}
	return pg, pp, errs
}

func adminID(c *engine.Context) (uint, bool) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return 0, false
	}
	return p.User.ID, true
}

// List answers GET /api/v1/admin/staff.
func (h *StaffAdminHandler) List(c *engine.Context) {
	var errs []apperror.FieldError
	status := enums.UserStatus(c.Query("status"))
	switch status {
	case "":
		status = enums.UserStatusActive
	case enums.UserStatusActive, enums.UserStatusInactive:
	default:
		errs = append(errs, apperror.InvalidValue("status"))
	}
	page, perPage, errs := parsePaging(c.Query("page"), c.Query("perPage"), errs)
	if len(errs) > 0 {
		response.WriteError(c, apperror.Validation(errs...))
		return
	}
	items, total, err := h.uc.List(c.Request.Context(), status, page, perPage)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := make([]responseForm.StaffResponse, len(items))
	for i := range items {
		out[i] = responseForm.NewStaffResponse(&items[i])
	}
	pg := engine.NewPagination(int64(page), int64(perPage), total)
	c.OK(engine.Data{Kind: KindStaffMember, Items: out, Pagination: &pg})
}

func (h *StaffAdminHandler) member(c *engine.Context, v *usecase.StaffView, err error) {
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindStaffMember, Item: responseForm.NewStaffResponse(v)})
}

// Get answers GET /api/v1/admin/staff/:staffId.
func (h *StaffAdminHandler) Get(c *engine.Context) {
	v, err := h.uc.Get(c.Request.Context(), c.Param("staffId"))
	h.member(c, v, err)
}

// Create answers POST /api/v1/admin/staff.
func (h *StaffAdminHandler) Create(c *engine.Context) {
	var req requestForm.CreateStaffRequest
	if !bind(c, &req) {
		return
	}
	in := usecase.CreateStaffInput{Name: req.Name, Email: req.Email, Password: req.Password}
	if req.Preset != "" {
		p := enums.StaffPreset(req.Preset)
		in.Preset = &p
	}
	v, err := h.uc.Create(c.Request.Context(), in)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.Created(engine.Data{Kind: KindStaffMember, Item: responseForm.NewStaffResponse(v)})
}

// Update answers PATCH /api/v1/admin/staff/:staffId.
func (h *StaffAdminHandler) Update(c *engine.Context) {
	var req requestForm.UpdateStaffRequest
	if !bind(c, &req) {
		return
	}
	var preset *enums.StaffPreset
	if req.Preset != nil {
		p := enums.StaffPreset(*req.Preset)
		preset = &p
	}
	v, err := h.uc.Update(c.Request.Context(), c.Param("staffId"), req.Name, preset)
	h.member(c, v, err)
}

// Deactivate answers POST /api/v1/admin/staff/:staffId/deactivate.
func (h *StaffAdminHandler) Deactivate(c *engine.Context) {
	v, err := h.uc.SetActive(c.Request.Context(), c.Param("staffId"), false)
	h.member(c, v, err)
}

// Activate answers POST /api/v1/admin/staff/:staffId/activate.
func (h *StaffAdminHandler) Activate(c *engine.Context) {
	v, err := h.uc.SetActive(c.Request.Context(), c.Param("staffId"), true)
	h.member(c, v, err)
}

// SetPassword answers POST /api/v1/admin/staff/:staffId/password.
func (h *StaffAdminHandler) SetPassword(c *engine.Context) {
	var req requestForm.SetStaffPasswordRequest
	if !bind(c, &req) {
		return
	}
	v, err := h.uc.SetPassword(c.Request.Context(), c.Param("staffId"), req.Password)
	h.member(c, v, err)
}

// AddHomeStation answers PUT /api/v1/admin/staff/:staffId/stations/:stationId.
func (h *StaffAdminHandler) AddHomeStation(c *engine.Context) {
	id, ok := adminID(c)
	if !ok {
		return
	}
	v, err := h.uc.AddHomeStation(c.Request.Context(), id, c.Param("staffId"), c.Param("stationId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindStaffHomeStation, Item: responseForm.NewHomeStationResponse(*v)})
}

// RemoveHomeStation answers DELETE /api/v1/admin/staff/:staffId/stations/:stationId.
func (h *StaffAdminHandler) RemoveHomeStation(c *engine.Context) {
	if err := h.uc.RemoveHomeStation(c.Request.Context(), c.Param("staffId"), c.Param("stationId")); err != nil {
		response.WriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ListTrips answers GET /api/v1/admin/staff/:staffId/trips.
func (h *StaffAdminHandler) ListTrips(c *engine.Context) {
	var errs []apperror.FieldError
	scope := enums.StaffTripScope(c.Query("scope"))
	if scope == "" {
		scope = enums.StaffTripScopeUpcoming
	} else if !scope.Valid() {
		errs = append(errs, apperror.InvalidValue("scope"))
	}
	page, perPage, errs := parsePaging(c.Query("page"), c.Query("perPage"), errs)
	if len(errs) > 0 {
		response.WriteError(c, apperror.Validation(errs...))
		return
	}
	items, total, err := h.uc.ListTrips(c.Request.Context(), c.Param("staffId"), scope, page, perPage)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := make([]responseForm.TripAssignmentResponse, len(items))
	for i := range items {
		out[i] = responseForm.NewTripAssignmentResponse(&items[i])
	}
	pg := engine.NewPagination(int64(page), int64(perPage), total)
	c.OK(engine.Data{Kind: KindStaffTripAssignment, Items: out, Pagination: &pg})
}

// AssignTrip answers PUT /api/v1/admin/staff/:staffId/trips/:tripId.
func (h *StaffAdminHandler) AssignTrip(c *engine.Context) {
	id, ok := adminID(c)
	if !ok {
		return
	}
	v, err := h.uc.AssignTrip(c.Request.Context(), id, c.Param("staffId"), c.Param("tripId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindStaffTripAssignment, Item: responseForm.NewTripAssignmentResponse(v)})
}

// UnassignTrip answers DELETE /api/v1/admin/staff/:staffId/trips/:tripId.
func (h *StaffAdminHandler) UnassignTrip(c *engine.Context) {
	if err := h.uc.UnassignTrip(c.Request.Context(), c.Param("staffId"), c.Param("tripId")); err != nil {
		response.WriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
