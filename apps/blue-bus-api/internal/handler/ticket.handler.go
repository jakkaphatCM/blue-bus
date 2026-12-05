package handler

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/ticketpdf"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// TicketHandler maps the ticket PDF endpoint onto the ticket usecase.
type TicketHandler struct {
	uc usecase.TicketUsecase
}

func NewTicketHandler(uc usecase.TicketUsecase) *TicketHandler {
	return &TicketHandler{uc: uc}
}

// PDF answers with the document itself: the one success response that is not
// an envelope. Errors keep the envelope.
func (h *TicketHandler) PDF(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	lang, ok := ticketpdf.ParseLang(c.Query("lang"))
	if !ok {
		response.WriteError(c, apperror.Validation(apperror.InvalidValue("lang")))
		return
	}
	out, err := h.uc.TicketsPDF(c.Request.Context(), usecase.TicketsPDFInput{
		UserID: p.User.ID, Role: p.User.Role, BookingPublicID: c.Param("bookingId"), Lang: lang,
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+out.Filename+`"`)
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "application/pdf", out.Content)
}
