//go:build integration

package usecase

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// reviewEnv is a confirmed booking (1A, 1B) three days out with a pending
// cancellation request, and an Admin to decide it.
type reviewEnv struct {
	*payEnv
	rv    CancellationReviewUsecase
	admin *models.User
	reqID string
}

func (e *holdEnv) reviewUC(clk func() time.Time) CancellationReviewUsecase {
	return NewCancellationReviewUsecase(BookingDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
		Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
		Orders:   repository.NewOrderRepository(e.db),
		Bookings: repository.NewBookingRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
		Tickets: repository.NewTicketRepository(e.db), CancellationRequests: repository.NewCancellationRequestRepository(e.db),
		PaymentRefunds: repository.NewPaymentRefundRepository(e.db), Clock: clk, QRSecret: []byte("review-test-qr-secret-0123456789abcdef"),
	})
}

func (e *holdEnv) admin(t *testing.T, name, email string) *models.User {
	t.Helper()
	u := &models.User{PublicID: id.New(), Name: name, Email: email, Role: enums.RoleAdmin, Status: enums.UserStatusActive}
	if err := repository.NewUserRepository(e.db).Create(t.Context(), u); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	return u
}

func newReviewEnv(t *testing.T) *reviewEnv {
	t.Helper()
	e := newPayEnv(t)
	e.confirmedFarOut(t)
	v, err := e.request(t.Context(), enums.CancellationRequestReasonChangeOfPlans, "")
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	return &reviewEnv{
		payEnv: e, rv: e.reviewUC(e.clk.Now), admin: e.admin(t, "Admin Somsri", "admin@example.com"),
		reqID: v.Cancellation.Request.PublicID,
	}
}

func (e *holdEnv) requestRow(t *testing.T, publicID string) models.CancellationRequest {
	t.Helper()
	var r models.CancellationRequest
	if err := e.db.Where("public_id = ?", publicID).First(&r).Error; err != nil {
		t.Fatalf("read request %s: %v", publicID, err)
	}
	return r
}

// requireApproved checks the whole approval outcome at the given time.
func requireApproved(t *testing.T, e *reviewEnv, at time.Time) {
	t.Helper()
	bk := e.bookingRow(t, e.bk1.PublicID)
	if bk.Status != enums.BookingStatusCancelled || bk.CancellationReason == nil ||
		*bk.CancellationReason != enums.CancellationReasonRequestApproved || bk.CancelledAt == nil || !sameMicros(*bk.CancelledAt, at) {
		t.Errorf("booking status %s reason %v at %v, want cancelled request_approved at %s", bk.Status, bk.CancellationReason, bk.CancelledAt, at)
	}
	for seat, st := range e.seatStates(t, e.trip, at, "1A", "1B") {
		if st != enums.SeatStateAvailable {
			t.Errorf("seat %s = %s, want available", seat, st)
		}
	}
	tickets := e.ticketsOf(t, e.bk1.PublicID)
	if len(tickets) != 2 {
		t.Fatalf("tickets = %d, want 2", len(tickets))
	}
	for _, tk := range tickets {
		if tk.Status != enums.TicketStatusCancelled {
			t.Errorf("ticket %s = %s, want cancelled", tk.PublicID, tk.Status)
		}
	}
	ps := e.paymentRows(t)
	if len(ps) != 1 || ps[0].Status != enums.PaymentStatusSucceeded || ps[0].Amount.StringFixed(2) != "2600.00" {
		t.Errorf("payments = %+v, want one succeeded of 2600.00", ps)
	}
	refunds := e.refundRows(t)
	if len(refunds) != 1 || refunds[0].BookingID != bk.ID || refunds[0].PaymentID != ps[0].ID ||
		refunds[0].Amount.StringFixed(2) != "1300.00" || !sameMicros(refunds[0].CreatedAt, at) {
		t.Errorf("refunds = %+v, want one of 1300.00 on booking %d from payment %d at %s", refunds, bk.ID, ps[0].ID, at)
	}
	r := e.requestRow(t, e.reqID)
	if r.Status != enums.CancellationRequestStatusApproved || r.DecidedBy == nil || *r.DecidedBy != e.admin.ID ||
		r.DecidedAt == nil || !sameMicros(*r.DecidedAt, at) || r.DecisionNote != nil {
		t.Errorf("request status %s by %v at %v note %v, want approved by %d at %s", r.Status, r.DecidedBy, r.DecidedAt, r.DecisionNote, e.admin.ID, at)
	}
}

