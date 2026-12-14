package routers

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
)

// RegisterCatalogueAdminRoutes mounts the Admin station and route management
// under /api/v1/admin. All of them need a session and the admin role; staff
// and customers get 403.
func RegisterCatalogueAdminRoutes(e *engine.Engine, h *handler.CatalogueAdminHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/admin", authn.Require(), middlewares.RequireRoles(enums.RoleAdmin))
	tags := engine.Tags("admin")
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	const listRules = "Not paginated. q is trimmed, at most 100 characters (TOO_LONG on q) and matched anywhere, case-insensitively; status is active or inactive (INVALID_VALUE), empty lists both. " +
		"counts {active, inactive} applies q but not status, for the tabs."
	const refusal = " A refusal is 409 with one fields[] entry {field, code: CATALOGUE_BLOCKED, params.reason}; the first matching reason wins."
	const stationFields = "Every field is trimmed: nameTh 1 to 100 characters, nameEn absent or 1 to 100, province one of the 77 provinces in Thai, address 1 to 500 " +
		"(REQUIRED, TOO_LONG, INVALID_VALUE on province; all bad fields at once as VALIDATION_FAILED). " +
		"A Thai or English name already used by another station in the same province is STATION_NAME_TAKEN (409, field nameTh or nameEn, code NAME_TAKEN)."
	const routeStations = "originId and destinationId are station public IDs: a missing one is REQUIRED, a destination equal to the origin SAME_AS_ORIGIN (VALIDATION_FAILED), " +
		"an unknown one STATION_NOT_FOUND (404, field originId or destinationId). Both stations must be active: otherwise ROUTE_STATION_INACTIVE (409, field of the first inactive one, code STATION_INACTIVE). " +
		"A taken origin/destination pair is ROUTE_EXISTS (409, field destinationId)."

	// Stations.
	g.GET("/stations", h.ListStations).Doc(
		engine.Summary("List stations"),
		engine.Description("Stations ordered by province, Thai name. q matches the Thai name, English name or province. "+
			"activeRouteCount counts the active routes using the station. "+listRules),
		tags,
		engine.In[requestForm.CatalogueAdminListQuery](),
		engine.Out[responseForm.AdminStationListEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	g.POST("/stations", h.CreateStation).Doc(
		engine.Summary("Create a station"),
		engine.Description("Creates an active station and returns its detail. "+stationFields),
		tags,
		engine.In[requestForm.CreateStationRequest](),
		engine.Out[responseForm.AdminStationEnvelope](http.StatusCreated),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusConflict),
	)
	g.GET("/stations/:stationId", h.GetStation).Doc(
		engine.Summary("Get a station"),
		engine.Description("The station with every route using it (any status) and the verdicts: deactivate {allowed, reason has_active_routes, activeRouteCount} "+
			"and delete {allowed, reason has_routes then home_station, routeCount, homeStaff[]}. An unknown ID is STATION_NOT_FOUND."),
		tags,
		engine.In[requestForm.StationPath](),
		engine.Out[responseForm.AdminStationEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.PATCH("/stations/:stationId", h.UpdateStation).Doc(
		engine.Summary("Edit a station"),
		engine.Description("Allowed at any time, in any status. An absent field is kept; nameEn null clears the English name and an empty nameEn is REQUIRED. "+
			"province is checked against the list only when it changes. "+stationFields+" An unknown ID is STATION_NOT_FOUND."),
		tags,
		engine.In[requestForm.UpdateStationRequest](),
		engine.Out[responseForm.AdminStationEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.POST("/stations/:stationId/deactivate", h.DeactivateStation).Doc(
		engine.Summary("Deactivate a station"),
		engine.Description("An inactive station is hidden from customer search. Refused while an active route uses it as origin or destination: "+
			"STATION_NOT_DEACTIVATABLE, reason has_active_routes (deactivate those routes first)."+refusal+
			" Already inactive is a no-op. An unknown ID is STATION_NOT_FOUND."),
		tags,
		engine.In[requestForm.StationPath](),
		engine.Out[responseForm.AdminStationEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.POST("/stations/:stationId/activate", h.ActivateStation).Doc(
		engine.Summary("Activate a station"),
		engine.Description("No precondition; its routes stay as they are. Already active is a no-op. An unknown ID is STATION_NOT_FOUND."),
		tags,
		engine.In[requestForm.StationPath](),
		engine.Out[responseForm.AdminStationEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.DELETE("/stations/:stationId", h.DeleteStation).Doc(
		engine.Summary("Delete a station"),
		engine.Description("Only for a station nothing refers to: STATION_NOT_DELETABLE with reason has_routes (any route, any status, uses it) "+
			"or home_station (a staff member has it as a home station)."+refusal+" Answers 204. An unknown ID is STATION_NOT_FOUND."),
		tags,
		engine.In[requestForm.StationPath](),
		engine.Out[any](http.StatusNoContent),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)

	// Routes.
	g.GET("/routes", h.ListRoutes).Doc(
		engine.Summary("List routes"),
		engine.Description("Every route with origin and destination (province and address included), ordered by origin province, origin name, destination. "+
			"q matches either station's Thai name, English name or province. status is the route's own; usable also needs both stations active "+
			"(the timetable picker relies on it, so call it without status to get both). hasReverse says the opposite direction exists; "+
			"activeScheduleCount counts active timetable slots and upcomingTripCount trips scheduled or departed whose departure is still ahead. "+listRules),
		tags,
		engine.In[requestForm.CatalogueAdminListQuery](),
		engine.Out[responseForm.AdminRouteListEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
	)
	g.POST("/routes", h.CreateRoute).Doc(
		engine.Summary("Create a route"),
		engine.Description("Creates an active route and returns its detail. With createReverse the opposite direction is created in the same transaction when it does not exist yet; "+
			"reverse.created says whether this call created it (false: it already existed), and reverse is null when there is no reverse route. "+
			"A taken pair creates nothing, the reverse included. "+routeStations),
		tags,
		engine.In[requestForm.CreateRouteRequest](),
		engine.Out[responseForm.AdminRouteCreatedEnvelope](http.StatusCreated),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.GET("/routes/:routeId", h.GetRoute).Doc(
		engine.Summary("Get a route"),
		engine.Description("The route with its reverse {id, status} (null when none), stationsEditable, and the verdicts: "+
			"deactivate {allowed, reason has_active_schedules then has_upcoming_trips, activeSchedules[], upcomingTrips[]} "+
			"and delete {allowed, reason has_trips then has_schedules, tripCount, scheduleCount}. An unknown ID is ROUTE_NOT_FOUND."),
		tags,
		engine.In[requestForm.RoutePath](),
		engine.Out[responseForm.AdminRouteEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.PATCH("/routes/:routeId", h.UpdateRoute).Doc(
		engine.Summary("Change a route's stations"),
		engine.Description("Only while the route has no trip and no timetable slot (any status), so no ticket or slot changes meaning: "+
			"otherwise ROUTE_STATIONS_LOCKED, reason has_trips then has_schedules."+refusal+" "+routeStations+" An unknown ID is ROUTE_NOT_FOUND."),
		tags,
		engine.In[requestForm.UpdateRouteRequest](),
		engine.Out[responseForm.AdminRouteEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.POST("/routes/:routeId/deactivate", h.DeactivateRoute).Doc(
		engine.Summary("Deactivate a route"),
		engine.Description("Refused while the route has an active timetable slot (reason has_active_schedules: turn the slots off first) "+
			"or an upcoming trip, any status but cancelled with its departure still ahead (reason has_upcoming_trips: cancel or let them run first): "+
			"ROUTE_NOT_DEACTIVATABLE."+refusal+" Already inactive is a no-op. An unknown ID is ROUTE_NOT_FOUND."),
		tags,
		engine.In[requestForm.RoutePath](),
		engine.Out[responseForm.AdminRouteEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.POST("/routes/:routeId/activate", h.ActivateRoute).Doc(
		engine.Summary("Activate a route"),
		engine.Description("Needs both stations active: otherwise ROUTE_STATION_INACTIVE (409, field originId or destinationId, code STATION_INACTIVE). "+
			"Already active is a no-op. An unknown ID is ROUTE_NOT_FOUND."),
		tags,
		engine.In[requestForm.RoutePath](),
		engine.Out[responseForm.AdminRouteEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.DELETE("/routes/:routeId", h.DeleteRoute).Doc(
		engine.Summary("Delete a route"),
		engine.Description("Only for a route with no trip and no timetable slot (any status): ROUTE_NOT_DELETABLE with reason has_trips then has_schedules "+
			"(deactivate it instead)."+refusal+" Answers 204. An unknown ID is ROUTE_NOT_FOUND."),
		tags,
		engine.In[requestForm.RoutePath](),
		engine.Out[any](http.StatusNoContent),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)

	// Buses. The list is GET /admin/buses in trip_admin.router.go; /buses/usage
	// is a static segment, which gin matches before /buses/:busId.
	const busFields = "plate is normalized (trimmed, spaces collapsed): empty is REQUIRED, over 50 characters TOO_LONG; type is standard or vip and layout 2-2 or 2-1 (INVALID_VALUE); " +
		"rowCount is 1 to 15 (INVALID_VALUE); all bad fields at once as VALIDATION_FAILED. A plate already used by another bus is BUS_PLATE_TAKEN (409, field plate, code PLATE_TAKEN). " +
		"The seat count is 4 per row for 2-2 and 3 per row for 2-1."
	const busLayoutRule = "layout and rowCount change only while no trip of any status has used the bus: otherwise BUS_LAYOUT_LOCKED, reason has_trips."
	g.POST("/buses", h.CreateBus).Doc(
		engine.Summary("Create a bus"),
		engine.Description("Creates an active bus with the seats of its layout and returns its detail. "+busFields),
		tags,
		engine.In[requestForm.BusCreateBody](),
		engine.Out[responseForm.AdminBusEnvelope](http.StatusCreated),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusConflict),
	)
	g.GET("/buses/:busId", h.GetBus).Doc(
		engine.Summary("Get a bus"),
		engine.Description("The bus with its seats (seatNo, row, col), its active timetable slots (weekdays as ISO numbers 1 to 7) and its upcoming trips "+
			"(movable: trip edit would accept a bus change now, i.e. the trip is scheduled with no booking row and no live seat hold), each naming origin and destination as station refs "+
			"(id, nameTh, nameEn, province, address), and the verdicts: "+
			"layoutVerdict {allowed, reason has_trips, tripCount} and delete {allowed, reason has_trips then has_schedules, tripCount, scheduleCount}. "+
			"Deactivation is never refused, so it has no verdict. An unknown ID is BUS_NOT_FOUND."),
		tags,
		engine.In[requestForm.BusPath](),
		engine.Out[responseForm.AdminBusEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.PATCH("/buses/:busId", h.UpdateBus).Doc(
		engine.Summary("Edit a bus"),
		engine.Description("An absent field is kept; plate and type may change at any time, in any status. "+busLayoutRule+refusal+" A layout change rebuilds the seats. "+
			busFields+" An unknown ID is BUS_NOT_FOUND."),
		tags,
		engine.In[requestForm.BusPatchBody](),
		engine.Out[responseForm.AdminBusEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
	g.POST("/buses/:busId/deactivate", h.DeactivateBus).Doc(
		engine.Summary("Deactivate a bus"),
		engine.Description("Never refused: an inactive bus takes no new active slot or trip, while its existing slots and trips stay as they are. "+
			"Already inactive is a no-op. An unknown ID is BUS_NOT_FOUND."),
		tags,
		engine.In[requestForm.BusPath](),
		engine.Out[responseForm.AdminBusEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.POST("/buses/:busId/activate", h.ActivateBus).Doc(
		engine.Summary("Activate a bus"),
		engine.Description("No precondition. After the status commits, the trips of the bus's active timetable slots are generated for the window (best effort: a failure is logged, not returned), "+
			"so the detail in the response is read after that commit and may list upcoming trips the activation just generated. "+
			"Already active is a no-op. An unknown ID is BUS_NOT_FOUND."),
		tags,
		engine.In[requestForm.BusPath](),
		engine.Out[responseForm.AdminBusEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	const imageRules = "Types image/jpeg, image/png and image/webp, 1 byte to 5 MiB (5242880), at most 3 images per bus. " +
		"Failures: BUS_IMAGE_LIMIT 409 (field images, code LIMIT_REACHED), BUS_IMAGE_NOT_FOUND 404, STORAGE_UNAVAILABLE 503; an unknown bus is BUS_NOT_FOUND."
	g.POST("/buses/:busId/images/uploads", h.PresignBusImage).Doc(
		engine.Summary("Presign a bus image upload"),
		engine.Description("Signs a 5 minute PUT to a staging object; the browser uploads the file there with the returned headers unchanged, then calls the attach route with uploadId. "+
			"replaceImageId names the image the upload will replace (allowed at 3 images); null adds one. A wrong type or size is VALIDATION_FAILED (UNSUPPORTED_TYPE, TOO_LARGE, INVALID_VALUE). "+imageRules),
		tags,
		engine.In[requestForm.BusImageUploadBody](),
		engine.Out[responseForm.BusImageUploadEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
		errorOut(http.StatusServiceUnavailable),
	)
	g.POST("/buses/:busId/images", h.AttachBusImage).Doc(
		engine.Summary("Attach an uploaded bus image"),
		engine.Description("Verifies the uploaded object by its real bytes, publishes it and links it to the bus (or replaces replaceImageId in place), then returns the bus detail. "+
			"An upload that is not an accepted image is BUS_IMAGE_INVALID 422 (field file, code CONTENT_MISMATCH); an unknown, expired or already used uploadId is BUS_IMAGE_UPLOAD_NOT_FOUND 409. "+imageRules),
		tags,
		engine.In[requestForm.BusImageAttachBody](),
		engine.Out[responseForm.AdminBusEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
		errorOut(http.StatusUnprocessableEntity),
		errorOut(http.StatusServiceUnavailable),
	)
	g.DELETE("/buses/:busId/images/:imageId", h.DeleteBusImage).Doc(
		engine.Summary("Delete a bus image"),
		engine.Description("Removes the image, moves the later ones up a slot and returns the updated bus detail (200, not 204). Its object is deleted afterwards by a background worker. "+
			"An unknown image is BUS_IMAGE_NOT_FOUND; an unknown bus is BUS_NOT_FOUND."),
		tags,
		engine.In[requestForm.BusImagePath](),
		engine.Out[responseForm.AdminBusEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
	)
	g.DELETE("/buses/:busId", h.DeleteBus).Doc(
		engine.Summary("Delete a bus"),
		engine.Description("Only for a bus no trip (any status) and no timetable slot (any status) refers to: BUS_NOT_DELETABLE with reason has_trips then has_schedules "+
			"(deactivate it instead)."+refusal+" Its seats are removed with it. Answers 204. An unknown ID is BUS_NOT_FOUND."),
		tags,
		engine.In[requestForm.BusPath](),
		engine.Out[any](http.StatusNoContent),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusNotFound),
		errorOut(http.StatusConflict),
	)
}
