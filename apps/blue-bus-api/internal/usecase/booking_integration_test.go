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

func requireHoldStatus(t *testing.T, e *holdEnv, hold *HoldView, want enums.HoldStatus) {
	t.Helper()
	if s := e.holdRow(t, hold.PublicID).Status; s != want {
		t.Errorf("hold status = %s, want %s", s, want)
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
	in := orderInput(u, hold)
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
