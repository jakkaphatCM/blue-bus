//go:build integration

package usecase

import (
	"context"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// getBooking reads the owner's booking at the env's clock.
func (e *payEnv) getBooking(t *testing.T, publicID string) *BookingView {
	t.Helper()
	v, err := e.bk.GetBooking(t.Context(), e.user.ID, publicID)
	if err != nil {
		t.Fatalf("GetBooking %s: %v", publicID, err)
	}
	return v
}

// payOrder runs one successful attempt and its callback on e.order.
func (e *payEnv) payOrder(t *testing.T) *PaymentView {
	t.Helper()
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(payDelay)
	e.callback(t, e.pay, successCallback(p), "succeeded")
	return p
}

// requirePendingOrder checks v's pendingOrder names the order total and
// exactly the other bookings' references and totals.
func requirePendingOrder(t *testing.T, name string, got *PendingOrderView, total string, others ...OrderBookingView) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s: pendingOrder = nil, want total %s", name, total)
	}
	if got.Total.StringFixed(2) != total || got.Others == nil || len(got.Others) != len(others) {
		t.Fatalf("%s: pendingOrder = %+v, want total %s with %d others", name, got, total, len(others))
	}
	for i, o := range others {
		if got.Others[i].Reference != o.Reference || got.Others[i].Total.StringFixed(2) != o.Total.StringFixed(2) {
			t.Errorf("%s: others[%d] = %+v, want %s %s", name, i, got.Others[i], o.Reference, o.Total.StringFixed(2))
		}
	}
}

func TestGetBooking_PaidRoundTripShowsOwnShare(t *testing.T) {
	e := newPayEnv(t)
	e.payOrder(t)

	for i, b := range e.order.Bookings {
		v := e.getBooking(t, b.PublicID)
		if v.Total.StringFixed(2) != "1300.00" || v.PaymentStatus != enums.PaymentStatusSucceeded || v.Refund != nil ||
			v.OrderID != e.order.PublicID || len(v.Legs) != 1 || v.Status != enums.BookingStatusConfirmed {
			t.Errorf("booking %d: total %s payment %s refund %+v order %q legs %d status %s",
				i, v.Total.StringFixed(2), v.PaymentStatus, v.Refund, v.OrderID, len(v.Legs), v.Status)
		}
		if v.LatestPaymentStatus == nil || *v.LatestPaymentStatus != enums.PaymentStatusSucceeded {
			t.Errorf("booking %d: latest = %v, want succeeded", i, v.LatestPaymentStatus)
		}
		if v.PendingOrder != nil {
			t.Errorf("booking %d: pendingOrder = %+v on a paid order, want nil", i, v.PendingOrder)
		}
		if len(v.Tickets) != 2 {
			t.Errorf("booking %d: tickets = %d, want 2", i, len(v.Tickets))
		}
		wantTrip := []string{e.out.PublicID, e.ret.PublicID}[i]
		if len(v.Legs) == 1 && v.Legs[0].Trip.PublicID != wantTrip {
			t.Errorf("booking %d: trip %s, want %s", i, v.Legs[0].Trip.PublicID, wantTrip)
		}
	}
}

// Each booking shows its own refund: the refunded booking reads refunded with
// its 1300.00, the other still reads succeeded.
func TestGetBooking_RefundedBookingShowsOwnRefund(t *testing.T) {
	e := newPayEnv(t)
	p := e.payOrder(t)
	ret := e.bookingRow(t, e.order.Bookings[1].PublicID)
	at := e.clk.Now()
	if err := repository.NewPaymentRepository(e.db).AddBookingRefund(t.Context(), &models.BookingRefund{
		BookingID: ret.ID, PaymentID: e.paymentRow(t, p.PublicID).ID, Amount: ret.Total, CreatedAt: at,
	}); err != nil {
		t.Fatal(err)
	}

	v := e.getBooking(t, ret.PublicID)
	if v.PaymentStatus != enums.PaymentStatusRefunded || v.Refund == nil ||
		v.Refund.Amount.StringFixed(2) != "1300.00" || !sameMicros(v.Refund.RefundedAt, at) {
		t.Errorf("refunded booking: payment %s refund %+v", v.PaymentStatus, v.Refund)
	}
	if v.LatestPaymentStatus == nil || *v.LatestPaymentStatus != enums.PaymentStatusSucceeded {
		t.Errorf("refunded booking latest = %v, want succeeded (the order's attempt)", v.LatestPaymentStatus)
	}
	out := e.getBooking(t, e.order.Bookings[0].PublicID)
	if out.PaymentStatus != enums.PaymentStatusSucceeded || out.Refund != nil {
		t.Errorf("other booking: payment %s refund %+v, want succeeded with none", out.PaymentStatus, out.Refund)
	}
}

