package repository

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// TripRepository reads and writes trips.
type TripRepository interface {
	// Create inserts the trip and one trip_seats row per seat of its bus, in
	// one transaction (joining an outer one). A bus double-booked over the
	// same time range returns ErrTripBusOverlap.
	Create(ctx context.Context, t *models.Trip) error
	// ExistsForBusAt reports whether the bus has a trip departing at exactly
	// departureAt, whatever its status.
	ExistsForBusAt(ctx context.Context, busID uint, departureAt time.Time) (bool, error)
	// FindByPublicID returns the trip row whatever its status, or ErrNotFound.
	FindByPublicID(ctx context.Context, publicID string) (*models.Trip, error)
	// FindSummaryByPublicID returns the trip's summary whatever its status,
	// or ErrNotFound for an unknown trip.
	FindSummaryByPublicID(ctx context.Context, publicID string, now time.Time) (*TripSummaryRow, error)
	// FindSummaryByID is FindSummaryByPublicID for an internal trip ID.
	FindSummaryByID(ctx context.Context, tripID uint, now time.Time) (*TripSummaryRow, error)
	// IsBookable reports whether the trip passes BookableTrips(now).
	IsBookable(ctx context.Context, tripID uint, now time.Time) (bool, error)
	// IsStillScheduled reports whether the trip passes StillScheduled (status scheduled; booking_open is not checked).
	IsStillScheduled(ctx context.Context, tripID uint) (bool, error)
	// IsCancelled reports whether the trip's status is cancelled. No lock.
	IsCancelled(ctx context.Context, tripID uint) (bool, error)
	// SearchBookable returns the bookable trips of the active route from
	// q.OriginID to q.DestinationID departing in [q.From, q.To), ordered by
	// departure.
	SearchBookable(ctx context.Context, q TripSearch, now time.Time) ([]TripSummaryRow, error)
	// ListDepartingBetween returns every trip, whatever its status, with
	// from <= departure_at < to, ordered by departure_at, id.
	ListDepartingBetween(ctx context.Context, from, to time.Time) ([]TripDetailRow, error)

	// ScheduleTripsAfter returns the slot's scheduled trips with
	// departure_at > now, ordered by departure_at.
	ScheduleTripsAfter(ctx context.Context, scheduleID uint, now time.Time) ([]models.Trip, error)
	// LockByIDs locks the trip rows (FOR UPDATE ORDER BY id). Reconcile calls
	// it after TripSeatRepository.LockByTrips.
	LockByIDs(ctx context.Context, ids []uint) error
	// Activity reports each trip's live business, history, seats sold and
	// assigned staff names, with one query per concern. Every id has an entry.
	Activity(ctx context.Context, tripIDs []uint, now time.Time) (map[uint]TripActivity, error)
	// Delete removes the trip (its trip_seats cascade); history returns
	// ErrReferenced.
	Delete(ctx context.Context, id uint) error
	// CancelAndDetach sets the trip cancelled and clears schedule_id and
	// service_date, freeing the slot-day key.
	CancelAndDetach(ctx context.Context, id uint) error
	// DetachSchedule clears schedule_id and service_date on every trip of the
	// slot, whatever its status, so the slot row can be deleted.
	DetachSchedule(ctx context.Context, scheduleID uint) error
	// AdoptForSchedule links a scheduled trip that has no slot (schedule_id
	// IS NULL) with exactly this route, bus and departure to the slot's day.
	// It does nothing, returning false, when there is no such trip or the
	// slot already has a trip that day. serviceDate is the Bangkok date.
	AdoptForSchedule(ctx context.Context, scheduleID uint, serviceDate time.Time, routeID, busID uint, departureAt time.Time) (bool, error)
	// SetBookingOpen writes booking_open and marks the trip hand-edited
	// (schedule_override = true) so timetable reconcile skips it. It takes no
	// lock itself: a caller that closes a live trip must first lock the trip's
	// trip_seats (LockByTrips), then the trip row (LockByIDs), because
	// CreateHold re-checks IsBookable after LockForHold. Closing stops new
	// holds only (ATR-05): confirm and payment ignore booking_open.
	SetBookingOpen(ctx context.Context, id uint, open bool) error
	// FindByIDForUpdate returns the trip row locked FOR UPDATE, or ErrNotFound.
	// Status writes use it; trips are outside the seat lock order.
	FindByIDForUpdate(ctx context.Context, id uint) (*models.Trip, error)
	// LockForShare returns the trip row locked FOR SHARE (it blocks status and
	// edit writes, not other shared readers), or ErrNotFound.
	LockForShare(ctx context.Context, id uint) (*models.Trip, error)
	// SetStatus changes the trip's status. The caller holds the row lock and
	// has checked the step.
	SetStatus(ctx context.Context, id uint, s enums.TripStatus) error
	// MarkCancelled sets status cancelled and schedule_override, keeping
	// schedule_id and service_date, so the slot's day stays taken and
	// timetable reconcile leaves the trip alone. The caller holds the trip's
	// seat locks, then the trip row lock.
	MarkCancelled(ctx context.Context, id uint) error
	// UpdatePrice changes the trip's price.
	UpdatePrice(ctx context.Context, id uint, price decimal.Decimal) error
	// Update writes the trip's route, bus, departure and arrival times, price
	// and schedule_override (t.ID names the row). The caller holds the trip's
	// seat locks, then the trip row lock. A bus double-booked over the new
	// time range returns ErrTripBusOverlap.
	Update(ctx context.Context, t *models.Trip) error
	// ScheduleDays returns the slots' trips with from <= service_date <= to,
	// any status, keyed by schedule id and then "YYYY-MM-DD".
	ScheduleDays(ctx context.Context, scheduleIDs []uint, from, to time.Time) (map[uint]map[string]models.Trip, error)
	// ExistsScheduleDay reports whether the slot has a trip for the date.
	ExistsScheduleDay(ctx context.Context, scheduleID uint, serviceDate time.Time) (bool, error)
	// OverlappingTrips returns the non-cancelled trips of the buses whose
	// range overlaps [from, to).
	OverlappingTrips(ctx context.Context, busIDs []uint, from, to time.Time) ([]TripDetailRow, error)
	// ListDay returns the trips matching q, any status, ordered by
	// departure_at, id. A positive q.Limit returns one page (q.Offset rows
	// skipped); zero returns every match.
	ListDay(ctx context.Context, q AdminTripQuery) ([]AdminTripRow, error)
	// CountDay counts the trips matching q's filters, ignoring Limit and Offset.
	CountDay(ctx context.Context, q AdminTripQuery) (int64, error)
	// ListForStaff returns the trips StaffTripScope(user) selects that depart in
	// [from, to), preceded by the trips in scope still departed that left
	// before from (carried over from an earlier day). Carried-over trips come
	// first, then departure_at, id. Any other status is listed as is.
	ListForStaff(ctx context.Context, user models.User, from, to time.Time) ([]AdminTripRow, error)
	// ListUpcomingForStaff returns the trips StaffTripScope(user) selects that
	// depart in [from, to), any status, ordered departure_at, id. Unlike
	// ListForStaff it carries nothing over.
	ListUpcomingForStaff(ctx context.Context, user models.User, from, to time.Time) ([]AdminTripRow, error)
	// FindAdminRow returns the trip as an admin list row whatever its status,
	// or ErrNotFound. No lock.
	FindAdminRow(ctx context.Context, publicID string) (*AdminTripRow, error)
	// SeatCounts counts the trip's seats by state at now (SeatStateSQL). No
	// lock: run it with the other reads inside InReadSnapshot.
	SeatCounts(ctx context.Context, tripID uint, now time.Time) (SeatCounts, error)
	// NextScheduled returns up to limit scheduled trips departing after now,
	// ordered departure_at, id, as admin rows (seat counts included). Empty is nil.
	NextScheduled(ctx context.Context, now time.Time, limit int) ([]AdminTripRow, error)
	// IDsDepartingBetween returns the IDs of the non-cancelled trips with
	// from <= departure_at < to, ordered departure_at, id.
	IDsDepartingBetween(ctx context.Context, from, to time.Time) ([]uint, error)
	// SeatPositions returns every seat of the trip with its position, ordered
	// row_no, col_no. Positions only: no state, hold or booking. No lock.
	SeatPositions(ctx context.Context, tripID uint) ([]SeatPositionRow, error)
}

