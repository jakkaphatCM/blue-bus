//go:build integration

package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// cancelDeparture is where confirmedFarOut moves the trip: three days after
// holdNow, so a cancellation request is still allowed.
var cancelDeparture = holdNow.Add(72 * time.Hour)

// confirmedFarOut pays e.bk1 through the success callback and moves its trip
// to cancelDeparture. It returns the request deadline.
func (e *payEnv) confirmedFarOut(t *testing.T) time.Time {
	t.Helper()
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(payDelay)
	e.callback(t, e.pay, successCallback(p), "succeeded")
	if err := e.db.Exec("UPDATE trips SET departure_at = ?, arrival_at = ? WHERE id = ?",
		cancelDeparture, cancelDeparture.Add(4*time.Hour), e.trip.ID).Error; err != nil {
		t.Fatal(err)
	}
	return cancelDeparture.Add(-repository.CancellationRequestCutoff)
}

// setClock moves e's clock to at.
func (e *holdEnv) setClock(at time.Time) { e.clk.ns.Store(at.UnixNano()) }

func (e *payEnv) request(ctx context.Context, reason enums.CancellationRequestReason, note string) (*BookingView, error) {
	return e.bk.RequestCancellation(ctx, RequestCancellationInput{
		UserID: e.user.ID, BookingPublicID: e.bk1.PublicID, Reason: reason, Note: note,
	})
}

func (e *payEnv) withdraw(ctx context.Context) (*BookingView, error) {
	return e.bk.WithdrawCancellationRequest(ctx, e.user.ID, e.bk1.PublicID)
}

func requireBlocked(t *testing.T, err error, want enums.CancellationBlock) {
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

func requireErr(t *testing.T, err error, want *apperror.AppError) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %s", err, want.Code)
	}
}

func (e *holdEnv) pendingRequestCount(t *testing.T) int64 {
	t.Helper()
	var n int64
	if err := e.db.Raw("SELECT count(*) FROM cancellation_requests WHERE status = 'pending'").Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCancelBooking_Unpaid(t *testing.T) {
	e := newPayEnv(t)
	v, err := e.bk.CancelBooking(t.Context(), e.user.ID, e.bk1.PublicID)
	if err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}
	if v.Status != enums.BookingStatusCancelled || v.CancellationReason == nil ||
		*v.CancellationReason != enums.CancellationReasonCustomer || v.CancelledAt == nil ||
		v.PaymentStatus != enums.PaymentStatusExpired {
		t.Fatalf("view: status %s reason %v at %v payment %s", v.Status, v.CancellationReason, v.CancelledAt, v.PaymentStatus)
	}
	if c := v.Cancellation; c.Allowed || c.Reason != enums.CancellationBlockNotCancellable {
		t.Errorf("cancellation = %+v, want not_cancellable", c)
	}
	row := e.bookingRow(t, e.bk1.PublicID)
	if row.Status != enums.BookingStatusCancelled || row.CancelledAt == nil || !sameMicros(*row.CancelledAt, e.clk.Now()) {
		t.Errorf("row status %s cancelled_at %v, want cancelled at %s", row.Status, row.CancelledAt, e.clk.Now())
	}
	for seat, st := range e.seatStates(t, e.trip, e.clk.Now(), "1A", "1B") {
		if st != enums.SeatStateAvailable {
			t.Errorf("seat %s = %s, want available", seat, st)
		}
	}
	if s := e.holdOfBooking(t, e.bk1.PublicID).Status; s != enums.HoldStatusConverted {
		t.Errorf("hold status = %s, want converted", s)
	}
}

func TestCancelBooking_PaymentInProgress(t *testing.T) {
	e := newPayEnv(t)
	e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	_, err := e.bk.CancelBooking(t.Context(), e.user.ID, e.bk1.PublicID)
	requireBlocked(t, err, enums.CancellationBlockPaymentInProgress)
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusPendingPayment {
		t.Errorf("booking status = %s, want pending_payment", s)
	}
	for seat, st := range e.seatStates(t, e.trip, e.clk.Now(), "1A", "1B") {
		if st != enums.SeatStateHeld {
			t.Errorf("seat %s = %s, want held", seat, st)
		}
	}
}

