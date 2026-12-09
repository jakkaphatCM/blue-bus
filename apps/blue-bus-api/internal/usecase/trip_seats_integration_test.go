//go:build integration

package usecase

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// adminSeat returns the named seat of an admin seat map.
func adminSeat(t *testing.T, v *AdminSeatMapView, seatNo string) repository.AdminSeatRow {
	t.Helper()
	for _, s := range v.Seats {
		if s.SeatNo == seatNo {
			return s
		}
	}
	t.Fatalf("seat %s not in map", seatNo)
	return repository.AdminSeatRow{}
}

// seatNosParam reads params.seatNos of the first field of an AppError.
func seatNosParam(t *testing.T, ae *apperror.AppError) []string {
	t.Helper()
	if len(ae.Fields) == 0 {
		t.Fatalf("%s has no fields", ae.Code)
	}
	got, ok := ae.Fields[0].Params["seatNos"].([]string)
	if !ok {
		t.Fatalf("params.seatNos = %#v", ae.Fields[0].Params["seatNos"])
	}
	return got
}

func TestTripSeats_MapLayout(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	u := e.customer(t, "a@example.com")
	e.mustHold(t, u, leg(trip, "3A"))
	mustExecUC(t, e.db, `UPDATE trip_seats SET status = 'booked' WHERE trip_id = ? AND seat_no = '1A'`, trip.ID)

	v, err := e.tripOps().SeatMap(t.Context(), trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if v.Rows != 10 || v.AisleAfterCol != 1 || len(v.Seats) != 40 || !v.ServerTime.Equal(holdNow) {
		t.Fatalf("map = rows %d aisle %d seats %d time %v", v.Rows, v.AisleAfterCol, len(v.Seats), v.ServerTime)
	}
	if s := adminSeat(t, v, "3A"); s.State != enums.SeatStateHeld || s.PendingPayment {
		t.Errorf("3A = %+v", s)
	}
	if s := adminSeat(t, v, "1A"); s.State != enums.SeatStateBooked {
		t.Errorf("1A = %+v", s)
	}

	_, err = e.tripOps().SeatMap(t.Context(), id.New())
	wantAppErr(t, err, apperror.ErrTripNotFound)
}

func TestBlockSeats_Blocks(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	uc := e.tripOps()
	before, err := uc.SeatMap(t.Context(), trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}

	v, err := uc.BlockSeats(t.Context(), trip.PublicID, []string{"7A", "7B"})
	if err != nil {
		t.Fatal(err)
	}
	for _, no := range []string{"7A", "7B"} {
		s := adminSeat(t, v, no)
		if s.State != enums.SeatStateBlocked {
			t.Errorf("%s = %s, want blocked", no, s.State)
		}
		if s.Version <= adminSeat(t, before, no).Version {
			t.Errorf("%s version %d did not bump from %d", no, s.Version, adminSeat(t, before, no).Version)
		}
	}
	if s := adminSeat(t, v, "7C"); s.State != enums.SeatStateAvailable || s.Version != adminSeat(t, before, "7C").Version {
		t.Errorf("7C touched: %+v", s)
	}
	d, err := uc.Detail(t.Context(), trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Seats.Blocked != 2 || d.Seats.Free != 38 {
		t.Errorf("detail seats = %+v", d.Seats)
	}
	if d.ScheduleOverride {
		t.Error("blocking must not mark the trip hand-edited")
	}

	v, err = uc.UnblockSeats(t.Context(), trip.PublicID, []string{"7A", "7B"})
	if err != nil {
		t.Fatal(err)
	}
	for _, no := range []string{"7A", "7B"} {
		if s := adminSeat(t, v, no); s.State != enums.SeatStateAvailable {
			t.Errorf("%s = %s after unblock", no, s.State)
		}
	}
}

func TestBlockSeats_HeldOrBookedRefused(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	mustExecUC(t, e.db, `UPDATE trip_seats SET status = 'booked' WHERE trip_id = ? AND seat_no = '1A'`, trip.ID)
	u := e.customer(t, "a@example.com")
	e.mustHold(t, u, leg(trip, "3A"))

	_, err := e.tripOps().BlockSeats(t.Context(), trip.PublicID, []string{"7A", "3A", "1A"})
	ae := wantAppErr(t, err, apperror.ErrSeatsUnavailable)
	if got := seatNosParam(t, ae); !slices.Equal(got, []string{"1A", "3A"}) {
		t.Errorf("params.seatNos = %v, want [1A 3A]", got)
	}
	st := e.seatStates(t, trip, e.clk.Now(), "1A", "3A", "7A")
	if st["7A"] != enums.SeatStateAvailable || st["3A"] != enums.SeatStateHeld || st["1A"] != enums.SeatStateBooked {
		t.Errorf("states after refusal = %v", st)
	}
}

func TestBlockSeats_UnknownSeat(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))

	_, err := e.tripOps().BlockSeats(t.Context(), trip.PublicID, []string{"99Z"})
	ae := wantAppErr(t, err, apperror.Validation())
	if f := ae.Fields[0]; f.Field != "seatNos" || f.Code != "UNKNOWN_SEAT" {
		t.Fatalf("field = %+v", f)
	}
	if got := seatNosParam(t, ae); !slices.Equal(got, []string{"99Z"}) {
		t.Errorf("params.seatNos = %v", got)
	}

	// All or nothing: a known seat in the same request is not blocked.
	_, err = e.tripOps().BlockSeats(t.Context(), trip.PublicID, []string{"7A", "99Z", "11A"})
	ae = wantAppErr(t, err, apperror.Validation())
	if got := seatNosParam(t, ae); !slices.Equal(got, []string{"11A", "99Z"}) {
		t.Errorf("params.seatNos = %v, want [11A 99Z]", got)
	}
	if st := e.seatStates(t, trip, e.clk.Now(), "7A"); st["7A"] != enums.SeatStateAvailable {
		t.Errorf("7A = %s", st["7A"])
	}
	_, err = e.tripOps().UnblockSeats(t.Context(), trip.PublicID, []string{"99Z"})
	if ae := wantAppErr(t, err, apperror.Validation()); ae.Fields[0].Code != "UNKNOWN_SEAT" {
		t.Errorf("unblock unknown = %+v", ae.Fields)
	}
}