// requireDecidedBy checks the review's decider name; want "" means none.
func requireDecidedBy(t *testing.T, got *string, want string) {
	t.Helper()
	switch {
	case want == "" && got != nil:
		t.Errorf("decidedByName = %q, want none", *got)
	case want != "" && (got == nil || *got != want):
		t.Errorf("decidedByName = %v, want %q", got, want)
	}
}

// Nobody decided a pending request; a withdrawn one was decided by the
// customer, so it has no Admin name either.
func TestGetReview_DecidedByNone(t *testing.T) {
	e := newReviewEnv(t)
	v, err := e.rv.Get(t.Context(), e.reqID)
	if err != nil {
		t.Fatalf("Get pending: %v", err)
	}
	requireDecidedBy(t, v.DecidedByName, "")

	if _, err := e.withdraw(t.Context()); err != nil {
		t.Fatalf("withdraw: %v", err)
	}
	v, err = e.rv.Get(t.Context(), e.reqID)
	if err != nil {
		t.Fatalf("Get withdrawn: %v", err)
	}
	if v.Request.Status != enums.CancellationRequestStatusWithdrawn {
		t.Fatalf("status = %s, want withdrawn", v.Request.Status)
	}
	requireDecidedBy(t, v.DecidedByName, "")
}

func TestApprove_CancelsAndRefunds(t *testing.T) {
	e := newReviewEnv(t)
	// Past the 24h request cutoff, still before departure: approval is
	// allowed until departure (C5).
	e.setClock(cancelDeparture.Add(-time.Hour))
	at := e.clk.Now()

	v, err := e.rv.Approve(t.Context(), e.admin.ID, e.reqID)
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if v.Request.Status != enums.CancellationRequestStatusApproved || v.Request.PublicID != e.reqID || v.Request.DecidedAt == nil {
		t.Errorf("request view = %+v", v.Request)
	}
	requireDecidedBy(t, v.DecidedByName, "Admin Somsri")
	if g, err := e.rv.Get(t.Context(), e.reqID); err != nil {
		t.Fatalf("Get after approve: %v", err)
	} else {
		requireDecidedBy(t, g.DecidedByName, "Admin Somsri")
	}
	b := v.Booking
	if b == nil || b.Status != enums.BookingStatusCancelled || b.CancellationReason == nil ||
		*b.CancellationReason != enums.CancellationReasonRequestApproved || b.PaymentStatus != enums.PaymentStatusRefunded ||
		b.Refund == nil || b.Refund.Amount.StringFixed(2) != "1300.00" {
		t.Fatalf("booking view = %+v", b)
	}
	for _, tk := range b.Tickets {
		if tk.Status != enums.TicketStatusCancelled || tk.QRToken != nil {
			t.Errorf("ticket view %s status %s qr %v, want cancelled with no QR token", tk.PublicID, tk.Status, tk.QRToken)
		}
	}
	if r := b.Cancellation.Request; r == nil || r.Status != enums.CancellationRequestStatusApproved {
		t.Errorf("booking's request = %+v, want approved", r)
	}
	requireApproved(t, e, at)

	_, err = e.rv.Approve(t.Context(), e.admin.ID, e.reqID)
	requireErr(t, err, apperror.ErrCancellationRequestNotPending)
}

