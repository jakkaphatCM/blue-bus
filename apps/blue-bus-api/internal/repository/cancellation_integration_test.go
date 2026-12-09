//go:build integration

package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func TestCancellationFacts(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	u := newUser(t, db, "u@example.com")
	now := time.Now().UTC().Truncate(time.Microsecond)
	first, second := now.Add(48*time.Hour), now.Add(72*time.Hour)

	oneWay := bookingWithLeg(t, db, cat, u.ID, "AAAAAA", enums.BookingStatusConfirmed, now.Add(time.Hour), time.Time{}, 1,
		legSpec{cat.RouteAB, first, first.Add(2 * time.Hour)})
	// A round trip is two bookings under one order; each has its own facts.
	o := newOrder(t, db, u.ID, enums.OrderStatusPaid, now.Add(time.Hour))
	ret := bookingInOrder(t, db, cat, o, "BBBBBB", enums.BookingStatusConfirmed, time.Time{}, 1,
		legSpec{cat.RouteBA, second, second.Add(2 * time.Hour)})
	out := bookingInOrder(t, db, cat, o, "CCCCCC", enums.BookingStatusConfirmed, time.Time{}, 1,
		legSpec{cat.RouteAB, first, first.Add(2 * time.Hour)})

	r := repository.NewBookingRepository(db)
	got, err := r.CancellationFacts(ctx, oneWay.ID)
	if err != nil || !got.FirstDeparture.Equal(first) || got.AnyTripDeparted || got.AnyTicketUsed {
		t.Fatalf("one-way = %+v, %v", got, err)
	}
	if got, err = r.CancellationFacts(ctx, ret.ID); err != nil || !got.FirstDeparture.Equal(second) {
		t.Fatalf("return = %+v, %v, want its own departure %v", got, err, second)
	}
	if got, err = r.CancellationFacts(ctx, out.ID); err != nil || !got.FirstDeparture.Equal(first) {
		t.Fatalf("outbound = %+v, %v", got, err)
	}

	_, items, err := r.Details(ctx, out.ID)
	if err != nil {
		t.Fatal(err)
	}
	tickets := make([]models.Ticket, len(items))
	for i, it := range items {
		tickets[i] = models.Ticket{PublicID: id.New(), BookingID: out.ID, BookingItemID: it.ID, Status: enums.TicketStatusValid}
	}
	if err := repository.NewTicketRepository(db).CreateMany(ctx, tickets); err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, "UPDATE tickets SET status = 'used' WHERE id = ?", tickets[0].ID)
	got, _ = r.CancellationFacts(ctx, out.ID)
	if !got.AnyTicketUsed || got.AnyTripDeparted {
		t.Fatalf("outbound after used = %+v", got)
	}
	mustExec(t, db, "UPDATE trips SET status = 'departed' WHERE id = ?", items[0].TripID)
	got, _ = r.CancellationFacts(ctx, out.ID)
	if !got.AnyTripDeparted {
		t.Fatalf("outbound after departed = %+v", got)
	}
	// The outbound's used ticket and departed trip are not the return's.
	if got, _ = r.CancellationFacts(ctx, ret.ID); got.AnyTicketUsed || got.AnyTripDeparted {
		t.Fatalf("return after outbound used and departed = %+v", got)
	}
	if _, err := r.CancellationFacts(ctx, 999999); err != repository.ErrNotFound {
		t.Fatalf("missing = %v, want ErrNotFound", err)
	}
}

