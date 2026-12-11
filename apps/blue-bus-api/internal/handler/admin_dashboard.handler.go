package handler

import (
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// KindAdminDashboard is the response kind of the Admin dashboard.
const KindAdminDashboard = "admin.dashboard"

// AdminDashboardHandler maps the Admin dashboard endpoint onto the usecase.
// The route behind it requires the admin role.
type AdminDashboardHandler struct {
	uc usecase.AdminDashboardUsecase
}

func NewAdminDashboardHandler(uc usecase.AdminDashboardUsecase) *AdminDashboardHandler {
	return &AdminDashboardHandler{uc: uc}
}

// Get answers GET /api/v1/admin/dashboard.
func (h *AdminDashboardHandler) Get(c *engine.Context) {
	v, err := h.uc.Get(c.Request.Context())
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAdminDashboard, Item: responseForm.NewAdminDashboardResponse(v)})
}