func TestApprove_Refused(t *testing.T) {
	requireUntouched := func(t *testing.T, e *reviewEnv) {
		t.Helper()
		if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusConfirmed {
			t.Errorf("booking status = %s, want confirmed", s)
		}
		if ps := e.paymentRows(t); len(ps) != 1 || ps[0].Status != enums.PaymentStatusSucceeded {
			t.Errorf("payments = %+v, want one succeeded", ps)
		}
		if refunds := e.refundRows(t); len(refunds) != 0 {
			t.Errorf("refunds = %+v, want none", refunds)
		}
	}
	t.Run("lapsed at departure", func(t *testing.T) {
		e := newReviewEnv(t)
		e.setClock(cancelDeparture)
		_, err := e.rv.Approve(t.Context(), e.admin.ID, e.reqID)
		requireErr(t, err, apperror.ErrCancellationRequestNotPending)
		requireUntouched(t, e)
		if st := e.requestRow(t, e.reqID).Status; st != enums.CancellationRequestStatusPending {
			t.Errorf("stored status = %s, want pending", st)
		}
	})
	t.Run("checked in", func(t *testing.T) {
		e := newReviewEnv(t)
		if err := e.db.Exec(`UPDATE tickets SET status = 'used' WHERE id = (SELECT min(id) FROM tickets)`).Error; err != nil {
			t.Fatal(err)
		}
		_, err := e.rv.Approve(t.Context(), e.admin.ID, e.reqID)
		requireBlocked(t, err, enums.CancellationBlockCheckedIn)
		requireUntouched(t, e)
	})
	t.Run("trip departed", func(t *testing.T) {
		e := newReviewEnv(t)
		if err := e.db.Exec(`UPDATE trips SET status = 'departed' WHERE id = ?`, e.trip.ID).Error; err != nil {
			t.Fatal(err)
		}
		_, err := e.rv.Approve(t.Context(), e.admin.ID, e.reqID)
		requireBlocked(t, err, enums.CancellationBlockDeparted)
		requireUntouched(t, e)
	})
	t.Run("withdrawn", func(t *testing.T) {
		e := newReviewEnv(t)
		if _, err := e.withdraw(t.Context()); err != nil {
			t.Fatal(err)
		}
		_, err := e.rv.Approve(t.Context(), e.admin.ID, e.reqID)
		requireErr(t, err, apperror.ErrCancellationRequestNotPending)
		requireUntouched(t, e)
	})
	t.Run("unknown request", func(t *testing.T) {
		e := newReviewEnv(t)
		_, err := e.rv.Approve(t.Context(), e.admin.ID, id.New())
		requireErr(t, err, apperror.ErrCancellationRequestNotFound)
		_, err = e.rv.Reject(t.Context(), e.admin.ID, id.New(), "no")
		requireErr(t, err, apperror.ErrCancellationRequestNotFound)
		_, err = e.rv.Get(t.Context(), id.New())
		requireErr(t, err, apperror.ErrCancellationRequestNotFound)
	})
}

// Review Focus 2: an Admin approving while the customer withdraws ends in
// exactly one outcome, without a deadlock.
func TestApprove_RacesWithdraw(t *testing.T) {
	approved, withdrawn := 0, 0
	for i := range 20 {
		e := newReviewEnv(t)
		var approveErr, withdrawErr error
		startTogether(2, func(j int) {
			if j == 0 {
				_, approveErr = e.rv.Approve(t.Context(), e.admin.ID, e.reqID)
				return
			}
			_, withdrawErr = e.withdraw(t.Context())
		})
		for _, err := range []error{approveErr, withdrawErr} {
			if err != nil && !errors.Is(err, apperror.ErrCancellationRequestNotPending) {
				t.Fatalf("iteration %d: unexpected error %v", i, err)
			}
		}
		r := e.requestRow(t, e.reqID)
		bk := e.bookingRow(t, e.bk1.PublicID)
		switch {
		case approveErr == nil && withdrawErr != nil:
			if r.Status != enums.CancellationRequestStatusApproved {
				t.Fatalf("iteration %d: approve won but request is %s", i, r.Status)
			}
			requireApproved(t, e, e.clk.Now())
			approved++
		case withdrawErr == nil && approveErr != nil:
			if r.Status != enums.CancellationRequestStatusWithdrawn || bk.Status != enums.BookingStatusConfirmed {
				t.Fatalf("iteration %d: withdraw won but request %s booking %s", i, r.Status, bk.Status)
			}
			if ps := e.paymentRows(t); ps[0].Status != enums.PaymentStatusSucceeded {
				t.Fatalf("iteration %d: payment %s, want succeeded", i, ps[0].Status)
			}
			if refunds := e.refundRows(t); len(refunds) != 0 {
				t.Fatalf("iteration %d: refunds %+v, want none", i, refunds)
			}
			withdrawn++
		default:
			t.Fatalf("iteration %d: approve err %v, withdraw err %v: want exactly one to win", i, approveErr, withdrawErr)
		}
	}
	t.Logf("outcomes over 20 iterations: approved %d, withdrawn %d", approved, withdrawn)
}

