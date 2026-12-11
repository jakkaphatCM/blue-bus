//go:build integration

package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// orderStatusFor is the order status a booking fixture's status implies.
func orderStatusFor(s enums.BookingStatus) enums.OrderStatus {
	switch s {
	case enums.BookingStatusPendingPayment:
		return enums.OrderStatusPendingPayment
	case enums.BookingStatusConfirmed, enums.BookingStatusCompleted:
		return enums.OrderStatusPaid
	case enums.BookingStatusExpired:
		return enums.OrderStatusExpired
	}
	return enums.OrderStatusCancelled
}

// newOrder inserts an order of the given status on a fresh converted hold (the
// hold is inactive so a user can own several without tripping
// holds_one_active_per_user). A cancelled order gets reason replaced, a paid
// one paid_at.
func newOrder(t *testing.T, db *repo.DB, userID uint, status enums.OrderStatus, expiresAt time.Time) *models.Order {
	t.Helper()
	h, err := newHold(t, db, userID, enums.HoldStatusConverted)
	if err != nil {
		t.Fatalf("hold: %v", err)
	}
	o := &models.Order{
		PublicID:     id.New(),
		UserID:       userID,
		HoldID:       h.ID,
		Status:       status,
		ContactPhone: "0812345678",
		ContactEmail: "a@example.com",
		ExpiresAt:    expiresAt,
		Total:        decimal.RequireFromString("650.00"),
	}
	now := time.Now()
	switch status {
	case enums.OrderStatusCancelled:
		reason := enums.CancellationReasonReplaced
		o.CancellationReason, o.CancelledAt = &reason, &now
	case enums.OrderStatusPaid:
		o.PaidAt = &now
	}
	if err := repository.NewOrderRepository(db).Create(t.Context(), o); err != nil {
		t.Fatalf("order: %v", err)
	}
	return o
}

// bookingOn builds (does not insert) a booking of the given status on o, with
// o's user, contact and deadline. A cancelled booking also gets the reason the
// database CHECK demands.
func bookingOn(o *models.Order, ref string, status enums.BookingStatus) *models.Booking {
	b := &models.Booking{
		PublicID:     id.New(),
		Reference:    ref,
		UserID:       o.UserID,
		OrderID:      o.ID,
		Status:       status,
		ContactPhone: o.ContactPhone,
		ContactEmail: o.ContactEmail,
		ExpiresAt:    o.ExpiresAt,
		Total:        decimal.RequireFromString("650.00"),
	}
	if status == enums.BookingStatusCancelled {
		reason, at := enums.CancellationReasonReplaced, time.Now()
		b.CancellationReason, b.CancelledAt = &reason, &at
	}
	return b
}

func insertBooking(t *testing.T, db *repo.DB, b *models.Booking) *models.Booking {
	t.Helper()
	if err := repository.NewBookingRepository(db).CreateWithReference(t.Context(), b, fixedRef(b.Reference), 1); err != nil {
		t.Fatalf("booking %s: %v", b.Reference, err)
	}
	return b
}

func TestOrderRepo_OnePendingPerUser(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	other := newUser(t, db, "b@example.com")
	exp := time.Now().Add(time.Hour)
	first := newOrder(t, db, u.ID, enums.OrderStatusPendingPayment, exp)
	newOrder(t, db, other.ID, enums.OrderStatusPendingPayment, exp)

	h, err := newHold(t, db, u.ID, enums.HoldStatusConverted)
	if err != nil {
		t.Fatal(err)
	}
	r := repository.NewOrderRepository(db)
	second := &models.Order{PublicID: id.New(), UserID: u.ID, HoldID: h.ID, Status: enums.OrderStatusPendingPayment,
		ContactPhone: "0812345678", ContactEmail: "a@example.com", ExpiresAt: exp, Total: decimal.RequireFromString("650.00")}
	uniqueViolation(t, r.Create(ctx, second), "orders_one_pending_per_user")

	if err := r.MarkCancelled(ctx, first.ID, enums.CancellationReasonReplaced, time.Now()); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	second.ID = 0
	if err := r.Create(ctx, second); err != nil {
		t.Fatalf("pending after cancel: %v", err)
	}
}

