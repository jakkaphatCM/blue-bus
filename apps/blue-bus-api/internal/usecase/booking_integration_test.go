//go:build integration

package usecase

import (
	"context"
	"errors"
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
	for seat, st := range e.seatStates(t, trip, e.clk.Now(), "1A", "1B") {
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

func TestCreateBooking_BookingClosed(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u := e.customer(t, "a@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A"))
	mustExecUC(t, e.db, "UPDATE trips SET booking_open = false WHERE id = ?", trip.ID)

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
