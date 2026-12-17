//go:build integration

package routers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/httpserver"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/routers"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// seatNow is 01:30 on 3 Dec 2026 in Bangkok.
var seatNow = time.Date(2026, 12, 2, 18, 30, 0, 0, time.UTC)

// seatHarness serves the catalogue routes on bluebus_test with a fixed clock.
type seatHarness struct {
	t   *testing.T
	db  *repo.DB
	h   http.Handler
	cat *testsupport.Catalogue
}

func newSeatHarness(t *testing.T) *seatHarness {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)
	now := func() time.Time { return seatNow }

	catalogue := usecase.NewCatalogueUsecase(
		repository.NewStationRepository(db),
		repository.NewTripRepository(db),
		repository.NewTripSeatRepository(db),
		repository.NewBusImageRepository(db),
		testsupport.NewFakeStore("http://img.test"),
		now,
	)
	e := httpserver.NewEngine(&config.Config{AppEnv: "development"}, zap.NewNop())
	routers.RegisterCatalogueRoutes(e, handler.NewCatalogueHandler(catalogue))
	return &seatHarness{t: t, db: db, h: e, cat: testsupport.NewCatalogue(t, db)}
}

// seatReply is one response with a loosely decoded envelope.
type seatReply struct {
	Status int
	Header http.Header
	Body   struct {
		Data struct {
			Kind  string           `json:"kind"`
			Item  map[string]any   `json:"item"`
			Items []map[string]any `json:"items"`
		} `json:"data"`
		Error struct {
			Code   string `json:"code"`
			Fields []struct {
				Field string `json:"field"`
				Code  string `json:"code"`
			} `json:"fields"`
		} `json:"error"`
	}
}

func (s *seatHarness) get(path string) seatReply {
	s.t.Helper()
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	r := seatReply{Status: w.Code, Header: w.Header()}
	if err := json.Unmarshal(w.Body.Bytes(), &r.Body); err != nil {
		s.t.Fatalf("GET %s: decode %q: %v", path, w.Body.String(), err)
	}
	return r
}

func TestStations_PublicAndShape(t *testing.T) {
	s := newSeatHarness(t)
	r := s.get("/api/v1/stations")
	if r.Status != http.StatusOK || r.Body.Data.Kind != "station.list" || len(r.Body.Data.Items) != 2 {
		t.Fatalf("GET stations = %d %q with %d items", r.Status, r.Body.Data.Kind, len(r.Body.Data.Items))
	}
	it := r.Body.Data.Items[0]
	if it["id"] != s.cat.StationA.PublicID || it["nameTh"] != "A" || it["province"] != "Chonburi" {
		t.Errorf("items[0] = %v", it)
	}
	if v, ok := it["nameEn"]; !ok || v != nil {
		t.Errorf("items[0].nameEn = %v (present %v), want null", v, ok)
	}
	// The fixture's province is not one of the 77, so provinceEn is present and null.
	if v, ok := it["provinceEn"]; !ok || v != nil {
		t.Errorf("items[0].provinceEn = %v (present %v), want null", v, ok)
	}
}