func TestCancelBooking_Confirmed(t *testing.T) {
	e := newPayEnv(t)
	e.confirmedFarOut(t)
	_, err := e.bk.CancelBooking(t.Context(), e.user.ID, e.bk1.PublicID)
	requireErr(t, err, apperror.ErrCancellationRequiresRequest)
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusConfirmed {
		t.Errorf("booking status = %s, want confirmed", s)
	}
}

func TestCancelBooking_Twice(t *testing.T) {
	e := newPayEnv(t)
	first, err := e.bk.CancelBooking(t.Context(), e.user.ID, e.bk1.PublicID)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	e.clk.Advance(time.Minute)
	second, err := e.bk.CancelBooking(t.Context(), e.user.ID, e.bk1.PublicID)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if second.Status != enums.BookingStatusCancelled || second.CancelledAt == nil || !second.CancelledAt.Equal(*first.CancelledAt) {
		t.Errorf("second: status %s cancelled_at %v, want the first's %v", second.Status, second.CancelledAt, first.CancelledAt)
	}
}

func TestCancelBooking_NotCancellable(t *testing.T) {
	t.Run("expired", func(t *testing.T) {
		e := newPayEnv(t)
		e.clk.Advance(holdTTL)
		_, err := e.bk.CancelBooking(t.Context(), e.user.ID, e.bk1.PublicID)
		requireBlocked(t, err, enums.CancellationBlockNotCancellable)
	})
	t.Run("replaced", func(t *testing.T) {
		e := newPayEnv(t)
		if _, err := e.holdWith(t.Context(), e.user, e.bk1.PublicID, leg(e.trip, "2A")); err != nil {
			t.Fatal(err)
		}
		_, err := e.bk.CancelBooking(t.Context(), e.user.ID, e.bk1.PublicID)
		requireBlocked(t, err, enums.CancellationBlockNotCancellable)
	})
}

func TestCancellation_OtherUser(t *testing.T) {
	e := newPayEnv(t)
	other := e.customer(t, "other@example.com")
	_, err := e.bk.CancelBooking(t.Context(), other.ID, e.bk1.PublicID)
	requireErr(t, err, apperror.ErrBookingNotFound)
	_, err = e.bk.RequestCancellation(t.Context(), RequestCancellationInput{
		UserID: other.ID, BookingPublicID: e.bk1.PublicID, Reason: enums.CancellationRequestReasonWrongBooking,
	})
	requireErr(t, err, apperror.ErrBookingNotFound)
	_, err = e.bk.WithdrawCancellationRequest(t.Context(), other.ID, e.bk1.PublicID)
	requireErr(t, err, apperror.ErrBookingNotFound)
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusPendingPayment {
		t.Errorf("booking status = %s, want pending_payment", s)
	}
}

func TestRequestCancellation_Flow(t *testing.T) {
	e := newPayEnv(t)
	deadline := e.confirmedFarOut(t)

	v, err := e.request(t.Context(), enums.CancellationRequestReasonOther, "  ไม่ว่างแล้ว  ")
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	c := v.Cancellation
	if c.Allowed || c.Reason != enums.CancellationBlockRequestPending || c.Request == nil ||
		c.Request.Status != enums.CancellationRequestStatusPending || c.Request.Reason != enums.CancellationRequestReasonOther ||
		c.Request.Note == nil || *c.Request.Note != "ไม่ว่างแล้ว" || len(c.Request.PublicID) != 26 {
		t.Fatalf("after request: %+v / %+v", c, c.Request)
	}
	firstID := c.Request.PublicID

	v, err = e.withdraw(t.Context())
	if err != nil {
		t.Fatalf("withdraw: %v", err)
	}
	c = v.Cancellation
	if !c.Allowed || c.Kind != enums.CancellationKindRequest || c.Request == nil ||
		c.Request.Status != enums.CancellationRequestStatusWithdrawn || c.Request.DecidedAt == nil {
		t.Fatalf("after withdraw: %+v / %+v", c, c.Request)
	}

	// A blank note is absent, so the stored note is NULL.
	v, err = e.request(t.Context(), enums.CancellationRequestReasonChangeOfPlans, "   ")
	if err != nil {
		t.Fatalf("request again: %v", err)
	}
	c = v.Cancellation
	if c.Request == nil || c.Request.Status != enums.CancellationRequestStatusPending || c.Request.PublicID == firstID ||
		c.Request.Note != nil {
		t.Fatalf("after second request: %+v / %+v", c, c.Request)
	}
	if _, err := e.withdraw(t.Context()); err != nil {
		t.Fatalf("withdraw again: %v", err)
	}

	e.setClock(deadline)
	_, err = e.request(t.Context(), enums.CancellationRequestReasonChangeOfPlans, "")
	requireBlocked(t, err, enums.CancellationBlockPastCutoff)
}

