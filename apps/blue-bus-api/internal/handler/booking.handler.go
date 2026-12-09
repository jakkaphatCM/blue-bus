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

// Response kinds of the booking endpoints.
const (
	KindBooking        = "booking"
	KindBookingSummary = "booking.summary"
)

// BookingHandler maps the customer booking endpoints onto the booking
// usecase. Routes behind it require the customer role.
type BookingHandler struct {
	uc usecase.BookingUsecase
}

func NewBookingHandler(uc usecase.BookingUsecase) *BookingHandler {
	return &BookingHandler{uc: uc}
}

func (h *BookingHandler) Get(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	v, err := h.uc.GetBooking(c.Request.Context(), p.User.ID, c.Param("bookingId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindBooking, Item: responseForm.NewBookingResponse(v)})
}

// List answers GET /api/v1/bookings: one page of the caller's bookings in a tab.
func (h *BookingHandler) List(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	tab, page, perPage, fields := parseBookingList(c.Query("tab"), c.Query("page"), c.Query("perPage"))
	if len(fields) > 0 {
		response.WriteError(c, apperror.Validation(fields...))
		return
	}
	res, err := h.uc.ListBookings(c.Request.Context(), usecase.BookingListInput{
		UserID: p.User.ID, Tab: tab, Page: page, PerPage: perPage,
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	items := make([]responseForm.BookingSummaryResponse, len(res.Items))
	for i, it := range res.Items {
		items[i] = responseForm.NewBookingSummaryResponse(it, res.ServerTime)
	}
	pg := engine.NewPagination(int64(res.Page), int64(res.PerPage), res.Total)
	c.OK(engine.Data{Kind: KindBookingSummary, Items: items, Pagination: &pg})
}

// RequestCancellation answers POST /api/v1/bookings/:bookingId/cancellation-request.
func (h *BookingHandler) RequestCancellation(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.CancellationRequestRequest
	if !bind(c, &req) {
		return
	}
	v, err := h.uc.RequestCancellation(c.Request.Context(), usecase.RequestCancellationInput{
		UserID: p.User.ID, BookingPublicID: c.Param("bookingId"),
		Reason: enums.CancellationRequestReason(req.Reason), Note: req.Note,
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindBooking, Item: responseForm.NewBookingResponse(v)})
}

// WithdrawCancellationRequest answers DELETE /api/v1/bookings/:bookingId/cancellation-request.
func (h *BookingHandler) WithdrawCancellationRequest(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	v, err := h.uc.WithdrawCancellationRequest(c.Request.Context(), p.User.ID, c.Param("bookingId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindBooking, Item: responseForm.NewBookingResponse(v)})
}
