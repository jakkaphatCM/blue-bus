package responseForm

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// A request is on one booking of one trip, so a queue item no longer says
// whether it was bought as a round trip.
func TestCancellationQueue_NoRoundTripField(t *testing.T) {
	now := time.Date(2026, 12, 9, 1, 0, 0, 0, time.UTC)
	m := toJSON(t, NewCancellationQueueItemResponse(usecase.CancellationQueueItem{
		BookingPublicID: "b1", Reference: "K7M2QX", PassengerCount: 2, Total: decimal.RequireFromString("1300"),
	}, now, 1))
	if _, ok := m["roundTrip"]; ok {
		t.Errorf("item has roundTrip: %v", m)
	}
	if m["total"] != "1300.00" || m["bookingId"] != "b1" || m["passengerCount"] != float64(2) {
		t.Errorf("item = %v", m)
	}
}
