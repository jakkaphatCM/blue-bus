//go:build integration

package usecase

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/shopspring/decimal"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/config"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

// adminBookingUC builds the Admin booking usecase over the same
// dependencies as e.bk (no QR secret), so its Booking part can be compared
// with GetBookingAny. Its emails go to the real outbox.
func (e *holdEnv) adminBookingUC() AdminBookingUsecase {
	return NewAdminBookingUsecase(BookingDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
		Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
		Orders: repository.NewOrderRepository(e.db), Bookings: repository.NewBookingRepository(e.db),
		Payments: repository.NewPaymentRepository(e.db), Tickets: repository.NewTicketRepository(e.db),
		CancellationRequests: repository.NewCancellationRequestRepository(e.db),
		CheckIns:             repository.NewCheckInRepository(e.db),
		PaymentRefunds:       repository.NewPaymentRefundRepository(e.db), Clock: e.clk.Now,
	}, NewEmailEnqueuer(repository.NewEmailOutboxRepository(e.db), e.clk.Now, &config.Config{ClientURL: "http://client.test/"}))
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
	if res.Total != 2 || res.Page != 2 || res.PerPage != 1 || len(res.Items) != 1 {
		t.Fatalf("result = total %d page %d perPage %d items %d", res.Total, res.Page, res.PerPage, len(res.Items))
	}
	// Both bookings share created_at, so page 2 is the lower id: the outbound.
	it := res.Items[0]
	if it.PublicID != e.bk1.PublicID || it.Reference != e.bk1.Reference || it.Status != enums.AdminBookingStatusPendingPayment ||
		it.PaymentStatus != enums.PaymentStatusPending || it.Total.StringFixed(2) != "1300.00" ||
		it.CustomerName != e.user.Name || it.CustomerEmail != "pay@example.com" || it.MatchedPassenger != nil || it.HasPendingRequest {
		t.Errorf("item = %+v", it)
	}
	if it.Trip.TripPublicID != e.out.PublicID || it.Trip.Origin.Province == "" || it.Trip.Destination.Province == "" ||
		it.Trip.Origin.Address != "1 Main Road" || it.Trip.Destination.Address != "1 Main Road" {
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

// adminCancelNote is a note with surrounding blanks: Cancel stores it trimmed.
const adminCancelNote = "  ลูกค้าโทรแจ้งว่าเดินทางไม่ได้  "

func requireAdminBlocked(t *testing.T, err error, want enums.AdminCancelBlock) {
	t.Helper()
	if !errors.Is(err, apperror.ErrCancellationNotAllowed) {
		t.Fatalf("err = %v, want CANCELLATION_NOT_ALLOWED", err)
	}
	ae := asAppError(t, err)
	f := requireField(t, ae, "booking", "CANCELLATION_BLOCKED")
	if ae.Status != 409 || f.Params["reason"] != string(want) {
		t.Fatalf("status %d params %v, want 409 reason %s", ae.Status, f.Params, want)
	}
}

// adminCancelState is everything an Admin cancel may write for one booking.
type adminCancelState struct {
	Booking  models.Booking
	Tickets  []enums.TicketStatus
	Seats    map[string]enums.SeatState
	Refunds  []models.BookingRefund
	Payments []enums.PaymentStatus
	Requests []models.CancellationRequest
	Outbox   []models.EmailOutbox
}

func (e *holdEnv) adminCancelState(t *testing.T, bookingPublicID string, trip *models.Trip, seats ...string) adminCancelState {
	t.Helper()
	s := adminCancelState{
		Booking: e.bookingRow(t, bookingPublicID), Seats: e.seatStates(t, trip, e.clk.Now(), seats...),
		Refunds: e.refundRows(t), Outbox: e.outbox(t),
	}
	for _, tk := range e.ticketsOf(t, bookingPublicID) {
		s.Tickets = append(s.Tickets, tk.Status)
	}
	var ps []models.Payment
	if err := e.db.Order("id").Find(&ps).Error; err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		s.Payments = append(s.Payments, p.Status)
	}
	if err := e.db.Order("id").Find(&s.Requests).Error; err != nil {
		t.Fatal(err)
	}
	return s
}

