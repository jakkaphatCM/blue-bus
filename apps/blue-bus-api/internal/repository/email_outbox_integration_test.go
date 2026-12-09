//go:build integration

package repository_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

func emailRow(t *testing.T, bookingID *uint, to string, next time.Time, d mailer.TripCancelledData) models.EmailOutbox {
	t.Helper()
	raw, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return models.EmailOutbox{Kind: enums.EmailKindTripCancelled, ToEmail: to, BookingID: bookingID, Payload: raw, NextAt: next}
}

func TestEmailOutbox_PayloadRoundTripAndLease(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	b := persistedBooking(t, db, ctx, u.ID, "AAAAAA")
	r := repository.NewEmailOutboxRepository(db)
	now := time.Now().Truncate(time.Millisecond)
	const lease, maxAttempts = 2 * time.Minute, 3

	want := mailer.TripCancelledData{Reference: "AAAAAA", Route: "ก - ข", DepartureTH: "8 ธ.ค. 08:00", Paid: true, Refund: "2,000.00", Link: "http://c/bookings/X"}
	if err := r.Enqueue(ctx, []models.EmailOutbox{
		emailRow(t, &b.ID, "due@x.com", now, want),
		emailRow(t, nil, "later@x.com", now.Add(time.Minute), want),
	}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	got, err := r.ClaimDue(ctx, now, lease, maxAttempts, 20)
	if err != nil || len(got) != 1 || got[0].ToEmail != "due@x.com" {
		t.Fatalf("claim 1 = %+v, %v", got, err)
	}
	var back mailer.TripCancelledData
	if err := json.Unmarshal(got[0].Payload, &back); err != nil || !reflect.DeepEqual(back, want) {
		t.Fatalf("payload round trip = %+v, %v; want %+v", back, err, want)
	}
	if got[0].PublicID == "" || got[0].Attempts != 1 || !got[0].NextAt.Equal(now.Add(lease)) || got[0].BookingID == nil || *got[0].BookingID != b.ID {
		t.Fatalf("claimed row = %+v", got[0])
	}
	second, err := r.ClaimDue(ctx, now.Add(lease-time.Second), lease, maxAttempts, 20)
	if err != nil || len(second) != 1 || second[0].ToEmail != "later@x.com" {
		t.Fatalf("claim before lease end = %+v, %v (want only the second row)", second, err)
	}

	if err := r.MarkFailed(ctx, second[0].ID, "boom", now.Add(lease)); err != nil {
		t.Fatal(err)
	}
	if c := countRows(t, db, "SELECT count(*) FROM email_outbox WHERE last_error = 'boom' AND attempts = 1"); c != 1 {
		t.Fatalf("failed rows = %d", c)
	}
	again, err := r.ClaimDue(ctx, now.Add(lease), lease, maxAttempts, 20)
	if err != nil || len(again) != 2 || again[0].Attempts != 2 || again[1].Attempts != 2 {
		t.Fatalf("claim after lease = %+v, %v", again, err)
	}
	if err := r.MarkDelivered(ctx, again[0].ID, now); err != nil {
		t.Fatal(err)
	}
	if got, err := r.ClaimDue(ctx, now.Add(10*lease), lease, maxAttempts, 20); err != nil || len(got) != 1 || got[0].ID != again[1].ID {
		t.Fatalf("after delivery claim = %+v, %v (want only the undelivered row)", got, err)
	}
}

func TestEmailOutbox_ClaimLeasesAndSkipsLocked(t *testing.T) {
	db, ctx := setup(t)
	r := repository.NewEmailOutboxRepository(db)
	now := time.Now().Truncate(time.Millisecond)
	rows := make([]models.EmailOutbox, 4)
	for i := range rows {
		rows[i] = emailRow(t, nil, "x@x.com", now, mailer.TripCancelledData{})
	}
	if err := r.Enqueue(ctx, rows); err != nil {
		t.Fatal(err)
	}

	// Claimer A holds its row locks while B claims from its own transaction.
	aHas, release := make(chan struct{}), make(chan struct{})
	var wg sync.WaitGroup
	var a, b []models.EmailOutbox
	var errA, errB error
	wg.Add(1)
	go func() {
		defer wg.Done()
		errA = db.InTx(ctx, func(ctx context.Context) error {
			a, errA = r.ClaimDue(ctx, now, time.Minute, 10, 2)
			close(aHas)
			<-release
			return errA
		})
	}()
	<-aHas
	errB = db.InTx(ctx, func(ctx context.Context) error {
		b, errB = r.ClaimDue(ctx, now, time.Minute, 10, 4)
		return errB
	})
	close(release)
	wg.Wait()
	if errA != nil || errB != nil {
		t.Fatalf("claim errors: %v, %v", errA, errB)
	}
	seen := map[uint]bool{}
	for _, row := range append(a, b...) {
		if seen[row.ID] {
			t.Fatalf("row %d claimed twice", row.ID)
		}
		seen[row.ID] = true
	}
	if len(a) != 2 || len(b) != 2 {
		t.Fatalf("claimed %d and %d rows, want 2 and 2", len(a), len(b))
	}
	if got, err := r.ClaimDue(ctx, now, time.Minute, 10, 4); err != nil || len(got) != 0 {
		t.Fatalf("re-claim inside lease = %+v, %v", got, err)
	}
}

func TestEmailOutbox_EnqueueRollsBack(t *testing.T) {
	db, ctx := setup(t)
	r := repository.NewEmailOutboxRepository(db)
	boom := errors.New("boom")
	err := db.InTx(ctx, func(ctx context.Context) error {
		if err := r.Enqueue(ctx, []models.EmailOutbox{emailRow(t, nil, "x@x.com", time.Now(), mailer.TripCancelledData{})}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("InTx = %v", err)
	}
	if c := countRows(t, db, "SELECT count(*) FROM email_outbox"); c != 0 {
		t.Fatalf("rows after rollback = %d", c)
	}
}
