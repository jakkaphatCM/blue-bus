package repository

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// BookingListRow is one booking of a list page with its trip aggregates.
type BookingListRow struct {
	models.Booking
	FirstDepartureAt time.Time `gorm:"column:first_departure_at"`
	LastArrivalAt    time.Time `gorm:"column:last_arrival_at"`
	PassengerCount   int       `gorm:"column:passenger_count"`
}

// BookingListLegRow is one leg of a listed booking (stations with province).
type BookingListLegRow struct {
	BookingID           uint      `gorm:"column:booking_id"`
	LegIndex            int       `gorm:"column:leg_index"`
	TripPublicID        string    `gorm:"column:trip_public_id"`
	DepartureAt         time.Time `gorm:"column:departure_at"`
	ArrivalAt           time.Time `gorm:"column:arrival_at"`
	OriginPublicID      string    `gorm:"column:origin_public_id"`
	OriginNameTH        string    `gorm:"column:origin_name_th"`
	OriginNameEN        *string   `gorm:"column:origin_name_en"`
	OriginProvince      string    `gorm:"column:origin_province"`
	OriginAddress       string    `gorm:"column:origin_address"`
	DestinationPublicID string    `gorm:"column:destination_public_id"`
	DestinationNameTH   string    `gorm:"column:destination_name_th"`
	DestinationNameEN   *string   `gorm:"column:destination_name_en"`
	DestinationProvince string    `gorm:"column:destination_province"`
	DestinationAddress  string    `gorm:"column:destination_address"`
	// TripStatus is the leg's trip's stored status.
	TripStatus enums.TripStatus `gorm:"column:trip_status"`
}

// BookingCancellationFacts is what a cancellation decision reads about a
// booking's legs in one query.
type BookingCancellationFacts struct {
	// FirstDeparture is the earliest departure_at over the booking's items.
	FirstDeparture time.Time
	// AnyTripDeparted is true when any leg's trip has status departed.
	AnyTripDeparted bool
	// AnyTicketUsed is true when any of the booking's tickets is used.
	AnyTicketUsed bool
}