func TestTripSearch_PublicAndShape(t *testing.T) {
	s := newSeatHarness(t)
	trip := s.cat.Trip(t, s.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok))
	q := url.Values{"from": {s.cat.StationA.PublicID}, "to": {s.cat.StationB.PublicID}, "date": {"2026-12-03"}}

	r := s.get("/api/v1/trips?" + q.Encode())
	if r.Status != http.StatusOK || r.Body.Data.Kind != "trip.list" || len(r.Body.Data.Items) != 1 {
		t.Fatalf("search = %d %q with %d items", r.Status, r.Body.Data.Kind, len(r.Body.Data.Items))
	}
	it := r.Body.Data.Items[0]
	origin, _ := it["origin"].(map[string]any)
	dest, _ := it["destination"].(map[string]any)
	if it["id"] != trip.PublicID || it["price"] != "650.00" || it["busType"] != "standard" || it["layout"] != "2-2" ||
		it["departureAt"] != "2026-12-03T01:00:00Z" || it["arrivalAt"] != "2026-12-03T03:00:00Z" ||
		it["seatsLeft"] != float64(40) || it["capacity"] != float64(40) {
		t.Errorf("items[0] = %v", it)
	}
	if origin["id"] != s.cat.StationA.PublicID || origin["nameTh"] != "A" || dest["id"] != s.cat.StationB.PublicID {
		t.Errorf("origin = %v, destination = %v", origin, dest)
	}

	q.Set("to", s.cat.StationA.PublicID)
	r = s.get("/api/v1/trips?" + q.Encode())
	if r.Status != http.StatusBadRequest || r.Body.Error.Code != "VALIDATION_FAILED" ||
		len(r.Body.Error.Fields) != 1 || r.Body.Error.Fields[0].Field != "to" || r.Body.Error.Fields[0].Code != "SAME_AS_ORIGIN" {
		t.Errorf("from == to = %d %+v", r.Status, r.Body.Error)
	}
}

func TestSeatMap_NoStoreHeader(t *testing.T) {
	s := newSeatHarness(t)
	trip := s.cat.Trip(t, s.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok))

	r := s.get("/api/v1/trips/" + trip.PublicID + "/seats")
	if r.Status != http.StatusOK || r.Body.Data.Kind != "trip.seatMap" {
		t.Fatalf("seat map = %d %q", r.Status, r.Body.Data.Kind)
	}
	if got := r.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	it := r.Body.Data.Item
	tr, _ := it["trip"].(map[string]any)
	seats, _ := it["seats"].([]any)
	if tr["id"] != trip.PublicID || it["bookable"] != true || it["layout"] != "2-2" || it["rows"] != float64(10) ||
		it["aisleAfterCol"] != float64(1) || it["serverTime"] != "2026-12-02T18:30:00Z" || len(seats) != 40 {
		t.Errorf("item = %v", it)
	}
	if len(seats) > 0 {
		first, _ := seats[0].(map[string]any)
		if first["seatNo"] != "1A" || first["row"] != float64(1) || first["col"] != float64(0) ||
			first["status"] != "available" || first["version"] != float64(0) {
			t.Errorf("seats[0] = %v", first)
		}
	}

	r = s.get("/api/v1/trips/" + id.New() + "/seats")
	if r.Status != http.StatusNotFound || r.Body.Error.Code != "TRIP_NOT_FOUND" {
		t.Errorf("unknown trip = %d %q, want 404 TRIP_NOT_FOUND", r.Status, r.Body.Error.Code)
	}
}

// holdHarness adds auth and the hold routes to the catalogue harness.
type holdHarness struct {
	*seatHarness
	auth  usecase.AuthUsecase
	store *testsupport.FakeStore
}

