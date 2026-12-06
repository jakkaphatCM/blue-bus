package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// TripSchedule is a recurring timetable slot: a bus runs a route at a
// Bangkok wall-clock time on some weekdays, and trips are generated from it.
type TripSchedule struct {
	ID       uint   `gorm:"primaryKey" json:"-"`
	PublicID string `gorm:"column:public_id"`
	RouteID  uint   `gorm:"column:route_id"`
	BusID    uint   `gorm:"column:bus_id"`
	// DepartureTime is "HH:MM:SS" Bangkok wall-clock time.
	DepartureTime   string `gorm:"type:time"`
	DurationMinutes int
	// Weekdays is an ISO bitmask (bit 0 = Monday ... bit 6 = Sunday).
	Weekdays int16
	Price    decimal.Decimal `gorm:"type:numeric(10,2)"`
	// Active has no default tag so GORM writes false instead of skipping the
	// zero value.
	Active    bool `gorm:"not null"`
	CreatedBy *uint
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (TripSchedule) TableName() string { return "trip_schedules" }
