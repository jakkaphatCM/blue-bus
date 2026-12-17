//go:build integration

package usecase

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// roundTripTrips makes the outbound trip A→B at holdNow+2d and its return
// B→A at holdNow+3d (both 08:00, 650.00 a seat).
func (e *holdEnv) roundTripTrips(t *testing.T) (out, ret *models.Trip) {
	t.Helper()
	out = e.cat.Trip(t, e.cat.RouteAB, holdNow.AddDate(0, 0, 2))
	ret = e.cat.Trip(t, e.cat.RouteBA, holdNow.AddDate(0, 0, 3))
	return out, ret
}

// roundTripHold holds 1A, 1B on out and 2A, 2B on ret for u.
func (e *holdEnv) roundTripHold(t *testing.T, u *models.User, out, ret *models.Trip) *HoldView {
	t.Helper()
	return e.mustHold(t, u, leg(out, "1A", "1B"), leg(ret, "2A", "2B"))
}

func (e *holdEnv) count(t *testing.T, table string) int64 {
	t.Helper()
	var n int64
	if err := e.db.Raw("SELECT count(*) FROM " + table).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func (e *holdEnv) orderRow(t *testing.T, publicID string) models.Order {
	t.Helper()
	var o models.Order
	if err := e.db.Where("public_id = ?", publicID).First(&o).Error; err != nil {
		t.Fatalf("read order %s: %v", publicID, err)
	}
	return o
}

// orderBookings reads the order's bookings ordered by id.
func (e *holdEnv) orderBookings(t *testing.T, orderPublicID string) []models.Booking {
	t.Helper()
	var bs []models.Booking
	if err := e.db.Raw(`SELECT b.* FROM bookings b JOIN orders o ON o.id = b.order_id
		WHERE o.public_id = ? ORDER BY b.id`, orderPublicID).Scan(&bs).Error; err != nil {
		t.Fatal(err)
	}
	return bs
}

// insertPayment adds an attempt of the given status on the order, as
// CreatePayment would (Task 5 builds that path on orders).
func (e *holdEnv) insertPayment(t *testing.T, o *OrderView, status enums.PaymentStatus) {
	t.Helper()
	row := e.orderRow(t, o.PublicID)
	now := e.clk.Now()
	p := &models.Payment{
		PublicID: id.New(), OrderID: row.ID, UserID: row.UserID, IdempotencyKey: id.New(),
		Amount: row.Total, Status: status, Outcome: outcomeOf(enums.PaymentOutcomeSuccess),
		CallbackDueAt: now.Add(time.Minute), CallbackNextAt: now.Add(time.Minute),
	}
	if status == enums.PaymentStatusFailed {
		reason := enums.PaymentFailureReason("card_declined")
		p.FailureReason, p.ResolvedAt = &reason, &now
	}
	if err := repository.NewPaymentRepository(e.db).Create(t.Context(), p); err != nil {
		t.Fatalf("insert payment: %v", err)
	}
}

func (e *holdEnv) holdWith(ctx context.Context, u *models.User, replaceOrderID string, legs ...HoldLegInput) (*HoldView, error) {
	return e.uc.CreateHold(ctx, CreateHoldInput{UserID: u.ID, Legs: legs, ReplaceOrderID: replaceOrderID})
}

func requireHoldExpired(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, apperror.ErrHoldExpired) || asAppError(t, err).Status != 409 {
		t.Fatalf("err = %v, want 409 HOLD_EXPIRED", err)
	}
}

// requireNoOrder checks that nothing was written: no order and no booking.
func requireNoOrder(t *testing.T, e *holdEnv) {
	t.Helper()
	if n := e.count(t, "orders"); n != 0 {
		t.Errorf("orders = %d, want 0", n)
	}
	if n := e.count(t, "bookings"); n != 0 {
		t.Errorf("bookings = %d, want 0", n)
	}
}

func orderRefs(o *OrderView) []string {
	out := make([]string, len(o.Bookings))
	for i, b := range o.Bookings {
		out[i] = b.Reference
	}
	return out
}

func orderSeats(b OrderBookingView) []string {
	out := make([]string, len(b.Seats))
	for i, s := range b.Seats {
		out[i] = s.SeatNo + "/" + string(rune('0'+s.PassengerPosition))
	}
	return out
}

// requireOrderBlocked checks err is the 409 naming the order and both
// references (departure order) under field replaceOrderId.
func requireOrderBlocked(t *testing.T, err error, sentinel *apperror.AppError, o *OrderView) {
	t.Helper()
	if !errors.Is(err, sentinel) || asAppError(t, err).Status != 409 {
		t.Fatalf("err = %v, want 409 %s", err, sentinel.Code)
	}
	f := requireField(t, asAppError(t, err), "replaceOrderId", sentinel.Code)
	refs, _ := f.Params["references"].([]string)
	if f.Params["orderId"] != o.PublicID || !slices.Equal(refs, orderRefs(o)) {
		t.Errorf("params = %+v, want orderId %s references %v", f.Params, o.PublicID, orderRefs(o))
	}
}

// requireOrderPending checks the order and its bookings are still pending and
// the order's hold still owns the given seats per trip.
func requireOrderPending(t *testing.T, e *holdEnv, o *OrderView, hold *HoldView, seats map[*models.Trip][]string) {
	t.Helper()
	if s := e.orderRow(t, o.PublicID).Status; s != enums.OrderStatusPendingPayment {
		t.Errorf("order status = %s, want pending_payment", s)
	}
	for _, b := range e.orderBookings(t, o.PublicID) {
		if b.Status != enums.BookingStatusPendingPayment {
			t.Errorf("booking %s status = %s, want pending_payment", b.Reference, b.Status)
		}
	}
	h := e.holdRow(t, hold.PublicID)
	if h.Status != enums.HoldStatusConverted {
		t.Errorf("order's hold status = %s, want converted", h.Status)
	}
	for trip, want := range seats {
		if got := e.seatsOf(t, trip, h.ID); !slices.Equal(got, want) {
			t.Errorf("order's hold seats on %s = %v, want %v", trip.PublicID, got, want)
		}
	}
}