func TestGetBooking_PendingShowsLatestAttempt(t *testing.T) {
	e := newPayEnv(t)
	v := e.getBooking(t, e.bk1.PublicID)
	if v.PaymentStatus != enums.PaymentStatusPending || v.LatestPaymentStatus != nil || v.Refund != nil ||
		v.ConfirmedAt != nil || v.Tickets == nil || len(v.Tickets) != 0 || v.OrderID != e.order.PublicID {
		t.Errorf("fresh: payment %s latest %v refund %+v confirmedAt %v tickets %v order %q",
			v.PaymentStatus, v.LatestPaymentStatus, v.Refund, v.ConfirmedAt, v.Tickets, v.OrderID)
	}

	reason := enums.FailureCardDeclined
	failed := e.startPayment(t, enums.PaymentOutcomeFailure, &reason)
	for _, b := range e.order.Bookings {
		v = e.getBooking(t, b.PublicID)
		if v.LatestPaymentStatus == nil || *v.LatestPaymentStatus != enums.PaymentStatusPending || v.PaymentStatus != enums.PaymentStatusPending {
			t.Errorf("%s while paying: latest %v payment %s, want pending", b.Reference, v.LatestPaymentStatus, v.PaymentStatus)
		}
	}
	e.clk.Advance(payDelay)
	e.callback(t, e.pay, PaymentCallback{PaymentID: failed.PublicID, Outcome: enums.PaymentOutcomeFailure, FailureReason: &reason}, "failed")
	for _, b := range e.order.Bookings {
		v = e.getBooking(t, b.PublicID)
		if v.LatestPaymentStatus == nil || *v.LatestPaymentStatus != enums.PaymentStatusFailed || v.PaymentStatus != enums.PaymentStatusFailed ||
			v.Status != enums.BookingStatusPendingPayment || len(v.Tickets) != 0 {
			t.Errorf("%s after failure: latest %v payment %s status %s tickets %d",
				b.Reference, v.LatestPaymentStatus, v.PaymentStatus, v.Status, len(v.Tickets))
		}
	}
}

// A success that lands after the order's deadline ends refund_required, and
// both bookings of the order show it.
func TestGetBooking_RefundRequiredOrder(t *testing.T) {
	e := newPayEnv(t)
	p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
	e.clk.Advance(e.order.ExpiresAt.Add(payDelay).Sub(e.clk.Now()))
	e.callback(t, e.pay, successCallback(p), "refund_required")

	for _, b := range e.order.Bookings {
		v := e.getBooking(t, b.PublicID)
		if v.Status != enums.BookingStatusExpired || v.PaymentStatus != enums.PaymentStatusRefundRequired ||
			v.LatestPaymentStatus == nil || *v.LatestPaymentStatus != enums.PaymentStatusRefundRequired ||
			v.Refund != nil || v.PendingOrder != nil {
			t.Errorf("%s: status %s payment %s latest %v refund %+v pendingOrder %+v",
				b.Reference, v.Status, v.PaymentStatus, v.LatestPaymentStatus, v.Refund, v.PendingOrder)
		}
	}
}