// SeatPositionRow is one seat of a trip and where it sits: row_no 1-based
// front to back, col_no 0-based left to right.
type SeatPositionRow struct {
	SeatNo string `gorm:"column:seat_no"`
	RowNo  int    `gorm:"column:row_no"`
	ColNo  int    `gorm:"column:col_no"`
}

// SeatCounts is a trip's seats by state at one moment. A held seat counts as
// PendingPayment when its hold is converted (a booking awaits payment) and as
// Held when the hold is still active. Blocked seats count in Blocked and
// Capacity only (never Free).
type SeatCounts struct {
	Sold, PendingPayment, Held, Free, Blocked, Capacity int
}

// TripDetailRow is a trip with its origin and destination stations and bus plate.
type TripDetailRow struct {
	Trip        models.Trip
	Origin      models.Station
	Destination models.Station
	BusPlate    string
}

// TripSearch selects trips by route stations and a departure window
// [From, To).
type TripSearch struct {
	OriginID, DestinationID uint
	From, To                time.Time
}

// TripSummaryRow is a trip joined with its route stations and bus, plus the
// number of seats available at now.
type TripSummaryRow struct {
	TripID              uint `gorm:"column:trip_id"`
	BusID               uint `gorm:"column:bus_id"`
	ShowImages          bool `gorm:"column:show_images"`
	PublicID            string
	DepartureAt         time.Time
	ArrivalAt           time.Time
	Price               decimal.Decimal
	BusType             enums.BusType
	Layout              enums.LayoutTemplate `gorm:"column:layout"`
	RowCount            int
	Capacity            int
	OriginPublicID      string  `gorm:"column:origin_public_id"`
	OriginNameTH        string  `gorm:"column:origin_name_th"`
	OriginNameEN        *string `gorm:"column:origin_name_en"`
	OriginProvince      string  `gorm:"column:origin_province"`
	OriginAddress       string  `gorm:"column:origin_address"`
	DestinationPublicID string  `gorm:"column:destination_public_id"`
	DestinationNameTH   string  `gorm:"column:destination_name_th"`
	DestinationNameEN   *string `gorm:"column:destination_name_en"`
	DestinationProvince string  `gorm:"column:destination_province"`
	DestinationAddress  string  `gorm:"column:destination_address"`
	RouteOriginID       uint    `gorm:"column:route_origin_id"`
	RouteDestinationID  uint    `gorm:"column:route_destination_id"`
	SeatsLeft           int     `gorm:"column:seats_left"`
	// TripStatus is the trip's stored status (a booking read tells a
	// cancelled trip apart from a booking cancelled with its order).
	TripStatus enums.TripStatus `gorm:"column:trip_status"`
}