// requireAdminCancelled checks the whole Admin cancel outcome of booking b
// (seats on trip) at the given time: booking, seats, tickets, one refund of
// its total, the payment still succeeded, and one email to its contact.
func requireAdminCancelled(t *testing.T, e *payEnv, admin *models.User, b *OrderBookingView, trip *models.Trip, at time.Time, seats ...string) {
	t.Helper()
	bk := e.bookingRow(t, b.PublicID)
	if bk.Status != enums.BookingStatusCancelled || bk.CancellationReason == nil || *bk.CancellationReason != enums.CancellationReasonAdmin ||
		bk.CancelledBy == nil || *bk.CancelledBy != admin.ID || bk.CancelledAt == nil || !sameMicros(*bk.CancelledAt, at) ||
		bk.CancellationNote == nil || *bk.CancellationNote != strings.TrimSpace(adminCancelNote) {
		t.Errorf("booking status %s reason %v by %v at %v note %v, want cancelled admin by %d at %s with the trimmed note",
			bk.Status, bk.CancellationReason, bk.CancelledBy, bk.CancelledAt, bk.CancellationNote, admin.ID, at)
	}
	for seat, st := range e.seatStates(t, trip, at, seats...) {
		if st != enums.SeatStateAvailable {
			t.Errorf("seat %s = %s, want available", seat, st)
		}
	}
	for _, tk := range e.ticketsOf(t, b.PublicID) {
		if tk.Status != enums.TicketStatusCancelled {
			t.Errorf("ticket %s = %s, want cancelled", tk.PublicID, tk.Status)
		}
	}
	ps := e.paymentRows(t)
	if len(ps) != 1 || ps[0].Status != enums.PaymentStatusSucceeded {
		t.Errorf("payments = %+v, want one succeeded", ps)
	}
	refunds := e.refundRows(t)
	if len(refunds) != 1 || refunds[0].BookingID != bk.ID || refunds[0].PaymentID != ps[0].ID ||
		!refunds[0].Amount.Equal(bk.Total) || !sameMicros(refunds[0].CreatedAt, at) {
		t.Errorf("refunds = %+v, want one of %s on booking %d at %s", refunds, bk.Total.StringFixed(2), bk.ID, at)
	}
	rows := e.outbox(t)
	if len(rows) != 1 {
		t.Fatalf("outbox = %d rows, want 1", len(rows))
	}
	row := rows[0]
	if row.Kind != enums.EmailKindBookingCancelledByAdmin || row.ToEmail != bk.ContactEmail || row.BookingID == nil || *row.BookingID != bk.ID {
		t.Errorf("outbox row kind %s to %q booking %v, want %s to %q booking %d",
			row.Kind, row.ToEmail, row.BookingID, enums.EmailKindBookingCancelledByAdmin, bk.ContactEmail, bk.ID)
	}
	var d mailer.BookingCancelledByAdminData
	if err := json.Unmarshal(row.Payload, &d); err != nil {
		t.Fatalf("payload: %v", err)
	}
	var dep time.Time
	if err := e.db.Raw("SELECT departure_at FROM trips WHERE id = ?", trip.ID).Scan(&dep).Error; err != nil {
		t.Fatal(err)
	}
	if d.Reference != bk.Reference || d.Refund != mailer.FormatBaht(bk.Total) || d.Link != "http://client.test/bookings/"+bk.PublicID ||
		!strings.Contains(d.Route, " → ") || d.DepartureTH != mailer.DateTimeTH(dep) || d.DepartureEN != mailer.DateTimeEN(dep) {
		t.Errorf("payload = %+v", d)
	}
	if strings.Contains(string(row.Payload), strings.TrimSpace(adminCancelNote)) || strings.Contains(strings.ToLower(string(row.Payload)), "note") {
		t.Errorf("payload carries the note: %s", row.Payload)
	}
}

func TestAdminCancel_Paid(t *testing.T) {
	e := newPayEnv(t)
	e.confirmedFarOut(t)
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	// created_at defaults to the database's now(), not the test clock: put
	// the order and its attempt on the test clock's timeline.
	mustExecUC(t, e.db, "UPDATE orders SET created_at = ? WHERE public_id = ?", holdNow, e.order.PublicID)
	mustExecUC(t, e.db, "UPDATE payments SET created_at = ?", holdNow)
	// The email names the route in Thai and in English (feature 28).
	mustExecUC(t, e.db, "UPDATE stations SET province = 'ชลบุรี'")
	mustExecUC(t, e.db, "UPDATE stations SET name_en = 'Alpha' WHERE id = ?", e.cat.StationA.ID)
	e.clk.Advance(time.Hour)
	at := e.clk.Now()

	v, err := e.adminBookingUC().Cancel(t.Context(), admin.ID, e.bk1.PublicID, adminCancelNote)
	if err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	requireAdminCancelled(t, e, admin, e.bk1, e.trip, at, "1A", "1B")
	var mail mailer.BookingCancelledByAdminData
	if err := json.Unmarshal(e.outbox(t)[0].Payload, &mail); err != nil {
		t.Fatal(err)
	}
	if mail.Route != "ชลบุรี (A) → ชลบุรี (B)" || mail.RouteEN != "Chon Buri (Alpha) → Chon Buri (B)" {
		t.Errorf("route = %q / %q", mail.Route, mail.RouteEN)
	}

	if v.Booking.Status != enums.BookingStatusCancelled || v.Booking.PaymentStatus != enums.PaymentStatusRefunded ||
		v.Booking.Refund == nil || v.Booking.Refund.Amount.StringFixed(2) != "1300.00" {
		t.Errorf("booking view = %+v", v.Booking)
	}
	if v.CancellationNote == nil || *v.CancellationNote != strings.TrimSpace(adminCancelNote) {
		t.Errorf("CancellationNote = %v", v.CancellationNote)
	}
	if v.AdminCancel.Allowed || v.AdminCancel.Reason == nil || *v.AdminCancel.Reason != enums.AdminCancelBlockNotConfirmed {
		t.Errorf("AdminCancel = %+v, want not_confirmed", v.AdminCancel)
	}
	actor := TimelineActor{Kind: enums.TimelineActorPerson, Name: "Admin Somsri", Role: enums.RoleAdmin}
	if v.CancelledBy == nil || *v.CancelledBy != actor {
		t.Errorf("CancelledBy = %+v, want %+v", v.CancelledBy, actor)
	}
	n := len(v.Timeline)
	if n < 2 {
		t.Fatalf("timeline = %v", timelineKinds(v.Timeline))
	}
	c, r := v.Timeline[n-2], v.Timeline[n-1]
	if c.Kind != enums.TimelineEventCancelled || c.Actor != actor || c.Data["reason"] != enums.CancellationReasonAdmin ||
		c.Data["note"] != strings.TrimSpace(adminCancelNote) || !sameMicros(c.At, at) {
		t.Errorf("second last event = %+v, want cancelled by the Admin with the note", c)
	}
	if r.Kind != enums.TimelineEventRefunded || r.Data["amount"] != "1300.00" || !sameMicros(r.At, at) {
		t.Errorf("last event = %+v, want refunded 1300.00", r)
	}
}