// pendingOrder is filled only while the order awaits payment, and names the
// order's other bookings, never the booking itself.
func TestGetBooking_PendingOrder(t *testing.T) {
	t.Run("round trip, pending", func(t *testing.T) {
		e := newPayEnv(t)
		out, ret := e.order.Bookings[0], e.order.Bookings[1]
		requirePendingOrder(t, "outbound", e.getBooking(t, out.PublicID).PendingOrder, "2600.00", ret)
		requirePendingOrder(t, "return", e.getBooking(t, ret.PublicID).PendingOrder, "2600.00", out)
		requirePendingOrder(t, "admin read", mustGetAny(t, e, ret.PublicID).PendingOrder, "2600.00", out)
	})
	t.Run("one way, pending", func(t *testing.T) {
		e := newOneWayPayEnv(t)
		requirePendingOrder(t, "one way", e.getBooking(t, e.bk1.PublicID).PendingOrder, "1300.00")
	})
	for name, end := range map[string]func(t *testing.T, e *payEnv){
		"paid": func(t *testing.T, e *payEnv) { e.payOrder(t) },
		"at the deadline": func(t *testing.T, e *payEnv) {
			e.clk.Advance(e.order.ExpiresAt.Sub(e.clk.Now()))
		},
		"expired by the sweeper": func(t *testing.T, e *payEnv) {
			e.clk.Advance(e.order.ExpiresAt.Sub(e.clk.Now()))
			if n, err := e.ord.ExpireDueOrders(t.Context()); err != nil || n != 1 {
				t.Fatalf("ExpireDueOrders = %d, %v", n, err)
			}
		},
		"cancelled": func(t *testing.T, e *payEnv) {
			if _, err := e.ord.CancelOrder(t.Context(), e.user.ID, e.order.PublicID); err != nil {
				t.Fatalf("CancelOrder: %v", err)
			}
		},
	} {
		for _, oneWay := range []bool{false, true} {
			label := name + map[bool]string{false: ", round trip", true: ", one way"}[oneWay]
			t.Run(label, func(t *testing.T) {
				e := newPayEnv(t)
				if oneWay {
					e = newOneWayPayEnv(t)
				}
				end(t, e)
				for _, b := range e.order.Bookings {
					if v := e.getBooking(t, b.PublicID); v.PendingOrder != nil {
						t.Errorf("%s: pendingOrder = %+v, want nil", b.Reference, v.PendingOrder)
					}
				}
			})
		}
	}
}

func mustGetAny(t *testing.T, e *payEnv, publicID string) *BookingView {
	t.Helper()
	v, err := e.bk.GetBookingAny(t.Context(), publicID)
	if err != nil {
		t.Fatalf("GetBookingAny: %v", err)
	}
	return v
}

// countingOrders counts the per-row order lookups a list read makes.
type countingOrders struct {
	repository.OrderRepository
	findByID int
}

func (r *countingOrders) FindByID(ctx context.Context, id uint) (*models.Order, error) {
	r.findByID++
	return r.OrderRepository.FindByID(ctx, id)
}

func (e *payEnv) list(t *testing.T, tab enums.BookingTab) []BookingListItemView {
	t.Helper()
	res, err := e.bk.ListBookings(t.Context(), BookingListInput{UserID: e.user.ID, Tab: tab, Page: 1, PerPage: 10})
	if err != nil {
		t.Fatalf("ListBookings %s: %v", tab, err)
	}
	return res.Items
}