func TestBlockSeats_BadInput(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	tooMany := make([]string, 61)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("%d%c", i/4+1, 'A'+rune(i%4))
	}
	for name, c := range map[string]struct {
		in   []string
		code string
	}{
		"empty":     {nil, "REQUIRED"},
		"duplicate": {[]string{"1A", "1A"}, "INVALID_VALUE"},
		"lowercase": {[]string{"1a"}, "INVALID_VALUE"},
		"row zero":  {[]string{"0A"}, "INVALID_VALUE"},
		"too many":  {tooMany, "TOO_LONG"},
	} {
		_, err := e.tripOps().BlockSeats(t.Context(), trip.PublicID, c.in)
		ae := wantAppErr(t, err, apperror.Validation())
		if f := ae.Fields[0]; f.Field != "seatNos" || f.Code != c.code {
			t.Errorf("%s: field = %+v, want seatNos %s", name, f, c.code)
		}
	}
	// 60 is the limit (unknown seats past row 10 are judged later).
	if _, err := e.tripOps().BlockSeats(t.Context(), trip.PublicID, tooMany[:60]); err == nil ||
		asAppError(t, err).Fields[0].Code != "UNKNOWN_SEAT" {
		t.Errorf("60 seats err = %v, want UNKNOWN_SEAT", err)
	}
}

func TestBlockSeats_NotScheduled(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	for _, st := range []string{"departed", "cancelled"} {
		mustExecUC(t, e.db, "UPDATE trips SET status = ? WHERE id = ?", st, trip.ID)
		_, err := e.tripOps().BlockSeats(t.Context(), trip.PublicID, []string{"7A"})
		wantAppErr(t, err, apperror.ErrTripNotEditable)
		_, err = e.tripOps().UnblockSeats(t.Context(), trip.PublicID, []string{"7A"})
		wantAppErr(t, err, apperror.ErrTripNotEditable)
		// The map stays readable.
		if _, err := e.tripOps().SeatMap(t.Context(), trip.PublicID); err != nil {
			t.Errorf("%s: SeatMap = %v", st, err)
		}
	}
	_, err := e.tripOps().BlockSeats(t.Context(), id.New(), []string{"7A"})
	wantAppErr(t, err, apperror.ErrTripNotFound)
}

