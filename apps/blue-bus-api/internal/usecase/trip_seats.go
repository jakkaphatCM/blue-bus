package usecase

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

const (
	maxBlockSeats  = 60
	blockSeatField = "seatNos"
)

var blockSeatNoPattern = regexp.MustCompile(`^[1-9][0-9]?[A-Z]$`)

// validateBlockSeatNos checks the shape of a block or unblock request: 1 to
// maxBlockSeats unique seat numbers. Whether the trip has them is judged
// under the seat lock.
func validateBlockSeatNos(seatNos []string) *apperror.AppError {
	switch {
	case len(seatNos) == 0:
		return apperror.Validation(apperror.Required(blockSeatField))
	case len(seatNos) > maxBlockSeats:
		return apperror.Validation(apperror.TooLong(blockSeatField, maxBlockSeats))
	}
	seen := make(map[string]bool, len(seatNos))
	for _, s := range seatNos {
		if !blockSeatNoPattern.MatchString(s) || seen[s] {
			return apperror.Validation(apperror.InvalidValue(blockSeatField))
		}
		seen[s] = true
	}
	return nil
}

func (u *tripOpsUsecase) SeatMap(ctx context.Context, tripID string) (*AdminSeatMapView, error) {
	var out *AdminSeatMapView
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.d.Clock()
		row, err := u.d.Trips.FindSummaryByPublicID(ctx, tripID, now)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrTripNotFound
		case err != nil:
			return err
		}
		tmpl, ok := seatlayout.Lookup(row.Layout)
		if !ok {
			return fmt.Errorf("trip %s: unknown layout %q", row.PublicID, row.Layout)
		}
		seats, err := u.d.Seats.AdminSeatMap(ctx, row.TripID, now)
		if err != nil {
			return err
		}
		out = &AdminSeatMapView{Rows: row.RowCount, AisleAfterCol: tmpl.Left - 1, Seats: seats, ServerTime: now}
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

func (u *tripOpsUsecase) BlockSeats(ctx context.Context, tripID string, seatNos []string) (*AdminSeatMapView, error) {
	return u.setSeatsBlocked(ctx, tripID, seatNos, true)
}

func (u *tripOpsUsecase) UnblockSeats(ctx context.Context, tripID string, seatNos []string) (*AdminSeatMapView, error) {
	return u.setSeatsBlocked(ctx, tripID, seatNos, false)
}

// setSeatsBlocked is BlockSeats (blocked true) and UnblockSeats (false).
func (u *tripOpsUsecase) setSeatsBlocked(ctx context.Context, tripID string, seatNos []string, blocked bool) (*AdminSeatMapView, error) {
	if e := validateBlockSeatNos(seatNos); e != nil {
		return nil, e
	}
	t, err := u.d.Trips.FindByPublicID(ctx, tripID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, apperror.ErrTripNotFound
	case err != nil:
		return nil, apperror.Internal(err)
	}
	keys := make([]repository.SeatKey, len(seatNos))
	for i, s := range seatNos {
		keys[i] = repository.SeatKey{TripID: t.ID, SeatNo: s}
	}
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		// Seat lock order: the named trip_seats rows first (no users row is
		// involved), then the trip row.
		locked, err := u.d.Seats.LockForHold(ctx, keys, nil)
		if err != nil {
			return err
		}
		found := make(map[string]bool, len(locked))
		for _, r := range locked {
			found[r.SeatNo] = true
		}
		var unknown []string
		for _, s := range seatNos {
			if !found[s] {
				unknown = append(unknown, s)
			}
		}
		if len(unknown) > 0 {
			slices.Sort(unknown)
			return apperror.Validation(apperror.UnknownSeat(blockSeatField, unknown))
		}
		trip, err := u.d.Trips.FindByIDForUpdate(ctx, t.ID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrTripNotFound
		case err != nil:
			return err
		}
		if trip.Status != enums.TripStatusScheduled {
			return apperror.ErrTripNotEditable
		}

		now := u.d.Clock()
		var change []uint
		var taken []string
		for _, r := range locked {
			switch r.StateAt(now) {
			case enums.SeatStateAvailable:
				if blocked {
					change = append(change, r.ID)
				}
			case enums.SeatStateBlocked:
				if !blocked {
					change = append(change, r.ID)
				}
			case enums.SeatStateHeld, enums.SeatStateBooked:
				if blocked {
					taken = append(taken, r.SeatNo)
				}
			}
		}
		if len(taken) > 0 {
			slices.Sort(taken)
			e := *apperror.ErrSeatsUnavailable
			e.Fields = []apperror.FieldError{apperror.SeatUnavailable(blockSeatField, trip.PublicID, taken)}
			return &e
		}
		_, err = u.d.Seats.SetBlocked(ctx, change, blocked, now)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return u.SeatMap(ctx, tripID)
}