func TestAdminCancel_ApprovesPendingRequest(t *testing.T) {
	t.Run("pending", func(t *testing.T) {
		e := newReviewEnv(t)
		at := e.clk.Now()
		if _, err := e.adminBookingUC().Cancel(t.Context(), e.admin.ID, e.bk1.PublicID, adminCancelNote); err != nil {
			t.Fatalf("Cancel: %v", err)
		}
		requireAdminCancelled(t, e.payEnv, e.admin, e.bk1, e.trip, at, "1A", "1B")
		requireOneCancelTimestamp(t, e, at)
		r := e.requestRow(t, e.reqID)
		if r.Status != enums.CancellationRequestStatusApproved || r.DecidedBy == nil || *r.DecidedBy != e.admin.ID ||
			r.DecidedAt == nil || !sameMicros(*r.DecidedAt, at) || r.DecisionNote != nil {
			t.Errorf("request status %s by %v at %v note %v, want approved by %d", r.Status, r.DecidedBy, r.DecidedAt, r.DecisionNote, e.admin.ID)
		}
	})
	t.Run("lapsed on an overdue trip", func(t *testing.T) {
		e := newReviewEnv(t)
		e.setClock(cancelDeparture.Add(time.Minute)) // still scheduled: overdue
		before := e.adminCancelState(t, e.bk1.PublicID, e.trip, "1A", "1B")
		_, err := e.adminBookingUC().Cancel(t.Context(), e.admin.ID, e.bk1.PublicID, adminCancelNote)
		requireAdminBlocked(t, err, enums.AdminCancelBlockDeparted)
		if after := e.adminCancelState(t, e.bk1.PublicID, e.trip, "1A", "1B"); !reflect.DeepEqual(after, before) {
			t.Errorf("state changed:\n%+v\nwant\n%+v", after, before)
		}
		if r := e.requestRow(t, e.reqID); r.Status != enums.CancellationRequestStatusPending || r.DecidedBy != nil {
			t.Errorf("request status %s by %v, want stored pending", r.Status, r.DecidedBy)
		}
	})
}

func TestAdminCancel_Refused(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, e *payEnv)
		want  enums.AdminCancelBlock
	}{
		{"pending order", func(*testing.T, *payEnv) {}, enums.AdminCancelBlockNotConfirmed},
		{"already cancelled", func(t *testing.T, e *payEnv) {
			e.confirmedFarOut(t)
			admin := e.admin(t, "First Admin", "first@example.com")
			if _, err := e.adminBookingUC().Cancel(t.Context(), admin.ID, e.bk1.PublicID, "first"); err != nil {
				t.Fatalf("first Cancel: %v", err)
			}
		}, enums.AdminCancelBlockNotConfirmed},
		{"trip marked cancelled, booking not processed yet", func(t *testing.T, e *payEnv) {
			e.confirmedFarOut(t)
			mustExecUC(t, e.db, "UPDATE trips SET status = 'cancelled' WHERE id = ?", e.trip.ID)
		}, enums.AdminCancelBlockTripCancelled},
		{"trip departed", func(t *testing.T, e *payEnv) {
			e.confirmedFarOut(t)
			mustExecUC(t, e.db, "UPDATE trips SET status = 'departed' WHERE id = ?", e.trip.ID)
		}, enums.AdminCancelBlockDeparted},
		{"one ticket checked in", func(t *testing.T, e *payEnv) {
			e.confirmedFarOut(t)
			staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
			e.checkInDirect(t, e.ticketsOf(t, e.bk1.PublicID)[0], e.trip.ID, staff.ID)
		}, enums.AdminCancelBlockCheckedIn},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newPayEnv(t)
			tc.setup(t, e)
			admin := e.admin(t, "Admin Somsri", "admin@example.com")
			before := e.adminCancelState(t, e.bk1.PublicID, e.trip, "1A", "1B")
			_, err := e.adminBookingUC().Cancel(t.Context(), admin.ID, e.bk1.PublicID, adminCancelNote)
			requireAdminBlocked(t, err, tc.want)
			if after := e.adminCancelState(t, e.bk1.PublicID, e.trip, "1A", "1B"); !reflect.DeepEqual(after, before) {
				t.Errorf("state changed:\n%+v\nwant\n%+v", after, before)
			}
		})
	}
}

func TestAdminCancel_NoteValidation(t *testing.T) {
	e := newPayEnv(t)
	e.confirmedFarOut(t)
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	uc := e.adminBookingUC()
	requireNote := func(t *testing.T, err error, code string) apperror.FieldError {
		t.Helper()
		ae := asAppError(t, err)
		if ae.Code != "VALIDATION_FAILED" {
			t.Fatalf("err = %v, want VALIDATION_FAILED", err)
		}
		return requireField(t, ae, "note", code)
	}
	for _, note := range []string{"", "   \n\t "} {
		_, err := uc.Cancel(t.Context(), admin.ID, e.bk1.PublicID, note)
		requireNote(t, err, "REQUIRED")
	}
	_, err := uc.Cancel(t.Context(), admin.ID, e.bk1.PublicID, strings.Repeat("ก", 501))
	if f := requireNote(t, err, "TOO_LONG"); f.Params["max"] != 500 {
		t.Errorf("params = %v, want max 500", f.Params)
	}
	// The note is judged before the booking is looked up.
	_, err = uc.Cancel(t.Context(), admin.ID, "01ARZ3NDEKTSV4RRFFQ69G5FAV", "")
	requireNote(t, err, "REQUIRED")
	_, err = uc.Cancel(t.Context(), admin.ID, "01ARZ3NDEKTSV4RRFFQ69G5FAV", "ok")
	requireErr(t, err, apperror.ErrBookingNotFound)
	if n := len(e.refundRows(t)); n != 0 {
		t.Fatalf("refunds = %d after refusals, want 0", n)
	}

	// 500 Thai runes (1500 bytes) pass.
	long := strings.Repeat("ก", 500)
	if _, err := uc.Cancel(t.Context(), admin.ID, e.bk1.PublicID, long); err != nil {
		t.Fatalf("Cancel with 500 runes: %v", err)
	}
	if bk := e.bookingRow(t, e.bk1.PublicID); bk.CancellationNote == nil || *bk.CancellationNote != long {
		t.Errorf("note not stored whole")
	}
}