// Another customer holds a seat the approval frees: no deadlock, and the
// hold either finds the seat still booked or gets it after the approval.
func TestApprove_RacesCreateHold(t *testing.T) {
	got, unavailable := 0, 0
	for i := range 20 {
		e := newReviewEnv(t)
		other := e.customer(t, "other@example.com")
		var approveErr, holdErr error
		var hv *HoldView
		startTogether(2, func(j int) {
			if j == 0 {
				_, approveErr = e.rv.Approve(t.Context(), e.admin.ID, e.reqID)
				return
			}
			hv, holdErr = e.hold(t.Context(), other, leg(e.trip, "1A"))
		})
		if approveErr != nil {
			t.Fatalf("iteration %d: approve: %v", i, approveErr)
		}
		switch {
		case holdErr == nil:
			h := e.holdRow(t, hv.PublicID)
			if seats := e.seatsOf(t, e.trip, h.ID); len(seats) != 1 || seats[0] != "1A" {
				t.Fatalf("iteration %d: new hold seats %v, want [1A]", i, seats)
			}
			got++
		case errors.Is(holdErr, apperror.ErrSeatsUnavailable):
			if st := e.seatStates(t, e.trip, e.clk.Now(), "1A"); st["1A"] != enums.SeatStateAvailable {
				t.Fatalf("iteration %d: 1A = %s after approval, want available", i, st["1A"])
			}
			unavailable++
		default:
			t.Fatalf("iteration %d: hold: %v", i, holdErr)
		}
		if st := e.seatStates(t, e.trip, e.clk.Now(), "1B"); st["1B"] != enums.SeatStateAvailable {
			t.Fatalf("iteration %d: 1B = %s, want available", i, st["1B"])
		}
	}
	t.Logf("outcomes over 20 iterations: hold got 1A %d, seats unavailable %d", got, unavailable)
}

func TestReject(t *testing.T) {
	e := newReviewEnv(t)
	for _, c := range []struct {
		name, note, code string
	}{
		{"missing", "", "REQUIRED"},
		{"blank", "   ", "REQUIRED"},
		{"501 Thai characters", strings.Repeat("ก", 501), "TOO_LONG"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := e.rv.Reject(t.Context(), e.admin.ID, e.reqID, c.note)
			ae := asAppError(t, err)
			if ae.Code != "VALIDATION_FAILED" {
				t.Fatalf("err = %v, want VALIDATION_FAILED", err)
			}
			f := requireField(t, ae, "note", c.code)
			if c.code == "TOO_LONG" && f.Params["max"] != 500 {
				t.Errorf("params = %v, want max 500", f.Params)
			}
		})
	}

	note := strings.Repeat("ข", 499)
	v, err := e.rv.Reject(t.Context(), e.admin.ID, e.reqID, "  "+note+"  ")
	if err != nil {
		t.Fatalf("Reject: %v", err)
	}
	if v.Request.Status != enums.CancellationRequestStatusRejected || v.Request.DecisionNote == nil || *v.Request.DecisionNote != note {
		t.Errorf("request view = %+v", v.Request)
	}
	requireDecidedBy(t, v.DecidedByName, "Admin Somsri")
	if g, err := e.rv.Get(t.Context(), e.reqID); err != nil {
		t.Fatalf("Get after reject: %v", err)
	} else {
		requireDecidedBy(t, g.DecidedByName, "Admin Somsri")
	}
	r := e.requestRow(t, e.reqID)
	if r.Status != enums.CancellationRequestStatusRejected || r.DecidedBy == nil || *r.DecidedBy != e.admin.ID ||
		r.DecidedAt == nil || r.DecisionNote == nil || *r.DecisionNote != note {
		t.Errorf("stored request = %+v", r)
	}
	if s := e.bookingRow(t, e.bk1.PublicID).Status; s != enums.BookingStatusConfirmed {
		t.Errorf("booking status = %s, want confirmed", s)
	}

	cv, err := e.bk.GetBooking(t.Context(), e.user.ID, e.bk1.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	c := cv.Cancellation
	if c.Allowed || c.Reason != enums.CancellationBlockRequestRejected || c.Request == nil ||
		c.Request.Status != enums.CancellationRequestStatusRejected || c.Request.DecisionNote == nil || *c.Request.DecisionNote != note {
		t.Errorf("customer view = %+v / %+v", c, c.Request)
	}
	_, err = e.request(t.Context(), enums.CancellationRequestReasonChangeOfPlans, "")
	requireBlocked(t, err, enums.CancellationBlockRequestRejected)

	_, err = e.rv.Reject(t.Context(), e.admin.ID, e.reqID, "again")
	requireErr(t, err, apperror.ErrCancellationRequestNotPending)
	_, err = e.rv.Approve(t.Context(), e.admin.ID, e.reqID)
	requireErr(t, err, apperror.ErrCancellationRequestNotPending)
}

func TestReject_Lapsed(t *testing.T) {
	e := newReviewEnv(t)
	e.setClock(cancelDeparture)
	_, err := e.rv.Reject(t.Context(), e.admin.ID, e.reqID, "too late")
	requireErr(t, err, apperror.ErrCancellationRequestNotPending)
	if st := e.requestRow(t, e.reqID).Status; st != enums.CancellationRequestStatusPending {
		t.Errorf("stored status = %s, want pending", st)
	}
}