func newHoldHarness(t *testing.T) *holdHarness {
	t.Helper()
	db := testsupport.OpenDB(t)
	testsupport.Reset(t, db)
	now := func() time.Time { return seatNow }

	cfg := &config.Config{
		AppEnv: "development", JWTAccessSecret: "integration-test-secret",
		PaymentCallbackSecret: paymentTestSecret,
		TicketQRSecret:        paymentTestSecret + "-ticket",
		AccessTokenTTL:        time.Hour, RefreshTokenTTL: 7 * 24 * time.Hour, SessionMaxAge: 30 * 24 * time.Hour,
	}
	log := zap.NewNop()
	jwt := engine.NewJWT(cfg.JWTAccessSecret, cfg.AccessTokenTTL)
	users := repository.NewUserRepository(db)
	auth := usecase.NewAuthUsecase(usecase.AuthDeps{
		Tx: db, Users: users, Sessions: repository.NewSessionRepository(db),
		Resets: repository.NewPasswordResetRepository(db), Mailer: testsupport.NewFakeMailer(),
		Google: testsupport.NewFakeGoogle(), Tokens: jwt, Clock: clock.Real(), Config: cfg, Log: log,
	})
	holds := usecase.NewHoldUsecase(usecase.HoldDeps{
		Tx: db, Users: users, Trips: repository.NewTripRepository(db), Seats: repository.NewTripSeatRepository(db),
		Holds: repository.NewHoldRepository(db), Orders: repository.NewOrderRepository(db), Bookings: repository.NewBookingRepository(db),
		Payments: repository.NewPaymentRepository(db), Clock: now, TTL: 10 * time.Minute,
	})
	bookingDeps := usecase.BookingDeps{
		Tx: db, Users: users, Trips: repository.NewTripRepository(db), Seats: repository.NewTripSeatRepository(db),
		Holds: repository.NewHoldRepository(db), Orders: repository.NewOrderRepository(db), Bookings: repository.NewBookingRepository(db), Payments: repository.NewPaymentRepository(db),
		Tickets: repository.NewTicketRepository(db), CancellationRequests: repository.NewCancellationRequestRepository(db), CheckIns: repository.NewCheckInRepository(db),
		PaymentRefunds: repository.NewPaymentRefundRepository(db), Clock: now, QRSecret: []byte(cfg.TicketQRSecret),
	}
	bookings := usecase.NewBookingUsecase(bookingDeps)
	payments := usecase.NewPaymentUsecase(usecase.PaymentDeps{
		Tx: db, Users: users, Trips: repository.NewTripRepository(db), Seats: repository.NewTripSeatRepository(db),
		Holds: repository.NewHoldRepository(db), Orders: repository.NewOrderRepository(db),
		Bookings: repository.NewBookingRepository(db), Payments: repository.NewPaymentRepository(db),
		Tickets: repository.NewTicketRepository(db), PaymentRefunds: repository.NewPaymentRefundRepository(db),
		Clock: now, CallbackDelay: 2 * time.Second, Log: log,
	})
	store := testsupport.NewFakeStore("http://img.test")
	e := httpserver.NewEngine(cfg, log)
	routers.RegisterCatalogueRoutes(e, handler.NewCatalogueHandler(usecase.NewCatalogueUsecase(
		repository.NewStationRepository(db), repository.NewTripRepository(db), repository.NewTripSeatRepository(db),
		repository.NewBusImageRepository(db), store, now,
	)))
	authn := middlewares.NewAuthenticator(jwt, auth)
	routers.RegisterHoldRoutes(e, handler.NewHoldHandler(holds), authn)
	routers.RegisterOrderRoutes(e, handler.NewOrderHandler(usecase.NewOrderUsecase(bookingDeps), cfg), authn)
	routers.RegisterBookingRoutes(e, handler.NewBookingHandler(bookings), authn)
	routers.RegisterPaymentRoutes(e, handler.NewPaymentHandler(payments, cfg, now), authn)
	routers.RegisterTicketRoutes(e, handler.NewTicketHandler(usecase.NewTicketUsecase(usecase.TicketDeps{Bookings: bookings, Clock: now})), authn)
	routers.RegisterCancellationReviewRoutes(e, handler.NewCancellationReviewHandler(usecase.NewCancellationReviewUsecase(bookingDeps)), authn)
	routers.RegisterAdminBookingRoutes(e, handler.NewAdminBookingHandler(usecase.NewAdminBookingUsecase(bookingDeps,
		usecase.NewEmailEnqueuer(repository.NewEmailOutboxRepository(db), now, cfg))), authn)
	routers.RegisterAdminDashboardRoutes(e, handler.NewAdminDashboardHandler(usecase.NewAdminDashboardUsecase(bookingDeps)), authn)
	routes := usecase.NewStaffAdminUsecase(usecase.StaffAdminDeps{
		Tx: db, Users: users, Access: repository.NewStaffAccessRepository(db), Stations: repository.NewStationRepository(db),
		Trips: repository.NewTripRepository(db), Clock: now, Auth: auth,
	})
	routers.RegisterAuthRoutes(e, handler.NewAuthHandler(auth), authn)
	routers.RegisterStaffAdminRoutes(e, handler.NewStaffAdminHandler(routes), authn)
	tripRepo, busRepo, routeRepo := repository.NewTripRepository(db), repository.NewBusRepository(db), repository.NewRouteRepository(db)
	schedules := repository.NewTripScheduleRepository(db)
	scheduleUC := usecase.NewTripScheduleUsecase(usecase.TripScheduleDeps{
		Tx: db, Schedules: schedules, Trips: tripRepo, Seats: repository.NewTripSeatRepository(db),
		Buses: busRepo, Routes: routeRepo, Clock: now, Log: log,
	})
	routers.RegisterTripAdminRoutes(e, handler.NewTripAdminHandler(
		scheduleUC,
		usecase.NewTripAdminUsecase(usecase.TripAdminDeps{
			Tx: db, Trips: tripRepo, Buses: busRepo, Routes: routeRepo, Schedules: schedules,
			Access: repository.NewStaffAccessRepository(db), Clock: now,
		}),
	), authn)
	routers.RegisterCatalogueAdminRoutes(e, handler.NewCatalogueAdminHandler(usecase.NewCatalogueAdminUsecase(usecase.CatalogueAdminDeps{
		Tx: db, Stations: repository.NewStationRepository(db), Routes: routeRepo, Buses: busRepo, Schedules: schedules,
		Trips: tripRepo, Generator: scheduleUC, Images: repository.NewBusImageRepository(db),
		Deletions: repository.NewObjectDeletionRepository(db), Store: store,
		Clock: now, Log: log,
	})), authn)
	tripOps := handler.NewTripOpsHandler(usecase.NewTripOpsUsecase(usecase.TripOpsDeps{
		Tx: db, Trips: tripRepo, Routes: routeRepo, Buses: busRepo, Holds: repository.NewHoldRepository(db), Seats: repository.NewTripSeatRepository(db),
		Bookings: repository.NewBookingRepository(db), Orders: repository.NewOrderRepository(db),
		Access: repository.NewStaffAccessRepository(db), Clock: now, Users: users, Payments: repository.NewPaymentRepository(db), Tickets: repository.NewTicketRepository(db),
		CancellationRequests: repository.NewCancellationRequestRepository(db), CheckIns: repository.NewCheckInRepository(db), Log: log,
		PaymentRefunds: repository.NewPaymentRefundRepository(db),
		Emails:         usecase.NewEmailEnqueuer(repository.NewEmailOutboxRepository(db), now, cfg),
	}))
	routers.RegisterTripOpsRoutes(e, tripOps, authn)
	routers.RegisterTripStatusRoutes(e, tripOps, authn)
	routers.RegisterStaffTripRoutes(e, tripOps, authn)
	routers.RegisterCheckInRoutes(e, handler.NewCheckInHandler(usecase.NewCheckInUsecase(usecase.CheckInDeps{
		Tx: db, Trips: tripRepo, Bookings: repository.NewBookingRepository(db), Tickets: repository.NewTicketRepository(db),
		Orders: repository.NewOrderRepository(db), Payments: repository.NewPaymentRepository(db), CheckIns: repository.NewCheckInRepository(db),
		Access: repository.NewStaffAccessRepository(db), QRSecret: []byte(cfg.TicketQRSecret), Clock: now,
	})), authn)
	return &holdHarness{
		seatHarness: &seatHarness{t: t, db: db, h: e, cat: testsupport.NewCatalogue(t, db)},
		auth:        auth,
		store:       store,
	}
}

