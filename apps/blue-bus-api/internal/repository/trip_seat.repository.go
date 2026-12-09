package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// SeatStateRow is one seat of a trip with its public state at a given now.
type SeatStateRow struct {
	SeatNo  string
	RowNo   int
	ColNo   int
	State   enums.SeatState
	Version int64
}

// AdminSeatRow is one seat of a trip as the admin seat map shows it. A held
// seat is PendingPayment when its hold is converted (a booking awaits
// payment). BookingReference is the booking that owns the seat: a booked
// seat's non-cancelled booking, or for a pending-payment seat the booking of
// the hold's order that has an item on that seat.
type AdminSeatRow struct {
	SeatNo           string
	RowNo            int
	ColNo            int
	State            enums.SeatState
	Version          int64
	PendingPayment   bool
	BookingReference *string
}

// SeatKey names one seat of one trip.
type SeatKey struct {
	TripID uint
	SeatNo string
}

// TripSeatRepository reads and writes the per-trip seat rows.
type TripSeatRepository interface {
	// SeatMap returns every seat of the trip with its state at now (see
	// SeatStateSQL), ordered by row_no, col_no.
	SeatMap(ctx context.Context, tripID uint, now time.Time) ([]SeatStateRow, error)

	// AdminSeatMap is SeatMap plus the pending-payment flag and the owning
	// booking's reference, ordered by row_no, col_no. No lock.
	AdminSeatMap(ctx context.Context, tripID uint, now time.Time) ([]AdminSeatRow, error)
	// SetBlocked turns exactly these rows from available to blocked (blocked
	// true; only seats available at now, so a live-held seat is never blocked)
	// or from blocked to available (false), touching no other row, and
	// returns how many it changed. Callers hold the LockForHold lock.
	SetBlocked(ctx context.Context, seatIDs []uint, blocked bool, now time.Time) (int64, error)

	// LockForHold locks, in one SELECT ... FOR UPDATE ordered by (trip_id,
	// bus_seat_id), the rows named by keys plus (when alsoHoldID is set) every
	// row owned by that hold. It has no availability predicate: the caller
	// judges each returned row. Unknown keys simply return no row. Call it
	// only with a ctx from InTx.
	LockForHold(ctx context.Context, keys []SeatKey, alsoHoldID *uint) ([]models.TripSeat, error)
	// LockByHold locks every row owned by the hold, in the same order.
	LockByHold(ctx context.Context, holdID uint) ([]models.TripSeat, error)
	// Claim sets hold_id and held_until on exactly the given trip_seats ids.
	Claim(ctx context.Context, seatIDs []uint, holdID uint, until time.Time) error
	// ReleaseByHold clears hold_id and held_until on the hold's rows and
	// returns how many it cleared.
	ReleaseByHold(ctx context.Context, holdID uint) (int64, error)
	// BookByHold marks the hold's rows booked and clears hold_id and
	// held_until, returning how many it changed. Callers hold the LockByHold
	// lock (seat lock order).
	BookByHold(ctx context.Context, holdID uint) (int64, error)
	// LockByBooking locks the booking's rows (via booking_items.trip_seat_id)
	// in one SELECT ... FOR UPDATE ordered by (trip_id, bus_seat_id). Call it
	// only with a ctx from InTx, in seat lock order.
	LockByBooking(ctx context.Context, bookingID uint) ([]models.TripSeat, error)
	// ReleaseBooked turns exactly these rows from booked to available and
	// returns how many it changed. Callers hold the LockByBooking lock.
	ReleaseBooked(ctx context.Context, seatIDs []uint) (int64, error)
	// LockByTrips locks every seat row of the trips in one SELECT ... FOR
	// UPDATE ordered by (trip_id, bus_seat_id). Call it only with a ctx from
	// InTx, in seat lock order.
	LockByTrips(ctx context.Context, tripIDs []uint) error
	// Rebuild deletes the trip's trip_seats rows and materializes them again
	// from the bus's layout, as TripRepository.Create does. Call it only for a
	// trip with no booking rows and no live hold, holding the LockByTrips lock.
	// Seats blocked on the old bus are dropped (the new layout starts
	// available). Every new row starts at the old rows' highest version + 1,
	// so no later seat event loses to a version a client cached, and the
	// DELETE makes the database notify a resync for the trip
	// (trip_seats_layout_notify_trg), so open seat streams reload.
	Rebuild(ctx context.Context, tripID, busID uint) error
	// SeatsOfHold lists the hold's rows ordered by trip_id, row_no, col_no.
	// No lock.
	SeatsOfHold(ctx context.Context, holdID uint) ([]models.TripSeat, error)
}
