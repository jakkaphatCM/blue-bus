//go:build integration

package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

// paidOn orders the legs for u, pays through the success callback and
// returns the paid order.
func (e *holdEnv) paidOn(t *testing.T, u *models.User, legs ...HoldLegInput) *OrderView {
	t.Helper()
	o := e.mustOrder(t, u, e.mustHold(t, u, legs...))
	pay := newPaymentUC(e, e.clk.Now)
	p, _, err := pay.CreatePayment(t.Context(), CreatePaymentInput{
		UserID: u.ID, OrderPublicID: o.PublicID, IdempotencyKey: "key-" + id.New(), Outcome: enums.PaymentOutcomeSuccess,
	})
	if err != nil {
		t.Fatal(err)
	}
	e.callback(t, pay, successCallback(p), "succeeded")
	o, err = e.ord.GetOrder(t.Context(), u.ID, o.PublicID)
	if err != nil {
		t.Fatalf("GetOrder: %v", err)
	}
	return o
}

// cancelFixture is the trip-cancel scene: on trip (three days out) a paid
// booking with a pending cancellation request, a pending booking, the
// outbound booking of a paid round-trip order whose return booking runs on
// other, and a live hold.
type cancelFixture struct {
	trip, other               *models.Trip
	admin                     *models.User
	paid, roundTrip, rtReturn *OrderBookingView
	pending                   *OrderBookingView
	holdID                    string
	requestID                 string
	paidUser, pendUser, rUser *models.User
}

func (e *holdEnv) cancelFixture(t *testing.T) cancelFixture {
	t.Helper()
	dep := holdNow.Add(72 * time.Hour)
	f := cancelFixture{
		trip:  e.cat.Trip(t, e.cat.RouteAB, dep),
		other: e.cat.Trip(t, e.cat.RouteBA, dep.Add(24*time.Hour)),
		admin: e.admin(t, "Admin Somsri", "admin@example.com"),
	}
	users := e.customers(t, 4)
	f.paidUser, f.pendUser, f.rUser = users[0], users[1], users[2]
	f.paid = &e.paidOn(t, users[0], leg(f.trip, "1A")).Bookings[0]
	v, err := e.bk.RequestCancellation(t.Context(), RequestCancellationInput{
		UserID: users[0].ID, BookingPublicID: f.paid.PublicID, Reason: enums.CancellationRequestReasonChangeOfPlans,
	})
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	f.requestID = v.Cancellation.Request.PublicID
	f.pending = &e.mustOrder(t, users[1], e.mustHold(t, users[1], leg(f.trip, "2A"))).Bookings[0]
	rt := e.paidOn(t, users[2], leg(f.trip, "3A"), leg(f.other, "3A"))
	f.roundTrip, f.rtReturn = &rt.Bookings[0], &rt.Bookings[1]
	f.holdID = e.mustHold(t, users[3], leg(f.trip, "4A")).PublicID
	return f
}

// requireTripCancelled checks a booking ended cancelled by the trip cancel.
func (e *holdEnv) requireTripCancelled(t *testing.T, publicID string) models.Booking {
	t.Helper()
	b := e.bookingRow(t, publicID)
	if b.Status != enums.BookingStatusCancelled || b.CancellationReason == nil ||
		*b.CancellationReason != enums.CancellationReasonTripCancelled || b.CancelledAt == nil {
		t.Errorf("booking %s status %s reason %v at %v, want cancelled trip_cancelled", publicID, b.Status, b.CancellationReason, b.CancelledAt)
	}
	return b
}

// requireOrderTripCancelled checks an order ended cancelled by the trip cancel.
func (e *holdEnv) requireOrderTripCancelled(t *testing.T, publicID string) {
	t.Helper()
	o := e.orderRow(t, publicID)
	if o.Status != enums.OrderStatusCancelled || o.CancellationReason == nil ||
		*o.CancellationReason != enums.CancellationReasonTripCancelled || o.CancelledAt == nil {
		t.Errorf("order %s status %s reason %v at %v, want cancelled trip_cancelled", publicID, o.Status, o.CancellationReason, o.CancelledAt)
	}
}

// requireOneRefund checks the only booking_refunds row is bookingID's, from
// the payment, of amount.
func (e *holdEnv) requireOneRefund(t *testing.T, bookingID, paymentID uint, amount string) {
	t.Helper()
	rs := e.refundRows(t)
	if len(rs) != 1 || rs[0].BookingID != bookingID || rs[0].PaymentID != paymentID || rs[0].Amount.StringFixed(2) != amount {
		t.Fatalf("refunds = %+v, want one of %s on booking %d from payment %d", rs, amount, bookingID, paymentID)
	}
}

// cancelledEmails decodes the trip_cancelled outbox rows by booking id.
func (e *holdEnv) cancelledEmails(t *testing.T) map[uint][]mailer.TripCancelledData {
	t.Helper()
	out := map[uint][]mailer.TripCancelledData{}
	for _, r := range e.outbox(t) {
		if r.Kind != enums.EmailKindTripCancelled || r.BookingID == nil {
			t.Fatalf("unexpected outbox row %+v", r)
		}
		var d mailer.TripCancelledData
		if err := json.Unmarshal(r.Payload, &d); err != nil {
			t.Fatal(err)
		}
		out[*r.BookingID] = append(out[*r.BookingID], d)
	}
	return out
}

// requireEmail checks bookingPublicID has exactly one trip_cancelled email
// and that it is want (Link filled in from the booking).
func (e *holdEnv) requireEmail(t *testing.T, bookingPublicID string, want mailer.TripCancelledData) {
	t.Helper()
	got := e.cancelledEmails(t)[e.bookingRow(t, bookingPublicID).ID]
	if len(got) != 1 {
		t.Fatalf("booking %s emails = %d, want 1", want.Reference, len(got))
	}
	want.Link = "http://client.test/bookings/" + bookingPublicID
	if !reflect.DeepEqual(got[0], want) {
		t.Errorf("booking %s payload = %+v\nwant      %+v", want.Reference, got[0], want)
	}
}

