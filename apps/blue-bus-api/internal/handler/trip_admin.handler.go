package handler

import (
	"strconv"
	"strings"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// Response kinds of the Admin timetable and trip endpoints. Trips reuse
// KindAdminTrip.
const (
	KindAdminSchedule     = "admin.schedule"
	KindAdminScheduleSync = "admin.scheduleSync"
	KindAdminRoute        = "admin.route"
	KindAdminBus          = "admin.bus"
	KindAdminBusUsage     = "admin.busUsage"
)

// TripAdminHandler maps the Admin timetable, route, bus and trip endpoints
// onto their usecases. Routes behind it require the admin role.
type TripAdminHandler struct {
	schedules usecase.TripScheduleUsecase
	admin     usecase.TripAdminUsecase
}

func NewTripAdminHandler(schedules usecase.TripScheduleUsecase, admin usecase.TripAdminUsecase) *TripAdminHandler {
	return &TripAdminHandler{schedules: schedules, admin: admin}
}

func scheduleInput(req requestForm.ScheduleRequest) usecase.ScheduleInput {
	return usecase.ScheduleInput{
		RouteID: req.RouteID, DepartureTime: req.DepartureTime, DurationMinutes: req.DurationMinutes,
		Weekdays: req.Weekdays, BusID: req.BusID, Price: req.Price, Active: req.Active,
	}
}

// ListSchedules answers GET /api/v1/admin/schedules.
func (h *TripAdminHandler) ListSchedules(c *engine.Context) {
	views, err := h.schedules.List(c.Request.Context(), c.Query("routeId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := make([]responseForm.ScheduleResponse, len(views))
	for i, v := range views {
		out[i] = responseForm.NewScheduleResponse(v)
	}
	c.OK(engine.Data{Kind: KindAdminSchedule, Items: out})
}

// CreateSchedule answers POST /api/v1/admin/schedules.
func (h *TripAdminHandler) CreateSchedule(c *engine.Context) {
	id, ok := adminID(c)
	if !ok {
		return
	}
	var req requestForm.ScheduleRequest
	if !bind(c, &req) {
		return
	}
	v, rep, err := h.schedules.Create(c.Request.Context(), id, scheduleInput(req))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.Created(engine.Data{Kind: KindAdminScheduleSync, Item: responseForm.ScheduleSyncResponse{
		Schedule: responseForm.NewScheduleResponse(*v), Sync: responseForm.NewSyncResponse(rep),
	}})
}

// UpdateSchedule answers PUT /api/v1/admin/schedules/:scheduleId.
func (h *TripAdminHandler) UpdateSchedule(c *engine.Context) {
	var req requestForm.ScheduleRequest
	if !bind(c, &req) {
		return
	}
	v, rep, err := h.schedules.Update(c.Request.Context(), c.Param("scheduleId"), scheduleInput(req))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAdminScheduleSync, Item: responseForm.ScheduleSyncResponse{
		Schedule: responseForm.NewScheduleResponse(*v), Sync: responseForm.NewSyncResponse(rep),
	}})
}

// DeleteSchedule answers DELETE /api/v1/admin/schedules/:scheduleId.
func (h *TripAdminHandler) DeleteSchedule(c *engine.Context) {
	rep, err := h.schedules.Delete(c.Request.Context(), c.Param("scheduleId"))
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAdminScheduleSync, Item: responseForm.SyncOnlyResponse{Sync: responseForm.NewSyncResponse(rep)}})
}

// Routes answers GET /api/v1/admin/routes.
func (h *TripAdminHandler) Routes(c *engine.Context) {
	views, err := h.admin.Routes(c.Request.Context())
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := make([]responseForm.AdminRouteResponse, len(views))
	for i, v := range views {
		out[i] = responseForm.NewAdminRouteResponse(v)
	}
	c.OK(engine.Data{Kind: KindAdminRoute, Items: out})
}

// parseWeekdays parses a comma-separated list of ISO weekday numbers.
func parseWeekdays(s string) ([]int, bool) {
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}