func TestCreateOrder_RoundTripMakesTwoBookings(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	hold := e.roundTripHold(t, u, out, ret)
	e.clk.Advance(time.Minute)

	// Passenger A names the return seat first; the seats still land on the
	// right bookings.
	in := orderInput(u, hold)
	slices.Reverse(in.Passengers[0].Seats)
	v, created, err := e.ord.CreateOrder(t.Context(), in)
	if err != nil || !created {
		t.Fatalf("CreateOrder: created=%v err=%v", created, err)
	}
	if v.Status != enums.OrderStatusPendingPayment || !v.ExpiresAt.Equal(hold.ExpiresAt) || !v.ServerTime.Equal(e.clk.Now()) {
		t.Errorf("order status %s expires %s server %s", v.Status, v.ExpiresAt, v.ServerTime)
	}
	if v.Total.StringFixed(2) != "2600.00" || v.PublicID == "" || v.Phone != "0812345678" || v.Email != "customer@example.com" {
		t.Errorf("order = %s total %s contact %s %s", v.PublicID, v.Total.StringFixed(2), v.Phone, v.Email)
	}
	if v.PaymentStatus != enums.PaymentStatusPending || len(v.Payments) != 0 || v.PaidAt != nil || v.CancelledAt != nil {
		t.Errorf("payment status %s payments %d paid %v cancelled %v", v.PaymentStatus, len(v.Payments), v.PaidAt, v.CancelledAt)
	}
	if !v.Cancellation.Allowed || v.Cancellation.Reason != "" {
		t.Errorf("cancellation = %+v, want allowed", v.Cancellation)
	}
	if len(v.Bookings) != 2 {
		t.Fatalf("bookings = %d, want 2", len(v.Bookings))
	}
	wantPs := []BookingPassengerView{
		{Position: 1, FullName: "Passenger A", IDType: enums.IDDocNationalID, IDLast4: "4521"},
		{Position: 2, FullName: "Passenger B", IDType: enums.IDDocNationalID, IDLast4: "4521"},
	}
	for i, want := range []struct {
		trip  *models.Trip
		seats []string
	}{{out, []string{"1A/1", "1B/2"}}, {ret, []string{"2A/1", "2B/2"}}} {
		b := v.Bookings[i]
		if b.Trip.PublicID != want.trip.PublicID {
			t.Errorf("booking %d trip = %s, want %s", i, b.Trip.PublicID, want.trip.PublicID)
		}
		if b.Total.StringFixed(2) != "1300.00" || b.Trip.Price.StringFixed(2) != "650.00" {
			t.Errorf("booking %d total %s price %s, want 1300.00 / 650.00", i, b.Total.StringFixed(2), b.Trip.Price.StringFixed(2))
		}
		if !slices.Equal(b.Passengers, wantPs) {
			t.Errorf("booking %d passengers = %+v", i, b.Passengers)
		}
		if got := orderSeats(b); !slices.Equal(got, want.seats) {
			t.Errorf("booking %d seats = %v, want %v", i, got, want.seats)
		}
		if !bookingReferencePattern.MatchString(b.Reference) || b.PublicID == "" {
			t.Errorf("booking %d reference %q id %q", i, b.Reference, b.PublicID)
		}
		if b.Status != enums.BookingStatusPendingPayment || b.Refund != nil {
			t.Errorf("booking %d status %s refund %v", i, b.Status, b.Refund)
		}
		if wantDL := want.trip.DepartureAt.Add(-repository.CancellationRequestCutoff); !b.RequestDeadline.Equal(wantDL) {
			t.Errorf("booking %d request deadline %s, want %s", i, b.RequestDeadline, wantDL)
		}
	}
	if v.Bookings[0].Reference == v.Bookings[1].Reference {
		t.Errorf("references are equal: %s", v.Bookings[0].Reference)
	}

	requireHoldStatus(t, e, hold, enums.HoldStatusConverted)
	o := e.orderRow(t, v.PublicID)
	if o.Status != enums.OrderStatusPendingPayment || o.UserID != u.ID || o.HoldID != e.holdRow(t, hold.PublicID).ID ||
		o.Total.StringFixed(2) != "2600.00" || !o.ExpiresAt.Equal(hold.ExpiresAt) {
		t.Errorf("order row = %+v", o)
	}
	rows := e.orderBookings(t, v.PublicID)
	if len(rows) != 2 {
		t.Fatalf("booking rows = %d, want 2", len(rows))
	}
	for _, b := range rows {
		if b.Status != enums.BookingStatusPendingPayment || !b.ExpiresAt.Equal(hold.ExpiresAt) || b.UserID != u.ID ||
			b.ContactPhone != "0812345678" || b.ContactEmail != "customer@example.com" || b.Total.StringFixed(2) != "1300.00" {
			t.Errorf("booking row = %+v", b)
		}
	}
	// Each booking has its own passengers and items, all on one trip with leg_index 0.
	var perBooking []struct {
		BookingID          uint
		Passengers, Trips  int
		MaxLeg             int
		ItemsWithOwnPerson int
	}
	if err := e.db.Raw(`SELECT b.id AS booking_id,
		(SELECT count(*) FROM booking_passengers p WHERE p.booking_id = b.id) AS passengers,
		(SELECT count(DISTINCT trip_id) FROM booking_items i WHERE i.booking_id = b.id) AS trips,
		(SELECT coalesce(max(leg_index), -1) FROM booking_items i WHERE i.booking_id = b.id) AS max_leg,
		(SELECT count(*) FROM booking_items i JOIN booking_passengers p ON p.id = i.passenger_id
		  WHERE i.booking_id = b.id AND p.booking_id = b.id) AS items_with_own_person
		FROM bookings b ORDER BY b.id`).Scan(&perBooking).Error; err != nil {
		t.Fatal(err)
	}
	for _, r := range perBooking {
		if r.Passengers != 2 || r.Trips != 1 || r.MaxLeg != 0 || r.ItemsWithOwnPerson != 2 {
			t.Errorf("booking %d: %+v", r.BookingID, r)
		}
	}
	for _, trip := range []*models.Trip{out, ret} {
		for seat, st := range e.seatStates(t, trip, e.clk.Now(), "1A", "1B", "2A", "2B") {
			want := enums.SeatStateAvailable
			if (trip == out && seat[0] == '1') || (trip == ret && seat[0] == '2') {
				want = enums.SeatStateHeld
			}
			if st != want {
				t.Errorf("trip %s seat %s = %s, want %s", trip.PublicID, seat, st, want)
			}
		}
	}
}