// The cancelled trip as the emails of newPayEnv's outbound trip show it.
const (
	payOutRoute = "Chonburi (A) → Chonburi (B)"
	payOutDepTH = "ส. 12 ธ.ค. 2569 08:00 น."
	payOutDepEN = "Sat, 12 Dec 2026 08:00"
)

func TestCancelTrip_Full(t *testing.T) {
	e := newHoldEnv(t)
	f := e.cancelFixture(t)

	v, err := e.tripOps().CancelTrip(t.Context(), f.admin.ID, f.trip.PublicID)
	if err != nil {
		t.Fatalf("CancelTrip: %v", err)
	}
	if v.Status != enums.TripStatusCancelled || v.UnfinishedCancel != 0 || !v.ScheduleOverride || v.Cancellable {
		t.Fatalf("view = %+v", v)
	}
	tr := e.tripRow(t, f.trip.ID)
	if tr.Status != enums.TripStatusCancelled || !tr.ScheduleOverride {
		t.Errorf("trip status %s override %v", tr.Status, tr.ScheduleOverride)
	}

	now := e.clk.Now()
	// Each paid booking on the trip is refunded its own total from its
	// order's payment, which stays succeeded.
	refunds := map[uint]models.BookingRefund{}
	for _, r := range e.refundRows(t) {
		refunds[r.BookingID] = r
	}
	if len(refunds) != 2 {
		t.Fatalf("refund rows = %+v, want 2", e.refundRows(t))
	}
	for _, b := range []*OrderBookingView{f.paid, f.roundTrip} {
		row := e.requireTripCancelled(t, b.PublicID)
		r, ok := refunds[row.ID]
		if !ok || r.Amount.StringFixed(2) != "650.00" {
			t.Errorf("booking %s refund = %+v, want 650.00", b.Reference, r)
		}
		var p models.Payment
		if err := e.db.First(&p, r.PaymentID).Error; err != nil {
			t.Fatal(err)
		}
		if p.OrderID != row.OrderID || p.Status != enums.PaymentStatusSucceeded {
			t.Errorf("booking %s refunded from payment %+v, want its order's, still succeeded", b.Reference, p)
		}
		tickets := e.ticketsOf(t, b.PublicID)
		if len(tickets) == 0 {
			t.Errorf("booking %s has no tickets", b.Reference)
		}
		for _, tk := range tickets {
			if tk.Status != enums.TicketStatusCancelled {
				t.Errorf("ticket %s = %s, want cancelled", tk.PublicID, tk.Status)
			}
		}
	}
	// The round trip's return booking runs on another trip and stays.
	if row := e.bookingRow(t, f.rtReturn.PublicID); row.Status != enums.BookingStatusConfirmed {
		t.Errorf("return booking = %s, want confirmed", row.Status)
	}
	if st := e.seatStates(t, f.other, now, "3A")["3A"]; st != enums.SeatStateBooked {
		t.Errorf("return booking's seat 3A = %s, want booked", st)
	}
	e.requireTripCancelled(t, f.pending.PublicID)
	if got := e.seatsOf(t, f.trip, e.holdOfBooking(t, f.pending.PublicID).ID); len(got) != 0 {
		t.Errorf("pending booking still holds %v", got)
	}
	for seat, st := range e.seatStates(t, f.trip, now, "1A", "2A", "3A", "4A") {
		if st != enums.SeatStateAvailable {
			t.Errorf("trip seat %s = %s, want available", seat, st)
		}
	}
	if h := e.holdRow(t, f.holdID); h.Status != enums.HoldStatusReleased {
		t.Errorf("hold = %s, want released", h.Status)
	}
	if r := e.requestRow(t, f.requestID); r.Status != enums.CancellationRequestStatusApproved ||
		r.DecidedBy == nil || *r.DecidedBy != f.admin.ID {
		t.Errorf("request %s by %v, want approved by the admin", r.Status, r.DecidedBy)
	}

	if n := len(e.outbox(t)); n != 3 {
		t.Fatalf("outbox = %d rows, want 3", n)
	}
	route, th, en := "Chonburi (A) → Chonburi (B)", "อา. 13 ธ.ค. 2569 08:00 น.", "Sun, 13 Dec 2026 08:00"
	for publicID, w := range map[string]mailer.TripCancelledData{
		f.paid.PublicID:      {Reference: f.paid.Reference, Paid: true, Refund: "650.00"},
		f.pending.PublicID:   {Reference: f.pending.Reference},
		f.roundTrip.PublicID: {Reference: f.roundTrip.Reference, Paid: true, Refund: "650.00"},
	} {
		w.Route, w.RouteEN, w.DepartureTH, w.DepartureEN = route, route, th, en
		e.requireEmail(t, publicID, w)
	}
}

