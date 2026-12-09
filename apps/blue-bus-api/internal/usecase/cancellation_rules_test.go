package usecase

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestCancellationEligibility(t *testing.T) {
	dep := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	reqDeadline := dep.Add(-repository.CancellationRequestCutoff)
	confirmed := CancellationFacts{Status: enums.BookingStatusConfirmed, FirstDeparture: dep}
	with := func(f CancellationFacts, fn func(*CancellationFacts)) CancellationFacts { fn(&f); return f }

	tests := []struct {
		name     string
		facts    CancellationFacts
		now      time.Time
		kind     enums.CancellationKind
		allowed  bool
		reason   enums.CancellationBlock
		deadline *time.Time
	}{
		{"unpaid allowed", CancellationFacts{Status: enums.BookingStatusPendingPayment, FirstDeparture: dep}, reqDeadline.Add(-time.Hour), enums.CancellationKindCancel, true, "", nil},
		{"unpaid with pending payment", CancellationFacts{Status: enums.BookingStatusPendingPayment, FirstDeparture: dep, HasPendingPayment: true}, reqDeadline.Add(-time.Hour), enums.CancellationKindCancel, false, enums.CancellationBlockPaymentInProgress, nil},
		{"confirmed just before cutoff", confirmed, reqDeadline.Add(-time.Nanosecond), enums.CancellationKindRequest, true, "", &reqDeadline},
		{"confirmed at cutoff", confirmed, reqDeadline, enums.CancellationKindRequest, false, enums.CancellationBlockPastCutoff, nil},
		{"confirmed at departure", confirmed, dep, enums.CancellationKindRequest, false, enums.CancellationBlockDeparted, nil},
		{"trip departed early", with(confirmed, func(f *CancellationFacts) { f.AnyTripDeparted = true }), reqDeadline.Add(-time.Hour), enums.CancellationKindRequest, false, enums.CancellationBlockDeparted, nil},
		{"used ticket beats departed", with(confirmed, func(f *CancellationFacts) { f.AnyTicketUsed = true; f.AnyTripDeparted = true }), dep.Add(time.Hour), enums.CancellationKindRequest, false, enums.CancellationBlockCheckedIn, nil},
		{"rejected", with(confirmed, func(f *CancellationFacts) { f.HasRejectedRequest = true }), reqDeadline.Add(-time.Hour), enums.CancellationKindRequest, false, enums.CancellationBlockRequestRejected, nil},
		{"rejected beats pending", with(confirmed, func(f *CancellationFacts) { f.HasRejectedRequest = true; f.PendingRequest = true }), reqDeadline.Add(-time.Hour), enums.CancellationKindRequest, false, enums.CancellationBlockRequestRejected, nil},
		{"pending request", with(confirmed, func(f *CancellationFacts) { f.PendingRequest = true }), reqDeadline.Add(-time.Hour), enums.CancellationKindRequest, false, enums.CancellationBlockRequestPending, nil},
		{"expired", CancellationFacts{Status: enums.BookingStatusExpired, FirstDeparture: dep}, reqDeadline.Add(-time.Hour), "", false, enums.CancellationBlockNotCancellable, nil},
		{"cancelled", CancellationFacts{Status: enums.BookingStatusCancelled, FirstDeparture: dep}, reqDeadline.Add(-time.Hour), "", false, enums.CancellationBlockNotCancellable, nil},
		{"completed", CancellationFacts{Status: enums.BookingStatusCompleted, FirstDeparture: dep}, dep.Add(time.Hour), "", false, enums.CancellationBlockNotCancellable, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := cancellationEligibility(tc.facts, tc.now)
			if got.Kind != tc.kind || got.Allowed != tc.allowed || got.Reason != tc.reason {
				t.Fatalf("got kind=%q allowed=%v reason=%q, want kind=%q allowed=%v reason=%q",
					got.Kind, got.Allowed, got.Reason, tc.kind, tc.allowed, tc.reason)
			}
			if (got.Deadline == nil) != (tc.deadline == nil) || (tc.deadline != nil && !got.Deadline.Equal(*tc.deadline)) {
				t.Fatalf("deadline = %v, want %v", got.Deadline, tc.deadline)
			}
			if !got.RequestDeadline.Equal(reqDeadline) {
				t.Fatalf("RequestDeadline = %v, want %v", got.RequestDeadline, reqDeadline)
			}
		})
	}
}

func TestUnpaidCancellation(t *testing.T) {
	if got := unpaidCancellation(false); got.Kind != enums.CancellationKindCancel || !got.Allowed || got.Reason != "" || got.Deadline != nil {
		t.Errorf("no pending attempt: %+v, want an allowed cancel", got)
	}
	if got := unpaidCancellation(true); got.Kind != enums.CancellationKindCancel || got.Allowed ||
		got.Reason != enums.CancellationBlockPaymentInProgress {
		t.Errorf("pending attempt: %+v, want payment_in_progress", got)
	}
}