func TestLockByBooking_ReleaseBooked(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	u := newUser(t, db, "u@example.com")
	now := time.Now().UTC()
	b := bookingWithLeg(t, db, cat, u.ID, "AAAAAA", enums.BookingStatusConfirmed, now.Add(time.Hour), time.Time{}, 4,
		legSpec{cat.RouteAB, now.Add(48 * time.Hour), now.Add(50 * time.Hour)})
	mustExec(t, db, "UPDATE trip_seats SET status = 'booked' WHERE id IN (SELECT trip_seat_id FROM booking_items WHERE booking_id = ?)", b.ID)

	r := repository.NewTripSeatRepository(db)
	var locked []models.TripSeat
	var n int64
	err := db.InTx(ctx, func(ctx context.Context) error {
		var err error
		if locked, err = r.LockByBooking(ctx, b.ID); err != nil {
			return err
		}
		ids := make([]uint, len(locked))
		for i, s := range locked {
			ids[i] = s.ID
		}
		n, err = r.ReleaseBooked(ctx, ids)
		return err
	})
	if err != nil || len(locked) != 4 || n != 4 {
		t.Fatalf("locked %d released %d err %v, want 4/4", len(locked), n, err)
	}
	for i := 1; i < len(locked); i++ {
		p, c := locked[i-1], locked[i]
		if p.TripID > c.TripID || (p.TripID == c.TripID && p.BusSeatID >= c.BusSeatID) {
			t.Fatalf("order broken at %d: %+v then %+v", i, p, c)
		}
	}
	if c := countRows(t, db, "SELECT count(*) FROM trip_seats WHERE id IN (SELECT trip_seat_id FROM booking_items WHERE booking_id = ?) AND status = 'available' AND version = 2", b.ID); c != 4 {
		t.Fatalf("available with bumped version = %d, want 4", c)
	}
	// Only booked rows are touched.
	if n, err := r.ReleaseBooked(ctx, []uint{locked[0].ID}); err != nil || n != 0 {
		t.Fatalf("second release = %d, %v, want 0", n, err)
	}
}

func TestCancelByBooking(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	u := newUser(t, db, "u@example.com")
	now := time.Now().UTC()
	b := bookingWithLeg(t, db, cat, u.ID, "AAAAAA", enums.BookingStatusConfirmed, now.Add(time.Hour), time.Time{}, 2,
		legSpec{cat.RouteAB, now.Add(48 * time.Hour), now.Add(50 * time.Hour)})
	_, items, _ := repository.NewBookingRepository(db).Details(ctx, b.ID)
	var ts []models.Ticket
	for _, it := range items {
		ts = append(ts, models.Ticket{PublicID: id.New(), BookingID: b.ID, BookingItemID: it.ID, Status: enums.TicketStatusValid})
	}
	r := repository.NewTicketRepository(db)
	if err := r.CreateMany(ctx, ts); err != nil {
		t.Fatal(err)
	}
	n, err := r.CancelByBooking(ctx, b.ID)
	if err != nil || n != 2 {
		t.Fatalf("CancelByBooking = %d, %v, want 2", n, err)
	}
	if n, _ := r.CancelByBooking(ctx, b.ID); n != 0 {
		t.Fatalf("repeat = %d, want 0", n)
	}
	if c := countRows(t, db, "SELECT count(*) FROM tickets WHERE booking_id = ? AND status = 'cancelled'", b.ID); c != 2 {
		t.Fatalf("cancelled = %d", c)
	}
}