// paidBooking orders seat on trip for u, pays it through the success
// callback and returns its one booking.
func (e *reviewEnv) paidBooking(t *testing.T, u *models.User, trip *models.Trip, seat string) *OrderBookingView {
	t.Helper()
	return &e.paidOn(t, u, leg(trip, seat)).Bookings[0]
}

// queueBooking is paidBooking plus a request; it returns the request's ID.
func (e *reviewEnv) queueBooking(t *testing.T, u *models.User, trip *models.Trip, seat string) string {
	t.Helper()
	b := e.paidBooking(t, u, trip, seat)
	v, err := e.bk.RequestCancellation(t.Context(), RequestCancellationInput{
		UserID: u.ID, BookingPublicID: b.PublicID, Reason: enums.CancellationRequestReasonWrongBooking,
	})
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	return v.Cancellation.Request.PublicID
}

func TestQueue(t *testing.T) {
	e := newReviewEnv(t) // e.reqID: e.user's request, departure cancelDeparture (+72h)
	// A second customer with two requests on trips departing sooner.
	soon := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(30*time.Hour))
	sooner := e.cat.Trip(t, e.cat.RouteBA, holdNow.Add(28*time.Hour))
	other := e.customer(t, "other@example.com")
	e.clk.Advance(time.Second)
	reqSoon := e.queueBooking(t, other, soon, "1A")
	e.clk.Advance(time.Second)
	reqSooner := e.queueBooking(t, other, sooner, "1A")

	list := func(tab enums.CancellationQueueTab) *CancellationQueueResult {
		t.Helper()
		res, err := e.rv.List(t.Context(), CancellationQueueInput{Tab: tab, Page: 1, PerPage: 10})
		if err != nil {
			t.Fatalf("List %s: %v", tab, err)
		}
		return res
	}
	ids := func(res *CancellationQueueResult) []string {
		out := make([]string, len(res.Items))
		for i, it := range res.Items {
			out[i] = it.Request.PublicID
		}
		return out
	}

	res := list(enums.CancellationQueueTabPending)
	if got := ids(res); len(got) != 3 || got[0] != reqSooner || got[1] != reqSoon || got[2] != e.reqID {
		t.Fatalf("pending order = %v, want [%s %s %s] (by first departure)", got, reqSooner, reqSoon, e.reqID)
	}
	if res.Total != 3 || res.PendingCount != 3 || !res.ServerTime.Equal(e.clk.Now()) {
		t.Errorf("total %d pending %d server time %s", res.Total, res.PendingCount, res.ServerTime)
	}
	first := res.Items[0]
	if first.PreviousRequests != 1 || first.CustomerEmail != "other@example.com" || first.CustomerName != "Customer" ||
		first.PassengerCount != 1 || first.Total.StringFixed(2) != "650.00" ||
		first.FirstLeg.TripPublicID != sooner.PublicID || first.FirstLeg.Origin.Province == "" || first.FirstLeg.Origin.Address != "1 Main Road" || first.Reference == "" ||
		first.DecidedByName != nil || first.Request.Status != enums.CancellationRequestStatusPending {
		t.Errorf("first item = %+v", first)
	}
	if res.Items[1].PreviousRequests != 0 || res.Items[2].PreviousRequests != 0 {
		t.Errorf("previous = %d, %d, want 0, 0", res.Items[1].PreviousRequests, res.Items[2].PreviousRequests)
	}
	if n, err := e.rv.Count(t.Context()); err != nil || n != 3 {
		t.Errorf("Count = %d, %v, want 3", n, err)
	}

	// Decide two: the Admin rejects one, the customer withdraws the other.
	if _, err := e.rv.Reject(t.Context(), e.admin.ID, reqSoon, "นอกเงื่อนไข"); err != nil {
		t.Fatal(err)
	}
	e.clk.Advance(time.Second)
	if _, err := e.withdraw(t.Context()); err != nil {
		t.Fatal(err)
	}
	// Then sooner's trip departs: its pending request lapses.
	e.setClock(sooner.DepartureAt)

	res = list(enums.CancellationQueueTabPending)
	if len(res.Items) != 0 || res.Total != 0 || res.PendingCount != 0 {
		t.Errorf("pending after decisions = %v (total %d, pending %d), want none", ids(res), res.Total, res.PendingCount)
	}
	if n, err := e.rv.Count(t.Context()); err != nil || n != 0 {
		t.Errorf("Count = %d, %v, want 0", n, err)
	}
	res = list(enums.CancellationQueueTabDecided)
	// coalesce(decided_at, first departure) desc: lapsed (sooner's departure,
	// +28h) first, then the withdrawal, then the rejection.
	if got := ids(res); len(got) != 3 || got[0] != reqSooner || got[1] != e.reqID || got[2] != reqSoon {
		t.Fatalf("decided order = %v, want [%s %s %s]", got, reqSooner, e.reqID, reqSoon)
	}
	byID := map[string]CancellationQueueItem{}
	for _, it := range res.Items {
		byID[it.Request.PublicID] = it
	}
	if it := byID[reqSooner]; it.Request.Status != enums.CancellationRequestStatusLapsed || it.DecidedByName != nil {
		t.Errorf("lapsed item = %+v", it)
	}
	if it := byID[e.reqID]; it.Request.Status != enums.CancellationRequestStatusWithdrawn || it.DecidedByName != nil {
		t.Errorf("withdrawn item = %+v", it)
	}
	if it := byID[reqSoon]; it.Request.Status != enums.CancellationRequestStatusRejected || it.DecidedByName == nil ||
		*it.DecidedByName != "Admin Somsri" || it.Request.DecisionNote == nil {
		t.Errorf("rejected item = %+v", it)
	}

	// Paging keeps the tab total.
	page2, err := e.rv.List(t.Context(), CancellationQueueInput{Tab: enums.CancellationQueueTabDecided, Page: 2, PerPage: 2})
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(page2); len(got) != 1 || got[0] != reqSoon || page2.Total != 3 {
		t.Errorf("decided page 2 = %v (total %d), want [%s] of 3", got, page2.Total, reqSoon)
	}
}