func TestListBookings_RoundTripOrderListsTwoItems(t *testing.T) {
	e := newPayEnv(t)
	out, ret := e.order.Bookings[0], e.order.Bookings[1]

	requireItems := func(label string, items []BookingListItemView, payment enums.PaymentStatus, latest *enums.PaymentStatus) {
		t.Helper()
		if len(items) != 2 {
			t.Fatalf("%s: %d items, want 2", label, len(items))
		}
		if items[0].PublicID != out.PublicID || items[1].PublicID != ret.PublicID || items[0].Reference == items[1].Reference {
			t.Errorf("%s: items %s/%s, want %s then %s", label, items[0].Reference, items[1].Reference, out.Reference, ret.Reference)
		}
		for i, it := range items {
			if it.OrderID != e.order.PublicID || len(it.Legs) != 1 || it.Total.StringFixed(2) != "1300.00" ||
				it.PaymentStatus != payment || it.PassengerCount != 2 {
				t.Errorf("%s: item %d order %q legs %d total %s payment %s pax %d",
					label, i, it.OrderID, len(it.Legs), it.Total.StringFixed(2), it.PaymentStatus, it.PassengerCount)
			}
			switch {
			case latest == nil && it.LatestPaymentStatus != nil:
				t.Errorf("%s: item %d latest = %s, want nil", label, i, *it.LatestPaymentStatus)
			case latest != nil && (it.LatestPaymentStatus == nil || *it.LatestPaymentStatus != *latest):
				t.Errorf("%s: item %d latest = %v, want %s", label, i, it.LatestPaymentStatus, *latest)
			}
		}
		if len(items[0].Legs) == 1 && len(items[1].Legs) == 1 &&
			(items[0].Legs[0].TripPublicID != e.out.PublicID || items[1].Legs[0].TripPublicID != e.ret.PublicID) {
			t.Errorf("%s: legs %s/%s", label, items[0].Legs[0].TripPublicID, items[1].Legs[0].TripPublicID)
		}
	}

	items := e.list(t, enums.BookingTabUpcoming)
	requireItems("pending", items, enums.PaymentStatusPending, nil)
	requirePendingOrder(t, "pending outbound", items[0].PendingOrder, "2600.00", ret)
	requirePendingOrder(t, "pending return", items[1].PendingOrder, "2600.00", out)

	reason := enums.FailureCardDeclined
	failed := e.startPayment(t, enums.PaymentOutcomeFailure, &reason)
	e.clk.Advance(payDelay)
	e.callback(t, e.pay, PaymentCallback{PaymentID: failed.PublicID, Outcome: enums.PaymentOutcomeFailure, FailureReason: &reason}, "failed")
	st := enums.PaymentStatusFailed
	requireItems("failed", e.list(t, enums.BookingTabUpcoming), enums.PaymentStatusFailed, &st)

	e.payOrder(t)
	orders := &countingOrders{OrderRepository: repository.NewOrderRepository(e.db)}
	e.bk = NewBookingUsecase(BookingDeps{
		Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
		Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
		Orders: orders, Bookings: repository.NewBookingRepository(e.db), Payments: repository.NewPaymentRepository(e.db),
		Tickets: repository.NewTicketRepository(e.db), CancellationRequests: repository.NewCancellationRequestRepository(e.db),
		Clock: e.clk.Now,
	})
	items = e.list(t, enums.BookingTabUpcoming)
	st = enums.PaymentStatusSucceeded
	requireItems("paid", items, enums.PaymentStatusSucceeded, &st)
	for i, it := range items {
		if it.PendingOrder != nil {
			t.Errorf("paid item %d: pendingOrder = %+v, want nil", i, it.PendingOrder)
		}
	}
	if orders.findByID != 0 {
		t.Errorf("ListBookings looked up orders one by one (%d FindByID calls), want one batch read", orders.findByID)
	}
}

// One-way pending: pendingOrder has the order total and no other booking.
// Once expired it moves to history with pendingOrder null.
func TestListBookings_OneWayPendingOrder(t *testing.T) {
	e := newOneWayPayEnv(t)
	items := e.list(t, enums.BookingTabUpcoming)
	if len(items) != 1 || items[0].OrderID != e.order.PublicID {
		t.Fatalf("upcoming = %+v, want the one booking", items)
	}
	requirePendingOrder(t, "one way", items[0].PendingOrder, "1300.00")

	e.clk.Advance(e.order.ExpiresAt.Sub(e.clk.Now()))
	items = e.list(t, enums.BookingTabHistory)
	if len(items) != 1 || items[0].Status != enums.BookingStatusExpired || items[0].PendingOrder != nil ||
		items[0].PaymentStatus != enums.PaymentStatusExpired {
		t.Fatalf("history = %+v, want the expired booking with no pendingOrder", items)
	}
}