// Review Focus 4, paid order: cancelling the outbound trip cancels and
// refunds only the outbound booking (its own 1300.00); the return booking
// keeps its tickets and seats, and one email goes out, for the outbound.
func TestCancelTrip_PaidRoundTripCancelsOnlyThatBooking(t *testing.T) {
	e := newPayEnv(t)
	p := e.payOrder(t)
	admin := e.admin(t, "Admin", "admin@example.com")
	out, ret := e.bk1, e.retBooking()

	if _, err := e.tripOps().CancelTrip(t.Context(), admin.ID, e.out.PublicID); err != nil {
		t.Fatalf("CancelTrip: %v", err)
	}

	outRow := e.requireTripCancelled(t, out.PublicID)
	pr := e.paymentRow(t, p.PublicID)
	if pr.Status != enums.PaymentStatusSucceeded || pr.Amount.StringFixed(2) != "2600.00" {
		t.Errorf("payment %s %s, want succeeded 2600.00", pr.Status, pr.Amount.StringFixed(2))
	}
	e.requireOneRefund(t, outRow.ID, pr.ID, "1300.00")
	for _, tk := range e.ticketsOf(t, out.PublicID) {
		if tk.Status != enums.TicketStatusCancelled {
			t.Errorf("outbound ticket %s = %s, want cancelled", tk.PublicID, tk.Status)
		}
	}
	for seat, st := range e.seatStates(t, e.out, e.clk.Now(), "1A", "1B") {
		if st != enums.SeatStateAvailable {
			t.Errorf("outbound seat %s = %s, want available", seat, st)
		}
	}
	if o := e.orderRow(t, e.order.PublicID); o.Status != enums.OrderStatusPaid {
		t.Errorf("order = %s, want paid", o.Status)
	}
	requireBookingKept(t, &reviewEnv{payEnv: e}, ret, e.ret, "2A", "2B")

	if n := len(e.outbox(t)); n != 1 {
		t.Fatalf("outbox = %d rows, want 1", n)
	}
	e.requireEmail(t, out.PublicID, mailer.TripCancelledData{
		Reference: out.Reference, Route: payOutRoute, RouteEN: payOutRoute, DepartureTH: payOutDepTH, DepartureEN: payOutDepEN,
		Paid: true, Refund: "1,300.00",
	})
}

// Review Focus 4, pending order: cancelling the outbound trip cancels the
// whole order and both bookings, frees the seats on both trips, emails each
// booking, and the attempt's later success ends refunded.
func TestCancelTrip_PendingOrderCancelledWhole(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	admin := e.admin(t, "Admin", "admin@example.com")
	out, ret := e.bk1, e.retBooking()

	if _, err := e.tripOps().CancelTrip(t.Context(), admin.ID, e.out.PublicID); err != nil {
		t.Fatalf("CancelTrip: %v", err)
	}

	e.requireOrderTripCancelled(t, e.order.PublicID)
	e.requireTripCancelled(t, out.PublicID)
	e.requireTripCancelled(t, ret.PublicID)
	now := e.clk.Now()
	for trip, seats := range e.heldSeats() {
		for seat, st := range e.seatStates(t, trip, now, seats...) {
			if st != enums.SeatStateAvailable {
				t.Errorf("seat %s = %s, want available", seat, st)
			}
		}
	}

	// Both bookings read trip_cancelled, but only the outbound's own trip was
	// cancelled: every read says which (booking, list item, order booking).
	requireTripCancelledFact(t, e, map[string]bool{out.PublicID: true, ret.PublicID: false})
	// Only the return names the booking whose trip was cancelled (read and list).
	requireCancelledWith(t, e, map[string]*CancelledWithView{out.PublicID: nil,
		ret.PublicID: {PublicID: out.PublicID, Reference: out.Reference}}, e.out.PublicID)

	if n := len(e.outbox(t)); n != 2 {
		t.Fatalf("outbox = %d rows, want 2 (one per booking)", n)
	}
	e.requireEmail(t, out.PublicID, mailer.TripCancelledData{
		Reference: out.Reference, Route: payOutRoute, RouteEN: payOutRoute, DepartureTH: payOutDepTH, DepartureEN: payOutDepEN,
		PaymentPending: true, AlsoCancelled: []string{ret.Reference},
	})
	e.requireEmail(t, ret.PublicID, mailer.TripCancelledData{
		Reference: ret.Reference, Route: payOutRoute, RouteEN: payOutRoute, DepartureTH: payOutDepTH, DepartureEN: payOutDepEN,
		PaymentPending: true, CancelledWith: out.Reference,
	})

	e.clk.Advance(payDelay)
	e.callback(t, e.pay, successCallback(p), "refunded")
	if n := e.count(t, "tickets"); n != 0 {
		t.Errorf("tickets = %d, want none", n)
	}
	if rs := e.refundRows(t); len(rs) != 0 {
		t.Errorf("booking refunds = %+v, want none (the attempt itself is refunded)", rs)
	}
	e.requireOrderTripCancelled(t, e.order.PublicID)
	if n := len(e.outbox(t)); n != 2 {
		t.Errorf("outbox after the callback = %d, want 2", n)
	}
}

// A round-trip order the customer cancelled before paying is not "cancelled
// with its order", even once the other booking's trip is cancelled later:
// its reason stays customer, so neither read names the other booking.
func TestCancelTrip_CustomerCancelledOrderNamesNoOther(t *testing.T) {
	e := newPayEnv(t)
	admin := e.admin(t, "Admin", "admin@example.com")
	out, ret := e.bk1, e.retBooking()

	if _, err := e.ord.CancelOrder(t.Context(), e.user.ID, e.order.PublicID); err != nil {
		t.Fatalf("CancelOrder: %v", err)
	}
	e.clk.Advance(time.Minute)
	if _, err := e.tripOps().CancelTrip(t.Context(), admin.ID, e.out.PublicID); err != nil {
		t.Fatalf("CancelTrip: %v", err)
	}

	for _, b := range e.orderBookings(t, e.order.PublicID) {
		if b.CancellationReason == nil || *b.CancellationReason != enums.CancellationReasonCustomer {
			t.Errorf("booking %s reason = %v, want customer", b.Reference, b.CancellationReason)
		}
	}
	// The other booking's trip really is cancelled now, so only the reason
	// keeps cancelledWith nil.
	if v := e.getBooking(t, out.PublicID); !v.TripCancelled {
		t.Fatalf("booking %s TripCancelled = false, want true", v.Reference)
	}
	listed := 0
	for _, it := range e.list(t, enums.BookingTabHistory) {
		if it.PublicID == out.PublicID || it.PublicID == ret.PublicID {
			listed++
		}
	}
	if listed != 2 {
		t.Fatalf("history lists %d of the 2 bookings", listed)
	}
	requireCancelledWith(t, e, map[string]*CancelledWithView{out.PublicID: nil, ret.PublicID: nil}, e.out.PublicID)
}