// Review Focus 4: cancelling the outbound booking of a paid round trip
// refunds only its own total; the return booking keeps its seats and valid
// tickets and the order's payment stays succeeded.
func TestAdminCancel_RoundTripOtherUntouched(t *testing.T) {
	e := newPayEnv(t)
	e.confirmedFarOut(t)
	admin := e.admin(t, "Admin Somsri", "admin@example.com")
	at := e.clk.Now()
	if _, err := e.adminBookingUC().Cancel(t.Context(), admin.ID, e.bk1.PublicID, adminCancelNote); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	requireAdminCancelled(t, e, admin, e.bk1, e.trip, at, "1A", "1B")
	requireBookingKept(t, &reviewEnv{payEnv: e}, e.retBooking(), e.ret, "2A", "2B")
	if ps := e.paymentRows(t); ps[0].Amount.StringFixed(2) != "2600.00" {
		t.Errorf("payment amount = %s, want 2600.00", ps[0].Amount.StringFixed(2))
	}
}

// Review Focus 5: two Admin cancels at once cancel, refund and email once;
// the other answers not_confirmed.
func TestAdminCancel_Twice(t *testing.T) {
	for i := range 10 {
		e := newPayEnv(t)
		e.confirmedFarOut(t)
		admins := []*models.User{e.admin(t, "Admin A", "a@example.com"), e.admin(t, "Admin B", "b@example.com")}
		uc := e.adminBookingUC()
		errs := make([]error, 2)
		startTogether(2, func(j int) {
			_, errs[j] = uc.Cancel(t.Context(), admins[j].ID, e.bk1.PublicID, adminCancelNote)
		})
		won := -1
		for j, err := range errs {
			switch {
			case err == nil && won < 0:
				won = j
			case err == nil:
				t.Fatalf("iteration %d: both cancels succeeded", i)
			default:
				requireAdminBlocked(t, err, enums.AdminCancelBlockNotConfirmed)
			}
		}
		if won < 0 {
			t.Fatalf("iteration %d: neither cancel succeeded: %v", i, errs)
		}
		requireAdminCancelled(t, e, admins[won], e.bk1, e.trip, e.clk.Now(), "1A", "1B")
	}
}

// Review Focus 2: an Admin cancel racing a Staff check-in on the same
// booking ends in exactly one of them, never both, and never deadlocks.
func TestAdminCancel_RacesCheckIn(t *testing.T) {
	cancelled, checkedIn := 0, 0
	for i := range 20 {
		e := newHoldEnv(t)
		trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(time.Hour))
		b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A")).Bookings[0]
		tk := e.ticketsOf(t, b.PublicID)[0]
		staff := e.statusActor(t, "s@example.com", enums.StaffPresetSupervisor)
		admin := e.admin(t, "Admin Somsri", "admin@example.com")
		uc, ci := e.adminBookingUC(), e.checkInUC()
		var cancelErr, checkInErr error
		startTogether(2, func(j int) {
			if j == 0 {
				_, cancelErr = uc.Cancel(t.Context(), admin.ID, b.PublicID, adminCancelNote)
				return
			}
			_, checkInErr = ci.CheckIn(t.Context(), staff, trip.PublicID, checkInIn(enums.CheckInMethodQR, tk))
		})
		if checkInErr != nil {
			t.Fatalf("iteration %d: check-in err %v", i, checkInErr)
		}
		rows := e.checkInRowCount(t)
		bk := e.bookingRow(t, b.PublicID)
		ticket := e.ticketsOf(t, b.PublicID)[0]
		switch {
		case cancelErr == nil:
			if rows != 0 || bk.Status != enums.BookingStatusCancelled || ticket.Status != enums.TicketStatusCancelled ||
				len(e.refundRows(t)) != 1 || len(e.outbox(t)) != 1 {
				t.Fatalf("iteration %d: cancel won but check-ins %d booking %s ticket %s", i, rows, bk.Status, ticket.Status)
			}
			cancelled++
		default:
			requireAdminBlocked(t, cancelErr, enums.AdminCancelBlockCheckedIn)
			if rows != 1 || bk.Status != enums.BookingStatusConfirmed || ticket.Status != enums.TicketStatusUsed ||
				len(e.refundRows(t)) != 0 || len(e.outbox(t)) != 0 {
				t.Fatalf("iteration %d: check-in won but check-ins %d booking %s ticket %s", i, rows, bk.Status, ticket.Status)
			}
			checkedIn++
		}
	}
	t.Logf("outcomes over 20 iterations: cancelled %d, checked in %d", cancelled, checkedIn)
}