func TestCreateOrder_OneWayMakesOneBooking(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A", "1B"))

	in := orderInput(u, hold, "  ณัฐพงศ์   ศรีสุข ", "John O'Neil")
	in.Passengers[1].IDType = enums.IDDocPassport
	in.Passengers[1].IDNumber = "aa 1234567"
	v, created, err := e.ord.CreateOrder(t.Context(), in)
	if err != nil || !created {
		t.Fatalf("CreateOrder: created=%v err=%v", created, err)
	}
	if v.Total.StringFixed(2) != "1300.00" || len(v.Bookings) != 1 {
		t.Fatalf("total %s, bookings %d; want 1300.00 and 1", v.Total.StringFixed(2), len(v.Bookings))
	}
	b := v.Bookings[0]
	wantPs := []BookingPassengerView{
		{Position: 1, FullName: "ณัฐพงศ์ ศรีสุข", IDType: enums.IDDocNationalID, IDLast4: "4521"},
		{Position: 2, FullName: "John O'Neil", IDType: enums.IDDocPassport, IDLast4: "4567"},
	}
	if b.Trip.PublicID != trip.PublicID || b.Total.StringFixed(2) != "1300.00" || !slices.Equal(b.Passengers, wantPs) ||
		!slices.Equal(orderSeats(b), []string{"1A/1", "1B/2"}) || b.Seats[0].Price.StringFixed(2) != "650.00" {
		t.Errorf("booking = %+v", b)
	}
	var stored []string
	if err := e.db.Raw("SELECT id_number FROM booking_passengers ORDER BY position").Scan(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(stored, []string{sampleNationalID, "AA1234567"}) {
		t.Errorf("stored id numbers = %v, want normalized", stored)
	}
	if n := e.count(t, "orders"); n != 1 {
		t.Errorf("orders = %d, want 1", n)
	}
	requireHoldStatus(t, e, hold, enums.HoldStatusConverted)
}

// Seats are listed in bus order (10A after 2A), each with its own passenger.
func TestCreateOrder_SeatsInBusOrder(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "10A", "2A"))
	in := orderInput(u, hold)
	in.Passengers[0].Seats[0].SeatNo, in.Passengers[1].Seats[0].SeatNo = "10A", "2A"
	created, _, err := e.ord.CreateOrder(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	v, err := e.ord.GetOrder(t.Context(), u.ID, created.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	for name, view := range map[string]*OrderView{"create": created, "get": v} {
		if got := orderSeats(view.Bookings[0]); !slices.Equal(got, []string{"2A/2", "10A/1"}) {
			t.Errorf("%s: seats = %v, want [2A/2 10A/1]", name, got)
		}
	}
}

func TestCreateOrder_PriceSnapshot(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	created := e.mustOrder(t, u, e.mustHold(t, u, leg(trip, "1A", "1B")))

	mustExecUC(t, e.db, "UPDATE trips SET price = 999.00 WHERE id = ?", trip.ID)

	v, err := e.ord.GetOrder(t.Context(), u.ID, created.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	b := v.Bookings[0]
	if v.Total.StringFixed(2) != "1300.00" || b.Total.StringFixed(2) != "1300.00" ||
		b.Seats[1].Price.StringFixed(2) != "650.00" || b.Trip.Price.StringFixed(2) != "650.00" {
		t.Errorf("order %s booking %s seat %s trip price %s, want the 650.00 snapshot",
			v.Total.StringFixed(2), b.Total.StringFixed(2), b.Seats[1].Price.StringFixed(2), b.Trip.Price.StringFixed(2))
	}
}

func TestCreateOrder_DuplicateReturnsSame(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	hold := e.roundTripHold(t, u, out, ret)
	first := e.mustOrder(t, u, hold)

	again, created, err := e.ord.CreateOrder(t.Context(), orderInput(u, hold, "Someone Else"))
	if err != nil || created {
		t.Fatalf("second call: created=%v err=%v, want false, nil", created, err)
	}
	if again.PublicID != first.PublicID || !slices.Equal(orderRefs(again), orderRefs(first)) ||
		again.Bookings[0].Passengers[0].FullName != "Passenger A" {
		t.Errorf("second view = %s %v %+v, want the first order", again.PublicID, orderRefs(again), again.Bookings[0].Passengers[0])
	}
	if n := e.count(t, "orders"); n != 1 {
		t.Errorf("orders = %d, want 1", n)
	}
	if n := e.count(t, "bookings"); n != 2 {
		t.Errorf("bookings = %d, want 2", n)
	}
}

func TestCreateOrder_ParallelDuplicate(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	hold := e.roundTripHold(t, u, out, ret)

	const n = 5
	views := make([]*OrderView, n)
	created := make([]bool, n)
	errs := make([]error, n)
	startTogether(n, func(i int) {
		views[i], created[i], errs[i] = e.ord.CreateOrder(context.Background(), orderInput(u, hold))
	})

	creators := 0
	for i := range n {
		if errs[i] != nil {
			if isDeadlock(errs[i]) {
				t.Fatalf("call %d deadlocked: %v", i, errs[i])
			}
			t.Fatalf("call %d: %v", i, errs[i])
		}
		if created[i] {
			creators++
		}
		if views[i].PublicID != views[0].PublicID {
			t.Errorf("call %d got %s, want %s", i, views[i].PublicID, views[0].PublicID)
		}
	}
	if creators != 1 {
		t.Errorf("created=true %d times, want 1", creators)
	}
	if c := e.count(t, "orders"); c != 1 {
		t.Errorf("orders = %d, want 1", c)
	}
	if c := e.count(t, "bookings"); c != 2 {
		t.Errorf("bookings = %d, want 2", c)
	}
}

func TestCreateOrder_AtDeadlineExpired(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	hold := e.roundTripHold(t, u, out, ret)

	e.clk.Advance(hold.ExpiresAt.Sub(e.clk.Now())) // now == expires_at
	_, _, err := e.ord.CreateOrder(t.Context(), orderInput(u, hold))
	requireHoldExpired(t, err)
	requireNoOrder(t, e)
	requireHoldStatus(t, e, hold, enums.HoldStatusActive)
}

func TestCreateOrder_ReleasedOrReplacedHold(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A"))
	if err := e.uc.ReleaseHold(t.Context(), u.ID, hold.PublicID); err != nil {
		t.Fatal(err)
	}
	_, _, err := e.ord.CreateOrder(t.Context(), orderInput(u, hold))
	requireHoldExpired(t, err)

	old := e.mustHold(t, u, leg(trip, "2A"))
	e.mustHold(t, u, leg(trip, "3A"))
	_, _, err = e.ord.CreateOrder(t.Context(), orderInput(u, old))
	requireHoldExpired(t, err)
	requireNoOrder(t, e)
}

func TestCreateOrder_OtherUsersHold(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	hold := e.mustHold(t, a, leg(trip, "1A"))

	_, _, err := e.ord.CreateOrder(t.Context(), orderInput(b, hold))
	requireHoldNotFound(t, err)
	unknown := orderInput(a, hold)
	unknown.HoldPublicID = id.New()
	_, _, err = e.ord.CreateOrder(t.Context(), unknown)
	requireHoldNotFound(t, err)
	requireHoldStatus(t, e, hold, enums.HoldStatusActive)
	requireNoOrder(t, e)
}

func TestCreateOrder_SeatsMismatch(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	other := e.cat.Trip(t, e.cat.RouteBA, holdNow.AddDate(0, 0, 4))
	u := e.customer(t, "a@example.com")
	hold := e.roundTripHold(t, u, out, ret)

	cases := map[string]func(in *CreateBookingInput){
		"one passenger for two seats": func(in *CreateBookingInput) { in.Passengers = in.Passengers[:1] },
		"seat not in the hold":        func(in *CreateBookingInput) { in.Passengers[1].Seats[0].SeatNo = "5C" },
		"one seat given twice":        func(in *CreateBookingInput) { in.Passengers[1].Seats[1].SeatNo = "2A" },
		"no return seat": func(in *CreateBookingInput) {
			in.Passengers[1].Seats = in.Passengers[1].Seats[:1]
		},
		"another trip": func(in *CreateBookingInput) { in.Passengers[1].Seats[1].TripPublicID = other.PublicID },
	}
	for name, mutate := range cases {
		in := orderInput(u, hold)
		mutate(&in)
		_, _, err := e.ord.CreateOrder(t.Context(), in)
		if !errors.Is(err, apperror.Validation()) {
			t.Errorf("%s: err = %v, want VALIDATION_FAILED", name, err)
			continue
		}
		requireField(t, asAppError(t, err), "passengers", "SEATS_MISMATCH")
	}
	requireHoldStatus(t, e, hold, enums.HoldStatusActive)
	requireNoOrder(t, e)
	e.mustOrder(t, u, hold) // the hold is still usable (TECH-05)
}

func TestCreateOrder_TripCancelled(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	hold := e.roundTripHold(t, u, out, ret)
	mustExecUC(t, e.db, "UPDATE trips SET status = 'cancelled' WHERE id = ?", ret.ID)

	_, _, err := e.ord.CreateOrder(t.Context(), orderInput(u, hold))
	if !errors.Is(err, apperror.ErrTripNotBookable) || asAppError(t, err).Status != 409 {
		t.Fatalf("err = %v, want 409 TRIP_NOT_BOOKABLE", err)
	}
	requireHoldStatus(t, e, hold, enums.HoldStatusActive)
	requireNoOrder(t, e)
}

func TestCreateOrder_InsideCutoffAndClosedStillWork(t *testing.T) {
	e := newHoldEnv(t)
	soon := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(20*time.Minute))
	closed := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	holdA := e.mustHold(t, a, leg(soon, "1A"))
	holdB := e.mustHold(t, b, leg(closed, "1A"))
	// ATR-05: closing booking leaves existing holds unaffected.
	if err := repository.NewTripRepository(e.db).SetBookingOpen(t.Context(), closed.ID, false); err != nil {
		t.Fatalf("SetBookingOpen: %v", err)
	}
	e.clk.Advance(6 * time.Minute) // soon departs in 14 minutes
	for _, v := range []*OrderView{e.mustOrder(t, a, holdA), e.mustOrder(t, b, holdB)} {
		if v.Status != enums.OrderStatusPendingPayment {
			t.Errorf("status = %s, want pending_payment", v.Status)
		}
	}
}

func TestGetOrder_OwnerOnly(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	created := e.mustOrder(t, a, e.roundTripHold(t, a, out, ret))

	v, err := e.ord.GetOrder(t.Context(), a.ID, created.PublicID)
	if err != nil || v.PublicID != created.PublicID || !slices.Equal(orderRefs(v), orderRefs(created)) ||
		v.Status != enums.OrderStatusPendingPayment {
		t.Fatalf("owner: %+v, %v", v, err)
	}
	for name, call := range map[string]func() error{
		"other user": func() error { _, err := e.ord.GetOrder(t.Context(), b.ID, created.PublicID); return err },
		"unknown id": func() error { _, err := e.ord.GetOrder(t.Context(), a.ID, id.New()); return err },
	} {
		err := call()
		if !errors.Is(err, apperror.ErrOrderNotFound) || asAppError(t, err).Status != 404 {
			t.Errorf("%s: err = %v, want 404 ORDER_NOT_FOUND", name, err)
		}
	}

	e.clk.Advance(holdTTL) // now == expires_at
	v, err = e.ord.GetOrder(t.Context(), a.ID, created.PublicID)
	if err != nil || v.Status != enums.OrderStatusExpired || !v.ServerTime.Equal(e.clk.Now()) {
		t.Fatalf("past deadline: %+v, %v; want status expired", v, err)
	}
	for _, bk := range v.Bookings {
		if bk.Status != enums.BookingStatusExpired {
			t.Errorf("booking %s shown %s, want expired", bk.Reference, bk.Status)
		}
	}
	if v.PaymentStatus != enums.PaymentStatusExpired || v.Cancellation.Allowed ||
		v.Cancellation.Reason != enums.CancellationBlockNotCancellable {
		t.Errorf("past deadline: payment %s cancellation %+v", v.PaymentStatus, v.Cancellation)
	}
	if s := e.orderRow(t, created.PublicID).Status; s != enums.OrderStatusPendingPayment {
		t.Errorf("row status = %s, want pending_payment (no sweep ran)", s)
	}
}

func TestCurrentOrder_LiveOnly(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")

	if v, err := e.ord.CurrentOrder(t.Context(), u.ID); err != nil || v != nil {
		t.Fatalf("no order: %v, %v; want nil, nil", v, err)
	}
	created := e.mustOrder(t, u, e.roundTripHold(t, u, out, ret))

	e.clk.Advance(holdTTL - time.Second)
	v, err := e.ord.CurrentOrder(t.Context(), u.ID)
	if err != nil || v == nil || v.PublicID != created.PublicID || v.Status != enums.OrderStatusPendingPayment || len(v.Bookings) != 2 {
		t.Fatalf("live: %+v, %v", v, err)
	}

	e.clk.Advance(time.Second) // now == expires_at
	if v, err := e.ord.CurrentOrder(t.Context(), u.ID); err != nil || v != nil {
		t.Fatalf("past deadline: %v, %v; want nil, nil", v, err)
	}
}

func TestCancelOrder_CancelsEveryBooking(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u, other := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	hold := e.roundTripHold(t, u, out, ret)
	o := e.mustOrder(t, u, hold)
	e.clk.Advance(time.Minute)

	if _, err := e.ord.CancelOrder(t.Context(), other.ID, o.PublicID); !errors.Is(err, apperror.ErrOrderNotFound) {
		t.Fatalf("other user: err = %v, want ORDER_NOT_FOUND", err)
	}

	v, err := e.ord.CancelOrder(t.Context(), u.ID, o.PublicID)
	if err != nil {
		t.Fatalf("CancelOrder: %v", err)
	}
	if v.Status != enums.OrderStatusCancelled || v.CancellationReason == nil || *v.CancellationReason != enums.CancellationReasonCustomer ||
		v.CancelledAt == nil || !v.CancelledAt.Equal(e.clk.Now()) {
		t.Errorf("view status %s reason %v at %v", v.Status, v.CancellationReason, v.CancelledAt)
	}
	if v.Cancellation.Allowed || v.Cancellation.Reason != enums.CancellationBlockNotCancellable {
		t.Errorf("cancellation after cancel = %+v", v.Cancellation)
	}
	row := e.orderRow(t, o.PublicID)
	if row.Status != enums.OrderStatusCancelled || row.CancellationReason == nil || *row.CancellationReason != enums.CancellationReasonCustomer {
		t.Errorf("order row = %+v", row)
	}
	for _, b := range e.orderBookings(t, o.PublicID) {
		if b.Status != enums.BookingStatusCancelled || b.CancellationReason == nil ||
			*b.CancellationReason != enums.CancellationReasonCustomer || b.CancelledAt == nil || !b.CancelledAt.Equal(e.clk.Now()) {
			t.Errorf("booking %s = %s %v %v, want cancelled customer", b.Reference, b.Status, b.CancellationReason, b.CancelledAt)
		}
	}
	for trip, seats := range map[*models.Trip][]string{out: {"1A", "1B"}, ret: {"2A", "2B"}} {
		for seat, st := range e.seatStates(t, trip, e.clk.Now(), seats...) {
			if st != enums.SeatStateAvailable {
				t.Errorf("seat %s = %s, want available", seat, st)
			}
		}
	}
	requireHoldStatus(t, e, hold, enums.HoldStatusConverted)

	e.clk.Advance(time.Minute)
	again, err := e.ord.CancelOrder(t.Context(), u.ID, o.PublicID)
	if err != nil || again.PublicID != o.PublicID || again.Status != enums.OrderStatusCancelled ||
		again.CancelledAt == nil || !again.CancelledAt.Equal(*v.CancelledAt) {
		t.Fatalf("repeat: %+v, %v; want the cancelled view with the first cancel's time", again, err)
	}
}

func TestCancelOrder_ReplacedNotCancellable(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	o := e.mustOrder(t, u, e.roundTripHold(t, u, out, ret))
	if _, err := e.holdWith(t.Context(), u, o.PublicID, leg(out, "3A")); err != nil {
		t.Fatal(err)
	}

	_, err := e.ord.CancelOrder(t.Context(), u.ID, o.PublicID)
	f := requireField(t, asAppError(t, err), "order", "CANCELLATION_BLOCKED")
	if !errors.Is(err, apperror.ErrCancellationNotAllowed) || f.Params["reason"] != string(enums.CancellationBlockNotCancellable) {
		t.Fatalf("err = %v %+v, want CANCELLATION_NOT_ALLOWED not_cancellable", err, f)
	}
	if r := e.orderRow(t, o.PublicID); r.CancellationReason == nil || *r.CancellationReason != enums.CancellationReasonReplaced {
		t.Errorf("order reason = %v, want replaced", r.CancellationReason)
	}
}

// A success callback that lands after the customer cancelled the unpaid order
// ends refund_required and changes nothing else. A cancel is refused while an
// attempt is pending, so the attempt is inserted after the cancel, as one
// that slipped past would be.
func TestCancelOrder_LateSuccessCallback(t *testing.T) {
	e := newPayEnv(t)
	if _, err := e.ord.CancelOrder(t.Context(), e.user.ID, e.order.PublicID); err != nil {
		t.Fatalf("CancelOrder: %v", err)
	}
	e.insertPayment(t, e.order, enums.PaymentStatusPending)
	p := e.paymentRows(t)[0]
	e.clk.Advance(time.Minute)

	e.callback(t, e.pay, PaymentCallback{PaymentID: p.PublicID, Outcome: enums.PaymentOutcomeSuccess}, "refund_required")
	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusRefundRequired || pr.ResolvedAt == nil {
		t.Errorf("payment status %s resolved_at %v, want refund_required", pr.Status, pr.ResolvedAt)
	}
	if r := e.orderRow(t, e.order.PublicID); r.Status != enums.OrderStatusCancelled || r.PaidAt != nil {
		t.Errorf("order = %s paid_at %v, want cancelled and unpaid", r.Status, r.PaidAt)
	}
	for _, b := range e.orderBookings(t, e.order.PublicID) {
		if b.Status != enums.BookingStatusCancelled || b.CancellationReason == nil ||
			*b.CancellationReason != enums.CancellationReasonCustomer || b.ConfirmedAt != nil {
			t.Errorf("booking %s = %s %v confirmed_at %v, want cancelled by customer", b.Reference, b.Status, b.CancellationReason, b.ConfirmedAt)
		}
		if n := len(e.ticketsOf(t, b.PublicID)); n != 0 {
			t.Errorf("booking %s tickets = %d, want 0", b.Reference, n)
		}
	}
	for trip, seats := range e.heldSeats() {
		for seat, st := range e.seatStates(t, trip, e.clk.Now(), seats...) {
			if st != enums.SeatStateAvailable {
				t.Errorf("seat %s = %s, want available", seat, st)
			}
		}
	}
}

func TestCancelOrder_RefusedWhilePaymentPending(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	hold := e.roundTripHold(t, u, out, ret)
	o := e.mustOrder(t, u, hold)
	e.insertPayment(t, o, enums.PaymentStatusPending)

	_, err := e.ord.CancelOrder(t.Context(), u.ID, o.PublicID)
	if !errors.Is(err, apperror.ErrCancellationNotAllowed) || asAppError(t, err).Status != 409 {
		t.Fatalf("err = %v, want 409 CANCELLATION_NOT_ALLOWED", err)
	}
	f := requireField(t, asAppError(t, err), "order", "CANCELLATION_BLOCKED")
	if f.Params["reason"] != string(enums.CancellationBlockPaymentInProgress) {
		t.Errorf("reason = %v, want payment_in_progress", f.Params["reason"])
	}
	requireOrderPending(t, e, o, hold, map[*models.Trip][]string{out: {"1A", "1B"}, ret: {"2A", "2B"}})

	v, err := e.ord.GetOrder(t.Context(), u.ID, o.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if v.Cancellation.Allowed || v.Cancellation.Reason != enums.CancellationBlockPaymentInProgress ||
		len(v.Payments) != 1 || v.Payments[0].Status != enums.PaymentStatusPending || v.Payments[0].Amount.StringFixed(2) != "2600.00" {
		t.Errorf("view cancellation %+v payments %+v", v.Cancellation, v.Payments)
	}
}

func TestCancelOrder_PaidRequiresRequest(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	o := e.mustOrder(t, u, e.roundTripHold(t, u, out, ret))
	mustExecUC(t, e.db, "UPDATE orders SET status = 'paid', paid_at = now() WHERE public_id = ?", o.PublicID)
	mustExecUC(t, e.db, "UPDATE bookings SET status = 'confirmed', confirmed_at = now() WHERE order_id = (SELECT id FROM orders WHERE public_id = ?)", o.PublicID)

	_, err := e.ord.CancelOrder(t.Context(), u.ID, o.PublicID)
	if !errors.Is(err, apperror.ErrCancellationRequiresRequest) {
		t.Fatalf("err = %v, want CANCELLATION_REQUIRES_REQUEST", err)
	}
	if s := e.orderRow(t, o.PublicID).Status; s != enums.OrderStatusPaid {
		t.Errorf("order status = %s, want paid", s)
	}
}

func TestCancelOrder_ExpiredNotCancellable(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	o := e.mustOrder(t, u, e.mustHold(t, u, leg(trip, "1A")))
	e.clk.Advance(holdTTL)

	_, err := e.ord.CancelOrder(t.Context(), u.ID, o.PublicID)
	f := requireField(t, asAppError(t, err), "order", "CANCELLATION_BLOCKED")
	if !errors.Is(err, apperror.ErrCancellationNotAllowed) || f.Params["reason"] != string(enums.CancellationBlockNotCancellable) {
		t.Fatalf("err = %v %+v, want CANCELLATION_NOT_ALLOWED not_cancellable", err, f)
	}
}

func TestExpireDueOrders_ExpiresEveryBooking(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	holdA := e.roundTripHold(t, a, out, ret)
	orderA := e.mustOrder(t, a, holdA)
	e.clk.Advance(holdTTL / 2)
	orderB := e.mustOrder(t, b, e.mustHold(t, b, leg(out, "3A"))) // expires later than A's

	conn := listenSeatChanges(t)
	drainNotifications(t, conn)

	e.clk.Advance(orderA.ExpiresAt.Sub(e.clk.Now())) // now == A's expires_at
	n, err := e.ord.ExpireDueOrders(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("ExpireDueOrders = %d, %v, want 1, nil", n, err)
	}
	if s := e.orderRow(t, orderA.PublicID).Status; s != enums.OrderStatusExpired {
		t.Errorf("A order = %s, want expired", s)
	}
	for _, bk := range e.orderBookings(t, orderA.PublicID) {
		if bk.Status != enums.BookingStatusExpired || bk.CancellationReason != nil {
			t.Errorf("A booking %s = %s (%v), want expired with no reason", bk.Reference, bk.Status, bk.CancellationReason)
		}
	}
	if s := e.orderRow(t, orderB.PublicID).Status; s != enums.OrderStatusPendingPayment {
		t.Errorf("B order = %s, want pending_payment", s)
	}
	for seat, st := range e.seatStates(t, out, e.clk.Now(), "1A", "1B", "3A") {
		want := enums.SeatStateAvailable
		if seat == "3A" {
			want = enums.SeatStateHeld
		}
		if st != want {
			t.Errorf("out seat %s = %s, want %s", seat, st, want)
		}
	}
	for seat, st := range e.seatStates(t, ret, e.clk.Now(), "2A", "2B") {
		if st != enums.SeatStateAvailable {
			t.Errorf("ret seat %s = %s, want available", seat, st)
		}
	}
	got := map[string]int{}
	for _, c := range drainNotifications(t, conn) {
		got[c.SeatNo]++
	}
	if len(got) != 4 || got["1A"] != 1 || got["1B"] != 1 || got["2A"] != 1 || got["2B"] != 1 {
		t.Errorf("notifications = %v, want one each for 1A, 1B, 2A and 2B", got)
	}
	requireHoldStatus(t, e, holdA, enums.HoldStatusConverted)

	if n, err := e.ord.ExpireDueOrders(t.Context()); err != nil || n != 0 {
		t.Errorf("second run = %d, %v, want 0, nil", n, err)
	}
}

// afterListDueOrders runs hook once, right after the first ListDue, which is
// where a new hold can slip in before the sweeper takes its locks.
type afterListDueOrders struct {
	repository.OrderRepository
	hook func()
}

func (r *afterListDueOrders) ListDue(ctx context.Context, now time.Time, limit int) ([]models.Order, error) {
	out, err := r.OrderRepository.ListDue(ctx, now, limit)
	if r.hook != nil {
		h := r.hook
		r.hook = nil
		h()
	}
	return out, err
}

func TestExpireDueOrders_SkipsReplaced(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	o := e.mustOrder(t, u, e.roundTripHold(t, u, out, ret))
	e.clk.Advance(holdTTL) // the order is due

	var newHold *HoldView
	orders := &afterListDueOrders{OrderRepository: repository.NewOrderRepository(e.db)}
	orders.hook = func() {
		var err error
		newHold, err = e.holdWith(t.Context(), u, o.PublicID, leg(out, "1A"))
		if err != nil {
			t.Errorf("new hold: %v", err)
		}
	}
	sweeper := NewOrderUsecase(BookingDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
		Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
		Orders: orders, Bookings: repository.NewBookingRepository(e.db), Clock: e.clk.Now,
	})

	n, err := sweeper.ExpireDueOrders(t.Context())
	if err != nil || n != 0 {
		t.Fatalf("ExpireDueOrders = %d, %v, want 0, nil (replaced order skipped)", n, err)
	}
	if newHold == nil {
		t.Fatal("new hold was not created")
	}
	if s := e.orderRow(t, o.PublicID).Status; s != enums.OrderStatusExpired {
		t.Errorf("order = %s, want expired (by the new hold)", s)
	}
	nh := e.holdRow(t, newHold.PublicID)
	if got := e.seatsOf(t, out, nh.ID); !slices.Equal(got, []string{"1A"}) {
		t.Errorf("new hold seats = %v, want [1A]", got)
	}
	if nh.Status != enums.HoldStatusActive {
		t.Errorf("new hold status = %s, want active", nh.Status)
	}
}

func TestCreateHold_PendingOrderNeedsConsent(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	hold := e.roundTripHold(t, u, out, ret)
	o := e.mustOrder(t, u, hold)
	seats := map[*models.Trip][]string{out: {"1A", "1B"}, ret: {"2A", "2B"}}

	_, err := e.hold(t.Context(), u, leg(out, "3A"))
	requireOrderBlocked(t, err, apperror.ErrPendingBookingExists, o)
	requireOrderPending(t, e, o, hold, seats)

	// A booking's public ID is not the order's: still no consent.
	_, err = e.holdWith(t.Context(), u, o.Bookings[0].PublicID, leg(out, "3A"))
	requireOrderBlocked(t, err, apperror.ErrPendingBookingExists, o)
	requireOrderPending(t, e, o, hold, seats)

	if got := e.seatHolder(t, out, "3A"); got != 0 {
		t.Errorf("3A hold_id = %d, want none", got)
	}
	if v, err := e.uc.CurrentHold(t.Context(), u.ID); err != nil || v != nil {
		t.Errorf("current hold = %+v, %v; want none", v, err)
	}
}

func TestCreateHold_ReplacesPendingRoundTripOrder(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	hold := e.roundTripHold(t, u, out, ret)
	o := e.mustOrder(t, u, hold)
	e.clk.Advance(time.Minute)
	conn := listenSeatChanges(t)
	drainNotifications(t, conn)

	nh, err := e.holdWith(t.Context(), u, o.PublicID, leg(out, "1A"))
	if err != nil {
		t.Fatalf("CreateHold with consent: %v", err)
	}
	changes := drainNotifications(t, conn)

	row := e.orderRow(t, o.PublicID)
	if row.Status != enums.OrderStatusCancelled || row.CancellationReason == nil || *row.CancellationReason != enums.CancellationReasonReplaced ||
		row.CancelledAt == nil || !row.CancelledAt.Equal(e.clk.Now()) {
		t.Errorf("order row = %+v, want cancelled replaced now", row)
	}
	for _, b := range e.orderBookings(t, o.PublicID) {
		if b.Status != enums.BookingStatusCancelled || b.CancellationReason == nil || *b.CancellationReason != enums.CancellationReasonReplaced ||
			b.CancelledAt == nil || !b.CancelledAt.Equal(e.clk.Now()) {
			t.Errorf("booking %s = %s %v %v, want cancelled replaced now", b.Reference, b.Status, b.CancellationReason, b.CancelledAt)
		}
	}
	old := e.holdRow(t, hold.PublicID)
	if old.Status != enums.HoldStatusConverted {
		t.Errorf("old hold status = %s, want converted", old.Status)
	}
	for _, trip := range []*models.Trip{out, ret} {
		if got := e.seatsOf(t, trip, old.ID); len(got) != 0 {
			t.Errorf("old hold still owns %v", got)
		}
	}
	if got := e.seatsOf(t, out, e.holdRow(t, nh.PublicID).ID); !slices.Equal(got, []string{"1A"}) {
		t.Errorf("new hold seats = %v, want [1A]", got)
	}
	for seat, st := range e.seatStates(t, out, e.clk.Now(), "1B") {
		if st != enums.SeatStateAvailable {
			t.Errorf("out %s = %s, want available", seat, st)
		}
	}
	for seat, st := range e.seatStates(t, ret, e.clk.Now(), "2A", "2B") {
		if st != enums.SeatStateAvailable {
			t.Errorf("ret %s = %s, want available", seat, st)
		}
	}
	// 1A moves from the old hold to the new one in one update.
	got := map[string][]string{}
	for _, c := range changes {
		got[c.SeatNo] = append(got[c.SeatNo], c.Status)
	}
	want := map[string]string{"1A": "held", "1B": "available", "2A": "available", "2B": "available"}
	if len(changes) != len(want) {
		t.Errorf("notifications = %+v, want one each for %v", changes, want)
	}
	for seat, status := range want {
		if !slices.Equal(got[seat], []string{status}) {
			t.Errorf("notifications for %s = %v, want exactly one %s", seat, got[seat], status)
		}
	}

	// The order is gone, so a stale replaceOrderId no longer matters.
	if _, err := e.holdWith(t.Context(), u, o.PublicID, leg(out, "3A")); err != nil {
		t.Errorf("CreateHold with a stale replaceOrderId and no pending order: %v", err)
	}
}

func TestCreateHold_ReplaceFailsKeepsOrder(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	a, other := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	hold := e.roundTripHold(t, a, out, ret)
	o := e.mustOrder(t, a, hold)
	e.mustHold(t, other, leg(out, "3A"))

	_, err := e.holdWith(t.Context(), a, o.PublicID, leg(out, "1A", "3A"))
	f := requireField(t, requireSeatsUnavailable(t, err), "legs[0].seatNos", "SEAT_UNAVAILABLE")
	if !slices.Equal(paramSeats(t, f), []string{"3A"}) {
		t.Errorf("unavailable = %v, want [3A] (1A is the caller's own)", paramSeats(t, f))
	}
	requireOrderPending(t, e, o, hold, map[*models.Trip][]string{out: {"1A", "1B"}, ret: {"2A", "2B"}})
}

func TestCreateHold_RefusedWhileOrderPaymentPending(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	hold := e.roundTripHold(t, u, out, ret)
	o := e.mustOrder(t, u, hold)
	e.insertPayment(t, o, enums.PaymentStatusPending)

	_, err := e.holdWith(t.Context(), u, o.PublicID, leg(out, "3A"))
	requireOrderBlocked(t, err, apperror.ErrPaymentInProgress, o)
	requireOrderPending(t, e, o, hold, map[*models.Trip][]string{out: {"1A", "1B"}, ret: {"2A", "2B"}})
	if st := e.seatStates(t, out, e.clk.Now(), "3A"); st["3A"] != enums.SeatStateAvailable {
		t.Errorf("3A = %s, want available", st["3A"])
	}
}

func TestCreateHold_ReplacesOrderAfterFailedPayment(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	o := e.mustOrder(t, u, e.roundTripHold(t, u, out, ret))
	e.insertPayment(t, o, enums.PaymentStatusFailed)

	if _, err := e.holdWith(t.Context(), u, o.PublicID, leg(out, "3A")); err != nil {
		t.Fatalf("CreateHold after a failed payment: %v", err)
	}
	if s := e.orderRow(t, o.PublicID).Status; s != enums.OrderStatusCancelled {
		t.Errorf("order status = %s, want cancelled", s)
	}
}

// Past its deadline the order is replaced without consent, even with a
// pending payment attempt, and is expired rather than cancelled.
func TestCreateHold_ExpiredOrderReplacedWithoutConsent(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	u := e.customer(t, "a@example.com")
	hold := e.roundTripHold(t, u, out, ret)
	o := e.mustOrder(t, u, hold)
	e.insertPayment(t, o, enums.PaymentStatusPending)

	e.clk.Advance(o.ExpiresAt.Sub(e.clk.Now())) // now == expires_at, no sweep
	nh, err := e.hold(t.Context(), u, leg(out, "1A"))
	if err != nil {
		t.Fatalf("CreateHold past the order's deadline: %v", err)
	}
	row := e.orderRow(t, o.PublicID)
	if row.Status != enums.OrderStatusExpired || row.CancellationReason != nil || row.CancelledAt != nil {
		t.Errorf("order row = %+v, want expired with no reason", row)
	}
	for _, b := range e.orderBookings(t, o.PublicID) {
		if b.Status != enums.BookingStatusExpired || b.CancellationReason != nil || b.CancelledAt != nil {
			t.Errorf("booking %s = %s %v %v, want expired with no reason", b.Reference, b.Status, b.CancellationReason, b.CancelledAt)
		}
	}
	old := e.holdRow(t, hold.PublicID)
	for _, trip := range []*models.Trip{out, ret} {
		if got := e.seatsOf(t, trip, old.ID); len(got) != 0 {
			t.Errorf("old hold still owns %v", got)
		}
	}
	if got := e.seatsOf(t, out, e.holdRow(t, nh.PublicID).ID); !slices.Equal(got, []string{"1A"}) {
		t.Errorf("new hold seats = %v, want [1A]", got)
	}
}

// CreateOrder on hold H races a new hold for the same user. The new hold
// retries with consent when it meets the order. Every round must end with no
// deadlock and one consistent state.
func TestCreateHold_ConcurrentWithCreateOrder(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	var seats []string
	for row := 1; row <= 15; row++ {
		for _, col := range "ABCD" {
			seats = append(seats, fmt.Sprintf("%d%c", row, col))
		}
	}

	const rounds = 20
	orderedFirst := 0
	for r := range rounds {
		u := e.customer(t, fmt.Sprintf("r%d@example.com", r))
		// The new hold picks H's outbound seat again plus one more.
		mine, extra := seats[2*r], seats[2*r+1]
		hold := e.mustHold(t, u, leg(out, mine), leg(ret, mine))

		var orderErr, holdErr error
		var newHold *HoldView
		startTogether(2, func(i int) {
			ctx := context.Background()
			if i == 0 {
				_, _, orderErr = e.ord.CreateOrder(ctx, orderInput(u, hold))
				return
			}
			newHold, holdErr = e.hold(ctx, u, leg(out, mine, extra))
			if errors.Is(holdErr, apperror.ErrPendingBookingExists) {
				var ae *apperror.AppError
				replace := ""
				if errors.As(holdErr, &ae) && len(ae.Fields) > 0 {
					replace, _ = ae.Fields[0].Params["orderId"].(string)
				}
				newHold, holdErr = e.holdWith(ctx, u, replace, leg(out, mine, extra))
			}
		})
		if holdErr != nil {
			t.Fatalf("round %d: CreateHold: %v (it retries with consent and must succeed)", r, holdErr)
		}
		for name, err := range map[string]error{"CreateOrder": orderErr, "CreateHold": holdErr} {
			if isDeadlock(err) {
				t.Fatalf("round %d: %s deadlocked: %v", r, name, err)
			}
		}
		if orderErr != nil && !errors.Is(orderErr, apperror.ErrHoldExpired) {
			t.Fatalf("round %d: CreateOrder: %v", r, orderErr)
		}

		var orders []models.Order
		if err := e.db.Where("user_id = ?", u.ID).Find(&orders).Error; err != nil {
			t.Fatal(err)
		}
		var bookings []models.Booking
		if err := e.db.Where("user_id = ?", u.ID).Find(&bookings).Error; err != nil {
			t.Fatal(err)
		}
		if len(orders) > 1 || len(bookings) != 2*len(orders) {
			t.Fatalf("round %d: %d orders, %d bookings; want at most 1 order with 2 bookings", r, len(orders), len(bookings))
		}
		if len(orders) == 1 {
			orderedFirst++
		}
		oldRow := e.holdRow(t, hold.PublicID)
		// The new hold won: it owns both seats, the order (if any) is cancelled.
		wantOld := enums.HoldStatusReleased
		if len(orders) == 1 {
			wantOld = enums.HoldStatusConverted
			if orders[0].Status != enums.OrderStatusCancelled {
				t.Errorf("round %d: order status = %s, want cancelled", r, orders[0].Status)
			}
			for _, b := range bookings {
				if b.Status != enums.BookingStatusCancelled {
					t.Errorf("round %d: booking status = %s, want cancelled", r, b.Status)
				}
			}
		}
		if oldRow.Status != wantOld {
			t.Errorf("round %d: old hold status = %s, want %s", r, oldRow.Status, wantOld)
		}
		if got := e.seatsOf(t, out, e.holdRow(t, newHold.PublicID).ID); len(got) != 2 {
			t.Errorf("round %d: new hold seats = %v, want 2", r, got)
		}
		for _, trip := range []*models.Trip{out, ret} {
			if got := e.seatsOf(t, trip, oldRow.ID); len(got) != 0 {
				t.Errorf("round %d: old hold still owns %v", r, got)
			}
		}
	}
	t.Logf("order committed first in %d of %d rounds", orderedFirst, rounds)
}

func outcomeOf(o enums.PaymentOutcome) *enums.PaymentOutcome { return &o }
