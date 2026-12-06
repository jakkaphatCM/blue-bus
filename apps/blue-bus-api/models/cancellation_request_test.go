package models

import (
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestCancellationRequest_ShownStatus(t *testing.T) {
	dep := time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		status enums.CancellationRequestStatus
		now    time.Time
		want   enums.CancellationRequestStatus
	}{
		{"pending just before departure", enums.CancellationRequestStatusPending, dep.Add(-time.Nanosecond), enums.CancellationRequestStatusPending},
		{"pending at departure lapses", enums.CancellationRequestStatusPending, dep, enums.CancellationRequestStatusLapsed},
		{"pending after departure lapses", enums.CancellationRequestStatusPending, dep.Add(time.Hour), enums.CancellationRequestStatusLapsed},
		{"approved stays approved after departure", enums.CancellationRequestStatusApproved, dep.Add(time.Hour), enums.CancellationRequestStatusApproved},
		{"rejected stays rejected after departure", enums.CancellationRequestStatusRejected, dep.Add(time.Hour), enums.CancellationRequestStatusRejected},
		{"withdrawn stays withdrawn after departure", enums.CancellationRequestStatusWithdrawn, dep.Add(time.Hour), enums.CancellationRequestStatusWithdrawn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (CancellationRequest{Status: tt.status}).ShownStatus(dep, tt.now); got != tt.want {
				t.Errorf("ShownStatus = %s, want %s", got, tt.want)
			}
		})
	}
}
