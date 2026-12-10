//go:build integration

package usecase

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ratelimit"
)

// liftHoldRateLimit removes the SEC-08 hold limit for a stress test that
// makes far more holds per user than a person could.
func (e *holdEnv) liftHoldRateLimit() {
	e.uc.(*holdUsecase).createLimit = ratelimit.New(math.MaxInt, time.Minute)
}

// SEC-08: a user's hold requests beyond HoldCreateLimit within
// HoldCreateWindow are refused before any lock, leaving the last hold as it
// was; other users are unaffected.
func TestCreateHold_RateLimited(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(2*time.Hour))
	u, other := e.customer(t, "a@example.com"), e.customer(t, "b@example.com")

	var last *HoldView
	for i := range HoldCreateLimit {
		seat := []string{"1A", "1B"}[i%2]
		last = e.mustHold(t, u, leg(trip, seat))
	}

	_, err := e.hold(t.Context(), u, leg(trip, "2A"))
	var ae *apperror.AppError
	if !errors.As(err, &ae) || !errors.Is(err, apperror.ErrRateLimited) || ae.RetryAfter != HoldCreateWindow {
		t.Fatalf("hold %d: err = %v, want RATE_LIMITED retry %v", HoldCreateLimit+1, err, HoldCreateWindow)
	}
	if s := e.holdRow(t, last.PublicID).Status; s != enums.HoldStatusActive {
		t.Errorf("last hold = %s, want still active", s)
	}
	if st := e.seatStates(t, trip, e.clk.Now(), "2A")["2A"]; st != enums.SeatStateAvailable {
		t.Errorf("2A = %s, want available", st)
	}

	e.mustHold(t, other, leg(trip, "3A"))

	e.clk.Advance(HoldCreateWindow)
	e.mustHold(t, u, leg(trip, "2A"))
}