// token creates a user of the role and returns an access token for it.
func (h *holdHarness) token(email string, role enums.Role) string {
	h.t.Helper()
	if _, err := h.auth.CreateUser(h.t.Context(), usecase.CreateUserInput{Name: "U", Email: email, Password: testPassword, Role: role}); err != nil {
		h.t.Fatalf("create %s: %v", email, err)
	}
	app := enums.AppClient
	if role != enums.RoleCustomer {
		app = enums.AppBackoffice
	}
	res, err := h.auth.Login(h.t.Context(), usecase.LoginInput{Email: email, Password: testPassword, App: app})
	if err != nil {
		h.t.Fatalf("login %s: %v", email, err)
	}
	return res.AccessToken
}

type holdReply struct {
	Status int
	Raw    string
	Body   struct {
		Data struct {
			Kind string         `json:"kind"`
			Item map[string]any `json:"item"`
		} `json:"data"`
		Error struct {
			Code   string `json:"code"`
			Fields []struct {
				Field  string         `json:"field"`
				Code   string         `json:"code"`
				Params map[string]any `json:"params"`
			} `json:"fields"`
		} `json:"error"`
	}
}

func (h *holdHarness) do(method, path, token string, body any) holdReply {
	h.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			h.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, req)
	r := holdReply{Status: w.Code, Raw: w.Body.String()}
	if w.Body.Len() > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &r.Body); err != nil {
			h.t.Fatalf("%s %s: decode %q: %v", method, path, r.Raw, err)
		}
	}
	return r
}