// SeatStateSQL is the only SQL definition of a seat's public state at now
// (available/held/booked/blocked). It must agree with
// models.TripSeat.StateAt: a hold whose deadline equals now has expired.
// It reads the unaliased trip_seats table.
func SeatStateSQL(now time.Time) clause.Expr {
	return gorm.Expr(`CASE WHEN trip_seats.status <> 'available' THEN trip_seats.status `+
		`WHEN trip_seats.hold_id IS NOT NULL AND trip_seats.held_until > ? THEN 'held' `+
		`ELSE 'available' END`, now)
}

// BookingCutoff is how long before departure online booking closes. It is at
// least the maximum seat hold TTL, so a hold can never outlive departure.
const BookingCutoff = 15 * time.Minute

// ScheduleHorizonDays is how many days ahead (Bangkok dates, today included
// plus this many) trips are generated from the timetable.
const ScheduleHorizonDays = 14

// CancellationRequestCutoff is how long before the first departure a customer
// may no longer ask to cancel a confirmed booking.
const CancellationRequestCutoff = 24 * time.Hour

// BookableTrips is the only definition of a bookable trip: scheduled, open
// for booking and departing strictly after now + BookingCutoff (a departure
// exactly at the cutoff is closed). Features that list or book
// trips must reuse it. Columns are qualified with "trips.", so the scope is
// safe to use in queries joined with routes, stations or buses, but callers
// must not alias the trips table.
func BookableTrips(now time.Time) repo.Scope {
	cutoff := now.Add(BookingCutoff)
	return func(q *gorm.DB) *gorm.DB {
		return q.Where("trips.status = ? AND trips.booking_open AND trips.departure_at > ?", enums.TripStatusScheduled, cutoff)
	}
}

// StillScheduled is the predicate for finishing a booking that a hold already
// started: the trip is still scheduled, with no departure cutoff and no
// booking_open check (ATR-05: closing booking leaves existing holds and
// bookings unaffected). Confirm and payment use it; holds and search use
// BookableTrips. Columns are qualified with "trips.", under the same rules as
// BookableTrips.
func StillScheduled() repo.Scope {
	return func(q *gorm.DB) *gorm.DB {
		return q.Where("trips.status = ?", enums.TripStatusScheduled)
	}
}

// TripActivity is what a trip has attached, for reconcile and the trip list.
type TripActivity struct {
	// Live: a confirmed booking, a pending booking before its deadline or a
	// seat hold before its deadline (the StatusAt and SeatStateSQL rules).
	Live bool
	// History: any booking_items row or staff assignment; blocks a delete.
	History bool
	// Blocked: any seat of the trip is blocked. Like History it stops reconcile
	// deleting the trip (it is cancelled and detached instead), but it does not
	// block a manual delete.
	Blocked   bool
	SeatsSold int
	// Staff holds the names of the staff assigned to the trip.
	Staff []string
}

// AdminTripQuery filters the admin trip list: departures in [From, To).
type AdminTripQuery struct {
	From, To       time.Time
	OriginProvince *string
	RouteID        *uint
	Status         *enums.TripStatus
	// Limit and Offset page the list; Limit 0 means no paging.
	Limit, Offset int
}

// AdminTripRow is a trip detail row plus what the admin list shows.
type AdminTripRow struct {
	TripDetailRow
	RouteID          uint
	SeatsSold        int
	Capacity         int
	SchedulePublicID *string
	// ScheduleOverride mirrors Trip.ScheduleOverride for the list chips.
	ScheduleOverride bool
	// Overdue is set by the usecase (rule Overdue); the repository leaves it false.
	Overdue bool
}