// Review Focus 1 under concurrency: an Admin cancel racing a trip cancel on
// the booking's trip never deadlocks (both take the trip's seats before the
// trip row) and the booking is cancelled, refunded and emailed exactly once:
// by the Admin (reason admin), or by the trip cancel (reason trip_cancelled;
// the Admin cancel refused trip_cancelled, before or after its seat lock, or
// not_confirmed once the trip cancel's booking pass committed).
func TestAdminCancel_RacesTripCancel(t *testing.T) {
	byAdmin, byTrip := 0, 0
	for i := range 10 {
		e := newHoldEnv(t)
		trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(72*time.Hour))
		b := e.paidOn(t, e.customer(t, "c@example.com"), leg(trip, "1A")).Bookings[0]
		admin := e.admin(t, "Admin Somsri", "admin@example.com")
		uc, ops := e.adminBookingUC(), e.tripOps()
		var cancelErr, tripErr error
		startTogether(2, func(j int) {
			if j == 0 {
				_, cancelErr = uc.Cancel(t.Context(), admin.ID, b.PublicID, adminCancelNote)
				return
			}
			_, tripErr = ops.CancelTrip(t.Context(), admin.ID, trip.PublicID)
		})
		if tripErr != nil {
			t.Fatalf("iteration %d: trip cancel err %v", i, tripErr)
		}
		bk := e.bookingRow(t, b.PublicID)
		rows := e.outbox(t)
		if bk.Status != enums.BookingStatusCancelled || len(e.refundRows(t)) != 1 || len(rows) != 1 {
			t.Fatalf("iteration %d: booking %s refunds %d emails %d, want cancelled once", i, bk.Status, len(e.refundRows(t)), len(rows))
		}
		switch {
		case cancelErr == nil:
			if *bk.CancellationReason != enums.CancellationReasonAdmin || rows[0].Kind != enums.EmailKindBookingCancelledByAdmin {
				t.Fatalf("iteration %d: admin won but reason %s email %s", i, *bk.CancellationReason, rows[0].Kind)
			}
			byAdmin++
		default:
			// trip_cancelled when the trip mark came first; not_confirmed
			// when the trip cancel's booking pass did too.
			want := enums.AdminCancelBlockTripCancelled
			if ae := asAppError(t, cancelErr); len(ae.Fields) == 1 && ae.Fields[0].Params["reason"] == string(enums.AdminCancelBlockNotConfirmed) {
				want = enums.AdminCancelBlockNotConfirmed
			}
			requireAdminBlocked(t, cancelErr, want)
			if *bk.CancellationReason != enums.CancellationReasonTripCancelled || rows[0].Kind != enums.EmailKindTripCancelled {
				t.Fatalf("iteration %d: trip cancel won but reason %s email %s", i, *bk.CancellationReason, rows[0].Kind)
			}
			byTrip++
		}
	}
	t.Logf("outcomes over 10 iterations: admin %d, trip cancel %d", byAdmin, byTrip)
}

// TestAdminCancel_TripChangedWhileWaiting pins the re-check after the seat
// lock, with the now read after it. A side transaction holds the booking's
// trip row while Cancel runs: Cancel's unlocked pre-check sees a scheduled
// trip, cancels under its seat lock and then waits on the trip FOR SHARE.
// The side transaction then commits a change (or the clock passes the
// departure meanwhile), so only the post-lock re-check can refuse the
// cancel, and the refusal rolls every write back.
func TestAdminCancel_TripChangedWhileWaiting(t *testing.T) {
	cases := []struct {
		name     string
		sideSQL  string
		midClock func(e *reviewEnv) // run while Cancel waits; nil for none
		want     enums.AdminCancelBlock
	}{
		{"trip departed", "UPDATE trips SET status = 'departed' WHERE id = ?", nil, enums.AdminCancelBlockDeparted},
		{"trip cancelled", "UPDATE trips SET status = 'cancelled' WHERE id = ?", nil, enums.AdminCancelBlockTripCancelled},
		{"clock passes the departure", "SELECT id FROM trips WHERE id = ? FOR UPDATE",
			func(e *reviewEnv) { e.setClock(cancelDeparture) }, enums.AdminCancelBlockDeparted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newReviewEnv(t)
			before := e.adminCancelState(t, e.bk1.PublicID, e.trip, "1A", "1B")
			uc := e.adminBookingUC()

			side := e.db.Gorm().Begin()
			defer side.Rollback()
			if err := side.Exec(tc.sideSQL, e.trip.ID).Error; err != nil {
				t.Fatalf("side transaction: %v", err)
			}
			done := make(chan struct{})
			var cancelErr error
			go func() {
				defer close(done)
				_, cancelErr = uc.Cancel(t.Context(), e.admin.ID, e.bk1.PublicID, adminCancelNote)
			}()
			e.waitForLockWait(t)
			if tc.midClock != nil {
				tc.midClock(e)
			}
			if err := side.Commit().Error; err != nil {
				t.Fatalf("side commit: %v", err)
			}
			<-done

			requireAdminBlocked(t, cancelErr, tc.want)
			after := e.adminCancelState(t, e.bk1.PublicID, e.trip, "1A", "1B")
			if !reflect.DeepEqual(after, before) {
				t.Errorf("state changed:\n%+v\nwant\n%+v", after, before)
			}
			if len(after.Refunds) != 0 || len(after.Outbox) != 0 || after.Booking.Status != enums.BookingStatusConfirmed {
				t.Errorf("refunds %d outbox %d booking %s, want none, none, confirmed", len(after.Refunds), len(after.Outbox), after.Booking.Status)
			}
			for seat, st := range after.Seats {
				if st != enums.SeatStateBooked {
					t.Errorf("seat %s = %s, want booked", seat, st)
				}
			}
			for _, st := range after.Tickets {
				if st != enums.TicketStatusValid {
					t.Errorf("ticket = %s, want valid", st)
				}
			}
			if r := e.requestRow(t, e.reqID); r.Status != enums.CancellationRequestStatusPending || r.DecidedBy != nil {
				t.Errorf("request status %s by %v, want pending", r.Status, r.DecidedBy)
			}
		})
	}

	// Only the re-check uses the post-lock now: every write keeps the first,
	// so the request is decided at the same instant as the cancel and its
	// refund even when the clock moved during the wait.
	t.Run("one timestamp for every write after a wait", func(t *testing.T) {
		e := newReviewEnv(t)
		start := e.clk.Now()
		uc := e.adminBookingUC()
		side := e.db.Gorm().Begin()
		defer side.Rollback()
		if err := side.Exec("SELECT id FROM trips WHERE id = ? FOR UPDATE", e.trip.ID).Error; err != nil {
			t.Fatalf("side transaction: %v", err)
		}
		done := make(chan struct{})
		var cancelErr error
		go func() {
			defer close(done)
			_, cancelErr = uc.Cancel(t.Context(), e.admin.ID, e.bk1.PublicID, adminCancelNote)
		}()
		e.waitForLockWait(t)
		e.clk.Advance(time.Minute)
		if err := side.Commit().Error; err != nil {
			t.Fatalf("side commit: %v", err)
		}
		<-done
		if cancelErr != nil {
			t.Fatalf("Cancel: %v", cancelErr)
		}
		requireAdminCancelled(t, e.payEnv, e.admin, e.bk1, e.trip, start, "1A", "1B")
		requireOneCancelTimestamp(t, e, start)
	})
}