// BookingRepository reads and writes bookings. Lookups that match nothing
// return ErrNotFound. The ForUpdate lookups lock the row; call them only with
// a ctx from InTx, after the users and holds rows (seat lock order).
type BookingRepository interface {
	// CreateWithReference sets b.Reference from next() and inserts it with
	// ON CONFLICT (reference) DO NOTHING, so a collision does not abort the
	// surrounding transaction. A collision calls next again; after attempts
	// tries it returns ErrReferenceExhausted. Any other constraint violation
	// is returned as an error.
	CreateWithReference(ctx context.Context, b *models.Booking, next func() string, attempts int) error
	// AddPassengers inserts the passengers and fills in their IDs.
	AddPassengers(ctx context.Context, ps []*models.BookingPassenger) error
	AddItems(ctx context.Context, items []models.BookingItem) error
	// FindOwnedByPublicID does not lock. Another user's booking is ErrNotFound.
	FindOwnedByPublicID(ctx context.Context, publicID string, userID uint) (*models.Booking, error)
	// FindByPublicID does not lock and does not filter by owner: callers
	// decide who may read it (admin).
	FindByPublicID(ctx context.Context, publicID string) (*models.Booking, error)
	// FindByReferenceOnTrip finds the booking with that reference that has an
	// item on the trip, else ErrNotFound. No lock and no owner filter (staff
	// lookup). reference must already be normalized (upper case, trimmed).
	FindByReferenceOnTrip(ctx context.Context, reference string, tripID uint) (*models.Booking, error)
	// FindByID does not lock: use it only for columns that never change
	// (user_id, order_id) before taking the seat lock order.
	FindByID(ctx context.Context, id uint) (*models.Booking, error)
	FindByIDForUpdate(ctx context.Context, id uint) (*models.Booking, error)
	// ListByOrder lists the order's bookings by id. No lock.
	ListByOrder(ctx context.Context, orderID uint) ([]models.Booking, error)
	// ListByOrders lists the bookings of several orders in one query, ordered
	// by order_id, then id (each order's ListByOrder order). No lock.
	ListByOrders(ctx context.Context, orderIDs []uint) ([]models.Booking, error)
	// LockByOrder locks the order's bookings (FOR UPDATE ORDER BY id) and
	// returns them. Call it with a ctx from InTx, after the order row and
	// before cancellation_requests, payments and trip_seats.
	LockByOrder(ctx context.Context, orderID uint) ([]models.Booking, error)
	// SetStatusByOrder sets every booking of the order to s. It cannot set
	// cancelled (use MarkCancelledByOrder). Call it under LockByOrder.
	SetStatusByOrder(ctx context.Context, orderID uint, s enums.BookingStatus) error
	// MarkCancelledByOrder cancels every booking of the order with its
	// reason, the person behind the cancel and the time. Call it under
	// LockByOrder.
	MarkCancelledByOrder(ctx context.Context, orderID uint, reason enums.CancellationReason, by *uint, at time.Time) error
	// ConfirmByOrder sets every booking of the order confirmed with
	// confirmed_at. Call it under LockByOrder.
	ConfirmByOrder(ctx context.Context, orderID uint, at time.Time) error
	// MarkCancelled sets status cancelled with its reason, the person behind
	// the cancel and the time. Call it under the booking row lock. A database
	// CHECK requires the reason with the cancelled status. by is nil only for
	// a system cancel (none today).
	MarkCancelled(ctx context.Context, id uint, reason enums.CancellationReason, by *uint, at time.Time) error
	// SetCancellationNote writes the Admin's note on an Admin-cancelled
	// booking. A database CHECK (bookings_cancellation_note_admin_only)
	// refuses it on any other reason and outside 1..500 characters. Call it
	// under the booking row lock.
	SetCancellationNote(ctx context.Context, id uint, note string) error
	// CancellationFacts reads the booking's first departure and whether any
	// leg departed or any ticket was used. No lock. A booking without items is
	// ErrNotFound.
	CancellationFacts(ctx context.Context, bookingID uint) (BookingCancellationFacts, error)
	// Details returns the booking's passengers by position and its items by
	// leg, then bus order (row, then column, like a hold's seats), so 2A comes
	// before 10A.
	Details(ctx context.Context, bookingID uint) ([]models.BookingPassenger, []models.BookingItem, error)
	// ListByUser pages the user's bookings of one tab at now (upcoming: a live
	// pending booking, or a confirmed one whose last arrival is still ahead;
	// history: every other). Order: upcoming pending first, then first
	// departure, then id; history newest created first, then id. No locks: run
	// it with CountByUser and ListLegs inside InReadSnapshot.
	ListByUser(ctx context.Context, userID uint, tab enums.BookingTab, now time.Time, limit, offset int) ([]BookingListRow, error)
	CountByUser(ctx context.Context, userID uint, tab enums.BookingTab, now time.Time) (int64, error)
	// ListLegs returns one row per (booking, leg_index), ordered by booking_id, leg_index.
	ListLegs(ctx context.Context, bookingIDs []uint) ([]BookingListLegRow, error)
	// CountLiveByTrip counts the bookings with a leg on the trip that are live
	// at now: paid (confirmed) and pending (pending_payment, expires_at > now,
	// the StatusAt rule). No lock.
	CountLiveByTrip(ctx context.Context, tripID uint, now time.Time) (paid, pending int, err error)
	// HasAnyByTrip reports whether any booking item, whatever the booking's
	// status, references the trip. No lock.
	HasAnyByTrip(ctx context.Context, tripID uint) (bool, error)
	// LiveByTrip lists the bookings with a leg on the trip that are live at
	// now (confirmed, or pending_payment with expires_at > now: the StatusAt
	// rule), ordered by id, each with PendingOrderTrips. No lock.
	LiveByTrip(ctx context.Context, tripID uint, now time.Time) ([]LiveTripBooking, error)
	// LiveIDsByTrip lists the ids of the bookings LiveByTrip returns, ordered
	// by id. No lock: the trip cancel re-judges each booking under its locks.
	LiveIDsByTrip(ctx context.Context, tripID uint, now time.Time) ([]uint, error)
	// CancelPreviewCounts counts what cancelling the trip would touch at now:
	// its live bookings (as LiveByTrip), the other bookings of the pending
	// orders among them (cancelled with them), and their cancellation
	// requests still pending at now (the ShownStatus rule: stored pending and
	// the booking's first departure after now). No lock.
	CancelPreviewCounts(ctx context.Context, tripID uint, now time.Time) (TripCancelCounts, error)
	// AdminList pages every customer's bookings matching f at now (shown
	// status, ShownPaymentStatusSQL), ordered created_at DESC, id DESC. A
	// round-trip order is two rows. No lock: run it with AdminCount in one
	// InReadSnapshot.
	AdminList(ctx context.Context, f AdminBookingFilter, now time.Time, limit, offset int) ([]AdminBookingRow, error)
	// AdminCount counts the bookings AdminList pages.
	AdminCount(ctx context.Context, f AdminBookingFilter, now time.Time) (int64, error)
	// AdminSummary counts f's bookings in total and per shown status on the
	// scope of AdminCount (f.Status ignored). No lock: run it in a snapshot.
	AdminSummary(ctx context.Context, f AdminBookingFilter, now time.Time) (AdminBookingSummary, error)
	// Revenue sums bookings.total of confirmed and completed bookings whose
	// confirmed_at is in [from, to); a nil bound is unbounded. Zero when none.
	// No lock: run it with the other dashboard reads in one InReadSnapshot.
	Revenue(ctx context.Context, from, to *time.Time) (decimal.Decimal, error)
}

// TripCancelCounts is what a trip cancel would touch, by CancelPreviewCounts.
// PendingOrderOthers counts the other bookings of the Pending bookings'
// orders: a trip cancel cancels a pending order whole.
type TripCancelCounts struct {
	Paid, Pending, PendingOrderOthers, PendingRequests int
}

// LiveTripBooking is a live booking on a trip. PendingOrderTrips are the
// trips of the other bookings of its order, ordered by departure, only while
// that order is pending_payment with expires_at > now (the Order.StatusAt
// rule); empty for a one-way order and once the order is paid, when its
// bookings are independent.
type LiveTripBooking struct {
	Booking           models.Booking
	PendingOrderTrips []models.Trip
}