// insertRequest stores a request on bookingPublicID created at created.
func (e *reviewEnv) insertRequest(t *testing.T, bookingPublicID string, status enums.CancellationRequestStatus, created time.Time) {
	t.Helper()
	r := &models.CancellationRequest{
		PublicID: id.New(), BookingID: e.bookingRow(t, bookingPublicID).ID, UserID: e.user.ID,
		Reason: enums.CancellationRequestReasonChangeOfPlans, Status: status, CreatedAt: created, UpdatedAt: created,
	}
	if status == enums.CancellationRequestStatusRejected {
		note := "no"
		r.DecisionNote = &note
	}
	if err := repository.NewCancellationRequestRepository(e.db).Create(t.Context(), r); err != nil {
		t.Fatal(err)
	}
}

func TestGetReview(t *testing.T) {
	e := newReviewEnv(t)
	reqAt := e.requestRow(t, e.reqID).CreatedAt
	// A second paid booking of the same customer, departing in 30h.
	soon := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(30*time.Hour))
	b2 := e.paidBooking(t, e.user, soon, "1A")
	// Before e.reqID: a pending request on b2 (lapses at its departure) and a
	// rejected one on bk1. After it: a withdrawn one on b2, not counted.
	e.insertRequest(t, b2.PublicID, enums.CancellationRequestStatusPending, reqAt.Add(-2*time.Hour))
	e.insertRequest(t, e.bk1.PublicID, enums.CancellationRequestStatusRejected, reqAt.Add(-time.Hour))
	e.insertRequest(t, b2.PublicID, enums.CancellationRequestStatusWithdrawn, reqAt.Add(time.Hour))
	e.setClock(soon.DepartureAt)

	v, err := e.rv.Get(t.Context(), e.reqID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if v.Request.PublicID != e.reqID || v.Request.Status != enums.CancellationRequestStatusPending ||
		v.Booking == nil || v.Booking.PublicID != e.bk1.PublicID || v.Booking.Status != enums.BookingStatusConfirmed ||
		len(v.Booking.Tickets) != 2 {
		t.Fatalf("view = %+v / booking %+v", v.Request, v.Booking)
	}
	var user models.User
	if err := e.db.First(&user, e.user.ID).Error; err != nil {
		t.Fatal(err)
	}
	c := v.Customer
	// Paid bookings count bookings: the round-trip order's two plus b2.
	if c.Name != "Customer" || c.Email != "pay@example.com" || c.PaidBookings != 3 || !c.MemberSince.Equal(user.CreatedAt) {
		t.Errorf("customer = %+v", c)
	}
	want := map[enums.CancellationRequestStatus]int{enums.CancellationRequestStatusLapsed: 1, enums.CancellationRequestStatusRejected: 1}
	if len(c.Previous) != len(want) || c.Previous[enums.CancellationRequestStatusLapsed] != 1 || c.Previous[enums.CancellationRequestStatusRejected] != 1 {
		t.Errorf("previous = %v, want %v", c.Previous, want)
	}
}

