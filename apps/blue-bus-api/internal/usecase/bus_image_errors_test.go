package usecase

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/objectstore"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
)

// storeErr keeps the outage's cause (for the log) while still matching the
// STORAGE_UNAVAILABLE sentinel, and never mutates it.
func TestStoreErr_KeepsCause(t *testing.T) {
	cause := fmt.Errorf("%w: dial tcp: connection refused", objectstore.ErrUnavailable)
	err := storeErr(cause)
	var ae *apperror.AppError
	if !errors.As(err, &ae) || ae.Code != apperror.ErrStorageUnavailable.Code || ae.Status != 503 {
		t.Fatalf("storeErr = %v, want STORAGE_UNAVAILABLE", err)
	}
	if !errors.Is(err, apperror.ErrStorageUnavailable) || !errors.Is(err, objectstore.ErrUnavailable) {
		t.Fatalf("storeErr = %v, want it to match the sentinel and keep the cause", err)
	}
	if !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("storeErr = %q, want the cause in the message", err)
	}
	if apperror.ErrStorageUnavailable.Err != nil {
		t.Fatal("sentinel mutated")
	}
}