// busQuery reads the filter and the two availability probes. Missing or
// out-of-range probe values are left to the usecase; only unparseable ones
// are field errors here.
func busQuery(c *engine.Context) (usecase.BusQuery, []apperror.FieldError) {
	var q usecase.BusQuery
	var errs []apperror.FieldError
	if s := c.Query("status"); s != "" {
		st := enums.CatalogueStatus(s)
		if !st.Valid() {
			errs = append(errs, apperror.InvalidValue("status"))
		}
		q.Status = &st
	}

	dt, dur, wd, excl := c.Query("departureTime"), c.Query("durationMinutes"), c.Query("weekdays"), c.Query("excludeScheduleId")
	if dt != "" || dur != "" || wd != "" || excl != "" {
		p := usecase.SlotProbe{DepartureTime: dt, ExcludeScheduleID: excl}
		if dur != "" {
			n, err := strconv.Atoi(dur)
			if err != nil {
				errs = append(errs, apperror.InvalidValue("durationMinutes"))
			}
			p.DurationMinutes = n
		}
		if wd != "" {
			days, ok := parseWeekdays(wd)
			if !ok {
				errs = append(errs, apperror.InvalidValue("weekdays"))
			}
			p.Weekdays = days
		}
		q.Slot = &p
	}

	dep, arr, exclTrip := c.Query("departureAt"), c.Query("arrivalAt"), c.Query("excludeTripId")
	if dep != "" || arr != "" || exclTrip != "" {
		p := usecase.TripProbe{ExcludeTripID: exclTrip}
		var err error
		if dep != "" {
			if p.DepartureAt, err = time.Parse(time.RFC3339, dep); err != nil {
				errs = append(errs, apperror.InvalidValue("departureAt"))
			}
		}
		if arr != "" {
			if p.ArrivalAt, err = time.Parse(time.RFC3339, arr); err != nil {
				errs = append(errs, apperror.InvalidValue("arrivalAt"))
			}
		}
		q.Trip = &p
	}
	return q, errs
}

// Buses answers GET /api/v1/admin/buses.
func (h *TripAdminHandler) Buses(c *engine.Context) {
	q, errs := busQuery(c)
	if len(errs) > 0 {
		response.WriteError(c, apperror.Validation(errs...))
		return
	}
	views, err := h.admin.Buses(c.Request.Context(), q)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := make([]responseForm.AdminBusResponse, len(views))
	for i, v := range views {
		out[i] = responseForm.NewAdminBusResponse(v)
	}
	c.OK(engine.Data{Kind: KindAdminBus, Items: out})
}

// BusUsage answers GET /api/v1/admin/buses/usage.
func (h *TripAdminHandler) BusUsage(c *engine.Context) {
	views, err := h.admin.BusUsage(c.Request.Context())
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := make([]responseForm.BusUsageResponse, len(views))
	for i, v := range views {
		out[i] = responseForm.NewBusUsageResponse(v)
	}
	c.OK(engine.Data{Kind: KindAdminBusUsage, Items: out})
}

// Trips answers GET /api/v1/admin/trips: the Admin trip list, which also
// serves the staff assignment picker.
func (h *TripAdminHandler) Trips(c *engine.Context) {
	q := usecase.TripDayQuery{
		Date: c.Query("date"), OriginProvince: c.Query("originProvince"), RouteID: c.Query("routeId"),
		Status: c.Query("status"), StaffID: c.Query("staffId"),
	}
	// Paged only when page is present; the staff picker sends neither.
	pageParam := c.Query("page")
	page, perPage, fields := parseTripPaging(pageParam, c.Query("perPage"))
	if len(fields) > 0 {
		response.WriteError(c, apperror.Validation(fields...))
		return
	}
	if pageParam != "" {
		q.Page, q.PerPage = page, perPage
	}
	res, err := h.admin.TripsForDay(c.Request.Context(), q)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	out := make([]responseForm.AdminTripListResponse, len(res.Items))
	for i, it := range res.Items {
		out[i] = responseForm.NewAdminTripListResponse(it)
	}
	data := engine.Data{Kind: KindAdminTrip, Items: out}
	if q.Page > 0 {
		pg := engine.NewPagination(int64(q.Page), int64(q.PerPage), res.Total)
		data.Pagination = &pg
	}
	c.OK(data)
}

const (
	defaultTripPerPage = 20
	maxTripPerPage     = 100
)

// parseTripPaging validates page and perPage, one field error per bad field.
// Empty page is 1 and empty perPage the default.
func parseTripPaging(page, perPage string) (int, int, []apperror.FieldError) {
	var errs []apperror.FieldError
	pg, bad := parseIntIn(page, 1, 1, maxBookingPage)
	if bad {
		errs = append(errs, apperror.InvalidValue("page"))
	}
	pp, bad := parseIntIn(perPage, defaultTripPerPage, 1, maxTripPerPage)
	if bad {
		errs = append(errs, apperror.InvalidValue("perPage"))
	}
	return pg, pp, errs
}

// CreateTrip answers POST /api/v1/admin/trips.
func (h *TripAdminHandler) CreateTrip(c *engine.Context) {
	var req requestForm.CreateTripRequest
	if !bind(c, &req) {
		return
	}
	v, err := h.admin.CreateTrip(c.Request.Context(), usecase.CreateTripInput{
		RouteID: req.RouteID, BusID: req.BusID, DepartureAt: req.DepartureAt, ArrivalAt: req.ArrivalAt, Price: req.Price,
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.Created(engine.Data{Kind: KindAdminTrip, Item: responseForm.NewAdminTripListResponse(*v)})
}
