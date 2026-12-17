package handler

import (
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// Response kinds of the order endpoints.
const (
	KindOrder        = "order"
	KindOrderCurrent = "order.current"
)

// OrderHandler maps the customer order endpoints (checkout, the live order,
// reading and the unpaid cancel) onto the order usecase. Routes behind it
// require the customer role.
type OrderHandler struct {
	uc      usecase.OrderUsecase
	gateway string
}

func NewOrderHandler(uc usecase.OrderUsecase, cfg *config.Config) *OrderHandler {
	return &OrderHandler{uc: uc, gateway: string(configuredGateway(cfg))}
}

// Create answers POST /api/v1/orders: 201 with a new order, 200 with the
// order the hold was already converted into.
func (h *OrderHandler) Create(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.CreateOrderRequest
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
	v, created, err := h.uc.CreateOrder(c.Request.Context(), in)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	data := engine.Data{Kind: KindOrder, Item: responseForm.NewOrderResponse(v, h.gateway)}
	if created {
		c.Created(data)
		return
	}
	c.OK(data)
}

// Current answers GET /api/v1/orders/current: the caller's pending order
// inside its deadline, or null.
func (h *OrderHandler) Current(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	v, err := h.uc.CurrentOrder(c.Request.Context(), p.User.ID)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := responseForm.CurrentOrderResponse{}
	if v != nil {
		o := responseForm.NewOrderResponse(v, h.gateway)
		out.Order = &o
	}
	c.OK(engine.Data{Kind: KindOrderCurrent, Item: out})
}

// Get answers GET /api/v1/orders/:orderId.
func (h *OrderHandler) Get(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	v, err := h.uc.GetOrder(c.Request.Context(), p.User.ID, c.Param("orderId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindOrder, Item: responseForm.NewOrderResponse(v, h.gateway)})
}

// Cancel answers POST /api/v1/orders/:orderId/cancel: the caller cancels an
// unpaid order with every booking of it.
func (h *OrderHandler) Cancel(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	v, err := h.uc.CancelOrder(c.Request.Context(), p.User.ID, c.Param("orderId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindOrder, Item: responseForm.NewOrderResponse(v, h.gateway)})
}