func TestMarkRefunded(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "u@example.com")
	b := persistedBooking(t, db, ctx, u.ID, "AAAAAA")
	due := time.Now().UTC().Truncate(time.Microsecond)
	p := newPayment(b.OrderID, u.ID, "k1", due)
	r := repository.NewPaymentRepository(db)
	if err := r.Create(ctx, p); err != nil {
		t.Fatal(err)
	}
	resolved := due.Add(time.Minute)
	if err := r.Resolve(ctx, p.ID, enums.PaymentStatusSucceeded, resolved); err != nil {
		t.Fatal(err)
	}
	at := due.Add(time.Hour)
	err := db.InTx(ctx, func(ctx context.Context) error {
		got, err := r.FindSucceededByOrderForUpdate(ctx, b.OrderID)
		if err != nil || got.ID != p.ID {
			t.Fatalf("find = %+v, %v", got, err)
		}
		return r.MarkRefunded(ctx, p.ID, at)
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.FindByPublicID(ctx, p.PublicID)
	if err != nil || got.Status != enums.PaymentStatusRefunded || got.ResolvedAt == nil ||
		!got.ResolvedAt.Equal(resolved) || !got.UpdatedAt.Equal(at) {
		t.Fatalf("after refund = %+v, %v", got, err)
	}
	if _, err := r.FindSucceededByOrderForUpdate(ctx, b.OrderID); err != repository.ErrNotFound {
		t.Fatalf("no succeeded left = %v, want ErrNotFound", err)
	}
}

func TestCancellationRequests_OnePendingPerBooking(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	u := newUser(t, db, "u@example.com")
	admin := newUser(t, db, "a@example.com")
	now := time.Now().UTC().Truncate(time.Microsecond)
	dep := now.Add(48 * time.Hour)
	b := bookingWithLeg(t, db, cat, u.ID, "AAAAAA", enums.BookingStatusConfirmed, now.Add(time.Hour), time.Time{}, 1,
		legSpec{cat.RouteAB, dep, dep.Add(2 * time.Hour)})
	r := repository.NewCancellationRequestRepository(db)
	newReq := func() *models.CancellationRequest {
		return &models.CancellationRequest{PublicID: id.New(), BookingID: b.ID, UserID: u.ID,
			Reason: enums.CancellationRequestReasonChangeOfPlans, Status: enums.CancellationRequestStatusPending}
	}

	if _, err := r.LatestByBooking(ctx, b.ID); err != repository.ErrNotFound {
		t.Fatalf("latest on empty = %v, want ErrNotFound", err)
	}
	first := newReq()
	if err := r.Create(ctx, first); err != nil {
		t.Fatal(err)
	}
	err := r.Create(ctx, newReq())
	uniqueViolation(t, err, "cancellation_requests_one_pending")
	if !errors.Is(err, repository.ErrCancellationRequestExists) {
		t.Fatalf("err = %v, want ErrCancellationRequestExists", err)
	}

	m, err := r.PendingBookingIDs(ctx, []uint{b.ID, 999999}, now)
	if err != nil || !m[b.ID] || len(m) != 1 {
		t.Fatalf("pending ids = %v, %v", m, err)
	}
	if m, _ := r.PendingBookingIDs(ctx, []uint{b.ID}, dep); len(m) != 0 {
		t.Fatalf("lapsed at departure still flagged: %v", m)
	}
	if m, err := r.PendingBookingIDs(ctx, nil, now); err != nil || len(m) != 0 {
		t.Fatalf("empty input = %v, %v", m, err)
	}

	err = db.InTx(ctx, func(ctx context.Context) error {
		got, err := r.FindPendingByBookingForUpdate(ctx, b.ID)
		if err != nil || got.ID != first.ID {
			t.Fatalf("pending = %+v, %v", got, err)
		}
		locked, err := r.FindByIDForUpdate(ctx, first.ID)
		if err != nil || locked.PublicID != first.PublicID {
			t.Fatalf("by id = %+v, %v", locked, err)
		}
		return r.Decide(ctx, first.ID, enums.CancellationRequestStatusWithdrawn, nil, nil, now.Add(time.Minute))
	})
	if err != nil {
		t.Fatal(err)
	}
	w, err := r.FindByPublicID(ctx, first.PublicID)
	if err != nil || w.Status != enums.CancellationRequestStatusWithdrawn || w.DecidedAt == nil || !w.UpdatedAt.Equal(now.Add(time.Minute)) {
		t.Fatalf("withdrawn = %+v, %v", w, err)
	}
	if _, err := r.FindPendingByBookingForUpdate(ctx, b.ID); err != repository.ErrNotFound {
		t.Fatalf("pending after withdraw = %v", err)
	}
	if rej, _ := r.HasRejected(ctx, b.ID); rej {
		t.Fatal("HasRejected true before any rejection")
	}

	second := newReq()
	second.CreatedAt = now.Add(time.Hour)
	if err := r.Create(ctx, second); err != nil {
		t.Fatalf("new pending after withdraw: %v", err)
	}
	note := "no refund window"
	if err := r.Decide(ctx, second.ID, enums.CancellationRequestStatusRejected, &admin.ID, &note, now.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if rej, err := r.HasRejected(ctx, b.ID); err != nil || !rej {
		t.Fatalf("HasRejected = %v, %v", rej, err)
	}
	latest, err := r.LatestByBooking(ctx, b.ID)
	if err != nil || latest.ID != second.ID || latest.DecidedBy == nil || *latest.DecidedBy != admin.ID ||
		latest.DecisionNote == nil || *latest.DecisionNote != note {
		t.Fatalf("latest = %+v, %v", latest, err)
	}
	if _, err := r.FindByPublicID(ctx, "nope"); err != repository.ErrNotFound {
		t.Fatalf("missing public id = %v", err)
	}
}