// afterBookingRead runs hook once, inside the first Details call (the read
// right after the booking row), before Details itself queries.
type afterBookingRead struct {
	repository.BookingRepository
	hook func()
}

func (r *afterBookingRead) Details(ctx context.Context, bookingID uint) ([]models.BookingPassenger, []models.BookingItem, error) {
	if r.hook != nil {
		h := r.hook
		r.hook = nil
		h()
	}
	return r.BookingRepository.Details(ctx, bookingID)
}

// A confirm that commits between the booking read and the order and payment
// reads of GetBooking or GetBookingAny must not leak into the view: the whole
// view is the pre-confirm state.
func TestBookingReads_OneSnapshot(t *testing.T) {
	reads := map[string]func(BookingUsecase, *payEnv) (*BookingView, error){
		"GetBooking": func(uc BookingUsecase, e *payEnv) (*BookingView, error) {
			return uc.GetBooking(t.Context(), e.user.ID, e.bk1.PublicID)
		},
		"GetBookingAny": func(uc BookingUsecase, e *payEnv) (*BookingView, error) {
			return uc.GetBookingAny(t.Context(), e.bk1.PublicID)
		},
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) {
			e := newPayEnv(t)
			p := e.startPayment(t, enums.PaymentOutcomeSuccess, nil)
			e.clk.Advance(payDelay)

			bookings := &afterBookingRead{BookingRepository: repository.NewBookingRepository(e.db)}
			bookings.hook = func() {
				e.callback(t, e.pay, successCallback(p), "succeeded")
			}
			reader := NewBookingUsecase(BookingDeps{
				Tx: e.db, Users: repository.NewUserRepository(e.db), Trips: repository.NewTripRepository(e.db),
				Seats: repository.NewTripSeatRepository(e.db), Holds: repository.NewHoldRepository(e.db),
				Orders: repository.NewOrderRepository(e.db), Bookings: bookings, Payments: repository.NewPaymentRepository(e.db),
				Tickets: repository.NewTicketRepository(e.db), CancellationRequests: repository.NewCancellationRequestRepository(e.db), Clock: e.clk.Now,
			})

			v, err := read(reader, e)
			if err != nil || v == nil {
				t.Fatalf("%s = %v, %v", name, v, err)
			}
			if bookings.hook != nil {
				t.Fatal("hook did not run")
			}
			if v.Status != enums.BookingStatusPendingPayment || v.ConfirmedAt != nil ||
				v.LatestPaymentStatus == nil || *v.LatestPaymentStatus != enums.PaymentStatusPending ||
				v.PaymentStatus != enums.PaymentStatusPending || len(v.Tickets) != 0 || v.PendingOrder == nil {
				t.Errorf("mixed view: status=%s confirmedAt=%v latest=%v paymentStatus=%s tickets=%d pendingOrder=%+v",
					v.Status, v.ConfirmedAt, v.LatestPaymentStatus, v.PaymentStatus, len(v.Tickets), v.PendingOrder)
			}
			requireOrderConfirmed(t, e.holdEnv, e.order, p, e.clk.Now())

			// The next read sees the confirm in full.
			v, err = read(reader, e)
			if err != nil {
				t.Fatalf("%s again: %v", name, err)
			}
			if v.Status != enums.BookingStatusConfirmed || v.LatestPaymentStatus == nil ||
				*v.LatestPaymentStatus != enums.PaymentStatusSucceeded || len(v.Tickets) != 2 || v.PendingOrder != nil {
				t.Errorf("after confirm: status=%s latest=%v tickets=%d pendingOrder=%+v",
					v.Status, v.LatestPaymentStatus, len(v.Tickets), v.PendingOrder)
			}
		})
	}
}
