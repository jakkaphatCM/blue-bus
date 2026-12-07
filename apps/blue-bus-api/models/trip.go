package models

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type Trip struct {
	ID          uint   `gorm:"primaryKey" json:"-"`
	PublicID    string `gorm:"column:public_id"`
	RouteID     uint   `gorm:"column:route_id"`
	BusID       uint   `gorm:"column:bus_id"`
	DepartureAt time.Time
	ArrivalAt   time.Time
	Price       decimal.Decimal `gorm:"type:numeric(10,2)"`
	Status      enums.TripStatus
	// BookingOpen has no default tag so GORM writes false instead of
	// skipping the zero value.
	BookingOpen bool `gorm:"not null"`
	// ScheduleOverride marks a hand-edited trip that timetable reconcile skips.
	// No default tag, same reason as BookingOpen.
	ScheduleOverride bool `gorm:"column:schedule_override;not null"`
	// ScheduleID and ServiceDate are set together for a trip generated from a
	// timetable slot; one-off trips leave both nil.
	ScheduleID  *uint      `gorm:"column:schedule_id"`
	ServiceDate *time.Time `gorm:"type:date"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Trip) TableName() string { return "trips" }