// requireCancelledWith checks CancelledWith on the booking read and the
// history list item: nil where want is nil, else want's id and reference
// with a cancelled leg on tripID.
func requireCancelledWith(t *testing.T, e *payEnv, want map[string]*CancelledWithView, tripID string) {
	t.Helper()
	check := func(where string, got *CancelledWithView, w *CancelledWithView) {
		t.Helper()
		switch {
		case w == nil && got != nil:
			t.Errorf("%s CancelledWith = %+v, want nil", where, got)
		case w != nil && (got == nil || got.PublicID != w.PublicID || got.Reference != w.Reference ||
			got.Leg.TripPublicID != tripID || !got.Leg.TripCancelled):
			t.Errorf("%s CancelledWith = %+v, want %s on trip %s", where, got, w.Reference, tripID)
		}
	}
	for id, w := range want {
		v, err := e.bk.GetBooking(t.Context(), e.user.ID, id)
		if err != nil {
			t.Fatal(err)
		}
		check("booking "+v.Reference, v.CancelledWith, w)
	}
	for _, it := range e.list(t, enums.BookingTabHistory) {
		if w, ok := want[it.PublicID]; ok {
			check("list item "+it.Reference, it.CancelledWith, w)
		}
	}
}

// requireTripCancelledFact checks TripCancelled on the booking read, the
// history list item and the order's booking for each booking of e's order.
func requireTripCancelledFact(t *testing.T, e *payEnv, want map[string]bool) {
	t.Helper()
	for id, w := range want {
		v, err := e.bk.GetBooking(t.Context(), e.user.ID, id)
		if err != nil {
			t.Fatal(err)
		}
		if v.TripCancelled != w {
			t.Errorf("booking %s TripCancelled = %v, want %v", v.Reference, v.TripCancelled, w)
		}
	}
	listed := 0
	for _, tab := range []enums.BookingTab{enums.BookingTabUpcoming, enums.BookingTabHistory} {
		for _, it := range e.list(t, tab) {
			if w, ok := want[it.PublicID]; ok {
				listed++
				if it.TripCancelled != w {
					t.Errorf("list item %s TripCancelled = %v, want %v", it.Reference, it.TripCancelled, w)
				}
			}
		}
	}
	if listed != len(want) {
		t.Errorf("listed %d of %d bookings", listed, len(want))
	}
	o, err := e.ord.GetOrder(t.Context(), e.user.ID, e.order.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range o.Bookings {
		if b.TripCancelled != want[b.PublicID] {
			t.Errorf("order booking %s TripCancelled = %v, want %v", b.Reference, b.TripCancelled, want[b.PublicID])
		}
		if b.CancellationReason == nil || *b.CancellationReason != enums.CancellationReasonTripCancelled {
			t.Errorf("order booking %s CancellationReason = %v, want trip_cancelled", b.Reference, b.CancellationReason)
		}
	}
}

func TestCancelPreview_Counts(t *testing.T) {
	e := newHoldEnv(t)
	f := e.cancelFixture(t)
	p, err := e.tripOps().CancelPreview(t.Context(), f.trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	want := CancelPreview{Paid: 2, Pending: 1, LiveHolds: 1, PendingRequests: 1, Emails: 3}
	if *p != want {
		t.Fatalf("preview = %+v, want %+v", *p, want)
	}

	// An expired pending booking and a lapsed request count for nothing.
	e.clk.Advance(holdTTL + time.Second)
	p, err = e.tripOps().CancelPreview(t.Context(), f.trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	want = CancelPreview{Paid: 2, Pending: 0, LiveHolds: 0, PendingRequests: 1, Emails: 2}
	if *p != want {
		t.Fatalf("after deadlines preview = %+v, want %+v", *p, want)
	}
	e.setClock(f.trip.DepartureAt)
	p, err = e.tripOps().CancelPreview(t.Context(), f.trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if p.PendingRequests != 0 || !p.Overdue {
		t.Fatalf("at departure preview = %+v, want the request lapsed and overdue", *p)
	}

	if _, err := e.tripOps().CancelPreview(t.Context(), id.New()); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Fatalf("unknown trip err = %v", err)
	}
}

// A paid round trip counts one booking on each of its trips; the other
// booking of a pending round-trip order is cancelled with it and gets an
// email of its own.
func TestCancelPreview_CountsBookingsNotRoundTrips(t *testing.T) {
	e := newHoldEnv(t)
	out, ret := e.roundTripTrips(t)
	users := e.customers(t, 3)
	e.paidOn(t, users[0], leg(out, "1A"), leg(ret, "1A"))
	e.paidOn(t, users[1], leg(out, "2A"))
	preview := func(trip *models.Trip) CancelPreview {
		t.Helper()
		p, err := e.tripOps().CancelPreview(t.Context(), trip.PublicID)
		if err != nil {
			t.Fatal(err)
		}
		return *p
	}
	if got, want := preview(out), (CancelPreview{Paid: 2, Emails: 2}); got != want {
		t.Fatalf("out preview = %+v, want %+v", got, want)
	}
	if got, want := preview(ret), (CancelPreview{Paid: 1, Emails: 1}); got != want {
		t.Fatalf("ret preview = %+v, want %+v", got, want)
	}

	e.mustOrder(t, users[2], e.mustHold(t, users[2], leg(out, "3A"), leg(ret, "3A")))
	if got, want := preview(out), (CancelPreview{Paid: 2, Pending: 1, Emails: 4}); got != want {
		t.Fatalf("out preview with a pending round trip = %+v, want %+v", got, want)
	}
}

func TestCancelTrip_DepartedRefused(t *testing.T) {
	e := newHoldEnv(t)
	admin := e.admin(t, "Admin", "admin@example.com")
	for _, st := range []enums.TripStatus{enums.TripStatusDeparted, enums.TripStatusCompleted} {
		trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(-time.Hour))
		mustExecUC(t, e.db, "UPDATE trips SET status = ? WHERE id = ?", st, trip.ID)
		_, err := e.tripOps().CancelTrip(t.Context(), admin.ID, trip.PublicID)
		wantAppErr(t, err, apperror.ErrTripNotCancellable)
		if got := e.tripRow(t, trip.ID); got.Status != st || got.ScheduleOverride {
			t.Errorf("%s trip changed to %s override %v", st, got.Status, got.ScheduleOverride)
		}
	}
	if _, err := e.tripOps().CancelTrip(t.Context(), admin.ID, id.New()); !errors.Is(err, apperror.ErrTripNotFound) {
		t.Fatalf("unknown trip err = %v", err)
	}
}

func TestCancelTrip_OverdueAllowed(t *testing.T) {
	e := newHoldEnv(t)
	admin := e.admin(t, "Admin", "admin@example.com")
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(-30*time.Minute))
	p, err := e.tripOps().CancelPreview(t.Context(), trip.PublicID)
	if err != nil || !p.Overdue {
		t.Fatalf("preview = %+v, %v, want overdue", p, err)
	}
	v, err := e.tripOps().CancelTrip(t.Context(), admin.ID, trip.PublicID)
	if err != nil || v.Status != enums.TripStatusCancelled {
		t.Fatalf("CancelTrip = %+v, %v", v, err)
	}
}

// failOnceBookings fails the first LockByOrder of one order, the first
// booking lock of that order's cancel pass.
type failOnceBookings struct {
	repository.BookingRepository
	target uint
	fired  atomic.Bool
}

func (f *failOnceBookings) LockByOrder(ctx context.Context, orderID uint) ([]models.Booking, error) {
	if orderID == f.target && f.fired.CompareAndSwap(false, true) {
		return nil, errors.New("connection reset")
	}
	return f.BookingRepository.LockByOrder(ctx, orderID)
}

// Review Focus 2: a pass that fails leaves its booking live, the trip page
// reports it, and a re-run finishes it without a second email to anyone.
func TestCancelTrip_RerunIsIdempotent(t *testing.T) {
	e := newHoldEnv(t)
	admin := e.admin(t, "Admin", "admin@example.com")
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(72*time.Hour))
	users := e.customers(t, 2)
	first := e.paidOn(t, users[0], leg(trip, "1A")).Bookings[0]
	secondOrder := e.mustOrder(t, users[1], e.mustHold(t, users[1], leg(trip, "2A")))
	second := secondOrder.Bookings[0]

	deps := e.tripOpsDeps()
	deps.Bookings = &failOnceBookings{BookingRepository: deps.Bookings, target: e.orderRow(t, secondOrder.PublicID).ID}
	uc := NewTripOpsUsecase(deps)

	v, err := uc.CancelTrip(t.Context(), admin.ID, trip.PublicID)
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	if v.UnfinishedCancel != 1 || v.Status != enums.TripStatusCancelled {
		t.Fatalf("first run view: status %s unfinished %d, want cancelled with 1", v.Status, v.UnfinishedCancel)
	}
	e.requireTripCancelled(t, first.PublicID)
	if s := e.bookingRow(t, second.PublicID).Status; s != enums.BookingStatusPendingPayment {
		t.Fatalf("second booking = %s, want still pending", s)
	}
	if n := len(e.outbox(t)); n != 1 {
		t.Fatalf("after the first run outbox = %d, want 1", n)
	}

	v, err = uc.CancelTrip(t.Context(), admin.ID, trip.PublicID)
	if err != nil {
		t.Fatalf("re-run: %v", err)
	}
	if v.UnfinishedCancel != 0 {
		t.Fatalf("re-run unfinished = %d", v.UnfinishedCancel)
	}
	e.requireTripCancelled(t, second.PublicID)
	e.requireOrderTripCancelled(t, secondOrder.PublicID)
	emails := e.cancelledEmails(t)
	if n := len(e.outbox(t)); n != 2 || len(emails) != 2 {
		t.Fatalf("after the re-run outbox = %d rows over %d bookings, want 2 and 2", n, len(emails))
	}
	if n := len(e.refundRows(t)); n != 1 {
		t.Fatalf("after the re-run refunds = %d, want 1", n)
	}

	// A third run finds nothing left and sends or refunds nothing.
	if _, err := uc.CancelTrip(t.Context(), admin.ID, trip.PublicID); err != nil {
		t.Fatal(err)
	}
	if n := len(e.outbox(t)); n != 2 {
		t.Fatalf("after a third run outbox = %d, want 2", n)
	}
	if n := len(e.refundRows(t)); n != 1 {
		t.Fatalf("after a third run refunds = %d, want 1", n)
	}
}