// refundRows reads every booking_refunds row ordered by id.
func (e *holdEnv) refundRows(t *testing.T) []models.BookingRefund {
	t.Helper()
	var rs []models.BookingRefund
	if err := e.db.Order("id").Find(&rs).Error; err != nil {
		t.Fatal(err)
	}
	return rs
}

// roundTripReviewEnv is a paid 2-passenger round trip (2600.00, both trips
// three days out) with a pending request on each booking in requestOn, and
// an Admin. It returns the request IDs by booking public ID.
func roundTripReviewEnv(t *testing.T, requestOn ...func(*payEnv) *OrderBookingView) (*reviewEnv, map[string]string) {
	t.Helper()
	e := newPayEnv(t)
	e.confirmedFarOut(t)
	reqs := map[string]string{}
	for _, pick := range requestOn {
		b := pick(e)
		v, err := e.requestOn(t.Context(), b.PublicID)
		if err != nil {
			t.Fatalf("request on %s: %v", b.Reference, err)
		}
		reqs[b.PublicID] = v.Cancellation.Request.PublicID
	}
	return &reviewEnv{payEnv: e, rv: e.reviewUC(e.clk.Now), admin: e.admin(t, "Admin Somsri", "admin@example.com")}, reqs
}

func outBooking(e *payEnv) *OrderBookingView { return e.bk1 }
func retBooking(e *payEnv) *OrderBookingView { return e.retBooking() }

// requireBookingKept checks a booking the approval must not touch: confirmed,
// its tickets valid, its seats booked and no refund.
func requireBookingKept(t *testing.T, e *reviewEnv, b *OrderBookingView, trip *models.Trip, seats ...string) {
	t.Helper()
	if row := e.bookingRow(t, b.PublicID); row.Status != enums.BookingStatusConfirmed || row.CancelledAt != nil {
		t.Errorf("booking %s status %s cancelled_at %v, want confirmed", b.Reference, row.Status, row.CancelledAt)
	}
	tickets := e.ticketsOf(t, b.PublicID)
	if len(tickets) != len(seats) {
		t.Fatalf("booking %s tickets = %d, want %d", b.Reference, len(tickets), len(seats))
	}
	for _, tk := range tickets {
		if tk.Status != enums.TicketStatusValid {
			t.Errorf("booking %s ticket %s = %s, want valid", b.Reference, tk.PublicID, tk.Status)
		}
	}
	for seat, st := range e.seatStates(t, trip, e.clk.Now(), seats...) {
		if st != enums.SeatStateBooked {
			t.Errorf("seat %s = %s, want booked", seat, st)
		}
	}
	v := e.getBooking(t, b.PublicID)
	if v.PaymentStatus != enums.PaymentStatusSucceeded || v.Refund != nil {
		t.Errorf("booking %s view payment %s refund %+v, want succeeded with no refund", b.Reference, v.PaymentStatus, v.Refund)
	}
}

// Review Focus 2: approving the return booking of a paid 2-passenger round
// trip refunds exactly that booking's 1300.00 from the order's payment and
// frees only its seats and tickets; the outbound booking stays as it was.
func TestApprove_RoundTripRefundsOnlyThatBooking(t *testing.T) {
	e, reqs := roundTripReviewEnv(t, retBooking)
	ret := e.retBooking()
	at := e.clk.Now()

	v, err := e.rv.Approve(t.Context(), e.admin.ID, reqs[ret.PublicID])
	if err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if v.Booking == nil || v.Booking.PublicID != ret.PublicID || v.Booking.PaymentStatus != enums.PaymentStatusRefunded ||
		v.Booking.Refund == nil || v.Booking.Refund.Amount.StringFixed(2) != "1300.00" {
		t.Fatalf("review booking = %+v", v.Booking)
	}

	row := e.bookingRow(t, ret.PublicID)
	if row.Status != enums.BookingStatusCancelled || row.CancellationReason == nil ||
		*row.CancellationReason != enums.CancellationReasonRequestApproved {
		t.Errorf("return status %s reason %v, want cancelled request_approved", row.Status, row.CancellationReason)
	}
	ps := e.paymentRows(t)
	if len(ps) != 1 || ps[0].Status != enums.PaymentStatusSucceeded || ps[0].Amount.StringFixed(2) != "2600.00" {
		t.Fatalf("payments = %+v, want one succeeded of 2600.00", ps)
	}
	refunds := e.refundRows(t)
	if len(refunds) != 1 || refunds[0].BookingID != row.ID || refunds[0].PaymentID != ps[0].ID ||
		refunds[0].Amount.StringFixed(2) != "1300.00" || !sameMicros(refunds[0].CreatedAt, at) {
		t.Errorf("refunds = %+v, want one of 1300.00 on booking %d from payment %d", refunds, row.ID, ps[0].ID)
	}
	for _, tk := range e.ticketsOf(t, ret.PublicID) {
		if tk.Status != enums.TicketStatusCancelled {
			t.Errorf("return ticket %s = %s, want cancelled", tk.PublicID, tk.Status)
		}
	}
	for seat, st := range e.seatStates(t, e.ret, at, "2A", "2B") {
		if st != enums.SeatStateAvailable {
			t.Errorf("return seat %s = %s, want available", seat, st)
		}
	}
	rv := e.getBooking(t, ret.PublicID)
	if rv.PaymentStatus != enums.PaymentStatusRefunded || rv.Refund == nil || rv.Refund.Amount.StringFixed(2) != "1300.00" {
		t.Errorf("return view payment %s refund %+v, want refunded 1300.00", rv.PaymentStatus, rv.Refund)
	}
	requireBookingKept(t, e, e.bk1, e.out, "1A", "1B")
}

