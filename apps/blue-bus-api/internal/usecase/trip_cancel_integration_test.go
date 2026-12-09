//go:build integration

package usecase

import (
	"context"
	"encoding/json"
	"errors"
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
// booking with a pending cancellation request, a pending booking, a paid
// round trip whose return runs on other, and a live hold.
type cancelFixture struct {
	trip, other               *models.Trip
	admin                     *models.User
	paid, roundTrip           *OrderBookingView
	pending                   *BookingView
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
	f.pending = e.mustBook(t, users[1], e.mustHold(t, users[1], leg(f.trip, "2A")))
	f.roundTrip = &e.paidOn(t, users[2], leg(f.trip, "3A"), leg(f.other, "3A")).Bookings[0]
	f.holdID = e.mustHold(t, users[3], leg(f.trip, "4A")).PublicID
	return f
}

// requireBookingCancelled checks a booking ended cancelled by the trip cancel.
func (e *holdEnv) requireTripCancelled(t *testing.T, publicID string) models.Booking {
	t.Helper()
	b := e.bookingRow(t, publicID)
	if b.Status != enums.BookingStatusCancelled || b.CancellationReason == nil ||
		*b.CancellationReason != enums.CancellationReasonTripCancelled || b.CancelledAt == nil {
		t.Errorf("booking %s status %s reason %v at %v, want cancelled trip_cancelled", publicID, b.Status, b.CancellationReason, b.CancelledAt)
	}
	return b
}

// paymentsOf lists a booking's attempts in id order.
func (e *holdEnv) paymentsOf(t *testing.T, bookingID uint) []models.Payment {
	t.Helper()
	var ps []models.Payment
	if err := e.db.Where("booking_id = ?", bookingID).Order("id").Find(&ps).Error; err != nil {
		t.Fatal(err)
	}
	return ps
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
	for _, b := range []*OrderBookingView{f.paid, f.roundTrip} {
		row := e.requireTripCancelled(t, b.PublicID)
		ps := e.paymentsOf(t, row.ID)
		if len(ps) != 1 || ps[0].Status != enums.PaymentStatusRefunded {
			t.Errorf("booking %s payments = %+v, want one refunded", b.Reference, ps)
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
	e.requireTripCancelled(t, f.pending.PublicID)
	if got := e.seatsOf(t, f.trip, e.holdOfBooking(t, f.pending.PublicID).ID); len(got) != 0 {
		t.Errorf("pending booking still holds %v", got)
	}
	for seat, st := range e.seatStates(t, f.trip, now, "1A", "2A", "3A", "4A") {
		if st != enums.SeatStateAvailable {
			t.Errorf("trip seat %s = %s, want available", seat, st)
		}
	}
	if st := e.seatStates(t, f.other, now, "3A")["3A"]; st != enums.SeatStateAvailable {
		t.Errorf("round trip's other leg 3A = %s, want available", st)
	}
	if h := e.holdRow(t, f.holdID); h.Status != enums.HoldStatusReleased {
		t.Errorf("hold = %s, want released", h.Status)
	}
	if r := e.requestRow(t, f.requestID); r.Status != enums.CancellationRequestStatusApproved ||
		r.DecidedBy == nil || *r.DecidedBy != f.admin.ID {
		t.Errorf("request %s by %v, want approved by the admin", r.Status, r.DecidedBy)
	}

	emails := e.cancelledEmails(t)
	if len(e.outbox(t)) != 3 || len(emails) != 3 {
		t.Fatalf("outbox = %d rows over %d bookings, want 3 and 3", len(e.outbox(t)), len(emails))
	}
	want := map[string]mailer.TripCancelledData{
		f.paid.PublicID:      {Reference: f.paid.Reference, Paid: true, Refund: "650.00"},
		f.pending.PublicID:   {Reference: f.pending.Reference},
		f.roundTrip.PublicID: {Reference: f.roundTrip.Reference, Paid: true, Refund: "1,300.00"},
	}
	for publicID, w := range want {
		got := emails[e.bookingRow(t, publicID).ID]
		if len(got) != 1 {
			t.Fatalf("booking %s emails = %d", w.Reference, len(got))
		}
		d := got[0]
		w.Route, w.DepartureTH, w.DepartureEN = "Chonburi (A) → Chonburi (B)", "อา. 13 ธ.ค. 2569 08:00 น.", "Sun, 13 Dec 2026 08:00"
		w.Link = "http://client.test/bookings/" + publicID
		if d != w {
			t.Errorf("payload = %+v\nwant      %+v", d, w)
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
	want := CancelPreview{Paid: 2, Pending: 1, LiveHolds: 1, PendingRequests: 1, RoundTrips: 1, Emails: 3}
	if *p != want {
		t.Fatalf("preview = %+v, want %+v", *p, want)
	}

	// An expired pending booking and a lapsed request count for nothing.
	e.clk.Advance(holdTTL + time.Second)
	p, err = e.tripOps().CancelPreview(t.Context(), f.trip.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	want = CancelPreview{Paid: 2, Pending: 0, LiveHolds: 0, PendingRequests: 1, RoundTrips: 1, Emails: 2}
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

// failOnceBookings fails the first FindByIDForUpdate of one booking, the
// first lock of that booking's cancel pass.
type failOnceBookings struct {
	repository.BookingRepository
	target uint
	fired  atomic.Bool
}

func (f *failOnceBookings) FindByIDForUpdate(ctx context.Context, id uint) (*models.Booking, error) {
	if id == f.target && f.fired.CompareAndSwap(false, true) {
		return nil, errors.New("connection reset")
	}
	return f.BookingRepository.FindByIDForUpdate(ctx, id)
}

// Review Focus 2: a pass that fails leaves its booking live, the trip page
// reports it, and a re-run finishes it without a second email to anyone.
func TestCancelTrip_RerunIsIdempotent(t *testing.T) {
	e := newHoldEnv(t)
	admin := e.admin(t, "Admin", "admin@example.com")
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(72*time.Hour))
	users := e.customers(t, 2)
	first := e.paidOn(t, users[0], leg(trip, "1A")).Bookings[0]
	second := e.mustBook(t, users[1], e.mustHold(t, users[1], leg(trip, "2A")))

	deps := e.tripOpsDeps()
	deps.Bookings = &failOnceBookings{BookingRepository: deps.Bookings, target: e.bookingRow(t, second.PublicID).ID}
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
	emails := e.cancelledEmails(t)
	if n := len(e.outbox(t)); n != 2 || len(emails) != 2 {
		t.Fatalf("after the re-run outbox = %d rows over %d bookings, want 2 and 2", n, len(emails))
	}

	// A third run finds nothing left and sends nothing.
	if _, err := uc.CancelTrip(t.Context(), admin.ID, trip.PublicID); err != nil {
		t.Fatal(err)
	}
	if n := len(e.outbox(t)); n != 2 {
		t.Fatalf("after a third run outbox = %d, want 2", n)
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
// the seat lock (users, hold, booking, payment and trip_seats are held).
type pausingScheduled struct {
	repository.TripRepository
	g *gate
}

func (p *pausingScheduled) IsStillScheduled(ctx context.Context, tripID uint) (bool, error) {
	p.g.wait()
	return p.TripRepository.IsStillScheduled(ctx, tripID)
}

// pausingRequests pauses a booking pass once it holds the users, hold and
// booking rows.
type pausingRequests struct {
	repository.CancellationRequestRepository
	g *gate
}

func (p *pausingRequests) FindPendingByBookingForUpdate(ctx context.Context, bookingID uint) (*models.CancellationRequest, error) {
	p.g.wait()
	return p.CancellationRequestRepository.FindPendingByBookingForUpdate(ctx, bookingID)
}

// requireRaceOutcome checks the only allowed end state of a trip cancel and a
// success callback on one pending booking: the booking cancelled by the trip
// cancel, the attempt refunded, the seats free, no valid ticket and exactly
// one email.
func requireRaceOutcome(t *testing.T, e *payEnv, p *PaymentView) mailer.TripCancelledData {
	t.Helper()
	b := e.requireTripCancelled(t, e.bk1.PublicID)
	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusRefunded {
		t.Errorf("payment = %s, want refunded", pr.Status)
	}
	for seat, st := range e.seatStates(t, e.trip, e.clk.Now(), "1A", "1B") {
		if st != enums.SeatStateAvailable {
			t.Errorf("seat %s = %s, want available", seat, st)
		}
	}
	for _, tk := range e.ticketsOf(t, e.bk1.PublicID) {
		if tk.Status != enums.TicketStatusCancelled {
			t.Errorf("ticket %s = %s, want cancelled", tk.PublicID, tk.Status)
		}
	}
	emails := e.cancelledEmails(t)[b.ID]
	if len(emails) != 1 || len(e.outbox(t)) != 1 {
		t.Fatalf("emails = %d (outbox %d), want exactly one", len(emails), len(e.outbox(t)))
	}
	return emails[0]
}

// Review Focus 1: a success callback racing a trip cancel for the same
// pending booking. Whatever the order, the booking ends cancelled with
// trip_cancelled and the attempt refunded, never succeeded or
// refund_required.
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
		if d := requireRaceOutcome(t, e, p); d.Paid || !d.PaymentPending {
			t.Errorf("email = %+v, want payment pending", d)
		}
	})

	t.Run("callback first", func(t *testing.T) {
		e, p, admin := setup(t)
		e.callback(t, e.pay, successCallback(p), "succeeded")
		if _, err := e.tripOps().CancelTrip(t.Context(), admin.ID, e.trip.PublicID); err != nil {
			t.Fatal(err)
		}
		e.callback(t, e.pay, successCallback(p), "refunded") // a replay after the refund
		if d := requireRaceOutcome(t, e, p); !d.Paid || d.Refund != "1,300.00" {
			t.Errorf("email = %+v, want paid 1,300.00", d)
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
		if d := requireRaceOutcome(t, e, p); d.Paid || !d.PaymentPending {
			t.Errorf("email = %+v, want payment pending", d)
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
		if d := requireRaceOutcome(t, e, p); !d.Paid {
			t.Errorf("email = %+v, want paid", d)
		}
	})

	t.Run("booking pass holds the booking lock", func(t *testing.T) {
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
			t.Fatalf("callback finished while the pass held the booking lock: %q", s)
		case <-time.After(blocked):
		}
		g.Release()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if s := <-cb; s != "refunded" {
			t.Fatalf("callback = %q", s)
		}
		if d := requireRaceOutcome(t, e, p); d.Paid || !d.PaymentPending {
			t.Errorf("email = %+v, want payment pending", d)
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
			if status != "succeeded" && status != "refunded" {
				t.Fatalf("run %d: callback = %q", i, status)
			}
			requireRaceOutcome(t, e, p)
			outcomes[status]++
		}
		t.Logf("callback results over 8 runs: %v", outcomes)
	})
}

// pausingSummary pauses CreateBooking at its first FindSummaryByID: the trip
// check has passed and the hold's seats are locked.
type pausingSummary struct {
	repository.TripRepository
	g *gate
}

func (p *pausingSummary) FindSummaryByID(ctx context.Context, tripID uint, now time.Time) (*repository.TripSummaryRow, error) {
	p.g.wait()
	return p.TripRepository.FindSummaryByID(ctx, tripID, now)
}

// A booking whose trip check passed before the cancel holds its seat locks;
// the cancel's first step waits for it, so the booking passes see it and
// nothing is left live on the cancelled trip.
func TestCancelTrip_WaitsForInflightBooking(t *testing.T) {
	e := newHoldEnv(t)
	admin := e.admin(t, "Admin", "admin@example.com")
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(72*time.Hour))
	u := e.customer(t, "late@example.com")
	hold := e.mustHold(t, u, leg(trip, "1A"))

	g := newGate(t)
	bk := NewBookingUsecase(BookingDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db),
		Trips: &pausingSummary{TripRepository: repository.NewTripRepository(e.db), g: g},
		Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
		Bookings: repository.NewBookingRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
		Tickets: repository.NewTicketRepository(e.db), CancellationRequests: repository.NewCancellationRequestRepository(e.db),
		Clock: e.clk.Now,
	})
	booked := make(chan error, 1)
	go func() {
		_, _, err := bk.CreateBooking(context.Background(), orderInput(u, hold))
		booked <- err
	}()
	<-g.paused
	done := make(chan *TripOpsView, 1)
	go func() {
		v, err := e.tripOps().CancelTrip(context.Background(), admin.ID, trip.PublicID)
		if err != nil {
			t.Error(err)
		}
		done <- v
	}()
	select {
	case <-done:
		t.Fatal("cancel finished while a booking held the trip's seat lock")
	case <-time.After(300 * time.Millisecond):
	}
	g.Release()
	if err := <-booked; err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	v := <-done
	if v == nil || v.UnfinishedCancel != 0 {
		t.Fatalf("view = %+v, want nothing unfinished", v)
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
