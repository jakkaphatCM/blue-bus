package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
)

// failingUsers fails every user lock, so no due hold can be expired.
type failingUsers struct{ repository.UserRepository }

func (failingUsers) FindByIDForUpdate(context.Context, uint) (*models.User, error) {
	return nil, errors.New("lock failed")
}

// fullBatchHolds always lists the same full batch of due holds.
type fullBatchHolds struct {
	repository.HoldRepository
	lists int
}

func (h *fullBatchHolds) ListDue(_ context.Context, _ time.Time, limit int) ([]models.Hold, error) {
	h.lists++
	out := make([]models.Hold, limit)
	for i := range out {
		out[i] = models.Hold{ID: uint(i + 1), UserID: uint(i + 1)}
	}
	return out, nil
}

// A full batch in which every hold fails makes no progress, so the sweep
// stops instead of listing the same holds forever, and reports every failure.
func TestExpireDueHolds_StopsWhenAFullBatchAllFails(t *testing.T) {
	holds := &fullBatchHolds{}
	uc := NewHoldUsecase(HoldDeps{
		Tx:    &fakeTx{},
		Users: failingUsers{},
		Holds: holds,
		Clock: func() time.Time { return testNow },
		TTL:   10 * time.Minute,
	})

	done := make(chan struct{})
	var n int
	var err error
	go func() {
		defer close(done)
		n, err = uc.ExpireDueHolds(t.Context())
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("ExpireDueHolds did not return")
	}

	if n != 0 {
		t.Errorf("expired = %d, want 0", n)
	}
	if holds.lists != 1 {
		t.Errorf("ListDue calls = %d, want 1", holds.lists)
	}
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != "INTERNAL_SERVER_ERROR" {
		t.Fatalf("err = %v, want an internal apperror", err)
	}
	var joined interface{ Unwrap() []error }
	if !errors.As(appErr.Err, &joined) || len(joined.Unwrap()) != sweepBatchSize {
		t.Errorf("err = %v, want one joined error per hold (%d)", appErr.Err, sweepBatchSize)
	}
}