func TestOrderRepo_Lookups(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	other := newUser(t, db, "b@example.com")
	now := time.Now().UTC().Truncate(time.Microsecond)
	r := repository.NewOrderRepository(db)

	paid := newOrder(t, db, u.ID, enums.OrderStatusPaid, now.Add(-time.Hour))
	if _, err := r.FindPendingByUser(ctx, u.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("pending with none = %v, want ErrNotFound", err)
	}
	due := newOrder(t, db, u.ID, enums.OrderStatusPendingPayment, now)

	if got, err := r.FindByID(ctx, paid.ID); err != nil || got.PublicID != paid.PublicID || got.Status != enums.OrderStatusPaid || got.PaidAt == nil {
		t.Fatalf("FindByID = %+v, %v", got, err)
	}
	if got, err := r.FindByHoldID(ctx, due.HoldID); err != nil || got.ID != due.ID {
		t.Fatalf("FindByHoldID = %+v, %v", got, err)
	}
	if got, err := r.FindOwnedByPublicID(ctx, due.PublicID, u.ID); err != nil || got.ID != due.ID {
		t.Fatalf("owned = %+v, %v", got, err)
	}
	if _, err := r.FindOwnedByPublicID(ctx, due.PublicID, other.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("other user = %v, want ErrNotFound", err)
	}
	// Any deadline: a pending order at its deadline is still found ...
	if got, err := r.FindPendingByUser(ctx, u.ID); err != nil || got.ID != due.ID {
		t.Fatalf("FindPendingByUser = %+v, %v", got, err)
	}
	// ... but it is not live (expires_at == now is expired, the StatusAt rule).
	if _, err := r.FindLivePendingByUser(ctx, u.ID, now); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("live at deadline = %v, want ErrNotFound", err)
	}
	if got, err := r.FindLivePendingByUser(ctx, u.ID, now.Add(-time.Microsecond)); err != nil || got.ID != due.ID {
		t.Fatalf("live before deadline = %+v, %v", got, err)
	}
	err := db.InTx(ctx, func(ctx context.Context) error {
		got, err := r.FindByIDForUpdate(ctx, due.ID)
		if err != nil || got.ID != due.ID {
			t.Fatalf("for update = %+v, %v", got, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.FindByID(ctx, 999999); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("missing = %v, want ErrNotFound", err)
	}
}

func TestOrderRepo_Writes(t *testing.T) {
	db, ctx := setup(t)
	u1, u2, u3 := newUser(t, db, "a@example.com"), newUser(t, db, "b@example.com"), newUser(t, db, "c@example.com")
	exp := time.Now().Add(time.Hour)
	r := repository.NewOrderRepository(db)
	paid := newOrder(t, db, u1.ID, enums.OrderStatusPendingPayment, exp)
	cancelled := newOrder(t, db, u2.ID, enums.OrderStatusPendingPayment, exp)
	expired := newOrder(t, db, u3.ID, enums.OrderStatusPendingPayment, exp)
	at := time.Now().UTC().Truncate(time.Microsecond)

	if err := r.MarkPaid(ctx, paid.ID, at); err != nil {
		t.Fatal(err)
	}
	if err := r.MarkCancelled(ctx, cancelled.ID, enums.CancellationReasonCustomer, at); err != nil {
		t.Fatal(err)
	}
	if err := r.SetStatus(ctx, expired.ID, enums.OrderStatusExpired); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.FindByID(ctx, paid.ID); got.Status != enums.OrderStatusPaid || got.PaidAt == nil || !got.PaidAt.Equal(at) {
		t.Errorf("paid = %+v", got)
	}
	if got, _ := r.FindByID(ctx, cancelled.ID); got.Status != enums.OrderStatusCancelled || got.CancelledAt == nil ||
		!got.CancelledAt.Equal(at) || got.CancellationReason == nil || *got.CancellationReason != enums.CancellationReasonCustomer {
		t.Errorf("cancelled = %+v", got)
	}
	if got, _ := r.FindByID(ctx, expired.ID); got.Status != enums.OrderStatusExpired || got.CancelledAt != nil {
		t.Errorf("expired = %+v", got)
	}
	// SetStatus cannot cancel: the CHECK demands a reason (use MarkCancelled).
	var pgErr *pgconn.PgError
	if err := r.SetStatus(ctx, paid.ID, enums.OrderStatusCancelled); !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Fatalf("SetStatus(cancelled) = %v, want a 23514 check violation", err)
	}
}

func TestOrderRepo_ListDueBoundary(t *testing.T) {
	db, ctx := setup(t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	mk := func(email string, exp time.Time, status enums.OrderStatus) *models.Order {
		return newOrder(t, db, newUser(t, db, email).ID, status, exp)
	}
	later := mk("a@example.com", now.Add(-time.Minute), enums.OrderStatusPendingPayment)
	atNow := mk("b@example.com", now, enums.OrderStatusPendingPayment)
	mk("c@example.com", now.Add(time.Microsecond), enums.OrderStatusPendingPayment)
	mk("d@example.com", now.Add(-time.Hour), enums.OrderStatusCancelled)
	mk("e@example.com", now.Add(-time.Hour), enums.OrderStatusExpired)

	got, err := repository.NewOrderRepository(db).ListDue(ctx, now, 10)
	if err != nil {
		t.Fatalf("ListDue: %v", err)
	}
	if len(got) != 2 || got[0].ID != later.ID || got[1].ID != atNow.ID {
		t.Fatalf("due = %+v, want the overdue order then the one due at now", got)
	}
	if got, _ := repository.NewOrderRepository(db).ListDue(ctx, now, 1); len(got) != 1 || got[0].ID != later.ID {
		t.Fatalf("limit 1 = %+v", got)
	}
}

func TestBookingRepo_LockByOrderOrdersByID(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	other := newUser(t, db, "b@example.com")
	exp := time.Now().Add(time.Hour)
	o := newOrder(t, db, u.ID, enums.OrderStatusPendingPayment, exp)
	b1 := insertBooking(t, db, bookingOn(o, "OUT001", enums.BookingStatusPendingPayment))
	b2 := insertBooking(t, db, bookingOn(o, "RET001", enums.BookingStatusPendingPayment))
	insertBooking(t, db, bookingOn(newOrder(t, db, other.ID, enums.OrderStatusPendingPayment, exp), "OTH001", enums.BookingStatusPendingPayment))
	r := repository.NewBookingRepository(db)

	if got, err := r.ListByOrder(ctx, o.ID); err != nil || len(got) != 2 || got[0].ID != b1.ID || got[1].ID != b2.ID {
		t.Fatalf("ListByOrder = %+v, %v", got, err)
	}
	err := db.InTx(ctx, func(ctx context.Context) error {
		got, err := r.LockByOrder(ctx, o.ID)
		if err != nil || len(got) != 2 || got[0].ID != b1.ID || got[1].ID != b2.ID {
			t.Fatalf("LockByOrder = %+v, %v", got, err)
		}
		// The rows are locked: another transaction cannot take them.
		other := db.Conn(context.Background()).Begin()
		defer other.Rollback()
		err = other.Exec("SELECT id FROM bookings WHERE id = ? FOR UPDATE NOWAIT", b2.ID).Error
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "55P03" {
			t.Fatalf("second locker: err = %v, want 55P03 lock_not_available", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// ListByIDs reads a page's orders in one query; unknown ids are skipped.
func TestOrderRepo_ListByIDs(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	exp := time.Now().Add(time.Hour)
	o1 := newOrder(t, db, u.ID, enums.OrderStatusPaid, exp)
	o2 := newOrder(t, db, u.ID, enums.OrderStatusPendingPayment, exp)
	newOrder(t, db, u.ID, enums.OrderStatusExpired, exp)
	r := repository.NewOrderRepository(db)

	got, err := r.ListByIDs(ctx, []uint{o2.ID, o1.ID, 999999})
	if err != nil || len(got) != 2 || got[0].ID != o1.ID || got[1].ID != o2.ID ||
		got[0].Status != enums.OrderStatusPaid || got[1].PublicID != o2.PublicID {
		t.Fatalf("ListByIDs = %+v, %v; want o1, o2 by id", got, err)
	}
	if got, err := r.ListByIDs(ctx, nil); err != nil || len(got) != 0 {
		t.Fatalf("ListByIDs(nil) = %+v, %v", got, err)
	}
}

// ListByOrders reads the bookings of several orders, by order then id.
func TestBookingRepo_ListByOrders(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	other := newUser(t, db, "b@example.com")
	exp := time.Now().Add(time.Hour)
	o1 := newOrder(t, db, u.ID, enums.OrderStatusPendingPayment, exp)
	o2 := newOrder(t, db, other.ID, enums.OrderStatusPendingPayment, exp)
	b2 := insertBooking(t, db, bookingOn(o2, "TWO001", enums.BookingStatusPendingPayment))
	b1 := insertBooking(t, db, bookingOn(o1, "OUT001", enums.BookingStatusPendingPayment))
	b3 := insertBooking(t, db, bookingOn(o1, "RET001", enums.BookingStatusPendingPayment))
	insertBooking(t, db, bookingOn(newOrder(t, db, u.ID, enums.OrderStatusPaid, exp), "OTH001", enums.BookingStatusConfirmed))
	r := repository.NewBookingRepository(db)

	got, err := r.ListByOrders(ctx, []uint{o2.ID, o1.ID})
	if err != nil || len(got) != 3 || got[0].ID != b1.ID || got[1].ID != b3.ID || got[2].ID != b2.ID {
		t.Fatalf("ListByOrders = %+v, %v; want OUT001, RET001, TWO001", got, err)
	}
	if got, err := r.ListByOrders(ctx, nil); err != nil || len(got) != 0 {
		t.Fatalf("ListByOrders(nil) = %+v, %v", got, err)
	}
}

func TestBookingRepo_ByOrderWritesEveryBooking(t *testing.T) {
	db, ctx := setup(t)
	u1, u2, u3 := newUser(t, db, "a@example.com"), newUser(t, db, "b@example.com"), newUser(t, db, "c@example.com")
	exp := time.Now().Add(time.Hour)
	pair := func(userID uint, ref1, ref2 string) (*models.Order, *models.Booking, *models.Booking) {
		o := newOrder(t, db, userID, enums.OrderStatusPendingPayment, exp)
		return o, insertBooking(t, db, bookingOn(o, ref1, enums.BookingStatusPendingPayment)),
			insertBooking(t, db, bookingOn(o, ref2, enums.BookingStatusPendingPayment))
	}
	a, a1, a2 := pair(u1.ID, "AAAAA1", "AAAAA2")
	c, c1, c2 := pair(u2.ID, "CCCCC1", "CCCCC2")
	control := insertBooking(t, db, bookingOn(newOrder(t, db, u3.ID, enums.OrderStatusPendingPayment, exp), "BBBBB1", enums.BookingStatusPendingPayment))
	r := repository.NewBookingRepository(db)
	at := time.Now().UTC().Truncate(time.Microsecond)

	get := func(id uint) *models.Booking {
		t.Helper()
		b, err := r.FindByID(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	assertControl := func(step string) {
		t.Helper()
		if b := get(control.ID); b.Status != enums.BookingStatusPendingPayment || b.ConfirmedAt != nil || b.CancelledAt != nil {
			t.Fatalf("%s touched another order's booking: %+v", step, b)
		}
	}

	if err := r.SetStatusByOrder(ctx, a.ID, enums.BookingStatusExpired); err != nil {
		t.Fatal(err)
	}
	for _, b := range []*models.Booking{a1, a2} {
		if got := get(b.ID); got.Status != enums.BookingStatusExpired {
			t.Errorf("SetStatusByOrder: %s = %s, want expired", got.Reference, got.Status)
		}
	}
	for _, b := range []*models.Booking{c1, c2} {
		if got := get(b.ID); got.Status != enums.BookingStatusPendingPayment {
			t.Errorf("SetStatusByOrder touched %s", got.Reference)
		}
	}
	assertControl("SetStatusByOrder")

	if err := r.MarkCancelledByOrder(ctx, a.ID, enums.CancellationReasonReplaced, &u1.ID, at); err != nil {
		t.Fatal(err)
	}
	for _, b := range []*models.Booking{a1, a2} {
		got := get(b.ID)
		if got.Status != enums.BookingStatusCancelled || got.CancellationReason == nil ||
			*got.CancellationReason != enums.CancellationReasonReplaced || got.CancelledAt == nil || !got.CancelledAt.Equal(at) ||
			got.CancelledBy == nil || *got.CancelledBy != u1.ID {
			t.Errorf("MarkCancelledByOrder: %+v", got)
		}
	}
	assertControl("MarkCancelledByOrder")

	if err := r.ConfirmByOrder(ctx, c.ID, at); err != nil {
		t.Fatal(err)
	}
	for _, b := range []*models.Booking{c1, c2} {
		if got := get(b.ID); got.Status != enums.BookingStatusConfirmed || got.ConfirmedAt == nil || !got.ConfirmedAt.Equal(at) {
			t.Errorf("ConfirmByOrder: %+v", got)
		}
	}
	for _, b := range []*models.Booking{a1, a2} {
		if got := get(b.ID); got.Status != enums.BookingStatusCancelled || got.ConfirmedAt != nil {
			t.Errorf("ConfirmByOrder touched %s: %+v", got.Reference, got)
		}
	}
	assertControl("ConfirmByOrder")
}

func TestPaymentRepo_OnePendingPerOrder(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	o := newOrder(t, db, u.ID, enums.OrderStatusPendingPayment, time.Now().Add(time.Hour))
	otherOrder := newOrder(t, db, u.ID, enums.OrderStatusCancelled, time.Now().Add(time.Hour))
	r := repository.NewPaymentRepository(db)
	now := time.Now()

	first := newPayment(o.ID, u.ID, "key-00000001", now)
	if err := r.Create(ctx, first); err != nil {
		t.Fatalf("first: %v", err)
	}
	uniqueViolation(t, r.Create(ctx, newPayment(o.ID, u.ID, "key-00000002", now)), "payments_one_pending_per_order")
	if err := r.Create(ctx, newPayment(otherOrder.ID, u.ID, "key-00000003", now)); err != nil {
		t.Fatalf("pending on another order: %v", err)
	}

	if p, err := r.FindPendingByOrder(ctx, o.ID); err != nil || p.ID != first.ID || p.OrderID != o.ID {
		t.Fatalf("pending = %+v, %v", p, err)
	}
	if err := r.Resolve(ctx, first.ID, enums.PaymentStatusFailed, now); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if _, err := r.FindPendingByOrder(ctx, o.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("pending after resolve: err = %v", err)
	}
	second := newPayment(o.ID, u.ID, "key-00000002", now)
	if err := r.Create(ctx, second); err != nil {
		t.Fatalf("second after resolve: %v", err)
	}
	list, err := r.ListByOrder(ctx, o.ID)
	if err != nil || len(list) != 2 || list[0].ID != second.ID || list[1].Status != enums.PaymentStatusFailed || list[1].ResolvedAt == nil {
		t.Fatalf("list = %+v, %v", list, err)
	}
	if p, err := r.FindByPublicID(ctx, second.PublicID); err != nil || p.ID != second.ID {
		t.Fatalf("by public id = %+v, %v", p, err)
	}
	err = db.InTx(ctx, func(ctx context.Context) error {
		p, err := r.FindByIDForUpdate(ctx, second.ID)
		if err != nil || p.ID != second.ID {
			t.Fatalf("for update = %+v, %v", p, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPaymentRepo_RefundsByBookings(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	o := newOrder(t, db, u.ID, enums.OrderStatusPaid, time.Now().Add(-time.Hour))
	out := insertBooking(t, db, bookingOn(o, "OUT001", enums.BookingStatusConfirmed))
	ret := insertBooking(t, db, bookingOn(o, "RET001", enums.BookingStatusConfirmed))
	r := repository.NewPaymentRepository(db)
	p := newPayment(o.ID, u.ID, "key-00000001", time.Now())
	p.Amount = decimal.RequireFromString("2600.00")
	if err := r.Create(ctx, p); err != nil {
		t.Fatal(err)
	}
	if err := r.Resolve(ctx, p.ID, enums.PaymentStatusSucceeded, time.Now()); err != nil {
		t.Fatal(err)
	}

	if m, err := r.RefundsByBookings(ctx, []uint{out.ID, ret.ID}); err != nil || len(m) != 0 {
		t.Fatalf("before = %v, %v", m, err)
	}
	refund := &models.BookingRefund{BookingID: ret.ID, PaymentID: p.ID, Amount: decimal.RequireFromString("1300.00")}
	if err := r.AddBookingRefund(ctx, refund); err != nil || refund.ID == 0 {
		t.Fatalf("add = %+v, %v", refund, err)
	}
	again := &models.BookingRefund{BookingID: ret.ID, PaymentID: p.ID, Amount: decimal.RequireFromString("1300.00")}
	uniqueViolation(t, r.AddBookingRefund(ctx, again), "booking_refunds_booking_id_key")

	m, err := r.RefundsByBookings(ctx, []uint{out.ID, ret.ID, 999999})
	if err != nil || len(m) != 1 {
		t.Fatalf("after = %v, %v", m, err)
	}
	got, ok := m[ret.ID]
	if !ok || got.ID != refund.ID || got.PaymentID != p.ID || got.Amount.StringFixed(2) != "1300.00" || got.CreatedAt.IsZero() {
		t.Fatalf("refund = %+v", got)
	}
	if m, err := r.RefundsByBookings(ctx, nil); err != nil || len(m) != 0 {
		t.Fatalf("empty input = %v, %v", m, err)
	}
	// The payment itself is untouched by a booking refund.
	if got, _ := r.FindByPublicID(ctx, p.PublicID); got.Status != enums.PaymentStatusSucceeded || got.Amount.StringFixed(2) != "2600.00" {
		t.Fatalf("payment = %+v", got)
	}
}

func TestTripSeatRepo_AdminSeatMapHeldReferencePerBooking(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	dep := time.Now().Add(48 * time.Hour)
	outTrip := cat.Trip(t, cat.RouteAB, dep)
	retTrip := cat.Trip(t, cat.RouteBA, dep.Add(24*time.Hour))
	u := newUser(t, db, "a@example.com")
	o := newOrder(t, db, u.ID, enums.OrderStatusPendingPayment, time.Now().Add(10*time.Minute))
	bookings := repository.NewBookingRepository(db)
	seats := repository.NewTripSeatRepository(db)

	// Outbound booked first, so it has the lower id: a lookup by hold alone
	// would name it for the return seat too.
	for _, leg := range []struct {
		ref  string
		trip *models.Trip
	}{{"OUT001", outTrip}, {"RET001", retTrip}} {
		b := insertBooking(t, db, bookingOn(o, leg.ref, enums.BookingStatusPendingPayment))
		p := &models.BookingPassenger{BookingID: b.ID, Position: 1, FullName: "P", IDType: enums.IDDocNationalID, IDNumber: "1234567890123"}
		if err := bookings.AddPassengers(ctx, []*models.BookingPassenger{p}); err != nil {
			t.Fatal(err)
		}
		sid := seatID(t, db, leg.trip.ID, "1A")
		item := models.BookingItem{BookingID: b.ID, PassengerID: p.ID, TripID: leg.trip.ID, TripSeatID: sid, SeatNo: "1A", Price: leg.trip.Price}
		if err := bookings.AddItems(ctx, []models.BookingItem{item}); err != nil {
			t.Fatal(err)
		}
		if err := seats.Claim(ctx, []uint{sid}, o.HoldID, o.ExpiresAt); err != nil {
			t.Fatal(err)
		}
	}

	for trip, want := range map[*models.Trip]string{outTrip: "OUT001", retTrip: "RET001"} {
		rows, err := seats.AdminSeatMap(ctx, trip.ID, time.Now())
		if err != nil {
			t.Fatalf("AdminSeatMap: %v", err)
		}
		for _, r := range rows {
			if r.SeatNo != "1A" {
				continue
			}
			ref := "<nil>"
			if r.BookingReference != nil {
				ref = *r.BookingReference
			}
			if r.State != enums.SeatStateHeld || !r.PendingPayment || ref != want {
				t.Errorf("trip %d seat 1A = state %s pending %v ref %s, want held, pending, %s", trip.ID, r.State, r.PendingPayment, ref, want)
			}
		}
	}
}