func TestCancelTrip_KeepsSlotDayEmpty(t *testing.T) {
	e := newHoldEnv(t)
	admin := e.admin(t, "Admin", "admin@example.com")
	slot := e.cat.Schedule(t, e.cat.RouteAB, e.cat.Buses[3], "10:00", 120, []int{1, 2, 3, 4, 5, 6, 7}, "650", true)
	gen := NewTripScheduleUsecase(TripScheduleDeps{
		Tx: e.db, Schedules: repository.NewTripScheduleRepository(e.db), Trips: repository.NewTripRepository(e.db),
		Seats: repository.NewTripSeatRepository(e.db), Buses: repository.NewBusRepository(e.db),
		Routes: repository.NewRouteRepository(e.db), Clock: e.clk.Now,
	})
	if res, err := gen.GenerateSchedule(t.Context(), slot.ID, holdNow, 2); err != nil || res.Created != 3 {
		t.Fatalf("generate = %+v, %v", res, err)
	}
	var day models.Trip // 11 Dec
	if err := e.db.Where("schedule_id = ? AND departure_at = ?", slot.ID, holdNow.Add(26*time.Hour)).First(&day).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := e.tripOps().CancelTrip(t.Context(), admin.ID, day.PublicID); err != nil {
		t.Fatal(err)
	}
	got := e.tripRow(t, day.ID)
	if got.ScheduleID == nil || *got.ScheduleID != slot.ID || got.ServiceDate == nil {
		t.Fatalf("cancelled trip lost its slot-day key: schedule %v date %v", got.ScheduleID, got.ServiceDate)
	}
	if res, err := gen.GenerateSchedule(t.Context(), slot.ID, holdNow, 2); err != nil || res.Created != 0 {
		t.Fatalf("regenerate = %+v, %v, want nothing created", res, err)
	}
	var n int64
	if err := e.db.Model(&models.Trip{}).Where("schedule_id = ?", slot.ID).Count(&n).Error; err != nil || n != 3 {
		t.Fatalf("slot trips = %d, %v, want 3", n, err)
	}
}

