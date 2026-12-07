package worker

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/third-party/mailer"
)

// memOutbox mimics the claim SQL in memory: due, undelivered, attempts below
// the cap, attempts bumped and next_at leased.
type memOutbox struct {
	mu   sync.Mutex
	rows []*models.EmailOutbox
}

func (m *memOutbox) Enqueue(_ context.Context, rows []models.EmailOutbox) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range rows {
		r := r
		m.rows = append(m.rows, &r)
	}
	return nil
}

func (m *memOutbox) ClaimDue(_ context.Context, now time.Time, lease time.Duration, maxAttempts, limit int) ([]models.EmailOutbox, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.EmailOutbox
	for _, r := range m.rows {
		if len(out) == limit {
			break
		}
		if r.DeliveredAt == nil && !r.NextAt.After(now) && r.Attempts < maxAttempts {
			r.Attempts++
			r.NextAt = now.Add(lease)
			out = append(out, *r)
		}
	}
	return out, nil
}

func (m *memOutbox) find(id uint) *models.EmailOutbox {
	for _, r := range m.rows {
		if r.ID == id {
			return r
		}
	}
	return nil
}

func (m *memOutbox) MarkDelivered(_ context.Context, id uint, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.find(id).DeliveredAt = &at
	return nil
}

func (m *memOutbox) MarkFailed(_ context.Context, id uint, errText string, nextAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.find(id)
	r.LastError, r.NextAt = &errText, nextAt
	return nil
}

type recMailer struct {
	mailer.Mailer
	mu     sync.Mutex
	sent   []mailer.Message
	failTo string
}

func (r *recMailer) Send(_ context.Context, m mailer.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if m.To == r.failTo {
		return errors.New("smtp down")
	}
	r.sent = append(r.sent, m)
	return nil
}

var emailNow = time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)

func emailRow(t *testing.T, id uint, to string) models.EmailOutbox {
	t.Helper()
	p, err := json.Marshal(mailer.TripCancelledData{Reference: "ABC123", Link: "http://c/bookings/X"})
	if err != nil {
		t.Fatal(err)
	}
	return models.EmailOutbox{ID: id, Kind: enums.EmailKindTripCancelled, ToEmail: to, Payload: p, NextAt: emailNow}
}

func newEmailUC(r *memOutbox, m *recMailer, now *time.Time) (usecase.EmailOutboxUsecase, *observer.ObservedLogs) {
	core, logs := observer.New(zap.InfoLevel)
	return usecase.NewEmailOutboxUsecase(r, m, func() time.Time { return *now }, zap.New(core)), logs
}

func TestDeliverDueEmails_SuccessMarksDelivered(t *testing.T) {
	r, m, now := &memOutbox{}, &recMailer{}, emailNow
	_ = r.Enqueue(t.Context(), []models.EmailOutbox{emailRow(t, 1, "a@x.com")})
	uc, _ := newEmailUC(r, m, &now)

	n, err := uc.DeliverDue(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("DeliverDue = %d, %v", n, err)
	}
	if len(m.sent) != 1 || m.sent[0].To != "a@x.com" || m.sent[0].Subject == "" {
		t.Fatalf("sent = %+v", m.sent)
	}
	if r.rows[0].DeliveredAt == nil {
		t.Error("delivered_at not set")
	}
	if n, _ := uc.DeliverDue(t.Context()); n != 0 {
		t.Errorf("second cycle delivered %d", n)
	}
}

func TestDeliverDueEmails_FailureDoesNotBlockBatch(t *testing.T) {
	r, m, now := &memOutbox{}, &recMailer{failTo: "bad@x"}, emailNow
	_ = r.Enqueue(t.Context(), []models.EmailOutbox{emailRow(t, 1, "bad@x"), emailRow(t, 2, "ok@x.com")})
	uc, logs := newEmailUC(r, m, &now)

	n, err := uc.DeliverDue(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("DeliverDue = %d, %v", n, err)
	}
	if r.rows[1].DeliveredAt == nil {
		t.Error("ok row not delivered")
	}
	bad := r.rows[0]
	if bad.DeliveredAt != nil || bad.Attempts != 1 || bad.LastError == nil || *bad.LastError == "" {
		t.Fatalf("bad row = %+v", bad)
	}
	if !bad.NextAt.Equal(emailNow.Add(time.Minute)) {
		t.Errorf("next_at = %v, want now+1m", bad.NextAt)
	}

	// Retry each time its backoff ends; the 10th failure is logged at error
	// and the row is then never claimed again.
	for i := 2; i <= usecase.EmailMaxAttempts; i++ {
		now = bad.NextAt
		if n, err := uc.DeliverDue(t.Context()); err != nil || n != 0 {
			t.Fatalf("attempt %d = %d, %v", i, n, err)
		}
		if bad.Attempts != i {
			t.Fatalf("attempts = %d, want %d", bad.Attempts, i)
		}
	}
	if logs.FilterLevelExact(zap.ErrorLevel).Len() != 1 {
		t.Errorf("error logs = %d, want 1 (given up)", logs.FilterLevelExact(zap.ErrorLevel).Len())
	}
	now = now.Add(24 * time.Hour)
	_, _ = uc.DeliverDue(t.Context())
	if bad.Attempts != usecase.EmailMaxAttempts {
		t.Errorf("row claimed past the cap: attempts = %d", bad.Attempts)
	}
}
