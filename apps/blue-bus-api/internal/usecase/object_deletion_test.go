package usecase

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

func TestObjectDeletionLease_CoversFullBatch(t *testing.T) {
	if ObjectDeletionLease <= ObjectDeletionBatch*ObjectDeleteTimeout {
		t.Fatalf("lease %v must exceed batch*timeout %v", ObjectDeletionLease, ObjectDeletionBatch*ObjectDeleteTimeout)
	}
}

// memDeletions mimics the claim SQL in memory.
type memDeletions struct {
	mu   sync.Mutex
	rows []*models.ObjectDeletion
}

func (m *memDeletions) add(key string, at time.Time) *models.ObjectDeletion {
	r := &models.ObjectDeletion{ID: uint(len(m.rows) + 1), ObjectKey: key, NextAt: at}
	m.rows = append(m.rows, r)
	return r
}

func (m *memDeletions) Enqueue(context.Context, []string, time.Time) error     { panic("unused") }
func (m *memDeletions) Guard(context.Context, string, time.Time) (bool, error) { panic("unused") }
func (m *memDeletions) Cancel(context.Context, string) error                   { panic("unused") }
func (m *memDeletions) CancelGuard(context.Context, string, time.Time) error   { panic("unused") }
func (m *memDeletions) DueNow(context.Context, string, time.Time) error        { panic("unused") }

func (m *memDeletions) ClaimDue(_ context.Context, now time.Time, lease time.Duration, batch int) ([]models.ObjectDeletion, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.ObjectDeletion
	for _, r := range m.rows {
		if len(out) == batch {
			break
		}
		if !r.NextAt.After(now) && (r.LeasedUntil == nil || !r.LeasedUntil.After(now)) {
			r.Attempts++
			lu := now.Add(lease)
			r.LeasedUntil = &lu
			out = append(out, *r)
		}
	}
	return out, nil
}

func (m *memDeletions) Done(_ context.Context, id uint, leasedUntil time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, r := range m.rows {
		if r.ID == id && r.LeasedUntil != nil && r.LeasedUntil.Equal(leasedUntil) {
			m.rows = append(m.rows[:i], m.rows[i+1:]...)
			return nil
		}
	}
	return nil
}

func (m *memDeletions) Retry(_ context.Context, id uint, leasedUntil, next time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.rows {
		if r.ID == id && r.LeasedUntil != nil && r.LeasedUntil.Equal(leasedUntil) {
			r.NextAt, r.LeasedUntil = next, nil
		}
	}
	return nil
}

type linkedImages struct {
	keys map[string]bool
}

func (l linkedImages) ListByBus(context.Context, uint) ([]models.BusImage, error) { panic("unused") }
func (l linkedImages) Count(context.Context, uint) (int, error)                   { panic("unused") }
func (l linkedImages) ExistsByKey(_ context.Context, k string) (bool, error)      { return l.keys[k], nil }
func (l linkedImages) Insert(context.Context, *models.BusImage) error             { panic("unused") }
func (l linkedImages) FindForBus(context.Context, uint, string) (*models.BusImage, error) {
	panic("unused")
}
func (l linkedImages) ReplaceObject(context.Context, *models.BusImage) error    { panic("unused") }
func (l linkedImages) DeleteAndCompact(context.Context, *models.BusImage) error { panic("unused") }
func (l linkedImages) KeysByBus(context.Context, uint) ([]string, error)        { panic("unused") }

var odNow = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

func newODUC(q *memDeletions, linked map[string]bool, st *testsupport.FakeStore, now *time.Time) (ObjectDeletionUsecase, *observer.ObservedLogs) {
	core, logs := observer.New(zap.InfoLevel)
	return NewObjectDeletionUsecase(q, linkedImages{keys: linked}, st, func() time.Time { return *now }, zap.New(core)), logs
}

func TestDeleteDue_DeletesAndDrops(t *testing.T) {
	q, st, now := &memDeletions{}, testsupport.NewFakeStore("http://img.test"), odNow
	st.Seed("a", []byte("x"), "image/jpeg")
	q.add("a", odNow)
	uc, _ := newODUC(q, nil, st, &now)

	n, err := uc.DeleteDue(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("DeleteDue = %d, %v", n, err)
	}
	if _, ok := st.Objects["a"]; ok || len(q.rows) != 0 {
		t.Fatalf("object kept or row left: %v %d", st.Objects, len(q.rows))
	}
}