// pausingLiveIDs pauses CancelTrip after the trip is marked cancelled and
// before any booking pass.
type pausingLiveIDs struct {
	repository.BookingRepository
	g *gate
}

func (p *pausingLiveIDs) LiveIDsByTrip(ctx context.Context, tripID uint, now time.Time) ([]uint, error) {
	p.g.wait()
	return p.BookingRepository.LiveIDsByTrip(ctx, tripID, now)
}

// pausingScheduled pauses the payment callback at its trip check, made under
// the seat lock (users, hold, order, bookings, payment and trip_seats are
// held).
type pausingScheduled struct {
	repository.TripRepository
	g *gate
}

func (p *pausingScheduled) IsStillScheduled(ctx context.Context, tripID uint) (bool, error) {
	p.g.wait()
	return p.TripRepository.IsStillScheduled(ctx, tripID)
}

// pausingRequests pauses a booking pass once it holds the users, hold,
// order and booking rows.
type pausingRequests struct {
	repository.CancellationRequestRepository
	g *gate
}

func (p *pausingRequests) FindPendingByBookingForUpdate(ctx context.Context, bookingID uint) (*models.CancellationRequest, error) {
	p.g.wait()
	return p.CancellationRequestRepository.FindPendingByBookingForUpdate(ctx, bookingID)
}

// requireRaceOutcome checks the only allowed end states of a trip cancel of
// the outbound trip and a success callback on a pending round-trip order,
// and returns the payment's status. Either the cancel reached the order
// first (the attempt refunded, the order and both bookings cancelled, every
// seat free, two emails) or the payment did (the attempt succeeded, only the
// outbound booking cancelled and refunded its own 1300.00, the return
// booking kept, one email). The customer is refunded exactly once.
func requireRaceOutcome(t *testing.T, e *payEnv, p *PaymentView) enums.PaymentStatus {
	t.Helper()
	out, ret := e.bk1, e.retBooking()
	outRow := e.requireTripCancelled(t, out.PublicID)
	for seat, st := range e.seatStates(t, e.out, e.clk.Now(), "1A", "1B") {
		if st != enums.SeatStateAvailable {
			t.Errorf("outbound seat %s = %s, want available", seat, st)
		}
	}
	for _, tk := range e.ticketsOf(t, out.PublicID) {
		if tk.Status != enums.TicketStatusCancelled {
			t.Errorf("outbound ticket %s = %s, want cancelled", tk.PublicID, tk.Status)
		}
	}
	emails := e.cancelledEmails(t)
	outMail := emails[outRow.ID]
	pr := e.paymentRow(t, p.PublicID)
	switch pr.Status {
	case enums.PaymentStatusRefunded:
		e.requireOrderTripCancelled(t, e.order.PublicID)
		e.requireTripCancelled(t, ret.PublicID)
		for seat, st := range e.seatStates(t, e.ret, e.clk.Now(), "2A", "2B") {
			if st != enums.SeatStateAvailable {
				t.Errorf("return seat %s = %s, want available", seat, st)
			}
		}
		if n := e.count(t, "tickets"); n != 0 {
			t.Errorf("tickets = %d, want none", n)
		}
		if rs := e.refundRows(t); len(rs) != 0 {
			t.Errorf("booking refunds = %+v, want none", rs)
		}
		retMail := emails[e.bookingRow(t, ret.PublicID).ID]
		if len(e.outbox(t)) != 2 || len(outMail) != 1 || len(retMail) != 1 {
			t.Fatalf("outbox = %d, outbound %d, return %d, want 2, 1, 1", len(e.outbox(t)), len(outMail), len(retMail))
		}
		if d := outMail[0]; d.Paid || !d.PaymentPending || !reflect.DeepEqual(d.AlsoCancelled, []string{ret.Reference}) {
			t.Errorf("outbound email = %+v, want payment pending, also cancelled %s", d, ret.Reference)
		}
		if d := retMail[0]; d.Paid || !d.PaymentPending || d.CancelledWith != out.Reference {
			t.Errorf("return email = %+v, want payment pending, cancelled with %s", d, out.Reference)
		}
	case enums.PaymentStatusSucceeded:
		e.requireOneRefund(t, outRow.ID, pr.ID, "1300.00")
		if o := e.orderRow(t, e.order.PublicID); o.Status != enums.OrderStatusPaid {
			t.Errorf("order = %s, want paid", o.Status)
		}
		requireBookingKept(t, &reviewEnv{payEnv: e}, ret, e.ret, "2A", "2B")
		if len(e.outbox(t)) != 1 || len(outMail) != 1 {
			t.Fatalf("outbox = %d, outbound %d, want 1 and 1", len(e.outbox(t)), len(outMail))
		}
		if d := outMail[0]; !d.Paid || d.Refund != "1,300.00" || len(d.AlsoCancelled) != 0 {
			t.Errorf("outbound email = %+v, want paid 1,300.00", d)
		}
	default:
		t.Fatalf("payment = %s, want refunded or succeeded", pr.Status)
	}
	return pr.Status
}