func TestRequestCancellation_AlreadyPending(t *testing.T) {
	e := newPayEnv(t)
	e.confirmedFarOut(t)
	if _, err := e.request(t.Context(), enums.CancellationRequestReasonWrongBooking, ""); err != nil {
		t.Fatal(err)
	}
	_, err := e.request(t.Context(), enums.CancellationRequestReasonWrongBooking, "")
	requireErr(t, err, apperror.ErrCancellationRequestExists)
	if n := e.pendingRequestCount(t); n != 1 {
		t.Errorf("pending requests = %d, want 1", n)
	}
}

func TestRequestCancellation_Parallel(t *testing.T) {
	e := newPayEnv(t)
	e.confirmedFarOut(t)
	errs := make([]error, 2)
	startTogether(2, func(i int) {
		_, errs[i] = e.request(t.Context(), enums.CancellationRequestReasonChangeOfPlans, "")
	})
	ok, exists := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, apperror.ErrCancellationRequestExists):
			exists++
		default:
			t.Errorf("unexpected err: %v", err)
		}
	}
	if ok != 1 || exists != 1 {
		t.Errorf("ok = %d, exists = %d, want 1 and 1", ok, exists)
	}
	if n := e.pendingRequestCount(t); n != 1 {
		t.Errorf("pending requests = %d, want 1", n)
	}
}

func TestRequestCancellation_AfterReject(t *testing.T) {
	e := newPayEnv(t)
	e.confirmedFarOut(t)
	note := "นอกเงื่อนไข"
	rejected := &models.CancellationRequest{
		PublicID: id.New(), BookingID: e.bookingRow(t, e.bk1.PublicID).ID, UserID: e.user.ID,
		Reason: enums.CancellationRequestReasonChangeOfPlans, Status: enums.CancellationRequestStatusRejected,
		DecisionNote: &note, CreatedAt: e.clk.Now(), UpdatedAt: e.clk.Now(),
	}
	if err := repository.NewCancellationRequestRepository(e.db).Create(t.Context(), rejected); err != nil {
		t.Fatal(err)
	}
	_, err := e.request(t.Context(), enums.CancellationRequestReasonChangeOfPlans, "")
	requireBlocked(t, err, enums.CancellationBlockRequestRejected)
}

func TestRequestCancellation_Unpaid(t *testing.T) {
	e := newPayEnv(t)
	_, err := e.request(t.Context(), enums.CancellationRequestReasonChangeOfPlans, "")
	requireBlocked(t, err, enums.CancellationBlockNotCancellable)
	if n := e.pendingRequestCount(t); n != 0 {
		t.Errorf("pending requests = %d, want 0", n)
	}
}

func TestRequestCancellation_Validation(t *testing.T) {
	e := newPayEnv(t)
	long := ""
	for range 501 {
		long += "ก"
	}
	for _, c := range []struct {
		name        string
		reason      enums.CancellationRequestReason
		note        string
		field, code string
	}{
		{"missing reason", "", "", "reason", "REQUIRED"},
		{"unknown reason", "x", "", "reason", "INVALID_VALUE"},
		{"other without note", enums.CancellationRequestReasonOther, "  ", "note", "REQUIRED"},
		{"note too long", enums.CancellationRequestReasonChangeOfPlans, long, "note", "TOO_LONG"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := e.request(t.Context(), c.reason, c.note)
			ae := asAppError(t, err)
			if ae.Code != "VALIDATION_FAILED" {
				t.Fatalf("err = %v, want VALIDATION_FAILED", err)
			}
			requireField(t, ae, c.field, c.code)
		})
	}
}

func TestWithdraw_NotPending(t *testing.T) {
	e := newPayEnv(t)
	e.confirmedFarOut(t)

	_, err := e.withdraw(t.Context())
	requireErr(t, err, apperror.ErrCancellationRequestNotPending)

	// After the request cutoff but before departure a withdraw still works (C12).
	if _, err := e.request(t.Context(), enums.CancellationRequestReasonChangeOfPlans, ""); err != nil {
		t.Fatal(err)
	}
	e.setClock(cancelDeparture.Add(-time.Hour))
	v, err := e.withdraw(t.Context())
	if err != nil {
		t.Fatalf("withdraw after cutoff: %v", err)
	}
	if r := v.Cancellation.Request; r == nil || r.Status != enums.CancellationRequestStatusWithdrawn {
		t.Errorf("request = %+v, want withdrawn", r)
	}
	_, err = e.withdraw(t.Context())
	requireErr(t, err, apperror.ErrCancellationRequestNotPending)
}