func TestDeleteDue_SkipsLinkedKey(t *testing.T) {
	q, st, now := &memDeletions{}, testsupport.NewFakeStore("http://img.test"), odNow
	st.Seed("live", []byte("x"), "image/jpeg")
	q.add("live", odNow)
	uc, _ := newODUC(q, map[string]bool{"live": true}, st, &now)

	n, err := uc.DeleteDue(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("DeleteDue = %d, %v", n, err)
	}
	if _, ok := st.Objects["live"]; !ok {
		t.Error("linked object was deleted")
	}
	if len(q.rows) != 0 {
		t.Error("row not dropped")
	}
	if st.CallCount() != 0 {
		t.Errorf("store calls = %v, want none", st.Calls)
	}
}

func TestDeleteDue_RetriesWithBackoff(t *testing.T) {
	q, st, now := &memDeletions{}, testsupport.NewFakeStore("http://img.test"), odNow
	st.FailAll = true
	row := q.add("a", odNow)
	q.add("b", odNow)
	uc, _ := newODUC(q, nil, st, &now)

	if n, err := uc.DeleteDue(t.Context()); err != nil || n != 0 {
		t.Fatalf("DeleteDue = %d, %v", n, err)
	}
	if row.Attempts != 1 || !row.NextAt.Equal(odNow.Add(time.Minute)) || row.LeasedUntil != nil {
		t.Fatalf("after 1st = %+v", row)
	}
	now = row.NextAt
	_, _ = uc.DeleteDue(t.Context())
	if row.Attempts != 2 || !row.NextAt.Equal(now.Add(5*time.Minute)) {
		t.Fatalf("after 2nd = %+v", row)
	}
	// A recovered store deletes the object on the next due retry.
	st.FailAll = false
	st.Seed("a", []byte("x"), "image/jpeg")
	now = row.NextAt
	if n, _ := uc.DeleteDue(t.Context()); n != 2 {
		t.Fatalf("recovered = %d, want 2", n)
	}
}

// OBJ-05: a row is never abandoned. Past ObjectDeletionMaxAttempts it keeps
// retrying at the last backoff step, logging at error on every failure.
func TestDeleteDue_NeverGivesUp(t *testing.T) {
	q, st, now := &memDeletions{}, testsupport.NewFakeStore("http://img.test"), odNow
	st.FailAll = true
	row := q.add("a", odNow)
	uc, logs := newODUC(q, nil, st, &now)

	const tries = ObjectDeletionMaxAttempts + 3
	for i := 1; i <= tries; i++ {
		now = row.NextAt
		if _, err := uc.DeleteDue(t.Context()); err != nil {
			t.Fatal(err)
		}
		if row.Attempts != i {
			t.Fatalf("attempt %d: attempts = %d (row claimed? %v)", i, row.Attempts, row.LeasedUntil == nil)
		}
		if i >= len(ObjectDeletionBackoff) && !row.NextAt.Equal(now.Add(time.Hour)) {
			t.Fatalf("attempt %d: next_at = %v, want the last step (60m) after %v", i, row.NextAt, now)
		}
	}
	if got, want := logs.FilterLevelExact(zap.ErrorLevel).Len(), tries-ObjectDeletionMaxAttempts+1; got != want {
		t.Errorf("error logs = %d, want %d (one per failure from attempt %d on)", got, want, ObjectDeletionMaxAttempts)
	}
	if got, want := logs.FilterLevelExact(zap.WarnLevel).Len(), ObjectDeletionMaxAttempts-1; got != want {
		t.Errorf("warn logs = %d, want %d", got, want)
	}
	st.FailAll = false
	st.Seed("a", []byte("x"), "image/jpeg")
	now = row.NextAt
	if n, _ := uc.DeleteDue(t.Context()); n != 1 || len(q.rows) != 0 {
		t.Fatalf("recovered = %d, rows %d; want the row done", n, len(q.rows))
	}
}

func TestDeleteDue_ClaimError(t *testing.T) {
	uc := NewObjectDeletionUsecase(&failingClaim{}, linkedImages{}, testsupport.NewFakeStore("http://x"), func() time.Time { return odNow }, zap.NewNop())
	if _, err := uc.DeleteDue(t.Context()); err == nil {
		t.Fatal("want claim error")
	}
}

type failingClaim struct{ memDeletions }

func (*failingClaim) ClaimDue(context.Context, time.Time, time.Duration, int) ([]models.ObjectDeletion, error) {
	return nil, errors.New("db down")
}