// Review Focus 1: a success callback racing a trip cancel of the outbound
// trip of a pending round-trip order. Whatever the order, the customer is
// refunded exactly once and never charged for a cancelled trip.
func TestCancelTrip_RacesPaymentSuccess(t *testing.T) {
	const blocked = 300 * time.Millisecond
	setup := func(t *testing.T) (*payEnv, *PaymentView, *models.User) {
		e := newPayEnv(t)
		return e, e.startPayment(t, enums.PaymentOutcomeSuccess, nil), e.admin(t, "Admin", "admin@example.com")
	}

	t.Run("cancel first", func(t *testing.T) {
		e, p, admin := setup(t)
		if _, err := e.tripOps().CancelTrip(t.Context(), admin.ID, e.trip.PublicID); err != nil {
			t.Fatal(err)
		}
		e.callback(t, e.pay, successCallback(p), "refunded")
		e.callback(t, e.pay, successCallback(p), "refunded") // a replay stays put
		if s := requireRaceOutcome(t, e, p); s != enums.PaymentStatusRefunded {
			t.Errorf("payment = %s, want refunded", s)
		}
	})

	t.Run("callback first", func(t *testing.T) {
		e, p, admin := setup(t)
		e.callback(t, e.pay, successCallback(p), "succeeded")
		if _, err := e.tripOps().CancelTrip(t.Context(), admin.ID, e.trip.PublicID); err != nil {
			t.Fatal(err)
		}
		e.callback(t, e.pay, successCallback(p), "succeeded") // a replay after the booking refund
		if s := requireRaceOutcome(t, e, p); s != enums.PaymentStatusSucceeded {
			t.Errorf("payment = %s, want succeeded", s)
		}
	})

	t.Run("callback between the trip mark and the booking pass", func(t *testing.T) {
		e, p, admin := setup(t)
		g := newGate(t)
		deps := e.tripOpsDeps()
		deps.Bookings = &pausingLiveIDs{BookingRepository: deps.Bookings, g: g}
		done := make(chan error, 1)
		go func() {
			_, err := NewTripOpsUsecase(deps).CancelTrip(context.Background(), admin.ID, e.trip.PublicID)
			done <- err
		}()
		<-g.paused // the trip is cancelled; no booking pass has run
		if st := e.tripRow(t, e.trip.ID).Status; st != enums.TripStatusCancelled {
			t.Fatalf("trip = %s at the pause", st)
		}
		e.callback(t, e.pay, successCallback(p), "refunded")
		g.Release()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if s := requireRaceOutcome(t, e, p); s != enums.PaymentStatusRefunded {
			t.Errorf("payment = %s, want refunded", s)
		}
	})

	t.Run("callback holds the seat lock", func(t *testing.T) {
		e, p, admin := setup(t)
		g := newGate(t)
		pay := NewPaymentUsecase(PaymentDeps{
			Tx: e.db, Users: repository.NewUserRepository(e.db),
			Trips: &pausingScheduled{TripRepository: repository.NewTripRepository(e.db), g: g},
			Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
			Orders:   repository.NewOrderRepository(e.db),
			Bookings: repository.NewBookingRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
			Tickets: repository.NewTicketRepository(e.db), Clock: e.clk.Now, CallbackDelay: payDelay, Log: zap.NewNop(),
		})
		cb := make(chan string, 1)
		go func() {
			s, err := pay.HandleCallback(context.Background(), successCallback(p))
			if err != nil {
				s = err.Error()
			}
			cb <- s
		}()
		<-g.paused
		done := make(chan error, 1)
		go func() {
			_, err := e.tripOps().CancelTrip(context.Background(), admin.ID, e.trip.PublicID)
			done <- err
		}()
		select {
		case err := <-done:
			t.Fatalf("cancel finished while the callback held the seat lock: %v", err)
		case <-time.After(blocked):
		}
		g.Release()
		if s := <-cb; s != "succeeded" {
			t.Fatalf("callback = %q", s)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if s := requireRaceOutcome(t, e, p); s != enums.PaymentStatusSucceeded {
			t.Errorf("payment = %s, want succeeded", s)
		}
	})

	t.Run("booking pass holds the order lock", func(t *testing.T) {
		e, p, admin := setup(t)
		g := newGate(t)
		deps := e.tripOpsDeps()
		deps.CancellationRequests = &pausingRequests{CancellationRequestRepository: deps.CancellationRequests, g: g}
		done := make(chan error, 1)
		go func() {
			_, err := NewTripOpsUsecase(deps).CancelTrip(context.Background(), admin.ID, e.trip.PublicID)
			done <- err
		}()
		<-g.paused
		cb := make(chan string, 1)
		go func() {
			s, err := e.pay.HandleCallback(context.Background(), successCallback(p))
			if err != nil {
				s = err.Error()
			}
			cb <- s
		}()
		select {
		case s := <-cb:
			t.Fatalf("callback finished while the pass held the order lock: %q", s)
		case <-time.After(blocked):
		}
		g.Release()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if s := <-cb; s != "refunded" {
			t.Fatalf("callback = %q", s)
		}
		if s := requireRaceOutcome(t, e, p); s != enums.PaymentStatusRefunded {
			t.Errorf("payment = %s, want refunded", s)
		}
	})

	t.Run("free race", func(t *testing.T) {
		outcomes := map[string]int{}
		for i := range 8 {
			e, p, admin := setup(t)
			startTogether(2, func(int) {
				if err := e.db.Exec("SELECT pg_sleep(0.005)").Error; err != nil {
					t.Error(err)
				}
			})
			var status string
			var cbErr, cancelErr error
			startTogether(2, func(j int) {
				if j == 0 {
					status, cbErr = e.pay.HandleCallback(t.Context(), successCallback(p))
					return
				}
				time.Sleep(time.Duration(i%4) * 4 * time.Millisecond) // vary who locks first
				_, cancelErr = e.tripOps().CancelTrip(t.Context(), admin.ID, e.trip.PublicID)
			})
			if cbErr != nil || cancelErr != nil {
				t.Fatalf("run %d: callback %v, cancel %v", i, cbErr, cancelErr)
			}
			if got := requireRaceOutcome(t, e, p); string(got) != status {
				t.Fatalf("run %d: callback answered %q, payment is %s", i, status, got)
			}
			outcomes[status]++
		}
		t.Logf("callback results over 8 runs: %v", outcomes)
	})
}

// pausingSummary pauses CreateOrder at its first FindSummaryByID: the trip
// check has passed and the hold's seats are locked.
type pausingSummary struct {
	repository.TripRepository
	g *gate
}

func (p *pausingSummary) FindSummaryByID(ctx context.Context, tripID uint, now time.Time) (*repository.TripSummaryRow, error) {
	p.g.wait()
	return p.TripRepository.FindSummaryByID(ctx, tripID, now)
}

// An order whose trip check passed before the cancel holds its seat locks;
// the cancel's first step waits for it, so the booking passes see it and
// nothing is left live on the cancelled trip.
func TestCancelTrip_WaitsForInflightBooking(t *testing.T) {
	e := newHoldEnv(t)
	admin := e.admin(t, "Admin", "admin@example.com")
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(72*time.Hour))
	u := e.customer(t, "late@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A"))

	g := newGate(t)
	ord := NewOrderUsecase(BookingDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db),
		Trips: &pausingSummary{TripRepository: repository.NewTripRepository(e.db), g: g},
		Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
		Orders:   repository.NewOrderRepository(e.db),
		Bookings: repository.NewBookingRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
		Tickets: repository.NewTicketRepository(e.db), CancellationRequests: repository.NewCancellationRequestRepository(e.db),
		Clock: e.clk.Now,
	})
	ordered := make(chan error, 1)
	go func() {
		_, _, err := ord.CreateOrder(context.Background(), orderInput(u, hold))
		ordered <- err
	}()
	<-g.paused
	// The goroutine only reports through the channel: it may outlive a
	// failed test, and must not touch t then.
	type result struct {
		v   *TripOpsView
		err error
	}
	done := make(chan result, 1)
	go func() {
		v, err := e.tripOps().CancelTrip(context.Background(), admin.ID, trip.PublicID)
		done <- result{v, err}
	}()
	select {
	case <-done:
		t.Fatal("cancel finished while an order held the trip's seat lock")
	case <-time.After(300 * time.Millisecond):
	}
	g.Release()
	if err := <-ordered; err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	r := <-done
	if r.err != nil || r.v == nil || r.v.UnfinishedCancel != 0 {
		t.Fatalf("view = %+v, %v, want nothing unfinished", r.v, r.err)
	}
	var b models.Booking
	if err := e.db.Where("user_id = ?", u.ID).First(&b).Error; err != nil {
		t.Fatal(err)
	}
	e.requireTripCancelled(t, b.PublicID)
	if n := len(e.outbox(t)); n != 1 {
		t.Fatalf("outbox = %d, want 1", n)
	}
}

