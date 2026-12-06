package models

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// Booking turns a live hold into an order awaiting payment. Its seats stay
// held through HoldID; ExpiresAt is copied from the hold.
type Booking struct {
	ID           uint   `gorm:"primaryKey" json:"-"`
	PublicID     string `gorm:"column:public_id"`
	Reference    string
	UserID       uint `gorm:"column:user_id"`
	HoldID       uint `gorm:"column:hold_id"`
	Status       enums.BookingStatus
	ContactPhone string
	ContactEmail string
	ExpiresAt    time.Time
	ConfirmedAt  *time.Time `gorm:"column:confirmed_at"`
	// CancelledAt and CancellationReason are set together, and only while
	// Status is cancelled (a database CHECK enforces it).
	CancelledAt        *time.Time                `gorm:"column:cancelled_at"`
	CancellationReason *enums.CancellationReason `gorm:"column:cancellation_reason"`
	Total              decimal.Decimal
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (Booking) TableName() string { return "bookings" }

// StatusAt is the shown status at now, and the only Go definition of it: an
// unpaid booking at or past its deadline reads expired even before a sweep
// has written it. SQL that filters on it must agree.
func (b Booking) StatusAt(now time.Time) enums.BookingStatus {
	if b.Status == enums.BookingStatusPendingPayment && !b.ExpiresAt.After(now) {
		return enums.BookingStatusExpired
	}
	return b.Status
}

// BookingPassenger is one person on a booking. A round-trip passenger is one
// row that sits on both legs.
type BookingPassenger struct {
	ID        uint `gorm:"primaryKey"`
	BookingID uint `gorm:"column:booking_id"`
	Position  int
	FullName  string
	IDType    enums.IDDocType `gorm:"column:id_type"`
	IDNumber  string          `gorm:"column:id_number" json:"-"`
}

func (BookingPassenger) TableName() string { return "booking_passengers" }

// BookingItem is one passenger's seat on one leg, with the price at booking time.
type BookingItem struct {
	ID          uint `gorm:"primaryKey"`
	BookingID   uint `gorm:"column:booking_id"`
	PassengerID uint `gorm:"column:passenger_id"`
	TripID      uint `gorm:"column:trip_id"`
	TripSeatID  uint `gorm:"column:trip_seat_id"`
	SeatNo      string
	LegIndex    int
	Price       decimal.Decimal
}

func (BookingItem) TableName() string { return "booking_items" }
