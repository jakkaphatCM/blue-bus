package handler

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// KindAdminStation is the response kind of the Admin station endpoints; the
// route endpoints use KindAdminRoute.
const KindAdminStation = "admin.station"

// CatalogueAdminHandler maps the Admin station and route endpoints onto
// CatalogueAdminUsecase. Routes behind it require the admin role.
type CatalogueAdminHandler struct {
	uc usecase.CatalogueAdminUsecase
}

func NewCatalogueAdminHandler(uc usecase.CatalogueAdminUsecase) *CatalogueAdminHandler {
	return &CatalogueAdminHandler{uc: uc}
}

func catalogueListInput(c *engine.Context) usecase.CatalogueListInput {
	return usecase.CatalogueListInput{Q: c.Query("q"), Status: c.Query("status")}
}

// ListStations answers GET /api/v1/admin/stations.
func (h *CatalogueAdminHandler) ListStations(c *engine.Context) {
	views, counts, err := h.uc.ListStations(c.Request.Context(), catalogueListInput(c))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := make([]responseForm.AdminStationResponse, len(views))
	for i, v := range views {
		out[i] = responseForm.NewAdminStationResponse(v)
	}
	c.OK(engine.Data{Kind: KindAdminStation, Items: out, Counts: responseForm.NewCatalogueCounts(counts.Active, counts.Inactive)})
}

// GetStation answers GET /api/v1/admin/stations/:stationId.
func (h *CatalogueAdminHandler) GetStation(c *engine.Context) {
	h.writeStation(c, http.StatusOK)(h.uc.GetStation(c.Request.Context(), c.Param("stationId")))
}

// CreateStation answers POST /api/v1/admin/stations.
func (h *CatalogueAdminHandler) CreateStation(c *engine.Context) {
	var req requestForm.CreateStationRequest
	if !bind(c, &req) {
		return
	}
	h.writeStation(c, http.StatusCreated)(h.uc.CreateStation(c.Request.Context(), usecase.StationInput{
		NameTH: req.NameTh, NameEN: req.NameEn, Province: req.Province, Address: req.Address,
	}))
}

// UpdateStation answers PATCH /api/v1/admin/stations/:stationId.
func (h *CatalogueAdminHandler) UpdateStation(c *engine.Context) {
	var req requestForm.UpdateStationRequest
	if !bind(c, &req) {
		return
	}
	p := usecase.StationPatch{NameTH: req.NameTh, Province: req.Province, Address: req.Address}
	if req.NameEn.Set {
		p.NameEN = &req.NameEn.Value
	}
	h.writeStation(c, http.StatusOK)(h.uc.UpdateStation(c.Request.Context(), c.Param("stationId"), p))
}

// DeactivateStation answers POST /api/v1/admin/stations/:stationId/deactivate.
func (h *CatalogueAdminHandler) DeactivateStation(c *engine.Context) {
	h.writeStation(c, http.StatusOK)(h.uc.SetStationActive(c.Request.Context(), c.Param("stationId"), false))
}

// ActivateStation answers POST /api/v1/admin/stations/:stationId/activate.
func (h *CatalogueAdminHandler) ActivateStation(c *engine.Context) {
	h.writeStation(c, http.StatusOK)(h.uc.SetStationActive(c.Request.Context(), c.Param("stationId"), true))
}