func holdBody(tripID string, seats ...string) map[string]any {
	return map[string]any{"legs": []map[string]any{{"tripId": tripID, "seatNos": seats}}}
}

func TestHolds_RequiresCustomer(t *testing.T) {
	h := newHoldHarness(t)
	admin := h.token("admin@example.com", enums.RoleAdmin)
	staff := h.token("staff@example.com", enums.RoleStaff)
	routes := []struct{ method, path string }{
		{http.MethodPost, "/api/v1/holds"},
		{http.MethodGet, "/api/v1/holds/current"},
		{http.MethodDelete, "/api/v1/holds/" + id.New()},
	}
	for _, rt := range routes {
		if r := h.do(rt.method, rt.path, "", nil); r.Status != http.StatusUnauthorized {
			t.Errorf("%s %s without token = %d, want 401", rt.method, rt.path, r.Status)
		}
		for name, tok := range map[string]string{"admin": admin, "staff": staff} {
			if r := h.do(rt.method, rt.path, tok, nil); r.Status != http.StatusForbidden {
				t.Errorf("%s %s as %s = %d, want 403", rt.method, rt.path, name, r.Status)
			}
		}
	}
}

func TestHolds_CreateAndCurrent(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)
	trip := h.cat.Trip(t, h.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok))

	r := h.do(http.MethodPost, "/api/v1/holds", tok, holdBody(trip.PublicID, "1A", "1B"))
	if r.Status != http.StatusCreated || r.Body.Data.Kind != "hold" {
		t.Fatalf("create = %d %s", r.Status, r.Raw)
	}
	it := r.Body.Data.Item
	holdID, _ := it["id"].(string)
	if len(holdID) != 26 || it["total"] != "1300.00" || it["serverTime"] != "2026-12-02T18:30:00Z" || it["expiresAt"] != "2026-12-02T18:40:00Z" {
		t.Errorf("item = %v", it)
	}
	if _, err := time.Parse(time.RFC3339, it["expiresAt"].(string)); err != nil {
		t.Errorf("expiresAt: %v", err)
	}
	legs, _ := it["legs"].([]any)
	if len(legs) != 1 {
		t.Fatalf("legs = %v", it["legs"])
	}
	leg := legs[0].(map[string]any)
	lt, _ := leg["trip"].(map[string]any)
	seats, _ := leg["seatNos"].([]any)
	if lt["id"] != trip.PublicID || lt["layout"] != "2-2" || leg["price"] != "650.00" || leg["subtotal"] != "1300.00" || len(seats) != 2 || seats[0] != "1A" {
		t.Errorf("leg = %v", leg)
	}

	r = h.do(http.MethodGet, "/api/v1/holds/current", tok, nil)
	hold, _ := r.Body.Data.Item["hold"].(map[string]any)
	if r.Status != http.StatusOK || r.Body.Data.Kind != "hold.current" || hold["id"] != holdID {
		t.Fatalf("current = %d %s", r.Status, r.Raw)
	}

	r = h.do(http.MethodDelete, "/api/v1/holds/"+holdID, tok, nil)
	if r.Status != http.StatusNoContent || r.Raw != "" {
		t.Fatalf("delete = %d %q, want 204 with no body", r.Status, r.Raw)
	}

	r = h.do(http.MethodGet, "/api/v1/holds/current", tok, nil)
	if want := `"data":{"kind":"hold.current","item":{"hold":null}}`; r.Status != http.StatusOK || !bytes.Contains([]byte(r.Raw), []byte(want)) {
		t.Errorf("current after delete = %d %s, want it to contain %s", r.Status, r.Raw, want)
	}
}

