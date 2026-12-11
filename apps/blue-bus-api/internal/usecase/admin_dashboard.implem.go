package usecase

import (
	"context"
	"errors"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

type adminDashboardUsecase struct {
	tx       TxRunner
	bookings repository.BookingRepository
	trips    repository.TripRepository
	checkIns repository.CheckInRepository
	now      clock.Clock
}

// NewAdminDashboardUsecase builds the usecase from the booking dependencies
// (Tx, Bookings, Trips, CheckIns and Clock are used).
func NewAdminDashboardUsecase(d BookingDeps) AdminDashboardUsecase {
	return &adminDashboardUsecase{tx: d.Tx, bookings: d.Bookings, trips: d.Trips, checkIns: d.CheckIns, now: d.Clock}
}

// Get reads now once and everything in one read snapshot.
func (u *adminDashboardUsecase) Get(ctx context.Context) (*AdminDashboardView, error) {
	now := u.now()
	view := &AdminDashboardView{ServerTime: now, UpcomingTrips: []DashboardTripView{}}
	err := u.tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		todayStart, tomorrowStart, weekStart := dashboardPeriods(now)
		var err error
		if view.RevenueToday, err = u.bookings.Revenue(ctx, &todayStart, &tomorrowStart); err != nil {
			return err
		}
		if view.RevenueLast7Days, err = u.bookings.Revenue(ctx, &weekStart, &tomorrowStart); err != nil {
			return err
		}
		if view.RevenueAllTime, err = u.bookings.Revenue(ctx, nil, nil); err != nil {
			return err
		}
		rows, err := u.trips.NextScheduled(ctx, now, DashboardUpcomingLimit)
		if err != nil {
			return err
		}
		for _, r := range rows {
			view.UpcomingTrips = append(view.UpcomingTrips, DashboardTripView{
				Trip: adminTripView(r.TripDetailRow), SeatsSold: r.SeatsSold, Capacity: r.Capacity,
			})
		}
		ids, err := u.trips.IDsDepartingBetween(ctx, todayStart, tomorrowStart)
		if err != nil {
			return err
		}
		counts, err := u.checkIns.CountsByTrips(ctx, ids)
		if err != nil {
			return err
		}
		view.CheckInToday.Trips = len(ids)
		for _, c := range counts {
			view.CheckInToday.CheckedIn += c.CheckedIn
			view.CheckInToday.Expected += c.Total
		}
		return nil
	})
	if err != nil {
		var ae *apperror.AppError
		if errors.As(err, &ae) {
			return nil, err
		}
		return nil, apperror.Internal(err)
	}
	return view, nil
}
