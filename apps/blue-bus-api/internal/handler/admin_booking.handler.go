package handler

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// Response kinds of the Admin booking endpoints.
const (
	KindAdminBooking       = "admin.booking"
	KindAdminBookingDetail = "admin.bookingDetail"
)

// Admin booking list limits.
const (
	defaultAdminBookingPerPage = 20
	maxAdminBookingPerPage     = 100
	// maxAdminBookingQRunes caps the trimmed search term, in code points.
	maxAdminBookingQRunes = 100
)

// AdminBookingHandler maps the Admin booking endpoints onto the usecase.
// Routes behind it require the admin role.
type AdminBookingHandler struct {
	uc usecase.AdminBookingUsecase
}

func NewAdminBookingHandler(uc usecase.AdminBookingUsecase) *AdminBookingHandler {
	return &AdminBookingHandler{uc: uc}
}

// parseAdminBookingQuery validates the list query, one field error per bad
// field. Dates are Bangkok calendar days; To is passed on exclusive (the day
// after), so the inclusive end day is listed.
func parseAdminBookingQuery(get func(string) string) (usecase.AdminBookingListInput, []apperror.FieldError) {
	var (
		errs []apperror.FieldError
		in   usecase.AdminBookingListInput
	)
	in.Filter.Q = strings.TrimSpace(get("q"))
	if utf8.RuneCountInString(in.Filter.Q) > maxAdminBookingQRunes {
		errs = append(errs, apperror.TooLong("q", maxAdminBookingQRunes))
	}
	in.Filter.TripPublicID = get("tripId")
	if s := get("status"); s != "" {
		st := enums.AdminBookingStatus(s)
		if !st.Valid() {
			errs = append(errs, apperror.InvalidValue("status"))
		} else {
			in.Filter.Status = &st
		}
	}
	if s := get("paymentStatus"); s != "" {
		ps := enums.PaymentStatus(s)
		if !ps.Valid() {
			errs = append(errs, apperror.InvalidValue("paymentStatus"))
		} else {
			in.Filter.PaymentStatus = &ps
		}
	}
	from, fromBad := parseBangkokDate(get("from"))
	to, toBad := parseBangkokDate(get("to"))
	if fromBad {
		errs = append(errs, apperror.InvalidValue("from"))
	}
	if toBad {
		errs = append(errs, apperror.InvalidValue("to"))
	}
	if !fromBad && !toBad && from != nil && to != nil && from.After(*to) {
		errs = append(errs, apperror.InvalidValue("to"))
	}
	pg, bad := parseIntIn(get("page"), 1, 1, maxBookingPage)
	if bad {
		errs = append(errs, apperror.InvalidValue("page"))
	}
	pp, bad := parseIntIn(get("perPage"), defaultAdminBookingPerPage, 1, maxAdminBookingPerPage)
	if bad {
		errs = append(errs, apperror.InvalidValue("perPage"))
	}
	if len(errs) > 0 {
		return in, errs
	}
	in.Filter.From = from
	if to != nil {
		end := to.AddDate(0, 0, 1)
		in.Filter.To = &end
	}
	in.Page, in.PerPage = pg, pp
	return in, nil
}

// parseBangkokDate reads YYYY-MM-DD as Bangkok midnight; empty is nil.
func parseBangkokDate(s string) (t *time.Time, bad bool) {
	if s == "" {
		return nil, false
	}
	d, err := time.ParseInLocation("2006-01-02", s, clock.Bangkok)
	if err != nil {
		return nil, true
	}
	return &d, false
}

// List answers GET /api/v1/admin/bookings.
func (h *AdminBookingHandler) List(c *engine.Context) {
	in, fields := parseAdminBookingQuery(c.Query)
	if len(fields) > 0 {
		response.WriteError(c, apperror.Validation(fields...))
		return
	}
	res, err := h.uc.List(c.Request.Context(), in)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	items := make([]responseForm.AdminBookingListItemResponse, len(res.Items))
	for i, it := range res.Items {
		items[i] = responseForm.NewAdminBookingListItemResponse(it)
	}
	pg := engine.NewPagination(int64(res.Page), int64(res.PerPage), res.Total)
	c.OK(engine.Data{Kind: KindAdminBooking, Items: items, Pagination: &pg})
}

// Get answers GET /api/v1/admin/bookings/:bookingId.
func (h *AdminBookingHandler) Get(c *engine.Context) {
	v, err := h.uc.Get(c.Request.Context(), c.Param("bookingId"))
	h.detail(c, v, err)
}

// Cancel answers POST /api/v1/admin/bookings/:bookingId/cancel.
func (h *AdminBookingHandler) Cancel(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.AdminCancelBookingRequest
	if !bind(c, &req) {
		return
	}
	v, err := h.uc.Cancel(c.Request.Context(), p.User.ID, c.Param("bookingId"), req.Note)
	h.detail(c, v, err)
}

func (h *AdminBookingHandler) detail(c *engine.Context, v *usecase.AdminBookingView, err error) {
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAdminBookingDetail, Item: responseForm.NewAdminBookingResponse(v)})
}