func TestBlockSeats_Idempotent(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour))
	uc := e.tripOps()
	v1, err := uc.BlockSeats(t.Context(), trip.PublicID, []string{"7A"})
	if err != nil {
		t.Fatal(err)
	}
	v2, err := uc.BlockSeats(t.Context(), trip.PublicID, []string{"7A"})
	if err != nil {
		t.Fatalf("second block: %v", err)
	}
	if a, b := adminSeat(t, v1, "7A"), adminSeat(t, v2, "7A"); b.State != enums.SeatStateBlocked || b.Version != a.Version {
		t.Errorf("second block changed 7A: %+v -> %+v", a, b)
	}
	v3, err := uc.UnblockSeats(t.Context(), trip.PublicID, []string{"8A"})
	if err != nil {
		t.Fatalf("unblock available: %v", err)
	}
	if a, b := adminSeat(t, v2, "8A"), adminSeat(t, v3, "8A"); b.State != enums.SeatStateAvailable || b.Version != a.Version {
		t.Errorf("unblock changed 8A: %+v -> %+v", a, b)
	}
}

func TestBlockSeats_ExpiredHoldIsBlockable(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	// Past the booking's deadline; no sweep has run, so 1A still names the hold.
	e.clk.Advance(e.order.ExpiresAt.Add(payDelay).Sub(e.clk.Now()))
	old := e.holdOfBooking(t, e.bk1.PublicID)
	if got := e.seatsOf(t, e.trip, old.ID); !slices.Contains(got, "1A") {
		t.Fatalf("hold seats = %v, want 1A still linked", got)
	}

	v, err := e.tripOps().BlockSeats(t.Context(), e.trip.PublicID, []string{"1A"})
	if err != nil {
		t.Fatalf("block lapsed seat: %v", err)
	}
	if s := adminSeat(t, v, "1A"); s.State != enums.SeatStateBlocked {
		t.Fatalf("1A = %+v", s)
	}

	e.callback(t, e.pay, successCallback(p), "refund_required")
	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusRefundRequired {
		t.Errorf("payment = %s", pr.Status)
	}
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusExpired {
		t.Errorf("booking = %s", s)
	}
	st := e.seatStates(t, e.trip, e.clk.Now(), "1A", "1B")
	if st["1A"] != enums.SeatStateBlocked || st["1B"] != enums.SeatStateAvailable {
		t.Errorf("states = %v, want 1A blocked, 1B available", st)
	}
	if n := len(e.ticketsOf(t, e.bk1.PublicID)); n != 0 {
		t.Errorf("tickets = %d", n)
	}
}

// TestBlockSeats_RacesHold: a customer's hold and an Admin block of the same
// seat run at once; exactly one wins and the seat shows the winner. The hold
// does more work before its seat lock than the block, so the block starts
// after a delay that grows with the iteration (0 to 1.8 ms) to let each side
// win some rounds.
func TestBlockSeats_RacesHold(t *testing.T) {
	e := newHoldEnv(t)
	uc := e.tripOps()
	var holdWins, blockWins int
	for i := range 20 {
		trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour+time.Duration(i)*3*time.Hour),
			func(tr *models.Trip) { tr.BusID = e.cat.Buses[0].ID })
		u := e.customer(t, fmt.Sprintf("race%d@example.com", i))

		start := make(chan struct{})
		var wg sync.WaitGroup
		var holdErr, blockErr error
		var hold *HoldView
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			hold, holdErr = e.hold(t.Context(), u, leg(trip, "5A"))
		}()
		go func() {
			defer wg.Done()
			<-start
			time.Sleep(time.Duration(i%10) * 200 * time.Microsecond)
			_, blockErr = uc.BlockSeats(t.Context(), trip.PublicID, []string{"5A"})
		}()
		close(start)
		wg.Wait()

		if (holdErr == nil) == (blockErr == nil) {
			t.Fatalf("iteration %d: hold err %v, block err %v; want exactly one success", i, holdErr, blockErr)
		}
		state := e.seatStates(t, trip, e.clk.Now(), "5A")["5A"]
		if holdErr == nil {
			holdWins++
			if !errors.Is(blockErr, apperror.ErrSeatsUnavailable) {
				t.Fatalf("iteration %d: block err = %v, want SEATS_UNAVAILABLE", i, blockErr)
			}
			if state != enums.SeatStateHeld || e.seatHolder(t, trip, "5A") != e.holdRow(t, hold.PublicID).ID {
				t.Fatalf("iteration %d: hold won but 5A = %s", i, state)
			}
		} else {
			blockWins++
			if !errors.Is(holdErr, apperror.ErrSeatsUnavailable) {
				t.Fatalf("iteration %d: hold err = %v, want SEATS_UNAVAILABLE", i, holdErr)
			}
			if state != enums.SeatStateBlocked || e.seatHolder(t, trip, "5A") != 0 {
				t.Fatalf("iteration %d: block won but 5A = %s", i, state)
			}
		}
	}
	t.Logf("hold won %d, block won %d", holdWins, blockWins)
}
