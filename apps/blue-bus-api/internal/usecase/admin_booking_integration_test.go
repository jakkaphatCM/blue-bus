//go:build integration

package usecase

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// adminBookingUC builds the Admin booking usecase over the same
// dependencies as e.bk (no QR secret), so its Booking part can be compared
// with GetBookingAny.
func (e *holdEnv) adminBookingUC() AdminBookingUsecase {
	return NewAdminBookingUsecase(BookingDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
		Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
		Orders: repository.NewOrderRepository(e.db), Bookings: repository.NewBookingRepository(e.db),
		Payments: repository.NewPaymentRepository(e.db), Tickets: repository.NewTicketRepository(e.db),
		CancellationRequests: repository.NewCancellationRequestRepository(e.db),
		CheckIns:             repository.NewCheckInRepository(e.db), Clock: e.clk.Now,
	}, nil)
}

func timelineKinds(evs []TimelineEvent) []enums.TimelineEventKind {
	out := make([]enums.TimelineEventKind, len(evs))
	for i, ev := range evs {
		out[i] = ev.Kind
	}
	return out
}

func findEvent(t *testing.T, evs []TimelineEvent, k enums.TimelineEventKind) TimelineEvent {
	t.Helper()
	for _, ev := range evs {
		if ev.Kind == k {
			return ev
		}
	}
	t.Fatalf("no %s event in %v", k, timelineKinds(evs))
	return TimelineEvent{}
}

