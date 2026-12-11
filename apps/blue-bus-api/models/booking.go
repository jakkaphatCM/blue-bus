package models

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// Booking is one trip of an order. Until payment its seats stay held by the
// order's hold; Status and ExpiresAt are copied from the order and written in
// the same transaction as the order's.
type Booking struct {
	ID           uint   `gorm:"primaryKey" json:"-"`
	PublicID     string `gorm:"column:public_id"`
	Reference    string
	UserID       uint `gorm:"column:user_id"`
	OrderID      uint `gorm:"column:order_id"`
	Status       enums.BookingStatus
	ContactPhone string
	ContactEmail string
	ExpiresAt    time.Time
	ConfirmedAt  *time.Time `gorm:"column:confirmed_at"`
	// CancelledAt and CancellationReason are set together, and only while
	// Status is cancelled (a database CHECK enforces it).
	CancelledAt        *time.Time                `gorm:"column:cancelled_at"`
	CancellationReason *enums.CancellationReason `gorm:"column:cancellation_reason"`
	// CancelledBy is the person behind the cancel (the customer, or the
	// Admin who approved, cancelled the trip or cancelled the booking). NULL
	// for a cancel made before it was recorded, or once that user is deleted.
	CancelledBy *uint `gorm:"column:cancelled_by"`
	// CancellationNote is the Admin's note on an Admin cancel, shown to
	// Admins only. A database CHECK allows it only with reason admin.
	CancellationNote *string `gorm:"column:cancellation_note"`
	Total            decimal.Decimal
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (Booking) TableName() string { return "bookings" }

// StatusAt is the shown status at now, and the only Go definition of it: an
// unpaid booking at or past its deadline reads expired even before a sweep
// has written it. SQL that filters on it must agree.
func (b Booking) StatusAt(now time.Time) enums.BookingStatus {
	if b.Status == enums.BookingStatusPendingPayment && deadlinePassed(b.ExpiresAt, now) {
		return enums.BookingStatusExpired
	}
	return b.Status
}

// deadlinePassed is the payment-deadline rule of Booking.StatusAt and
// Order.StatusAt: a deadline equal to now has passed.
func deadlinePassed(expiresAt, now time.Time) bool {
	return !expiresAt.After(now)
}

// BookingPassenger is one person on a booking. A round-trip passenger has one
// row on each of the order's two bookings.
type BookingPassenger struct {
	ID        uint `gorm:"primaryKey"`
	BookingID uint `gorm:"column:booking_id"`
	Position  int
	FullName  string
	IDType    enums.IDDocType `gorm:"column:id_type"`
	IDNumber  string          `gorm:"column:id_number" json:"-"`
}

func (BookingPassenger) TableName() string { return "booking_passengers" }

// BookingItem is one passenger's seat on the booking's trip, with the price at
// booking time. LegIndex is always 0 (booking_items_leg_index_zero).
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
