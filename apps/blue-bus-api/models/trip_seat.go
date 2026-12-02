package models

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// TripSeat is one bus seat on one trip. RowNo and ColNo are copied from
// bus_seats so the seat map needs no join.
type TripSeat struct {
	ID        uint `gorm:"primaryKey"`
	TripID    uint `gorm:"column:trip_id"`
	BusSeatID uint `gorm:"column:bus_seat_id"`
	SeatNo    string
	RowNo     int
	ColNo     int
	Status    enums.SeatStatus
	HoldID    *uint `gorm:"column:hold_id"`
	HeldUntil *time.Time
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (TripSeat) TableName() string { return "trip_seats" }

// StateAt is the public state at now. Booked and blocked win; otherwise the
// seat is held iff it has a hold whose deadline is strictly after now.
func (s TripSeat) StateAt(now time.Time) enums.SeatState {
	switch s.Status {
	case enums.SeatStatusBooked:
		return enums.SeatStateBooked
	case enums.SeatStatusBlocked:
		return enums.SeatStateBlocked
	}
	if s.HoldID != nil && s.HeldUntil != nil && s.HeldUntil.After(now) {
		return enums.SeatStateHeld
	}
	return enums.SeatStateAvailable
}