func mustAdminGet(t *testing.T, uc AdminBookingUsecase, publicID string) *AdminBookingView {
	t.Helper()
	v, err := uc.Get(t.Context(), publicID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	return v
}

// A paid round-trip booking after one failed and one successful attempt.
func TestAdminGet_PaidRoundTrip(t *testing.T) {
	e := newPayEnv(t)
	orderAt := e.clk.Now()
	reason := enums.FailureCardDeclined
	failedAt := e.clk.Now()
	failed := e.startPayment(t, enums.PaymentOutcomeFailure, &reason)
	e.clk.Advance(payDelay)
	e.callback(t, e.pay, PaymentCallback{PaymentID: failed.PublicID, Outcome: enums.PaymentOutcomeFailure, FailureReason: &reason}, "failed")
	e.clk.Advance(time.Minute)
	okAt := e.clk.Now()
	ok := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(payDelay)
	e.callback(t, e.pay, successCallback(ok), "succeeded")
	// created_at defaults to the database's now(), not the test clock:
	// put the rows on the test clock's timeline.
	mustExecUC(t, e.db, "UPDATE orders SET created_at = ? WHERE public_id = ?", orderAt, e.order.PublicID)
	mustExecUC(t, e.db, "UPDATE payments SET created_at = ? WHERE public_id = ?", failedAt, failed.PublicID)
	mustExecUC(t, e.db, "UPDATE payments SET created_at = ? WHERE public_id = ?", okAt, ok.PublicID)

	v := mustAdminGet(t, e.adminBookingUC(), e.bk1.PublicID)
	if want := mustGetAny(t, e, e.bk1.PublicID); !reflect.DeepEqual(v.Booking, *want) {
		t.Errorf("Booking = %+v\nwant %+v", v.Booking, *want)
	}
	if !v.ServerTime.Equal(e.clk.Now()) {
		t.Errorf("ServerTime = %s, want %s", v.ServerTime, e.clk.Now())
	}
	if v.Customer.PublicID != e.user.PublicID || v.Customer.Name != e.user.Name || v.Customer.Email != "pay@example.com" {
		t.Errorf("Customer = %+v", v.Customer)
	}
	if len(v.Attempts) != 2 {
		t.Fatalf("attempts = %d, want 2", len(v.Attempts))
	}
	a0, a1 := v.Attempts[0], v.Attempts[1]
	if a0.PublicID != ok.PublicID || a0.Status != enums.PaymentStatusSucceeded || a0.Amount.StringFixed(2) != "2600.00" ||
		a0.ResolvedAt == nil || a0.FailureReason != nil || a0.Late {
		t.Errorf("attempt 0 = %+v, want the success", a0)
	}
	if a1.PublicID != failed.PublicID || a1.Status != enums.PaymentStatusFailed || a1.FailureReason == nil ||
		*a1.FailureReason != reason || !a1.CreatedAt.Before(a0.CreatedAt) {
		t.Errorf("attempt 1 = %+v, want the earlier failure", a1)
	}
	ret := e.retBooking()
	if v.Order.PublicID != e.order.PublicID || v.Order.Total.StringFixed(2) != "2600.00" || len(v.Order.Others) != 1 ||
		v.Order.Others[0].PublicID != ret.PublicID || v.Order.Others[0].Reference != ret.Reference ||
		v.Order.Others[0].Total.StringFixed(2) != "1300.00" {
		t.Errorf("Order = %+v, want others = [%s]", v.Order, ret.Reference)
	}
	if !v.AdminCancel.Allowed || v.AdminCancel.Reason != nil {
		t.Errorf("AdminCancel = %+v, want allowed", v.AdminCancel)
	}
	if v.TripStatus != enums.TripStatusScheduled || v.BusPlate == "" {
		t.Errorf("trip status %s plate %q", v.TripStatus, v.BusPlate)
	}
	if v.CancelledBy != nil || v.CancellationNote != nil {
		t.Errorf("CancelledBy %+v note %v, want none", v.CancelledBy, v.CancellationNote)
	}
	want := []enums.TimelineEventKind{
		enums.TimelineEventCreated, enums.TimelineEventPaymentSubmitted, enums.TimelineEventPaymentResult,
		enums.TimelineEventPaymentSubmitted, enums.TimelineEventPaymentResult, enums.TimelineEventConfirmed,
	}
	if got := timelineKinds(v.Timeline); !slices.Equal(got, want) {
		t.Fatalf("timeline = %v, want %v", got, want)
	}
	if c := v.Timeline[5]; c.Data["tickets"] != 2 {
		t.Errorf("confirmed data = %v, want 2 tickets", c.Data)
	}
	if r := v.Timeline[4]; !reflect.DeepEqual(r.Data["others"], []string{ret.Reference}) || r.Data["orderTotal"] != "2600.00" {
		t.Errorf("payment_result data = %v, want the other booking and the order total", r.Data)
	}
}

// A late success after the order expired: the attempt ends refund_required.
func TestAdminGet_RefundRequired(t *testing.T) {
	e := newPayEnv(t)
	in := e.in("key-late-admin1")
	in.LateCallback = true
	p, _, err := e.pay.CreatePayment(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	e.setClock(e.order.ExpiresAt.Add(payDelay))
	e.callback(t, e.pay, successCallback(p), "refund_required")

	v := mustAdminGet(t, e.adminBookingUC(), e.bk1.PublicID)
	if v.Booking.Status != enums.BookingStatusExpired {
		t.Errorf("booking status = %s, want expired", v.Booking.Status)
	}
	if len(v.Attempts) != 1 || v.Attempts[0].Status != enums.PaymentStatusRefundRequired || !v.Attempts[0].Late {
		t.Fatalf("attempts = %+v, want one late refund_required", v.Attempts)
	}
	if v.AdminCancel.Allowed || v.AdminCancel.Reason == nil || *v.AdminCancel.Reason != enums.AdminCancelBlockNotConfirmed {
		t.Errorf("AdminCancel = %+v, want not_confirmed", v.AdminCancel)
	}
	findEvent(t, v.Timeline, enums.TimelineEventExpired)
	if r := findEvent(t, v.Timeline, enums.TimelineEventPaymentResult); r.Data["status"] != enums.PaymentStatusRefundRequired || r.Data["late"] != true {
		t.Errorf("payment_result data = %v", r.Data)
	}
}

func TestAdminGet_NotFound(t *testing.T) {
	e := newHoldEnv(t)
	uc := e.adminBookingUC()
	for _, id := range []string{"01ARZ3NDEKTSV4RRFFQ69G5FAV", "not-a-ulid", ""} {
		if _, err := uc.Get(t.Context(), id); !errors.Is(err, apperror.ErrBookingNotFound) {
			t.Errorf("Get(%q) = %v, want BOOKING_NOT_FOUND", id, err)
		}
	}
}

// An approved request: the deciding Admin is named on the request and the
// cancel, and the refund is on the timeline.
func TestAdminGet_ApprovedRequest(t *testing.T) {
	e := newReviewEnv(t)
	if _, err := e.rv.Approve(t.Context(), e.admin.ID, e.reqID); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	v := mustAdminGet(t, e.adminBookingUC(), e.bk1.PublicID)
	admin := TimelineActor{Kind: enums.TimelineActorPerson, Name: "Admin Somsri", Role: enums.RoleAdmin}
	if v.CancelledBy == nil || *v.CancelledBy != admin || v.CancellationNote != nil {
		t.Errorf("CancelledBy = %+v note %v, want %+v and no note", v.CancelledBy, v.CancellationNote, admin)
	}
	if v.AdminCancel.Allowed || v.AdminCancel.Reason == nil || *v.AdminCancel.Reason != enums.AdminCancelBlockNotConfirmed {
		t.Errorf("AdminCancel = %+v, want not_confirmed", v.AdminCancel)
	}
	customer := TimelineActor{Kind: enums.TimelineActorPerson, Name: e.user.Name, Role: enums.RoleCustomer}
	if ev := findEvent(t, v.Timeline, enums.TimelineEventRequestCreated); ev.Actor != customer {
		t.Errorf("request_created actor = %+v", ev.Actor)
	}
	if ev := findEvent(t, v.Timeline, enums.TimelineEventRequestApproved); ev.Actor != admin {
		t.Errorf("request_approved actor = %+v", ev.Actor)
	}
	if ev := findEvent(t, v.Timeline, enums.TimelineEventCancelled); ev.Actor != admin || ev.Data["reason"] != enums.CancellationReasonRequestApproved {
		t.Errorf("cancelled = %+v", ev)
	}
	if ev := findEvent(t, v.Timeline, enums.TimelineEventRefunded); ev.Data["amount"] != "1300.00" {
		t.Errorf("refunded data = %v", ev.Data)
	}
}

// A checked-in ticket blocks the Admin cancel and names the Staff member,
// seat and passenger on the timeline.
func TestAdminGet_CheckedIn(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
	b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A")).Bookings[0]
	staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
	e.checkInDirect(t, e.ticketsOf(t, b.PublicID)[0], trip.ID, staff.ID)

	v := mustAdminGet(t, e.adminBookingUC(), b.PublicID)
	if v.AdminCancel.Allowed || v.AdminCancel.Reason == nil || *v.AdminCancel.Reason != enums.AdminCancelBlockCheckedIn {
		t.Errorf("AdminCancel = %+v, want checked_in", v.AdminCancel)
	}
	ev := findEvent(t, v.Timeline, enums.TimelineEventCheckedIn)
	if ev.Actor != (TimelineActor{Kind: enums.TimelineActorPerson, Name: staff.Name, Role: enums.RoleStaff}) ||
		ev.Data["seatNo"] != "1A" || ev.Data["passengerName"] != v.Booking.Passengers[0].FullName ||
		ev.Data["method"] != enums.CheckInMethodQR || !ev.At.Equal(e.clk.Now()) {
		t.Errorf("checked_in = %+v", ev)
	}
}

func TestAdminList_Paging(t *testing.T) {
	e := newPayEnv(t)
	uc := e.adminBookingUC()
	res, err := uc.List(t.Context(), AdminBookingListInput{Page: 2, PerPage: 1})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if res.Total != 2 || res.Page != 2 || res.PerPage != 1 || !res.ServerTime.Equal(e.clk.Now()) || len(res.Items) != 1 {
		t.Fatalf("result = total %d page %d perPage %d serverTime %s items %d", res.Total, res.Page, res.PerPage, res.ServerTime, len(res.Items))
	}
	// Both bookings share created_at, so page 2 is the lower id: the outbound.
	it := res.Items[0]
	if it.PublicID != e.bk1.PublicID || it.Reference != e.bk1.Reference || it.Status != enums.AdminBookingStatusPendingPayment ||
		it.PaymentStatus != enums.PaymentStatusPending || it.Total.StringFixed(2) != "1300.00" ||
		it.CustomerName != e.user.Name || it.CustomerEmail != "pay@example.com" || it.MatchedPassenger != nil || it.HasPendingRequest {
		t.Errorf("item = %+v", it)
	}
	if it.Trip.TripPublicID != e.out.PublicID || it.Trip.Origin.Province == "" || it.Trip.Destination.Province == "" {
		t.Errorf("item trip = %+v, want the outbound trip with provinces", it.Trip)
	}

	// Past the deadline the same booking lists as expired.
	e.setClock(e.order.ExpiresAt)
	res, err = uc.List(t.Context(), AdminBookingListInput{Page: 1, PerPage: 20})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, it := range res.Items {
		if it.Status != enums.AdminBookingStatusExpired || it.PaymentStatus != enums.PaymentStatusExpired {
			t.Errorf("%s at deadline: status %s payment %s, want expired", it.Reference, it.Status, it.PaymentStatus)
		}
	}
}
