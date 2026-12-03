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