func TestWithdraw_Lapsed(t *testing.T) {
	e := newPayEnv(t)
	e.confirmedFarOut(t)
	if _, err := e.request(t.Context(), enums.CancellationRequestReasonChangeOfPlans, ""); err != nil {
		t.Fatal(err)
	}
	e.setClock(cancelDeparture)
	_, err := e.withdraw(t.Context())
	requireErr(t, err, apperror.ErrCancellationRequestNotPending)
	var st enums.CancellationRequestStatus
	if err := e.db.Raw("SELECT status FROM cancellation_requests").Scan(&st).Error; err != nil {
		t.Fatal(err)
	}
	if st != enums.CancellationRequestStatusPending {
		t.Errorf("stored status = %s, want pending (lapsed is never stored)", st)
	}
}

// Review Focus 4: a success callback that lands after the customer cancelled
// the unpaid booking ends refund_required and changes nothing else. A cancel
// is refused while an attempt is pending, so the attempt is inserted after
// the cancel, as one that slipped past would be.
func TestCancelBooking_LateSuccessCallback(t *testing.T) {
	e := newPayEnv(t)
	if _, err := e.bk.CancelBooking(t.Context(), e.user.ID, e.bk1.PublicID); err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}
	b := e.bookingRow(t, e.bk1.PublicID)
	now := e.clk.Now()
	p := &models.Payment{
		PublicID: id.New(), BookingID: b.ID, UserID: e.user.ID, IdempotencyKey: "key-" + id.New(),
		Amount: b.Total, Status: enums.PaymentStatusPending, Outcome: enums.PaymentOutcomeSuccess,
		CallbackDueAt: now.Add(payDelay), CallbackNextAt: now.Add(payDelay), CreatedAt: now, UpdatedAt: now,
	}
	if err := repository.NewPaymentRepository(e.db).Create(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	e.clk.Advance(payDelay)

	e.callback(t, e.pay, PaymentCallback{PaymentID: p.PublicID, Outcome: enums.PaymentOutcomeSuccess}, "refund_required")
	if pr := e.paymentRow(t, p.PublicID); pr.Status != enums.PaymentStatusRefundRequired || pr.ResolvedAt == nil {
		t.Errorf("payment status %s resolved_at %v, want refund_required", pr.Status, pr.ResolvedAt)
	}
	row := e.bookingRow(t, e.bk1.PublicID)
	if row.Status != enums.BookingStatusCancelled || row.CancellationReason == nil ||
		*row.CancellationReason != enums.CancellationReasonCustomer || row.ConfirmedAt != nil {
		t.Errorf("booking status %s reason %v confirmed_at %v, want cancelled by customer", row.Status, row.CancellationReason, row.ConfirmedAt)
	}
	for seat, st := range e.seatStates(t, e.trip, e.clk.Now(), "1A", "1B") {
		if st != enums.SeatStateAvailable {
			t.Errorf("seat %s = %s, want available", seat, st)
		}
	}
	if n := len(e.ticketsOf(t, e.bk1.PublicID)); n != 0 {
		t.Errorf("tickets = %d, want 0", n)
	}
}

// retBooking is the order's return booking (Bookings are in departure order).
func (e *payEnv) retBooking() *OrderBookingView { return &e.order.Bookings[1] }

// requestOn files a request on the caller's booking bookingPublicID.
func (e *payEnv) requestOn(ctx context.Context, bookingPublicID string) (*BookingView, error) {
	return e.bk.RequestCancellation(ctx, RequestCancellationInput{
		UserID: e.user.ID, BookingPublicID: bookingPublicID, Reason: enums.CancellationRequestReasonChangeOfPlans,
	})
}