// Approving both bookings of the order writes one refund each, and together
// they return exactly the payment.
func TestApprove_BothBookingsRefundsSumToPayment(t *testing.T) {
	e, reqs := roundTripReviewEnv(t, outBooking, retBooking)
	for _, b := range []*OrderBookingView{e.bk1, e.retBooking()} {
		if _, err := e.rv.Approve(t.Context(), e.admin.ID, reqs[b.PublicID]); err != nil {
			t.Fatalf("Approve %s: %v", b.Reference, err)
		}
	}
	ps := e.paymentRows(t)
	if len(ps) != 1 || ps[0].Status != enums.PaymentStatusSucceeded {
		t.Fatalf("payments = %+v, want one succeeded", ps)
	}
	refunds := e.refundRows(t)
	sum := decimal.Zero
	for _, r := range refunds {
		if r.PaymentID != ps[0].ID || r.Amount.StringFixed(2) != "1300.00" {
			t.Errorf("refund = %+v, want 1300.00 from payment %d", r, ps[0].ID)
		}
		sum = sum.Add(r.Amount)
	}
	if len(refunds) != 2 || refunds[0].BookingID == refunds[1].BookingID || !sum.Equal(ps[0].Amount) {
		t.Errorf("refunds = %+v (sum %s), want two bookings summing to %s", refunds, sum.StringFixed(2), ps[0].Amount.StringFixed(2))
	}
	for seat, st := range e.seatStates(t, e.out, e.clk.Now(), "1A", "1B") {
		if st != enums.SeatStateAvailable {
			t.Errorf("outbound seat %s = %s, want available", seat, st)
		}
	}
}

// The refunds of an order never sum to more than its succeeded payment: an
// approval that would is refused and changes nothing.
func TestApprove_RefusesRefundBeyondPayment(t *testing.T) {
	e, reqs := roundTripReviewEnv(t, retBooking)
	out := e.bookingRow(t, e.bk1.PublicID)
	p := e.paymentRows(t)[0]
	// A stray refund on the outbound larger than its share (not something any
	// path writes) leaves less than the return's 1300.00 of the payment.
	if err := e.db.Exec(`INSERT INTO booking_refunds (booking_id, payment_id, amount) VALUES (?, ?, 1300.01)`, out.ID, p.ID).Error; err != nil {
		t.Fatal(err)
	}
	_, err := e.rv.Approve(t.Context(), e.admin.ID, reqs[e.retBooking().PublicID])
	if ae := asAppError(t, err); ae.Status != 500 {
		t.Fatalf("err = %v, want internal", err)
	}
	if row := e.bookingRow(t, e.retBooking().PublicID); row.Status != enums.BookingStatusConfirmed {
		t.Errorf("return status = %s, want confirmed", row.Status)
	}
	if refunds := e.refundRows(t); len(refunds) != 1 {
		t.Errorf("refunds = %+v, want only the stray one", refunds)
	}
	if st := e.requestRow(t, reqs[e.retBooking().PublicID]).Status; st != enums.CancellationRequestStatusPending {
		t.Errorf("request = %s, want pending", st)
	}
	for seat, st := range e.seatStates(t, e.ret, e.clk.Now(), "2A", "2B") {
		if st != enums.SeatStateBooked {
			t.Errorf("return seat %s = %s, want booked", seat, st)
		}
	}
}
