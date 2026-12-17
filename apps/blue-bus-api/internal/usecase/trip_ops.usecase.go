package usecase

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// Trip sources shown in TripOpsView.Source.
const (
	TripSourceSchedule = "schedule"
	TripSourceManual   = "manual"
	TripSourceOverride = "override"
)

// TripOpsView is one trip as the Admin trip page shows it: the list item plus
// what the rules in trip_ops_rules.go allow at the moment of the read.
type TripOpsView struct {
	AdminTripListItem
	Status           enums.TripStatus
	BookingOpen      bool
	ScheduleOverride bool
	// Source is "schedule" (generated, untouched), "override" (hand-edited) or
	// "manual" (one-off or detached from its slot).
	Source       string
	Seats        repository.SeatCounts
	Overdue      bool
	AllowedSteps []enums.TripStatus
	Locks        EditLocks
	Cancellable  bool
	// DeleteBlock is why the trip cannot be deleted (generated, has_bookings,
	// held), nil when it can.
	DeleteBlock *string
	// Coverage lists the Checkers who cover the trip; Supervisors cover every
	// trip and are left out.
	Coverage []repository.CoverageRow
	// UnfinishedCancel counts live bookings still on a cancelled trip.
	UnfinishedCancel int
}

// TripOpsUsecase serves the Admin trip page: reading a trip and the
// operations on it. Callers check the role: Admin for every method except
// SetStatus (Admin and Staff) and the staff trip list (Staff); IDs are public IDs.
type TripOpsUsecase interface {
	// Detail reads the trip with its rules at one moment (InReadSnapshot).
	// An unknown trip is TRIP_NOT_FOUND.
	Detail(ctx context.Context, tripID string) (*TripOpsView, error)
	// SetStatus moves the trip one step (departed, completed, or back to
	// scheduled) when AllowedSteps says so at a time read after the trip lock;
	// otherwise TRIP_STATUS_INVALID with the allowed steps. A Staff actor must
	// cover the trip (CanAccessTrip), else TRIP_NOT_FOUND. It takes no seat
	// lock. Returns the trip as Detail shows it.
	SetStatus(ctx context.Context, actor models.User, tripID string, to enums.TripStatus) (*TripOpsView, error)
	// SetBookingOpen opens or closes online booking on a scheduled trip (else
	// TRIP_NOT_EDITABLE) and marks it hand-edited. It locks the trip's seats,
	// then the trip row, so a hold that already holds the seat lock finishes
	// first; closing stops new holds only, existing holds and pending bookings
	// still confirm and pay (ATR-05). Admin only.
	SetBookingOpen(ctx context.Context, tripID string, open bool) (*TripOpsView, error)
	// EditTrip changes a scheduled trip's route, bus, times and price
	// (ATR-03; otherwise TRIP_NOT_EDITABLE) and marks it hand-edited. It
	// locks the trip's seats, then the trip row, and judges live business at
	// a time read after the locks: live business locks route, bus, price and
	// the service day, and the departure must clear every live deadline by
	// HoldDeadlineMargin and keep the bookings of a still-pending order in
	// trip order (after payment they are independent). Refusals are field
	// errors (VALIDATION_FAILED). ROUTE_INACTIVE applies whenever the new
	// departure is after now and the route is not usable; BUS_INACTIVE only to
	// a bus that changes. A bus change rebuilds the seats. When a
	// time changes, every live booking on the trip gets a time-change email
	// queued in the same transaction. Returns the trip as Detail shows it.
	EditTrip(ctx context.Context, tripID string, in EditTripInput) (*TripOpsView, error)
	// CancelPreview counts what CancelTrip would touch at this moment (one
	// read snapshot): live paid and pending bookings, live holds, pending
	// cancellation requests, one email per booking the cancel would cancel
	// (each paid or pending booking on the trip, plus the other bookings of
	// the pending orders, cancelled whole), and whether the trip is overdue.
	// The counts inform the confirmation only; CancelTrip re-judges
	// everything under its locks. An unknown trip is TRIP_NOT_FOUND.
	CancelPreview(ctx context.Context, tripID string) (*CancelPreview, error)
	// CancelTrip cancels a scheduled trip, also past its departure (ATR-06),
	// for the Admin adminID; departed and completed trips are
	// TRIP_NOT_CANCELLABLE. It marks the trip cancelled and hand-edited (the
	// slot-day key stays) in one short transaction, then cancels each live
	// booking on the trip in its own transaction in the seat lock order: a
	// paid one alone (refunded its own total, its pending request approved;
	// the other booking of its order stays), a pending one with its whole
	// order. Each cancelled booking gets an email queued in that transaction.
	// It then releases each live hold in its own transaction. A failing
	// booking or hold is logged and skipped; on an already cancelled trip it
	// only runs those passes, so calling it again finishes what is left and
	// never emails a booking twice. Returns the trip as Detail shows it, whose
	// UnfinishedCancel counts the bookings still live.
	CancelTrip(ctx context.Context, adminID uint, tripID string) (*TripOpsView, error)
	// DeleteTrip deletes a one-off trip that was never booked: no slot key
	// (generated), no booking of any status and no live hold, else
	// TRIP_NOT_DELETABLE with the reason (generated, has_bookings, held),
	// judged under the locks. It locks the trip's seats, then the trip row,
	// removes the staff assignments, then the trip (its seats cascade). An
	// unknown trip is TRIP_NOT_FOUND. Admin only.
	DeleteTrip(ctx context.Context, tripID string) error
	// StaffTrips lists the trips the Staff actor covers (StaffTripScope: a
	// Supervisor every trip, a Checker trips departing from a home station or
	// assigned) for the Asia/Bangkok date (YYYY-MM-DD, empty is today; a bad
	// value is VALIDATION_FAILED on date). Trips still departed from an earlier
	// day come first with CarriedOver set, then the day's trips by departure.
	// One read snapshot; the scope is never taken from the client.
	StaffTrips(ctx context.Context, actor models.User, date string) ([]StaffTripView, error)
	// StaffUpcomingTrips lists the trips the Staff actor covers (same scope as
	// StaffTrips) departing from tomorrow 00:00 Asia/Bangkok for
	// StaffUpcomingDays days, any status, ordered by departure. CarriedOver is
	// never set. One read snapshot.
	StaffUpcomingTrips(ctx context.Context, actor models.User) ([]StaffTripView, error)
	// SeatMap reads the trip's seats for the Admin seat page at one moment
	// (InReadSnapshot): each seat's state (SeatStateSQL), whether a held seat
	// awaits payment, and the owning booking's reference. Any trip status is
	// readable. An unknown trip is TRIP_NOT_FOUND.
	SeatMap(ctx context.Context, tripID string) (*AdminSeatMapView, error)
	// BlockSeats takes the named seats out of sale (ATR-07), all or nothing.
	// seatNos is 1 to 60 unique seat numbers (else VALIDATION_FAILED on
	// seatNos); a number the trip lacks is UNKNOWN_SEAT. It locks the named
	// seats (LockForHold, no users row), then the trip row; the trip must be
	// scheduled (else TRIP_NOT_EDITABLE). Each seat is judged by StateAt at a
	// time read after the locks: a held or booked seat refuses the whole
	// request with SEATS_UNAVAILABLE naming those seats (sorted), an already
	// blocked seat is a no-op, and a seat whose hold has lapsed blocks. It does
	// not mark the trip hand-edited; the trip_seats trigger sends the seat
	// events. Returns the map as SeatMap reads it after the commit.
	BlockSeats(ctx context.Context, tripID string, seatNos []string) (*AdminSeatMapView, error)
	// UnblockSeats returns the named blocked seats to sale; any other seat is
	// a no-op. Input, locks and trip rules are those of BlockSeats. Returns the
	// map as SeatMap reads it after the commit.
	UnblockSeats(ctx context.Context, tripID string, seatNos []string) (*AdminSeatMapView, error)
}