// moveTrip sets trip's departure to dep (arrival two hours later) in the
// database and in the env's copy.
func (e *holdEnv) moveTrip(t *testing.T, trip *models.Trip, dep time.Time) {
	t.Helper()
	if err := e.db.Exec("UPDATE trips SET departure_at = ?, arrival_at = ? WHERE id = ?",
		dep, dep.Add(2*time.Hour), trip.ID).Error; err != nil {
		t.Fatal(err)
	}
	trip.DepartureAt, trip.ArrivalAt = dep, dep.Add(2*time.Hour)
}

// Review Focus 3: each booking of a paid round trip is judged against its own
// departure. The outbound is inside its 24h cutoff, the return is not; once
// the outbound departs, the return's request is still pending and its
// deadline is still its own.
func TestRequestCancellation_RoundTripUsesEachBookingsDeparture(t *testing.T) {
	e := newPayEnv(t)
	e.payOrder(t)
	e.moveTrip(t, e.out, holdNow.Add(30*time.Hour))
	e.moveTrip(t, e.ret, holdNow.Add(5*24*time.Hour))
	e.setClock(holdNow.Add(7 * time.Hour))
	retDeadline := e.ret.DepartureAt.Add(-repository.CancellationRequestCutoff)

	_, err := e.requestOn(t.Context(), e.bk1.PublicID)
	requireBlocked(t, err, enums.CancellationBlockPastCutoff)

	if c := e.getBooking(t, e.retBooking().PublicID).Cancellation; !c.Allowed || c.Deadline == nil || !c.Deadline.Equal(retDeadline) {
		t.Fatalf("return before request: %+v, want allowed until %s", c, retDeadline)
	}
	v, err := e.requestOn(t.Context(), e.retBooking().PublicID)
	if err != nil {
		t.Fatalf("return request: %v", err)
	}
	if r := v.Cancellation.Request; r == nil || r.Status != enums.CancellationRequestStatusPending {
		t.Fatalf("return request = %+v, want pending", r)
	}

	if err := e.db.Exec("UPDATE trips SET status = 'departed' WHERE id = ?", e.out.ID).Error; err != nil {
		t.Fatal(err)
	}
	e.setClock(e.out.DepartureAt.Add(time.Minute))
	_, err = e.requestOn(t.Context(), e.bk1.PublicID)
	requireBlocked(t, err, enums.CancellationBlockDeparted)

	c := e.getBooking(t, e.retBooking().PublicID).Cancellation
	if c.Request == nil || c.Request.Status != enums.CancellationRequestStatusPending ||
		c.Reason != enums.CancellationBlockRequestPending || !c.RequestDeadline.Equal(retDeadline) {
		t.Errorf("return after outbound departed: %+v / %+v, want pending, deadline %s", c, c.Request, retDeadline)
	}
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusConfirmed {
		t.Errorf("outbound status = %s, want confirmed", s)
	}
}

// A request on the return booking lapses at the return's departure, not at the
// outbound's.
func TestWithdraw_LapsesAtOwnDeparture(t *testing.T) {
	setup := func(t *testing.T) *payEnv {
		e := newPayEnv(t)
		e.payOrder(t)
		if _, err := e.requestOn(t.Context(), e.retBooking().PublicID); err != nil {
			t.Fatalf("request: %v", err)
		}
		return e
	}
	t.Run("pending at the outbound's departure", func(t *testing.T) {
		e := setup(t)
		e.setClock(e.out.DepartureAt)
		if r := e.getBooking(t, e.retBooking().PublicID).Cancellation.Request; r == nil ||
			r.Status != enums.CancellationRequestStatusPending {
			t.Fatalf("request = %+v, want pending", r)
		}
		v, err := e.bk.WithdrawCancellationRequest(t.Context(), e.user.ID, e.retBooking().PublicID)
		if err != nil {
			t.Fatalf("withdraw: %v", err)
		}
		if r := v.Cancellation.Request; r == nil || r.Status != enums.CancellationRequestStatusWithdrawn {
			t.Errorf("request = %+v, want withdrawn", r)
		}
	})
	t.Run("lapsed at its own departure", func(t *testing.T) {
		e := setup(t)
		e.setClock(e.ret.DepartureAt)
		_, err := e.bk.WithdrawCancellationRequest(t.Context(), e.user.ID, e.retBooking().PublicID)
		requireErr(t, err, apperror.ErrCancellationRequestNotPending)
		if r := e.getBooking(t, e.retBooking().PublicID).Cancellation.Request; r == nil ||
			r.Status != enums.CancellationRequestStatusLapsed {
			t.Errorf("request = %+v, want lapsed", r)
		}
	})
}
