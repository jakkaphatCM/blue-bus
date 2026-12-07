//go:build integration

package usecase

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

var bookingReferencePattern = regexp.MustCompile(`^[A-HJ-KM-NP-Z2-9]{6}$`)

func (e *holdEnv) bookingCount(t *testing.T) int64 {
	t.Helper()
	var n int64
	if err := e.db.Raw("SELECT count(*) FROM bookings").Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func (e *holdEnv) bookingRow(t *testing.T, publicID string) models.Booking {
	t.Helper()
	var b models.Booking
	if err := e.db.Where("public_id = ?", publicID).First(&b).Error; err != nil {
		t.Fatalf("read booking %s: %v", publicID, err)
	}
	return b
}

// seatStates returns the SeatMap state of the named seats of trip at now.
func (e *holdEnv) seatStates(t *testing.T, trip *models.Trip, now time.Time, seatNos ...string) map[string]enums.SeatState {
	t.Helper()
	rows, err := repository.NewTripSeatRepository(e.db).SeatMap(t.Context(), trip.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]enums.SeatState{}
	for _, r := range rows {
		if slices.Contains(seatNos, r.SeatNo) {
			out[r.SeatNo] = r.State
		}
	}
	return out
}

// legSeats renders a leg's seats as "seatNo/position" in view order.
func legSeats(l BookingLegView) []string {
	out := make([]string, len(l.Seats))
	for i, s := range l.Seats {
		out[i] = s.SeatNo + "/" + string(rune('0'+s.PassengerPosition))
	}
	return out
}

func requireHoldStatus(t *testing.T, e *holdEnv, hold *HoldView, want enums.HoldStatus) {
	t.Helper()
	if s := e.holdRow(t, hold.PublicID).Status; s != want {
		t.Errorf("hold status = %s, want %s", s, want)
	}
}

func TestCreateBooking_Success(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A", "1B"))
	e.clk.Advance(time.Minute)

	in := bookingInput(u, hold, "  ณัฐพงศ์   ศรีสุข ", "John O'Neil")
	in.Passengers[1].IDType = enums.IDDocPassport
	in.Passengers[1].IDNumber = "aa 1234567"
	v, created, err := e.bk.CreateBooking(t.Context(), in)
	if err != nil || !created {
		t.Fatalf("CreateBooking: created=%v err=%v", created, err)
	}

	if v.Status != enums.BookingStatusPendingPayment || !v.ExpiresAt.Equal(hold.ExpiresAt) || !v.ServerTime.Equal(e.clk.Now()) {
		t.Errorf("view status %s expires %s server %s", v.Status, v.ExpiresAt, v.ServerTime)
	}
	if !bookingReferencePattern.MatchString(v.Reference) || v.PublicID == "" {
		t.Errorf("reference %q / id %q", v.Reference, v.PublicID)
	}
	if v.Phone != "0812345678" || v.Email != "customer@example.com" {
		t.Errorf("contact = %s %s", v.Phone, v.Email)
	}
	if v.Total.StringFixed(2) != "1300.00" {
		t.Errorf("total = %s, want 1300.00", v.Total.StringFixed(2))
	}
	wantPs := []BookingPassengerView{
		{Position: 1, FullName: "ณัฐพงศ์ ศรีสุข", IDType: enums.IDDocNationalID, IDLast4: "4521"},
		{Position: 2, FullName: "John O'Neil", IDType: enums.IDDocPassport, IDLast4: "4567"},
	}
	if !slices.Equal(v.Passengers, wantPs) {
		t.Errorf("passengers = %+v", v.Passengers)
	}
	if len(v.Legs) != 1 {
		t.Fatalf("legs = %d, want 1", len(v.Legs))
	}
	l := v.Legs[0]
	if l.Trip.PublicID != trip.PublicID || !slices.Equal(legSeats(l), []string{"1A/1", "1B/2"}) ||
		l.Subtotal.StringFixed(2) != "1300.00" || l.Seats[0].Price.StringFixed(2) != "650.00" {
		t.Errorf("leg = %+v", l)
	}

	requireHoldStatus(t, e, hold, enums.HoldStatusConverted)
	row := e.bookingRow(t, v.PublicID)
	if row.Status != enums.BookingStatusPendingPayment || row.UserID != u.ID || row.HoldID != e.holdRow(t, hold.PublicID).ID ||
		row.Total.StringFixed(2) != "1300.00" || row.Reference != v.Reference {
		t.Errorf("booking row = %+v", row)
	}
	var stored []string
	if err := e.db.Raw("SELECT id_number FROM booking_passengers ORDER BY position").Scan(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(stored, []string{sampleNationalID, "AA1234567"}) {
		t.Errorf("stored id numbers = %v, want normalized", stored)
	}
	states := e.seatStates(t, trip, e.clk.Now(), "1A", "1B")
	if len(states) != 2 {
		t.Fatalf("seat states = %v, want 1A and 1B", states)
	}
	for seat, st := range states {
		if st != enums.SeatStateHeld {
			t.Errorf("seat %s = %s, want held", seat, st)
		}
	}
}

func TestCreateBooking_RoundTrip(t *testing.T) {
	e := newHoldEnv(t)
	out := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	back := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(5*time.Hour))
	u := e.customer(t, "a@example.com")
	// The return leg is listed first in the request; legs come back by departure.
	hold := e.mustHold(t, u, leg(out, "2A", "2B"), leg(back, "7A", "7C"))

	in := bookingInput(u, hold)
	slices.Reverse(in.Passengers[0].Seats)
	v, _, err := e.bk.CreateBooking(t.Context(), in)
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	if len(v.Legs) != 2 || v.Legs[0].Trip.PublicID != out.PublicID || v.Legs[1].Trip.PublicID != back.PublicID {
		t.Fatalf("legs = %+v", v.Legs)
	}
	if !slices.Equal(legSeats(v.Legs[0]), []string{"2A/1", "2B/2"}) || !slices.Equal(legSeats(v.Legs[1]), []string{"7A/1", "7C/2"}) {
		t.Errorf("seats = %v %v", legSeats(v.Legs[0]), legSeats(v.Legs[1]))
	}
	if v.Total.StringFixed(2) != "2600.00" || v.Legs[1].Subtotal.StringFixed(2) != "1300.00" {
		t.Errorf("total %s, return subtotal %s", v.Total.StringFixed(2), v.Legs[1].Subtotal.StringFixed(2))
	}
	var legIdx []int
	if err := e.db.Raw("SELECT leg_index FROM booking_items WHERE trip_id = ? ORDER BY id", back.ID).Scan(&legIdx).Error; err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(legIdx, []int{1, 1}) {
		t.Errorf("return leg_index = %v, want [1 1]", legIdx)
	}
}

func TestCreateBooking_DuplicateReturnsSame(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A", "1B"))
	first := e.mustBook(t, u, hold)

	again, created, err := e.bk.CreateBooking(t.Context(), bookingInput(u, hold, "Someone Else"))
	if err != nil || created {
		t.Fatalf("second call: created=%v err=%v, want false, nil", created, err)
	}
	if again.PublicID != first.PublicID || again.Reference != first.Reference || again.Passengers[0].FullName != "Passenger A" {
		t.Errorf("second view = %s %s %+v, want the first booking", again.PublicID, again.Reference, again.Passengers[0])
	}
	if n := e.bookingCount(t); n != 1 {
		t.Errorf("bookings = %d, want 1", n)
	}
}

func TestCreateBooking_ParallelDuplicate(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A", "1B"))

	const n = 5
	views := make([]*BookingView, n)
	created := make([]bool, n)
	errs := make([]error, n)
	startTogether(n, func(i int) {
		views[i], created[i], errs[i] = e.bk.CreateBooking(context.Background(), bookingInput(u, hold))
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
	if c := e.bookingCount(t); c != 1 {
		t.Errorf("bookings = %d, want 1", c)
	}
}

func requireHoldExpired(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, apperror.ErrHoldExpired) || asAppError(t, err).Status != 409 {
		t.Fatalf("err = %v, want 409 HOLD_EXPIRED", err)
	}
}

func TestCreateBooking_AtDeadlineExpired(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A"))

	e.clk.Advance(hold.ExpiresAt.Sub(e.clk.Now())) // now == expires_at
	_, _, err := e.bk.CreateBooking(t.Context(), bookingInput(u, hold))
	requireHoldExpired(t, err)
	if n := e.bookingCount(t); n != 0 {
		t.Errorf("bookings = %d, want 0", n)
	}
	requireHoldStatus(t, e, hold, enums.HoldStatusActive)
}

func TestCreateBooking_ReleasedHold(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A"))
	if err := e.uc.ReleaseHold(t.Context(), u.ID, hold.PublicID); err != nil {
		t.Fatal(err)
	}
	_, _, err := e.bk.CreateBooking(t.Context(), bookingInput(u, hold))
	requireHoldExpired(t, err)

	// A hold replaced by a newer one is refused the same way.
	old := e.mustHold(t, u, leg(trip, "2A"))
	e.mustHold(t, u, leg(trip, "3A"))
	_, _, err = e.bk.CreateBooking(t.Context(), bookingInput(u, old))
	requireHoldExpired(t, err)
	if n := e.bookingCount(t); n != 0 {
		t.Errorf("bookings = %d, want 0", n)
	}
}

func TestCreateBooking_OtherUsersHold(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	hold := e.mustHold(t, a, leg(trip, "1A"))

	_, _, err := e.bk.CreateBooking(t.Context(), bookingInput(b, hold))
	requireHoldNotFound(t, err)
	unknown := bookingInput(a, hold)
	unknown.HoldPublicID = id.New()
	_, _, err = e.bk.CreateBooking(t.Context(), unknown)
	requireHoldNotFound(t, err)
	requireHoldStatus(t, e, hold, enums.HoldStatusActive)
}

func TestCreateBooking_SeatsMismatch(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	other := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(5*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A", "1B"))

	cases := map[string]func(in *CreateBookingInput){
		"one passenger for two seats": func(in *CreateBookingInput) { in.Passengers = in.Passengers[:1] },
		"seat not in the hold":        func(in *CreateBookingInput) { in.Passengers[1].Seats[0].SeatNo = "5C" },
		"one seat given twice":        func(in *CreateBookingInput) { in.Passengers[1].Seats[0].SeatNo = "1A" },
		"two seats for one passenger": func(in *CreateBookingInput) {
			in.Passengers[0].Seats = append(in.Passengers[0].Seats, in.Passengers[1].Seats...)
			in.Passengers = in.Passengers[:1]
		},
		"another trip": func(in *CreateBookingInput) { in.Passengers[1].Seats[0].TripPublicID = other.PublicID },
	}
	for name, mutate := range cases {
		in := bookingInput(u, hold)
		mutate(&in)
		_, _, err := e.bk.CreateBooking(t.Context(), in)
		if !errors.Is(err, apperror.Validation()) {
			t.Errorf("%s: err = %v, want VALIDATION_FAILED", name, err)
			continue
		}
		requireField(t, asAppError(t, err), "passengers", "SEATS_MISMATCH")
	}
	requireHoldStatus(t, e, hold, enums.HoldStatusActive)
	if n := e.bookingCount(t); n != 0 {
		t.Errorf("bookings = %d, want 0", n)
	}
	e.mustBook(t, u, hold) // the hold is still usable (TECH-05)
}

func TestCreateBooking_InsideCutoffStillWorks(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(20*time.Minute))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A"))

	e.clk.Advance(6 * time.Minute) // departure is now 14 minutes away
	v := e.mustBook(t, u, hold)
	if v.Status != enums.BookingStatusPendingPayment {
		t.Errorf("status = %s", v.Status)
	}
}

func TestCreateBooking_ClosedAfterHoldStillConfirms(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A"))
	// ATR-05: closing booking leaves existing holds unaffected.
	if err := repository.NewTripRepository(e.db).SetBookingOpen(t.Context(), trip.ID, false); err != nil {
		t.Fatalf("SetBookingOpen: %v", err)
	}
	v := e.mustBook(t, u, hold)
	if v.Status != enums.BookingStatusPendingPayment {
		t.Errorf("status = %s, want pending_payment", v.Status)
	}
}

func TestCreateBooking_TripCancelled(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A"))
	mustExecUC(t, e.db, "UPDATE trips SET status = 'cancelled' WHERE id = ?", trip.ID)

	_, _, err := e.bk.CreateBooking(t.Context(), bookingInput(u, hold))
	if !errors.Is(err, apperror.ErrTripNotBookable) || asAppError(t, err).Status != 409 {
		t.Fatalf("err = %v, want 409 TRIP_NOT_BOOKABLE", err)
	}
	requireHoldStatus(t, e, hold, enums.HoldStatusActive)
	if n := e.bookingCount(t); n != 0 {
		t.Errorf("bookings = %d, want 0", n)
	}
}

func TestCreateBooking_PriceSnapshot(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A", "1B"))
	created := e.mustBook(t, u, hold)

	mustExecUC(t, e.db, "UPDATE trips SET price = 999.00 WHERE id = ?", trip.ID)

	var prices []string
	if err := e.db.Raw("SELECT price::text FROM booking_items ORDER BY id").Scan(&prices).Error; err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(prices, []string{"650.00", "650.00"}) {
		t.Errorf("item prices = %v", prices)
	}
	if got := e.bookingRow(t, created.PublicID).Total.StringFixed(2); got != "1300.00" {
		t.Errorf("stored total = %s", got)
	}
	v, err := e.bk.GetBooking(t.Context(), u.ID, created.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	l := v.Legs[0]
	if v.Total.StringFixed(2) != "1300.00" || l.Subtotal.StringFixed(2) != "1300.00" ||
		l.Seats[1].Price.StringFixed(2) != "650.00" || l.Trip.Price.StringFixed(2) != "650.00" {
		t.Errorf("view total %s subtotal %s seat %s trip price %s, want the 650.00 snapshot",
			v.Total.StringFixed(2), l.Subtotal.StringFixed(2), l.Seats[1].Price.StringFixed(2), l.Trip.Price.StringFixed(2))
	}
}

func TestGetBooking_OwnerOnly(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	created := e.mustBook(t, a, e.mustHold(t, a, leg(trip, "1A")))

	v, err := e.bk.GetBooking(t.Context(), a.ID, created.PublicID)
	if err != nil || v.PublicID != created.PublicID || v.Reference != created.Reference || v.Status != enums.BookingStatusPendingPayment {
		t.Fatalf("owner: %+v, %v", v, err)
	}
	for name, call := range map[string]func() error{
		"other user": func() error { _, err := e.bk.GetBooking(t.Context(), b.ID, created.PublicID); return err },
		"unknown id": func() error { _, err := e.bk.GetBooking(t.Context(), a.ID, id.New()); return err },
	} {
		err := call()
		if !errors.Is(err, apperror.ErrBookingNotFound) || asAppError(t, err).Status != 404 {
			t.Errorf("%s: err = %v, want 404 BOOKING_NOT_FOUND", name, err)
		}
	}

	e.clk.Advance(holdTTL) // now == expires_at
	v, err = e.bk.GetBooking(t.Context(), a.ID, created.PublicID)
	if err != nil || v.Status != enums.BookingStatusExpired || !v.ServerTime.Equal(e.clk.Now()) {
		t.Fatalf("past deadline: %+v, %v; want status expired", v, err)
	}
	if s := e.bookingRow(t, created.PublicID).Status; s != enums.BookingStatusPendingPayment {
		t.Errorf("row status = %s, want pending_payment (no sweep ran)", s)
	}
}

// Seats are listed in bus order, not seat_no text order (10A after 2A), with
// each seat's own passenger.
func TestGetBooking_SeatsInBusOrder(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "10A", "2A"))
	in := bookingInput(u, hold)
	// Passenger 1 sits in 10A, passenger 2 in 2A.
	in.Passengers[0].Seats[0].SeatNo, in.Passengers[1].Seats[0].SeatNo = "10A", "2A"
	created, _, err := e.bk.CreateBooking(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	v, err := e.bk.GetBooking(t.Context(), u.ID, created.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	for name, view := range map[string]*BookingView{"create": created, "get": v} {
		if got := legSeats(view.Legs[0]); !slices.Equal(got, []string{"2A/2", "10A/1"}) {
			t.Errorf("%s: seats = %v, want [2A/2 10A/1]", name, got)
		}
	}
}

func TestCurrentBooking_LiveOnly(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")

	if v, err := e.bk.CurrentBooking(t.Context(), u.ID); err != nil || v != nil {
		t.Fatalf("no booking: %v, %v; want nil, nil", v, err)
	}
	created := e.mustBook(t, u, e.mustHold(t, u, leg(trip, "1A")))

	e.clk.Advance(holdTTL - time.Second)
	v, err := e.bk.CurrentBooking(t.Context(), u.ID)
	if err != nil || v == nil || v.PublicID != created.PublicID || v.Status != enums.BookingStatusPendingPayment {
		t.Fatalf("live: %+v, %v", v, err)
	}

	e.clk.Advance(time.Second) // now == expires_at
	if v, err := e.bk.CurrentBooking(t.Context(), u.ID); err != nil || v != nil {
		t.Fatalf("past deadline: %v, %v; want nil, nil", v, err)
	}
}

func (e *holdEnv) holdWith(ctx context.Context, u *models.User, replaceBookingID string, legs ...HoldLegInput) (*HoldView, error) {
	return e.uc.CreateHold(ctx, CreateHoldInput{UserID: u.ID, Legs: legs, ReplaceBookingID: replaceBookingID})
}

// requirePendingBookingExists checks err is the 409 naming booking b.
func requirePendingBookingExists(t *testing.T, err error, b *BookingView) {
	t.Helper()
	if !errors.Is(err, apperror.ErrPendingBookingExists) || asAppError(t, err).Status != 409 {
		t.Fatalf("err = %v, want 409 PENDING_BOOKING_EXISTS", err)
	}
	f := requireField(t, asAppError(t, err), "replaceBookingId", "PENDING_BOOKING_EXISTS")
	if f.Params["bookingId"] != b.PublicID || f.Params["reference"] != b.Reference {
		t.Errorf("params = %+v, want bookingId %s reference %s", f.Params, b.PublicID, b.Reference)
	}
}

// requireBookingUntouched checks the booking is still pending_payment, its
// hold converted and still owning seats.
func requireBookingUntouched(t *testing.T, e *holdEnv, trip *models.Trip, b *BookingView, hold *HoldView, seats ...string) {
	t.Helper()
	if s := e.bookingRow(t, b.PublicID).Status; s != enums.BookingStatusPendingPayment {
		t.Errorf("booking status = %s, want pending_payment", s)
	}
	h := e.holdRow(t, hold.PublicID)
	if h.Status != enums.HoldStatusConverted {
		t.Errorf("booking's hold status = %s, want converted", h.Status)
	}
	if got := e.seatsOf(t, trip, h.ID); !slices.Equal(got, seats) {
		t.Errorf("booking's hold seats = %v, want %v", got, seats)
	}
}

func TestCreateHold_PendingBookingNeedsConsent(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A", "1B"))
	b := e.mustBook(t, u, hold)

	_, err := e.hold(t.Context(), u, leg(trip, "3A"))
	requirePendingBookingExists(t, err, b)
	requireBookingUntouched(t, e, trip, b, hold, "1A", "1B")
	if got := e.seatHolder(t, trip, "3A"); got != 0 {
		t.Errorf("3A hold_id = %d, want none", got)
	}
	if v, err := e.uc.CurrentHold(t.Context(), u.ID); err != nil || v != nil {
		t.Errorf("current hold = %+v, %v; want none", v, err)
	}
}

func TestCreateHold_WrongReplaceID(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A"))
	b := e.mustBook(t, u, hold)

	_, err := e.holdWith(t.Context(), u, id.New(), leg(trip, "3A"))
	requirePendingBookingExists(t, err, b)
	requireBookingUntouched(t, e, trip, b, hold, "1A")
}

func TestCreateHold_ReplacesPendingBooking(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	conn := listenSeatChanges(t)
	hold := e.mustHold(t, u, leg(trip, "1A", "1B"))
	b := e.mustBook(t, u, hold)
	drainNotifications(t, conn)

	// 1B is picked again, 1A is dropped, 2A is new.
	nh, err := e.holdWith(t.Context(), u, b.PublicID, leg(trip, "1B", "2A"))
	if err != nil {
		t.Fatalf("CreateHold with consent: %v", err)
	}
	changes := drainNotifications(t, conn)

	if s := e.bookingRow(t, b.PublicID).Status; s != enums.BookingStatusCancelled {
		t.Errorf("booking status = %s, want cancelled", s)
	}
	old := e.holdRow(t, hold.PublicID)
	if old.Status != enums.HoldStatusConverted {
		t.Errorf("old hold status = %s, want converted", old.Status)
	}
	if got := e.seatsOf(t, trip, old.ID); len(got) != 0 {
		t.Errorf("old hold still owns %v", got)
	}
	if got := e.seatsOf(t, trip, e.holdRow(t, nh.PublicID).ID); !slices.Equal(got, []string{"1B", "2A"}) {
		t.Errorf("new hold seats = %v, want [1B 2A]", got)
	}
	if st := e.seatStates(t, trip, e.clk.Now(), "1A"); st["1A"] != enums.SeatStateAvailable {
		t.Errorf("1A = %s, want available", st["1A"])
	}

	want := map[string]string{"1A": "available", "1B": "held", "2A": "held"}
	got := map[string][]string{}
	for _, c := range changes {
		got[c.SeatNo] = append(got[c.SeatNo], c.Status)
	}
	if len(changes) != len(want) {
		t.Errorf("notifications = %+v, want one each for %v", changes, want)
	}
	for seat, status := range want {
		if !slices.Equal(got[seat], []string{status}) {
			t.Errorf("notifications for %s = %v, want exactly one %s", seat, got[seat], status)
		}
	}

	// The booking is gone, so a stale replaceBookingId no longer matters.
	if _, err := e.holdWith(t.Context(), u, b.PublicID, leg(trip, "3A")); err != nil {
		t.Errorf("CreateHold with a stale replaceBookingId and no pending booking: %v", err)
	}
}

func TestCreateHold_ReplaceFailsKeepsBooking(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, other := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	hold := e.mustHold(t, a, leg(trip, "1A", "1B"))
	b := e.mustBook(t, a, hold)
	e.mustHold(t, other, leg(trip, "2A"))

	_, err := e.holdWith(t.Context(), a, b.PublicID, leg(trip, "1A", "2A"))
	f := requireField(t, requireSeatsUnavailable(t, err), "legs[0].seatNos", "SEAT_UNAVAILABLE")
	if !slices.Equal(paramSeats(t, f), []string{"2A"}) {
		t.Errorf("unavailable = %v, want [2A] (1A is the caller's own)", paramSeats(t, f))
	}
	requireBookingUntouched(t, e, trip, b, hold, "1A", "1B")
}

func TestCreateHold_ExpiredBookingNoConsent(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A", "1B"))
	b := e.mustBook(t, u, hold)

	e.clk.Advance(holdTTL) // now == expires_at, no sweep
	nh, err := e.hold(t.Context(), u, leg(trip, "1A"))
	if err != nil {
		t.Fatalf("CreateHold past the booking's deadline: %v", err)
	}
	if s := e.bookingRow(t, b.PublicID).Status; s != enums.BookingStatusExpired {
		t.Errorf("booking status = %s, want expired", s)
	}
	old := e.holdRow(t, hold.PublicID)
	if old.Status != enums.HoldStatusConverted {
		t.Errorf("old hold status = %s, want converted", old.Status)
	}
	if got := e.seatsOf(t, trip, old.ID); len(got) != 0 {
		t.Errorf("old hold still owns %v", got)
	}
	if got := e.seatsOf(t, trip, e.holdRow(t, nh.PublicID).ID); !slices.Equal(got, []string{"1A"}) {
		t.Errorf("new hold seats = %v, want [1A]", got)
	}
}

// CreateBooking on hold H races a new hold for the same user. The new hold
// retries with consent when it meets the booking. Every round must end with
// no deadlock and one consistent state.
func TestCreateHold_ConcurrentWithCreateBooking(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	var seats []string
	for row := 1; row <= 15; row++ {
		for _, col := range "ABCD" {
			seats = append(seats, fmt.Sprintf("%d%c", row, col))
		}
	}

	const rounds = 20
	bookedFirst := 0
	for r := range rounds {
		u := e.customer(t, fmt.Sprintf("r%d@example.com", r))
		// The new hold picks H's seat again plus one more.
		mine, extra := seats[2*r], seats[2*r+1]
		hold := e.mustHold(t, u, leg(trip, mine))

		var bookErr, holdErr error
		var newHold *HoldView
		startTogether(2, func(i int) {
			ctx := context.Background()
			if i == 0 {
				_, _, bookErr = e.bk.CreateBooking(ctx, bookingInput(u, hold))
				return
			}
			newHold, holdErr = e.hold(ctx, u, leg(trip, mine, extra))
			if errors.Is(holdErr, apperror.ErrPendingBookingExists) {
				var ae *apperror.AppError
				replace := ""
				if errors.As(holdErr, &ae) && len(ae.Fields) > 0 {
					replace, _ = ae.Fields[0].Params["bookingId"].(string)
				}
				newHold, holdErr = e.holdWith(ctx, u, replace, leg(trip, mine, extra))
			}
		})
		if holdErr != nil {
			t.Fatalf("round %d: CreateHold: %v (it retries with consent and must succeed)", r, holdErr)
		}
		for name, err := range map[string]error{"CreateBooking": bookErr, "CreateHold": holdErr} {
			if isDeadlock(err) {
				t.Fatalf("round %d: %s deadlocked: %v", r, name, err)
			}
		}
		if bookErr != nil && !errors.Is(bookErr, apperror.ErrHoldExpired) {
			t.Fatalf("round %d: CreateBooking: %v", r, bookErr)
		}

		var bookings []models.Booking
		if err := e.db.Where("user_id = ?", u.ID).Find(&bookings).Error; err != nil {
			t.Fatal(err)
		}
		if len(bookings) > 1 {
			t.Fatalf("round %d: %d bookings, want at most 1", r, len(bookings))
		}
		if len(bookings) == 1 {
			bookedFirst++
		}
		oldRow := e.holdRow(t, hold.PublicID)
		// The new hold won: it owns both seats, the booking (if any) is cancelled.
		{
			wantOld := enums.HoldStatusReleased
			if len(bookings) == 1 {
				wantOld = enums.HoldStatusConverted
			}
			if oldRow.Status != wantOld {
				t.Errorf("round %d: old hold status = %s, want %s", r, oldRow.Status, wantOld)
			}
			if got := e.seatsOf(t, trip, e.holdRow(t, newHold.PublicID).ID); len(got) != 2 {
				t.Errorf("round %d: new hold seats = %v, want 2", r, got)
			}
			if len(bookings) == 1 && bookings[0].Status != enums.BookingStatusCancelled {
				t.Errorf("round %d: booking status = %s, want cancelled", r, bookings[0].Status)
			}
			if got := e.seatsOf(t, trip, oldRow.ID); len(got) != 0 {
				t.Errorf("round %d: old hold still owns %v", r, got)
			}
		}
	}
	t.Logf("booking committed first in %d of %d rounds", bookedFirst, rounds)
}

func TestExpireDueBookings(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	a, b := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")
	holdA := e.mustHold(t, a, leg(trip, "1A", "1B"))
	bookA := e.mustBook(t, a, holdA)
	e.clk.Advance(holdTTL / 2)
	holdB := e.mustHold(t, b, leg(trip, "2A"))
	bookB := e.mustBook(t, b, holdB) // expires later than A's

	conn := listenSeatChanges(t)
	drainNotifications(t, conn)

	e.clk.Advance(holdTTL / 2) // A is due, B is live
	n, err := e.bk.ExpireDueBookings(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("ExpireDueBookings = %d, %v, want 1, nil", n, err)
	}
	if s := e.bookingRow(t, bookA.PublicID).Status; s != enums.BookingStatusExpired {
		t.Errorf("A status = %s, want expired", s)
	}
	if s := e.bookingRow(t, bookB.PublicID).Status; s != enums.BookingStatusPendingPayment {
		t.Errorf("B status = %s, want pending_payment", s)
	}
	for seat, st := range e.seatStates(t, trip, e.clk.Now(), "1A", "1B", "2A") {
		want := enums.SeatStateAvailable
		if seat == "2A" {
			want = enums.SeatStateHeld
		}
		if st != want {
			t.Errorf("seat %s = %s, want %s", seat, st, want)
		}
	}
	got := map[string]int{}
	for _, c := range drainNotifications(t, conn) {
		got[c.SeatNo]++
	}
	if len(got) != 2 || got["1A"] != 1 || got["1B"] != 1 {
		t.Errorf("notifications = %v, want one each for 1A and 1B", got)
	}

	if n, err := e.bk.ExpireDueBookings(t.Context()); err != nil || n != 0 {
		t.Errorf("second run = %d, %v, want 0, nil", n, err)
	}
}

// afterListDueBookings runs hook once, right after the first ListDue, which
// is where a new hold can slip in before the sweeper takes its locks.
type afterListDueBookings struct {
	repository.BookingRepository
	hook func()
}

func (r *afterListDueBookings) ListDue(ctx context.Context, now time.Time, limit int) ([]models.Booking, error) {
	out, err := r.BookingRepository.ListDue(ctx, now, limit)
	if r.hook != nil {
		h := r.hook
		r.hook = nil
		h()
	}
	return out, err
}

func TestExpireDueBookings_SkipsReplaced(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A", "1B"))
	b := e.mustBook(t, u, hold)
	e.clk.Advance(holdTTL) // the booking is due

	var newHold *HoldView
	bookings := &afterListDueBookings{BookingRepository: repository.NewBookingRepository(e.db)}
	bookings.hook = func() {
		var err error
		newHold, err = e.holdWith(t.Context(), u, b.PublicID, leg(trip, "1A"))
		if err != nil {
			t.Errorf("new hold: %v", err)
		}
	}
	sweeper := NewBookingUsecase(BookingDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
		Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
		Bookings: bookings, Clock: e.clk.Now,
	})

	n, err := sweeper.ExpireDueBookings(t.Context())
	if err != nil || n != 0 {
		t.Fatalf("ExpireDueBookings = %d, %v, want 0, nil (replaced booking skipped)", n, err)
	}
	if newHold == nil {
		t.Fatal("new hold was not created")
	}
	if s := e.bookingRow(t, b.PublicID).Status; s == enums.BookingStatusPendingPayment {
		t.Errorf("booking still pending")
	}
	nh := e.holdRow(t, newHold.PublicID)
	if got := e.seatsOf(t, trip, nh.ID); !slices.Equal(got, []string{"1A"}) {
		t.Errorf("new hold seats = %v, want [1A]", got)
	}
	if nh.Status != enums.HoldStatusActive {
		t.Errorf("new hold status = %s, want active", nh.Status)
	}
}

func TestCreateHold_RefusedWhilePaymentPending(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)

	_, err := e.holdWith(t.Context(), e.user, e.bk1.PublicID, leg(e.trip, "3A"))
	if !errors.Is(err, apperror.ErrPaymentInProgress) || asAppError(t, err).Status != 409 {
		t.Fatalf("err = %v, want 409 PAYMENT_IN_PROGRESS", err)
	}
	f := requireField(t, asAppError(t, err), "replaceBookingId", "PAYMENT_IN_PROGRESS")
	if f.Params["bookingId"] != e.bk1.PublicID || f.Params["reference"] != e.bk1.Reference {
		t.Errorf("params = %+v, want bookingId %s reference %s", f.Params, e.bk1.PublicID, e.bk1.Reference)
	}
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusPendingPayment {
		t.Errorf("booking status = %s, want pending_payment", s)
	}
	if s := e.paymentRow(t, p.PublicID).Status; s != enums.PaymentStatusPending {
		t.Errorf("payment status = %s, want pending", s)
	}
	if st := e.seatStates(t, e.trip, e.clk.Now(), "1A", "1B", "3A"); st["1A"] != enums.SeatStateHeld ||
		st["1B"] != enums.SeatStateHeld || st["3A"] != enums.SeatStateAvailable {
		t.Errorf("seat states = %v, want 1A/1B held, 3A available", st)
	}
}

func TestCreateHold_ReplacesAfterFailedPayment(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	mustExecUC(t, e.db, "UPDATE payments SET status = 'failed', failure_reason = 'card_declined', resolved_at = now() WHERE public_id = ?", p.PublicID)

	if _, err := e.holdWith(t.Context(), e.user, e.bk1.PublicID, leg(e.trip, "3A")); err != nil {
		t.Fatalf("CreateHold after a failed payment: %v", err)
	}
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusCancelled {
		t.Errorf("booking status = %s, want cancelled", s)
	}
}

func TestCreateHold_ReplacesExpiredDespitePending(t *testing.T) {
	e := newPayEnv(t)
	e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(e.bk1.ExpiresAt.Sub(e.clk.Now())) // now == expires_at, no sweep

	if _, err := e.holdWith(t.Context(), e.user, e.bk1.PublicID, leg(e.trip, "3A")); err != nil {
		t.Fatalf("CreateHold past the deadline with a pending attempt: %v", err)
	}
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusExpired {
		t.Errorf("booking status = %s, want expired", s)
	}
}

func TestCreateHold_ReplacedBookingRecordsReason(t *testing.T) {
	t.Run("live pending booking is cancelled as replaced", func(t *testing.T) {
		e := newHoldEnv(t)
		trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
		u := e.customer(t, "a@example.com")
		b := e.mustBook(t, u, e.mustHold(t, u, leg(trip, "1A")))

		if _, err := e.holdWith(t.Context(), u, b.PublicID, leg(trip, "2A")); err != nil {
			t.Fatalf("CreateHold with consent: %v", err)
		}
		row := e.bookingRow(t, b.PublicID)
		if row.Status != enums.BookingStatusCancelled {
			t.Fatalf("status = %s, want cancelled", row.Status)
		}
		if row.CancellationReason == nil || *row.CancellationReason != enums.CancellationReasonReplaced {
			t.Errorf("cancellation_reason = %v, want replaced", row.CancellationReason)
		}
		if row.CancelledAt == nil || !row.CancelledAt.Equal(e.clk.Now()) {
			t.Errorf("cancelled_at = %v, want the hold's now %v", row.CancelledAt, e.clk.Now())
		}
	})
	t.Run("booking past its deadline is expired with no reason", func(t *testing.T) {
		e := newHoldEnv(t)
		trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
		u := e.customer(t, "a@example.com")
		b := e.mustBook(t, u, e.mustHold(t, u, leg(trip, "1A")))

		e.clk.Advance(holdTTL)
		if _, err := e.holdWith(t.Context(), u, b.PublicID, leg(trip, "2A")); err != nil {
			t.Fatalf("CreateHold: %v", err)
		}
		row := e.bookingRow(t, b.PublicID)
		if row.Status != enums.BookingStatusExpired {
			t.Fatalf("status = %s, want expired", row.Status)
		}
		if row.CancellationReason != nil || row.CancelledAt != nil {
			t.Errorf("expired booking has reason %v / cancelled_at %v, want both NULL", row.CancellationReason, row.CancelledAt)
		}
	})
}

func TestGetBooking_CancellationBlock(t *testing.T) {
	e := newPayEnv(t)
	dep := e.trip.DepartureAt
	deadline := dep.Add(-repository.CancellationRequestCutoff)

	// Pending booking: unpaid cancel, request deadline still reported (C11).
	v, err := e.bk.GetBooking(t.Context(), e.user.ID, e.bk1.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	c := v.Cancellation
	if c.Kind != enums.CancellationKindCancel || !c.Allowed || c.Request != nil || !c.RequestDeadline.Equal(deadline) || c.Deadline != nil {
		t.Fatalf("pending: %+v", c)
	}
	if v.CancelledAt != nil || v.CancellationReason != nil {
		t.Errorf("pending booking shows cancelled fields: %v %v", v.CancelledAt, v.CancellationReason)
	}

	// Confirmed, far from departure: a request is allowed with a deadline.
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(payDelay)
	e.callback(t, e.pay, successCallback(p), "succeeded")
	// holdNow+2h departure is inside 24h, so move the departure out first.
	if err := e.db.Exec("UPDATE trips SET departure_at = ?, arrival_at = ? WHERE id = ?",
		e.clk.Now().Add(72*time.Hour), e.clk.Now().Add(76*time.Hour), e.trip.ID).Error; err != nil {
		t.Fatal(err)
	}
	var first time.Time
	if err := e.db.Raw("SELECT departure_at FROM trips WHERE id = ?", e.trip.ID).Scan(&first).Error; err != nil {
		t.Fatal(err)
	}
	deadline = first.Add(-repository.CancellationRequestCutoff)
	v, err = e.bk.GetBooking(t.Context(), e.user.ID, e.bk1.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	c = v.Cancellation
	if c.Kind != enums.CancellationKindRequest || !c.Allowed || c.Deadline == nil || !c.Deadline.Equal(deadline) ||
		!c.RequestDeadline.Equal(deadline) || c.Request != nil {
		t.Fatalf("confirmed: %+v", c)
	}

	// A pending request replaces the offer with the request itself.
	req := &models.CancellationRequest{
		PublicID: id.New(), BookingID: e.bookingRow(t, e.bk1.PublicID).ID, UserID: e.user.ID,
		Reason: enums.CancellationRequestReasonChangeOfPlans, Status: enums.CancellationRequestStatusPending,
		CreatedAt: e.clk.Now(), UpdatedAt: e.clk.Now(),
	}
	if err := repository.NewCancellationRequestRepository(e.db).Create(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	v, err = e.bk.GetBooking(t.Context(), e.user.ID, e.bk1.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	c = v.Cancellation
	if c.Allowed || c.Reason != enums.CancellationBlockRequestPending || c.Request == nil ||
		c.Request.Status != enums.CancellationRequestStatusPending || c.Request.PublicID != req.PublicID {
		t.Fatalf("with request: %+v", c)
	}
}