// requireOneCancelTimestamp checks that the Admin cancel of e.bk1 wrote the
// request decision, cancelled_at and the refund at one instant, at.
func requireOneCancelTimestamp(t *testing.T, e *reviewEnv, at time.Time) {
	t.Helper()
	r := e.requestRow(t, e.reqID)
	bk := e.bookingRow(t, e.bk1.PublicID)
	refunds := e.refundRows(t)
	if r.Status != enums.CancellationRequestStatusApproved || r.DecidedAt == nil || bk.CancelledAt == nil || len(refunds) != 1 {
		t.Fatalf("request %s decided %v, cancelled_at %v, refunds %d", r.Status, r.DecidedAt, bk.CancelledAt, len(refunds))
	}
	if !r.DecidedAt.Equal(*bk.CancelledAt) || !r.DecidedAt.Equal(refunds[0].CreatedAt) || !sameMicros(*r.DecidedAt, at) {
		t.Errorf("decided_at %s, cancelled_at %s, refund created_at %s, want all %s",
			r.DecidedAt, bk.CancelledAt, refunds[0].CreatedAt, at)
	}
}

// buildAdminStatusFixture creates one booking in every shown status (and the
// boundary cases around now) and returns each booking's intended status by
// public ID.
func buildAdminStatusFixture(t *testing.T, e *holdEnv) map[string]enums.AdminBookingStatus {
	t.Helper()
	ctx := t.Context()
	now := e.clk.Now()
	n := 0
	customer := func() *models.User {
		n++
		return e.customer(t, fmt.Sprintf("status-%d@example.com", n))
	}
	// The bookings whose arrival does not matter share one trip, one seat
	// each; the others get a trip of their own, so its arrival can move.
	trip := func() *models.Trip { return e.cat.Trip(t, e.cat.RouteAB, now.Add(48*time.Hour)) }
	shared, seat := trip(), 0
	nextSeat := func() HoldLegInput {
		seat++
		return leg(shared, fmt.Sprintf("%d%c", (seat-1)/4+1, 'A'+(seat-1)%4))
	}
	pendingFor := func(u *models.User) *OrderView { return e.mustOrder(t, u, e.mustHold(t, u, nextSeat())) }
	pendingOn := func() *OrderView { return pendingFor(customer()) }
	setDeadline := func(o *OrderView, at time.Time) {
		mustExecUC(t, e.db, "UPDATE orders SET expires_at = ? WHERE public_id = ?", at, o.PublicID)
		mustExecUC(t, e.db, "UPDATE bookings SET expires_at = ? WHERE order_id = (SELECT id FROM orders WHERE public_id = ?)", at, o.PublicID)
	}
	paidArriving := func(arrival time.Time) *OrderView {
		o := e.paidOn(t, customer(), leg(trip(), "1A"))
		mustExecUC(t, e.db, `UPDATE trips SET departure_at = ?, arrival_at = ?
			WHERE id = (SELECT bi.trip_id FROM booking_items bi JOIN bookings b ON b.id = bi.booking_id WHERE b.public_id = ?)`,
			arrival.Add(-2*time.Hour), arrival, o.Bookings[0].PublicID)
		return o
	}

	// The fixture's intended status per booking public ID.
	meant := map[string]enums.AdminBookingStatus{}
	add := func(o *OrderView, s enums.AdminBookingStatus) { meant[o.Bookings[0].PublicID] = s }

	add(pendingOn(), enums.AdminBookingStatusPendingPayment)
	o := pendingOn()
	setDeadline(o, now.Add(time.Microsecond))
	add(o, enums.AdminBookingStatusPendingPayment)
	o = pendingOn()
	setDeadline(o, now) // expires_at == now reads expired
	add(o, enums.AdminBookingStatusExpired)
	o = pendingOn()
	setDeadline(o, now.Add(-time.Minute)) // stored pending, past its deadline
	add(o, enums.AdminBookingStatusExpired)
	o = pendingOn()
	setDeadline(o, now.Add(-time.Minute))
	mustExecUC(t, e.db, "UPDATE orders SET status = 'expired' WHERE public_id = ?", o.PublicID)
	mustExecUC(t, e.db, "UPDATE bookings SET status = 'expired' WHERE public_id = ?", o.Bookings[0].PublicID)
	add(o, enums.AdminBookingStatusExpired)
	u := customer()
	o = pendingFor(u)
	if _, err := e.ord.CancelOrder(ctx, u.ID, o.PublicID); err != nil {
		t.Fatalf("CancelOrder: %v", err)
	}
	add(o, enums.AdminBookingStatusCancelled)
	add(e.paidOn(t, customer(), nextSeat()), enums.AdminBookingStatusConfirmed)
	add(paidArriving(now.Add(time.Microsecond)), enums.AdminBookingStatusConfirmed)
	add(paidArriving(now), enums.AdminBookingStatusTravelled) // arrival == now has travelled
	add(paidArriving(now.Add(-time.Hour)), enums.AdminBookingStatusTravelled)
	return meant
}

