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
	KindBookingCurrent = "booking.current"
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

func (h *BookingHandler) Create(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.CreateBookingRequest
	if !bind(c, &req) {
		return
	}
	in := usecase.CreateBookingInput{
		UserID: p.User.ID, HoldPublicID: req.HoldID,
		Phone: req.Contact.Phone, Email: req.Contact.Email,
		Passengers: make([]usecase.BookingPassengerInput, len(req.Passengers)),
	}
	for i, pax := range req.Passengers {
		seats := make([]usecase.BookingSeatInput, len(pax.Seats))
		for j, s := range pax.Seats {
			seats[j] = usecase.BookingSeatInput{TripPublicID: s.TripID, SeatNo: s.SeatNo}
		}
		in.Passengers[i] = usecase.BookingPassengerInput{
			FullName: pax.FullName, IDType: enums.IDDocType(pax.IDType), IDNumber: pax.IDNumber, Seats: seats,
		}
	}
	v, created, err := h.uc.CreateBooking(c.Request.Context(), in)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	data := engine.Data{Kind: KindBooking, Item: responseForm.NewBookingResponse(v)}
	if created {
		c.Created(data)
		return
	}
	c.OK(data)
}

func (h *BookingHandler) Current(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	v, err := h.uc.CurrentBooking(c.Request.Context(), p.User.ID)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := responseForm.CurrentBookingResponse{}
	if v != nil {
		b := responseForm.NewBookingResponse(v)
		out.Booking = &b
	}
	c.OK(engine.Data{Kind: KindBookingCurrent, Item: out})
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

// Cancel answers POST /api/v1/bookings/:bookingId/cancel: the caller cancels
// an unpaid booking.
func (h *BookingHandler) Cancel(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	v, err := h.uc.CancelBooking(c.Request.Context(), p.User.ID, c.Param("bookingId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindBooking, Item: responseForm.NewBookingResponse(v)})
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
