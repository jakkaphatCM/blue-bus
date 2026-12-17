package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/paysig"
)

// Response kinds of the payment endpoints.
const (
	KindPayment         = "payment"
	KindPaymentCallback = "payment.callback"
)

// maxCallbackBody bounds the callback body read before verification.
const maxCallbackBody = 64 << 10

// PaymentHandler maps the payment endpoints onto the payment usecase.
type PaymentHandler struct {
	uc      usecase.PaymentUsecase
	secret  []byte
	clock   clock.Clock
	gateway enums.PaymentGateway
}

func NewPaymentHandler(uc usecase.PaymentUsecase, cfg *config.Config, c clock.Clock) *PaymentHandler {
	return &PaymentHandler{
		uc: uc, secret: []byte(cfg.PaymentCallbackSecret), clock: c, gateway: configuredGateway(cfg),
	}
}

// configuredGateway is the payment gateway the config names (simulator when
// unset).
func configuredGateway(cfg *config.Config) enums.PaymentGateway {
	if cfg.PaymentGateway == config.PaymentGatewayOmise {
		return enums.PaymentGatewayOmise
	}
	return enums.PaymentGatewaySimulator
}

// Create starts a payment attempt on the caller's order.
func (h *PaymentHandler) Create(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.CreatePaymentRequest
	if !bind(c, &req) {
		return
	}
	in := usecase.CreatePaymentInput{
		UserID: p.User.ID, OrderPublicID: c.Param("orderId"),
		IdempotencyKey:    c.GetHeader("Idempotency-Key"),
		Outcome:           enums.PaymentOutcome(req.Outcome),
		DuplicateCallback: req.DuplicateCallback, LateCallback: req.LateCallback,
		CardToken: req.CardToken,
	}
	if req.FailureReason != nil {
		r := enums.PaymentFailureReason(*req.FailureReason)
		in.FailureReason = &r
	}
	if fields := usecase.ValidatePaymentRequest(in, h.gateway); len(fields) > 0 {
		response.WriteError(c, apperror.Validation(fields...))
		return
	}
	v, created, err := h.uc.CreatePayment(c.Request.Context(), in)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	data := engine.Data{Kind: KindPayment, Item: responseForm.NewPaymentAttemptResponse(v)}
	if created {
		c.Created(data)
		return
	}
	c.OK(data)
}

// Callback applies the simulator's signed callback. The signature covers the
// raw bytes, so it is verified before the body is decoded.
func (h *PaymentHandler) Callback(c *engine.Context) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxCallbackBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			response.WriteError(c, apperror.New(http.StatusRequestEntityTooLarge, engine.ErrBadRequest))
			return
		}
		response.WriteError(c, apperror.New(http.StatusBadRequest, engine.ErrBadRequest))
		return
	}
	if err := paysig.Verify(h.secret, c.GetHeader(paysig.HeaderTimestamp), c.GetHeader(paysig.HeaderSignature), body, h.clock()); err != nil {
		response.WriteError(c, apperror.ErrInvalidSignature)
		return
	}
	var cb usecase.PaymentCallback
	if err := json.Unmarshal(body, &cb); err != nil {
		response.WriteError(c, apperror.New(http.StatusBadRequest, engine.ErrBadRequest))
		return
	}
	status, err := h.uc.HandleCallback(c.Request.Context(), cb)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindPaymentCallback, Item: responseForm.CallbackResultResponse{Status: status}})
}