// TestAdminBookingStatusSQL_AgreesWithGo pins the list's two definitions of
// a booking's status together: for bookings in every state, the SQL status
// filter (repository adminStatusPredicates) lists a booking iff
// adminBookingStatus gives it the filter's value, at one now.
func TestAdminBookingStatusSQL_AgreesWithGo(t *testing.T) {
	e := newHoldEnv(t)
	ctx := t.Context()
	meant := buildAdminStatusFixture(t, e)

	uc := e.adminBookingUC()
	list := func(s *enums.AdminBookingStatus) []AdminBookingListItem {
		t.Helper()
		res, err := uc.List(ctx, AdminBookingListInput{Filter: repository.AdminBookingFilter{Status: s}, Page: 1, PerPage: 100})
		if err != nil {
			t.Fatalf("List %v: %v", s, err)
		}
		if int(res.Total) != len(res.Items) {
			t.Fatalf("List %v: total %d, items %d", s, res.Total, len(res.Items))
		}
		return res.Items
	}

	// The Go rule (adminBookingStatus on each unfiltered row), at now.
	goStatus := map[string]enums.AdminBookingStatus{}
	for _, it := range list(nil) {
		goStatus[it.PublicID] = it.Status
	}
	if len(goStatus) != len(meant) {
		t.Fatalf("unfiltered list has %d bookings, fixture made %d", len(goStatus), len(meant))
	}
	for id, s := range meant {
		if goStatus[id] != s {
			t.Fatalf("booking %s: Go rule = %s, fixture meant %s", id, goStatus[id], s)
		}
	}

	// The SQL filter, value by value.
	for _, s := range []enums.AdminBookingStatus{enums.AdminBookingStatusPendingPayment, enums.AdminBookingStatusConfirmed,
		enums.AdminBookingStatusTravelled, enums.AdminBookingStatusCancelled, enums.AdminBookingStatusExpired} {
		var got, want []string
		for _, it := range list(&s) {
			got = append(got, it.PublicID)
		}
		for id, gs := range goStatus {
			if gs == s {
				want = append(want, id)
			}
		}
		slices.Sort(got)
		slices.Sort(want)
		if len(want) == 0 {
			t.Errorf("status %s: the fixture has no booking in it", s)
		}
		if !slices.Equal(got, want) {
			t.Errorf("status %s: SQL filter lists %v, Go rule gives %v", s, got, want)
		}
	}
}

// TestAdminBookingSummary_MatchesListCounts pins the dashboard's counts to the
// list's: Total and every status count equal AdminCount of the same filter
// with and without the status, with and without a departure range.
func TestAdminBookingSummary_MatchesListCounts(t *testing.T) {
	e := newHoldEnv(t)
	ctx := t.Context()
	now := e.clk.Now()
	buildAdminStatusFixture(t, e)
	// One paid booking far outside the range below, on a bus the fixture used
	// (30 days later, so no overlap).
	far := e.cat.Trip(t, e.cat.RouteAB, now.Add(30*24*time.Hour), func(tr *models.Trip) { tr.BusID = e.cat.Buses[0].ID })
	e.paidOn(t, e.customer(t, "far@example.com"), leg(far, "1A"))

	uc := e.adminBookingUC()
	bookings := repository.NewBookingRepository(e.db)
	statuses := []enums.AdminBookingStatus{enums.AdminBookingStatusPendingPayment, enums.AdminBookingStatusConfirmed,
		enums.AdminBookingStatusTravelled, enums.AdminBookingStatusCancelled, enums.AdminBookingStatusExpired}
	// The fixture's trips depart from now-3h to now+48h.
	d0, dEnd := clock.StartOfDay(now.Add(-24*time.Hour)), clock.StartOfDay(now.Add(5*24*time.Hour))

	check := func(name string, f repository.AdminBookingFilter, wantTotal int64, everyStatus bool) {
		t.Helper()
		got, err := uc.Summary(ctx, f)
		if err != nil {
			t.Fatalf("%s: Summary: %v", name, err)
		}
		sum := got.Summary
		if got.ServerTime.IsZero() {
			t.Errorf("%s: ServerTime is zero", name)
		}
		if sum.Total != wantTotal {
			t.Errorf("%s: Total %d, want %d", name, sum.Total, wantTotal)
		}
		if len(sum.ByStatus) != len(statuses) {
			t.Errorf("%s: ByStatus has %d keys, want %d", name, len(sum.ByStatus), len(statuses))
		}
		var parts int64
		for _, s := range statuses {
			c, ok := sum.ByStatus[s]
			if !ok {
				t.Errorf("%s: ByStatus lacks %s", name, s)
			}
			fs := f
			fs.Status = &s
			want, err := bookings.AdminCount(ctx, fs, got.ServerTime)
			if err != nil {
				t.Fatalf("%s: AdminCount %s: %v", name, s, err)
			}
			if c != want {
				t.Errorf("%s: ByStatus[%s] %d, list count %d", name, s, c, want)
			}
			if everyStatus && c < 1 {
				t.Errorf("%s: no booking counted as %s", name, s)
			}
			parts += c
		}
		if parts != sum.Total {
			t.Errorf("%s: statuses sum to %d, Total %d", name, parts, sum.Total)
		}
	}

	all, err := bookings.AdminCount(ctx, repository.AdminBookingFilter{}, now)
	if err != nil {
		t.Fatal(err)
	}
	ranged, err := bookings.AdminCount(ctx, repository.AdminBookingFilter{From: &d0, To: &dEnd}, now)
	if err != nil {
		t.Fatal(err)
	}
	if ranged != all-1 {
		t.Fatalf("range holds %d of %d bookings, want all but the +30d one", ranged, all)
	}
	check("range", repository.AdminBookingFilter{From: &d0, To: &dEnd}, ranged, true)
	check("no range", repository.AdminBookingFilter{}, all, true)

	// A non-date filter: some statuses count 0, but each still equals the list.
	succeeded := enums.PaymentStatusSucceeded
	paid, err := bookings.AdminCount(ctx, repository.AdminBookingFilter{PaymentStatus: &succeeded}, now)
	if err != nil {
		t.Fatal(err)
	}
	if paid < 1 || paid > all {
		t.Fatalf("succeeded filter holds %d of %d bookings", paid, all)
	}
	check("paymentStatus", repository.AdminBookingFilter{PaymentStatus: &succeeded}, paid, false)
	check("trip", repository.AdminBookingFilter{TripPublicID: far.PublicID}, 1, false)

	// The summary ignores the filter's own status.
	s := enums.AdminBookingStatusCancelled
	got, err := uc.Summary(ctx, repository.AdminBookingFilter{Status: &s})
	if err != nil {
		t.Fatal(err)
	}
	if got.Summary.Total != all {
		t.Errorf("Total with a status filter %d, want %d", got.Summary.Total, all)
	}
}

