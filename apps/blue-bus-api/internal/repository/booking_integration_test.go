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

// bookingFor builds a pending booking on a fresh converted hold (the hold is
// inactive so a user can own several without tripping holds_one_active_per_user).
func bookingFor(t *testing.T, db *repo.DB, userID uint, ref string, expiresAt time.Time) *models.Booking {
	t.Helper()
	h, err := newHold(t, db, userID, enums.HoldStatusConverted)
	if err != nil {
		t.Fatalf("hold: %v", err)
	}
	return &models.Booking{
		PublicID:     id.New(),
		Reference:    ref,
		UserID:       userID,
		HoldID:       h.ID,
		Status:       enums.BookingStatusPendingPayment,
		ContactPhone: "0812345678",
		ContactEmail: "a@example.com",
		ExpiresAt:    expiresAt,
		Total:        decimal.RequireFromString("650.00"),
	}
}

func fixedRef(refs ...string) func() string {
	i := 0
	return func() string {
		r := refs[min(i, len(refs)-1)]
		i++
		return r
	}
}

func TestBookingRepo_ReferenceCollisionRetries(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	r := repository.NewBookingRepository(db)

	first := bookingFor(t, db, u.ID, "AAAAAA", time.Now().Add(time.Hour))
	first.Status = enums.BookingStatusCancelled
	if err := r.CreateWithReference(ctx, first, fixedRef("AAAAAA"), 3); err != nil {
		t.Fatalf("first: %v", err)
	}

	second := bookingFor(t, db, u.ID, "", time.Now().Add(time.Hour))
	if err := r.CreateWithReference(ctx, second, fixedRef("AAAAAA", "BBBBBB"), 3); err != nil {
		t.Fatalf("second: %v", err)
	}
	if second.Reference != "BBBBBB" || second.ID == 0 {
		t.Fatalf("second = ref %q id %d, want BBBBBB and an id", second.Reference, second.ID)
	}

	third := bookingFor(t, db, u.ID, "", time.Now().Add(time.Hour))
	third.Status = enums.BookingStatusCancelled
	err := db.InTx(ctx, func(ctx context.Context) error {
		if err := r.CreateWithReference(ctx, third, fixedRef("AAAAAA"), 3); !errors.Is(err, repository.ErrReferenceExhausted) {
			t.Fatalf("exhausted: err = %v", err)
		}
		// The failed conflicts must not have aborted the transaction.
		return db.Conn(ctx).Exec("SELECT 1").Error
	})
	if err != nil {
		t.Fatalf("transaction aborted: %v", err)
	}
}

func TestBookingRepo_OnePendingPerUser(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	r := repository.NewBookingRepository(db)
	exp := time.Now().Add(time.Hour)

	first := bookingFor(t, db, u.ID, "", exp)
	if err := r.CreateWithReference(ctx, first, fixedRef("AAAAAA"), 3); err != nil {
		t.Fatalf("first: %v", err)
	}
	second := bookingFor(t, db, u.ID, "", exp)
	err := r.CreateWithReference(ctx, second, fixedRef("BBBBBB"), 3)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" || pgErr.ConstraintName != "bookings_one_pending_per_user" {
		t.Fatalf("second pending: err = %v, want 23505 bookings_one_pending_per_user", err)
	}

	if err := r.SetStatus(ctx, first.ID, enums.BookingStatusCancelled); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	third := bookingFor(t, db, u.ID, "", exp)
	if err := r.CreateWithReference(ctx, third, fixedRef("CCCCCC"), 3); err != nil {
		t.Fatalf("pending after cancel: %v", err)
	}
}

func TestBookingRepo_FindOwnedOtherUser(t *testing.T) {
	db, ctx := setup(t)
	owner := newUser(t, db, "a@example.com")
	other := newUser(t, db, "b@example.com")
	r := repository.NewBookingRepository(db)
	b := bookingFor(t, db, owner.ID, "", time.Now().Add(time.Hour))
	if err := r.CreateWithReference(ctx, b, fixedRef("AAAAAA"), 3); err != nil {
		t.Fatalf("create: %v", err)
	}

	if got, err := r.FindOwnedByPublicID(ctx, b.PublicID, owner.ID); err != nil || got.ID != b.ID {
		t.Fatalf("owner: %v, %v", got, err)
	}
	if _, err := r.FindOwnedByPublicID(ctx, b.PublicID, other.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("other user: err = %v, want ErrNotFound", err)
	}
}

func TestBookingRepo_ListDueBoundary(t *testing.T) {
	db, ctx := setup(t)
	r := repository.NewBookingRepository(db)
	now := time.Now().Truncate(time.Second)

	mk := func(email, ref string, exp time.Time, status enums.BookingStatus) *models.Booking {
		u := newUser(t, db, email)
		b := bookingFor(t, db, u.ID, "", exp)
		b.Status = status
		if err := r.CreateWithReference(ctx, b, fixedRef(ref), 3); err != nil {
			t.Fatalf("create %s: %v", ref, err)
		}
		return b
	}
	atNow := mk("a@example.com", "AAAAAA", now, enums.BookingStatusPendingPayment)
	mk("b@example.com", "BBBBBB", now.Add(time.Second), enums.BookingStatusPendingPayment)
	mk("c@example.com", "CCCCCC", now.Add(-time.Minute), enums.BookingStatusCancelled)

	got, err := r.ListDue(ctx, now, 10)
	if err != nil {
		t.Fatalf("ListDue: %v", err)
	}
	if len(got) != 1 || got[0].ID != atNow.ID {
		t.Fatalf("due = %+v, want only the booking due at now", got)
	}
}

func TestTripRepo_IsOpenForBooking(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	r := repository.NewTripRepository(db)
	dep := time.Now().Add(5 * time.Minute)

	open := cat.Trip(t, cat.RouteAB, dep)
	closed := cat.Trip(t, cat.RouteAB, dep, func(tr *models.Trip) { tr.BookingOpen = false })
	cancelled := cat.Trip(t, cat.RouteAB, dep, func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })

	for _, c := range []struct {
		name string
		trip *models.Trip
		want bool
	}{{"open, departs in 5m", open, true}, {"booking closed", closed, false}, {"cancelled", cancelled, false}} {
		got, err := r.IsOpenForBooking(ctx, c.trip.ID)
		if err != nil || got != c.want {
			t.Errorf("%s: got %v, %v; want %v", c.name, got, err, c.want)
		}
	}
}
