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

// Response kinds of the Admin cancellation review endpoints.
const (
	KindCancellationRequest = "cancellation.request"
	KindCancellationCount   = "cancellation.count"
	KindCancellationReview  = "cancellation.review"
)

// CancellationReviewHandler maps the Admin cancellation review endpoints onto
// the review usecase. Routes behind it require the admin role.
type CancellationReviewHandler struct {
	uc usecase.CancellationReviewUsecase
}

func NewCancellationReviewHandler(uc usecase.CancellationReviewUsecase) *CancellationReviewHandler {
	return &CancellationReviewHandler{uc: uc}
}

// parseCancellationQueue validates the queue query, one field error per bad
// field. An empty tab is pending; page and perPage follow the bookings list.
func parseCancellationQueue(tab, page, perPage string) (enums.CancellationQueueTab, int, int, []apperror.FieldError) {
	var errs []apperror.FieldError
	t := enums.CancellationQueueTab(tab)
	if tab == "" {
		t = enums.CancellationQueueTabPending
	} else if !t.Valid() {
		errs = append(errs, apperror.InvalidValue("tab"))
	}
	pg, bad := parseIntIn(page, 1, 1, maxBookingPage)
	if bad {
		errs = append(errs, apperror.InvalidValue("page"))
	}
	pp, bad := parseIntIn(perPage, defaultBookingPerPage, 1, maxBookingPerPage)
	if bad {
		errs = append(errs, apperror.InvalidValue("perPage"))
	}
	if len(errs) > 0 {
		return "", 0, 0, errs
	}
	return t, pg, pp, nil
}

// List answers GET /api/v1/admin/cancellation-requests.
func (h *CancellationReviewHandler) List(c *engine.Context) {
	tab, page, perPage, fields := parseCancellationQueue(c.Query("tab"), c.Query("page"), c.Query("perPage"))
	if len(fields) > 0 {
		response.WriteError(c, apperror.Validation(fields...))
		return
	}
	res, err := h.uc.List(c.Request.Context(), usecase.CancellationQueueInput{Tab: tab, Page: page, PerPage: perPage})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	items := make([]responseForm.CancellationQueueItemResponse, len(res.Items))
	for i, it := range res.Items {
		items[i] = responseForm.NewCancellationQueueItemResponse(it, res.ServerTime, res.PendingCount)
	}
	pg := engine.NewPagination(int64(res.Page), int64(res.PerPage), res.Total)
	c.OK(engine.Data{Kind: KindCancellationRequest, Items: items, Pagination: &pg})
}

// Count answers GET /api/v1/admin/cancellation-requests/count.
func (h *CancellationReviewHandler) Count(c *engine.Context) {
	n, err := h.uc.Count(c.Request.Context())
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindCancellationCount, Item: responseForm.CancellationCountResponse{Pending: n}})
}

// Get answers GET /api/v1/admin/cancellation-requests/:requestId.
func (h *CancellationReviewHandler) Get(c *engine.Context) {
	v, err := h.uc.Get(c.Request.Context(), c.Param("requestId"))
	h.review(c, v, err)
}

// Approve answers POST /api/v1/admin/cancellation-requests/:requestId/approve.
func (h *CancellationReviewHandler) Approve(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	v, err := h.uc.Approve(c.Request.Context(), p.User.ID, c.Param("requestId"))
	h.review(c, v, err)
}

// Reject answers POST /api/v1/admin/cancellation-requests/:requestId/reject.
func (h *CancellationReviewHandler) Reject(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.RejectCancellationRequest
	if !bind(c, &req) {
		return
	}
	v, err := h.uc.Reject(c.Request.Context(), p.User.ID, c.Param("requestId"), req.Note)
	h.review(c, v, err)
}

func (h *CancellationReviewHandler) review(c *engine.Context, v *usecase.CancellationReviewView, err error) {
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindCancellationReview, Item: responseForm.NewCancellationReviewResponse(v)})
}