// The detail lists the booking's own refund job and the order's
// whole-attempt jobs, oldest first, never the order's other booking's job;
// a simulator booking has none.
func TestAdminBookingDetail_ShowsGatewayRefunds(t *testing.T) {
	// omiseRoundTrip is a paid Omise round trip with both trips far out.
	omiseRoundTrip := func(t *testing.T) (*payEnv, *models.User, models.Booking) {
		e := newPayEnv(t)
		e.confirmedFarOut(t)
		mustExecUC(t, e.db, "UPDATE trips SET departure_at = ?, arrival_at = ? WHERE id = ?",
			cancelDeparture.Add(24*time.Hour), cancelDeparture.Add(28*time.Hour), e.ret.ID)
		e.paidAsOmise(t)
		admin := e.admin(t, "Admin Somsri", "admin@example.com")
		bk2 := e.bookingRow(t, e.order.Bookings[1].PublicID)
		return e, admin, bk2
	}
	wholeJob := func(t *testing.T, e *payEnv, paymentID uint) *models.PaymentRefund {
		e.clk.Advance(time.Minute)
		w := &models.PaymentRefund{
			PublicID: "01JDX3M8Q5Z7K2V9W4Y6T1R0PG", PaymentID: paymentID, Amount: decimal.RequireFromString("2600.00"),
			Status: enums.RefundJobFailed, LastError: ptr("charge not found"), NextAt: e.clk.Now(),
		}
		if err := repository.NewPaymentRefundRepository(e.db).Enqueue(t.Context(), w); err != nil {
			t.Fatal(err)
		}
		mustExecUC(t, e.db, "UPDATE payment_refunds SET created_at = ? WHERE public_id = ?", e.clk.Now(), w.PublicID)
		return w
	}
	ids := func(rs []AdminGatewayRefund) []string {
		out := make([]string, len(rs))
		for i, r := range rs {
			out[i] = r.PublicID
		}
		return out
	}
	jobOf := func(t *testing.T, e *payEnv, bookingID uint) models.PaymentRefund {
		var j models.PaymentRefund
		if err := e.db.Where("booking_refund_id = (SELECT id FROM booking_refunds WHERE booking_id = ?)", bookingID).First(&j).Error; err != nil {
			t.Fatal(err)
		}
		return j
	}

	t.Run("own row and order row, not the other booking's", func(t *testing.T) {
		e, admin, bk2 := omiseRoundTrip(t)
		uc := e.adminBookingUC()
		for _, id := range []string{e.bk1.PublicID, bk2.PublicID} {
			if _, err := uc.Cancel(t.Context(), admin.ID, id, adminCancelNote); err != nil {
				t.Fatalf("Cancel %s: %v", id, err)
			}
		}
		j1, j2 := jobOf(t, e, e.bookingRow(t, e.bk1.PublicID).ID), jobOf(t, e, bk2.ID)
		whole := wholeJob(t, e, j1.PaymentID)

		v1 := mustAdminGet(t, uc, e.bk1.PublicID)
		if got, want := ids(v1.GatewayRefunds), []string{j1.PublicID, whole.PublicID}; !slices.Equal(got, want) {
			t.Fatalf("booking 1 rows = %v, want %v", got, want)
		}
		v2 := mustAdminGet(t, uc, bk2.PublicID)
		if got, want := ids(v2.GatewayRefunds), []string{j2.PublicID, whole.PublicID}; !slices.Equal(got, want) {
			t.Fatalf("booking 2 rows = %v, want %v", got, want)
		}
		own, order := v1.GatewayRefunds[0], v1.GatewayRefunds[1]
		if own.Status != enums.RefundJobPending || own.Amount.StringFixed(2) != "1300.00" || own.LastError != nil {
			t.Errorf("booking-level row = %+v", own)
		}
		if order.Status != enums.RefundJobFailed || order.LastError == nil || *order.LastError != "charge not found" {
			t.Errorf("order-level row = %+v", order)
		}
		a := v1.Attempts[0]
		if a.Gateway != enums.PaymentGateway("omise") || a.GatewayChargeID == nil || *a.GatewayChargeID != paidChargeID {
			t.Errorf("attempt = %+v", a)
		}
	})
	t.Run("no refund of its own sees only order rows", func(t *testing.T) {
		e, admin, bk2 := omiseRoundTrip(t)
		uc := e.adminBookingUC()
		if _, err := uc.Cancel(t.Context(), admin.ID, e.bk1.PublicID, adminCancelNote); err != nil {
			t.Fatal(err)
		}
		whole := wholeJob(t, e, jobOf(t, e, e.bookingRow(t, e.bk1.PublicID).ID).PaymentID)
		v := mustAdminGet(t, uc, bk2.PublicID)
		if got, want := ids(v.GatewayRefunds), []string{whole.PublicID}; !slices.Equal(got, want) {
			t.Fatalf("booking 2 rows = %v, want %v", got, want)
		}
	})
	t.Run("simulator", func(t *testing.T) {
		e := newPayEnv(t)
		e.confirmedFarOut(t)
		v := mustAdminGet(t, e.adminBookingUC(), e.bk1.PublicID)
		if v.GatewayRefunds == nil || len(v.GatewayRefunds) != 0 {
			t.Errorf("GatewayRefunds = %#v, want empty non-nil", v.GatewayRefunds)
		}
		if v.Attempts[0].Gateway != enums.PaymentGateway("simulator") || v.Attempts[0].GatewayChargeID != nil {
			t.Errorf("attempt = %+v", v.Attempts[0])
		}
	})
}