func TestHolds_CreateConflictShape(t *testing.T) {
	h := newHoldHarness(t)
	a := h.token("a@example.com", enums.RoleCustomer)
	b := h.token("b@example.com", enums.RoleCustomer)
	trip := h.cat.Trip(t, h.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok))

	if r := h.do(http.MethodPost, "/api/v1/holds", a, holdBody(trip.PublicID, "1A")); r.Status != http.StatusCreated {
		t.Fatalf("first hold = %d %s", r.Status, r.Raw)
	}
	r := h.do(http.MethodPost, "/api/v1/holds", b, holdBody(trip.PublicID, "1A"))
	e := r.Body.Error
	if r.Status != http.StatusConflict || e.Code != "SEATS_UNAVAILABLE" || len(e.Fields) != 1 ||
		e.Fields[0].Field != "legs[0].seatNos" {
		t.Fatalf("conflict = %d %s", r.Status, r.Raw)
	}
	if got, _ := e.Fields[0].Params["seatNos"].([]any); len(got) != 1 || got[0] != "1A" {
		t.Errorf("params = %v, want seatNos [1A]", e.Fields[0].Params)
	}
}

func TestHolds_DeleteOthers404(t *testing.T) {
	h := newHoldHarness(t)
	a := h.token("a@example.com", enums.RoleCustomer)
	b := h.token("b@example.com", enums.RoleCustomer)
	trip := h.cat.Trip(t, h.cat.RouteAB, time.Date(2026, 12, 3, 8, 0, 0, 0, clock.Bangkok))

	r := h.do(http.MethodPost, "/api/v1/holds", a, holdBody(trip.PublicID, "1A"))
	holdID, _ := r.Body.Data.Item["id"].(string)

	if r = h.do(http.MethodDelete, "/api/v1/holds/"+holdID, b, nil); r.Status != http.StatusNotFound || r.Body.Error.Code != "HOLD_NOT_FOUND" {
		t.Errorf("other's hold = %d %s, want 404 HOLD_NOT_FOUND", r.Status, r.Raw)
	}
	if r = h.do(http.MethodGet, "/api/v1/holds/current", a, nil); r.Body.Data.Item["hold"] == nil {
		t.Errorf("owner's hold was released: %s", r.Raw)
	}
}

func TestHolds_ValidationShape(t *testing.T) {
	h := newHoldHarness(t)
	tok := h.token("c@example.com", enums.RoleCustomer)

	r := h.do(http.MethodPost, "/api/v1/holds", tok, map[string]any{"legs": []any{}})
	e := r.Body.Error
	if r.Status != http.StatusBadRequest || e.Code != "VALIDATION_FAILED" || len(e.Fields) != 1 || e.Fields[0].Field != "legs" || e.Fields[0].Code != "REQUIRED" {
		t.Errorf("empty legs = %d %s", r.Status, r.Raw)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/holds", bytes.NewBufferString("{nope"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("malformed JSON = %d %s, want 400", w.Code, w.Body.String())
	}
}