// DeleteStation answers DELETE /api/v1/admin/stations/:stationId.
func (h *CatalogueAdminHandler) DeleteStation(c *engine.Context) {
	if err := h.uc.DeleteStation(c.Request.Context(), c.Param("stationId")); err != nil {
		response.WriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// writeStation returns a writer for a station detail result with status.
func (h *CatalogueAdminHandler) writeStation(c *engine.Context, status int) func(*usecase.AdminStationDetail, error) {
	return func(v *usecase.AdminStationDetail, err error) {
		if err != nil {
			response.WriteError(c, err)
			return
		}
		c.SuccessStatus(status, engine.Data{Kind: KindAdminStation, Item: responseForm.NewAdminStationDetailResponse(*v)})
	}
}

// ListRoutes answers GET /api/v1/admin/routes.
func (h *CatalogueAdminHandler) ListRoutes(c *engine.Context) {
	items, counts, err := h.uc.ListRoutes(c.Request.Context(), catalogueListInput(c))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := make([]responseForm.AdminRouteListItemResponse, len(items))
	for i, v := range items {
		out[i] = responseForm.NewAdminRouteListItemResponse(v)
	}
	c.OK(engine.Data{Kind: KindAdminRoute, Items: out, Counts: responseForm.NewCatalogueCounts(counts.Active, counts.Inactive)})
}

// GetRoute answers GET /api/v1/admin/routes/:routeId.
func (h *CatalogueAdminHandler) GetRoute(c *engine.Context) {
	h.writeRoute(c)(h.uc.GetRoute(c.Request.Context(), c.Param("routeId")))
}

// CreateRoute answers POST /api/v1/admin/routes.
func (h *CatalogueAdminHandler) CreateRoute(c *engine.Context) {
	var req requestForm.CreateRouteRequest
	if !bind(c, &req) {
		return
	}
	v, err := h.uc.CreateRoute(c.Request.Context(), usecase.RouteInput{
		OriginID: req.OriginID, DestinationID: req.DestinationID, CreateReverse: req.CreateReverse,
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.Created(engine.Data{Kind: KindAdminRoute, Item: responseForm.NewAdminRouteCreatedResponse(*v)})
}

// UpdateRoute answers PATCH /api/v1/admin/routes/:routeId.
func (h *CatalogueAdminHandler) UpdateRoute(c *engine.Context) {
	var req requestForm.UpdateRouteRequest
	if !bind(c, &req) {
		return
	}
	h.writeRoute(c)(h.uc.UpdateRouteStations(c.Request.Context(), c.Param("routeId"), usecase.RouteStationsInput{
		OriginID: req.OriginID, DestinationID: req.DestinationID,
	}))
}

// DeactivateRoute answers POST /api/v1/admin/routes/:routeId/deactivate.
func (h *CatalogueAdminHandler) DeactivateRoute(c *engine.Context) {
	h.writeRoute(c)(h.uc.SetRouteActive(c.Request.Context(), c.Param("routeId"), false))
}

// ActivateRoute answers POST /api/v1/admin/routes/:routeId/activate.
func (h *CatalogueAdminHandler) ActivateRoute(c *engine.Context) {
	h.writeRoute(c)(h.uc.SetRouteActive(c.Request.Context(), c.Param("routeId"), true))
}

// DeleteRoute answers DELETE /api/v1/admin/routes/:routeId.
func (h *CatalogueAdminHandler) DeleteRoute(c *engine.Context) {
	if err := h.uc.DeleteRoute(c.Request.Context(), c.Param("routeId")); err != nil {
		response.WriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// writeRoute returns a writer for a route detail result (200).
func (h *CatalogueAdminHandler) writeRoute(c *engine.Context) func(*usecase.AdminRouteDetail, error) {
	return func(v *usecase.AdminRouteDetail, err error) {
		if err != nil {
			response.WriteError(c, err)
			return
		}
		c.OK(engine.Data{Kind: KindAdminRoute, Item: responseForm.NewAdminRouteDetailResponse(*v)})
	}
}

// GetBus answers GET /api/v1/admin/buses/:busId.
func (h *CatalogueAdminHandler) GetBus(c *engine.Context) {
	h.writeBus(c, http.StatusOK)(h.uc.GetBus(c.Request.Context(), c.Param("busId")))
}

// CreateBus answers POST /api/v1/admin/buses.
func (h *CatalogueAdminHandler) CreateBus(c *engine.Context) {
	var req requestForm.BusCreateBody
	if !bind(c, &req) {
		return
	}
	h.writeBus(c, http.StatusCreated)(h.uc.CreateBus(c.Request.Context(), usecase.BusInput{
		Plate: req.Plate, Type: req.Type, Layout: req.Layout, RowCount: req.RowCount,
	}))
}

// UpdateBus answers PATCH /api/v1/admin/buses/:busId.
func (h *CatalogueAdminHandler) UpdateBus(c *engine.Context) {
	var req requestForm.BusPatchBody
	if !bind(c, &req) {
		return
	}
	h.writeBus(c, http.StatusOK)(h.uc.UpdateBus(c.Request.Context(), c.Param("busId"), usecase.BusPatch{
		Plate: req.Plate, Type: req.Type, Layout: req.Layout, RowCount: req.RowCount, ShowImages: req.ShowImages,
	}))
}

// DeactivateBus answers POST /api/v1/admin/buses/:busId/deactivate.
func (h *CatalogueAdminHandler) DeactivateBus(c *engine.Context) {
	h.writeBus(c, http.StatusOK)(h.uc.SetBusActive(c.Request.Context(), c.Param("busId"), false))
}

// ActivateBus answers POST /api/v1/admin/buses/:busId/activate.
func (h *CatalogueAdminHandler) ActivateBus(c *engine.Context) {
	h.writeBus(c, http.StatusOK)(h.uc.SetBusActive(c.Request.Context(), c.Param("busId"), true))
}

// DeleteBus answers DELETE /api/v1/admin/buses/:busId.
func (h *CatalogueAdminHandler) DeleteBus(c *engine.Context) {
	if err := h.uc.DeleteBus(c.Request.Context(), c.Param("busId")); err != nil {
		response.WriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// PresignBusImage answers POST /api/v1/admin/buses/:busId/images/uploads.
func (h *CatalogueAdminHandler) PresignBusImage(c *engine.Context) {
	var req requestForm.BusImageUploadBody
	if !bind(c, &req) {
		return
	}
	up, err := h.uc.PresignBusImage(c.Request.Context(), c.Param("busId"), usecase.BusImageUploadInput{
		ContentType: req.ContentType, Size: req.Size, ReplaceImageID: req.ReplaceImageID,
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindBusImageUpload, Item: responseForm.NewBusImageUploadResponse(*up)})
}

// AttachBusImage answers POST /api/v1/admin/buses/:busId/images.
func (h *CatalogueAdminHandler) AttachBusImage(c *engine.Context) {
	var req requestForm.BusImageAttachBody
	if !bind(c, &req) {
		return
	}
	h.writeBus(c, http.StatusOK)(h.uc.AttachBusImage(c.Request.Context(), c.Param("busId"), usecase.BusImageAttachInput{
		UploadID: req.UploadID, ReplaceImageID: req.ReplaceImageID,
	}))
}

// DeleteBusImage answers DELETE /api/v1/admin/buses/:busId/images/:imageId
// with the updated bus detail.
func (h *CatalogueAdminHandler) DeleteBusImage(c *engine.Context) {
	h.writeBus(c, http.StatusOK)(h.uc.DeleteBusImage(c.Request.Context(), c.Param("busId"), c.Param("imageId")))
}

// writeBus returns a writer for a bus detail result with status.
func (h *CatalogueAdminHandler) writeBus(c *engine.Context, status int) func(*usecase.AdminBusDetail, error) {
	return func(v *usecase.AdminBusDetail, err error) {
		if err != nil {
			response.WriteError(c, err)
			return
		}
		c.SuccessStatus(status, engine.Data{Kind: KindAdminBus, Item: responseForm.NewAdminBusDetailResponse(*v)})
	}
}