// AdminSeatMapView is a trip's seat map for the Admin seat page.
// AisleAfterCol is the 0-based column after which the aisle runs.
type AdminSeatMapView struct {
	Rows, AisleAfterCol int
	Seats               []repository.AdminSeatRow
	ServerTime          time.Time
}

// StaffUpcomingDays is how many days after today StaffUpcomingTrips lists.
const StaffUpcomingDays = 7

// StaffTripView is one row of the Staff trip list: the list item (Overdue
// included) plus the status, the steps open now, whether the trip is an
// earlier day's trip still departed, the check-in counts (Passengers is the
// manifest size) and when check-in opens (CheckInOpensAt).
type StaffTripView struct {
	AdminTripListItem
	Status         enums.TripStatus
	AllowedSteps   []enums.TripStatus
	CarriedOver    bool
	CheckedIn      int
	Passengers     int
	CheckInOpensAt time.Time
}

// CancelPreview is what cancelling a trip would touch, from
// TripOpsUsecase.CancelPreview. Emails is one per booking the cancel would
// cancel: each live booking on the trip and the other bookings of the
// pending orders among them. Overdue is the trip still scheduled at or after
// its departure.
type CancelPreview struct {
	Paid, Pending, LiveHolds, PendingRequests, Emails int
	Overdue                                           bool
}

// EditTripInput is the raw body of a trip edit, like CreateTripInput: every
// field is required and the times are RFC 3339.
type EditTripInput struct{ RouteID, BusID, DepartureAt, ArrivalAt, Price string }

// TripOpsDeps are the trip operations usecase's collaborators. Users,
// Payments, Tickets and CancellationRequests serve the trip cancel's booking
// passes. Log may be nil.
type TripOpsDeps struct {
	Tx                   TxRunner
	Trips                repository.TripRepository
	Routes               repository.RouteRepository
	Buses                repository.BusRepository
	Holds                repository.HoldRepository
	Seats                repository.TripSeatRepository
	Orders               repository.OrderRepository
	Bookings             repository.BookingRepository
	Access               repository.StaffAccessRepository
	Users                repository.UserRepository
	Payments             repository.PaymentRepository
	Tickets              repository.TicketRepository
	CancellationRequests repository.CancellationRequestRepository
	CheckIns             repository.CheckInRepository
	PaymentRefunds       repository.PaymentRefundRepository
	Emails               EmailEnqueuer
	Clock                clock.Clock
	Log                  *zap.Logger
}

func NewTripOpsUsecase(d TripOpsDeps) TripOpsUsecase {
	if d.Log == nil {
		d.Log = zap.NewNop()
	}
	// The booking usecase's cancel steps, over the same repositories.
	b := newBookingUsecase(BookingDeps{
		Tx: d.Tx, Users: d.Users, Trips: d.Trips, Seats: d.Seats, Holds: d.Holds, Orders: d.Orders, Bookings: d.Bookings,
		Payments: d.Payments, Tickets: d.Tickets, CancellationRequests: d.CancellationRequests,
		PaymentRefunds: d.PaymentRefunds, Clock: d.Clock,
	})
	return &tripOpsUsecase{d: d, b: b}
}
