package usecase

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// DashboardUpcomingLimit is how many next scheduled trips the dashboard lists.
const DashboardUpcomingLimit = 10

// DashboardTripView is an upcoming trip with its sold seats and capacity.
type DashboardTripView struct {
	Trip      AdminTripView
	SeatsSold int
	Capacity  int
}

// DashboardCheckIn is today's check-in progress over the non-cancelled trips
// departing today (Bangkok): Trips counts those trips.
type DashboardCheckIn struct{ CheckedIn, Expected, Trips int }

// AdminDashboardView is the Admin dashboard at ServerTime. Revenue is the
// sum of confirmed and completed bookings by payment (confirmed_at) date.
type AdminDashboardView struct {
	ServerTime       time.Time
	RevenueToday     decimal.Decimal
	RevenueLast7Days decimal.Decimal
	RevenueAllTime   decimal.Decimal
	UpcomingTrips    []DashboardTripView
	CheckInToday     DashboardCheckIn
}

// AdminDashboardUsecase serves the Admin dashboard.
type AdminDashboardUsecase interface {
	Get(ctx context.Context) (*AdminDashboardView, error)
}

// dashboardPeriods returns the Bangkok midnight of now's day, the next one
// and the one six days before today (the last-7-days window start).
func dashboardPeriods(now time.Time) (todayStart, tomorrowStart, weekStart time.Time) {
	todayStart = clock.StartOfDay(now)
	return todayStart, todayStart.AddDate(0, 0, 1), todayStart.AddDate(0, 0, -6)
}