// TestCancelTrip_QueueShowsReason: the Admin queue shows a request settled by
// a trip cancel as approved, with the booking's reason trip_cancelled.
func TestCancelTrip_QueueShowsReason(t *testing.T) {
	e := newHoldEnv(t)
	f := e.cancelFixture(t)
	rv := e.reviewUC(e.clk.Now)
	list := func(tab enums.CancellationQueueTab) []CancellationQueueItem {
		t.Helper()
		res, err := rv.List(t.Context(), CancellationQueueInput{Tab: tab, Page: 1, PerPage: 10})
		if err != nil {
			t.Fatalf("List %s: %v", tab, err)
		}
		return res.Items
	}
	if items := list(enums.CancellationQueueTabPending); len(items) != 1 || items[0].CancellationReason != nil {
		t.Fatalf("pending before cancel = %+v, want one item with no booking reason", items)
	}

	if _, err := e.tripOps().CancelTrip(t.Context(), f.admin.ID, f.trip.PublicID); err != nil {
		t.Fatalf("CancelTrip: %v", err)
	}
	items := list(enums.CancellationQueueTabDecided)
	if len(items) != 1 {
		t.Fatalf("decided = %+v, want one item", items)
	}
	it := items[0]
	if it.Request.PublicID != f.requestID || it.Request.Status != enums.CancellationRequestStatusApproved ||
		it.CancellationReason == nil || *it.CancellationReason != enums.CancellationReasonTripCancelled {
		t.Errorf("decided item = %+v (reason %v), want approved with trip_cancelled", it, it.CancellationReason)
	}
}
