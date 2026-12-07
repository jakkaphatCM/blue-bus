package responseForm

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestNewBookingSummaryResponse_CancellationReason(t *testing.T) {
	now := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)
	if got := NewBookingSummaryResponse(usecase.BookingListItemView{}, now).CancellationReason; got != nil {
		t.Errorf("no reason = %q, want nil", *got)
	}
	r := enums.CancellationReasonTripCancelled
	got := NewBookingSummaryResponse(usecase.BookingListItemView{CancellationReason: &r}, now).CancellationReason
	if got == nil || *got != "trip_cancelled" {
		t.Errorf("reason = %v, want trip_cancelled", got)
	}
}
