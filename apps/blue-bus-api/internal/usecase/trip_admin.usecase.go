package usecase

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// AdminRouteView is a route as the Admin pickers list it. Status is the
// route's own status; Usable also needs both stations active.
type AdminRouteView struct {
	PublicID    string
	Origin      StationRef
	Destination StationRef
	Status      enums.CatalogueStatus
	Usable      bool
}

// SlotConflict is an active slot of a bus that overlaps a probed slot.
type SlotConflict struct {
	ScheduleID    string
	Route         RouteRef
	DepartureTime string
	ArrivalTime   string
	Weekdays      []int
}

// TripConflict is a non-cancelled trip of a bus that overlaps a probed time
// range.
type TripConflict struct {
	TripID      string
	Route       RouteRef
	DepartureAt time.Time
	ArrivalAt   time.Time
}

// SlotProbe asks which buses are free for a weekly slot. ExcludeScheduleID
// is the public ID of the slot being edited, which never conflicts with
// itself.
type SlotProbe struct {
	DepartureTime     string // "HH:MM"
	DurationMinutes   int
	Weekdays          []int // ISO
	ExcludeScheduleID string
}

// TripProbe asks which buses are free for [DepartureAt, ArrivalAt).
// ExcludeTripID is the public ID of the trip being edited, which never
// conflicts with itself.
type TripProbe struct {
	DepartureAt, ArrivalAt time.Time
	ExcludeTripID          string
}

// BusQuery filters the bus list. Q searches the plate (trimmed, at most 100
// code points, TOO_LONG on q); an unknown Type is INVALID_VALUE on type.
// Slot and Trip are mutually exclusive availability probes; with neither,
// the conflict slices stay nil.
type BusQuery struct {
	Q      string
	Status *enums.CatalogueStatus
	Type   *enums.BusType
	Slot   *SlotProbe
	Trip   *TripProbe
}

// AdminBusView is a bus as the Admin list and pickers show it. The usage
// counts are set by Buses only (active slots, upcoming trips).
type AdminBusView struct {
	PublicID            string
	Plate               string
	Type                enums.BusType
	Layout              enums.LayoutTemplate
	RowCount            int
	Capacity            int
	Status              enums.CatalogueStatus
	ActiveScheduleCount int
	UpcomingTripCount   int
	SlotConflicts       []SlotConflict
	TripConflicts       []TripConflict
}

// BusSlot is one slot (active or off) of a bus.
type BusSlot struct {
	ScheduleID      string
	Route           RouteRef
	DepartureTime   string
	DurationMinutes int
	Weekdays        []int
	Active          bool
}

// BusUsageView is a bus with its weekly slots. TripsPerWeek counts active
// slots only.
type BusUsageView struct {
	Bus          AdminBusView
	Slots        []BusSlot
	TripsPerWeek int
}

// TripDayQuery selects the trips departing on Date (YYYY-MM-DD, Bangkok).
// Every other field is optional; StaffID adds the assignment flags.
type TripDayQuery struct {
	Date           string
	OriginProvince string
	RouteID        string
	Status         string
	StaffID        string
	// Page (1-based) and PerPage page the list; Page 0 means the whole day.
	Page, PerPage int
}

// TripDayResult is the trips of a day (one page when paged) and the total
// matching the filters, ignoring paging.
type TripDayResult struct {
	Items []AdminTripListItem
	Total int64
}

// AdminTripListItem is a picker trip plus what the Admin trip list shows.
// ScheduleID is nil for a one-off trip.
type AdminTripListItem struct {
	PickerTripView
	RouteID     string
	Price       decimal.Decimal
	BookingOpen bool
	SeatsSold   int
	Capacity    int
	ScheduleID  *string
	// ScheduleOverride marks a hand-edited trip that timetable reconcile
	// skips; Overdue a trip still scheduled at or after its departure.
	ScheduleOverride bool
	Overdue          bool
}

// CreateTripInput is the raw body of a one-off trip (ATR-01). DepartureAt
// and ArrivalAt are RFC 3339.
type CreateTripInput struct {
	RouteID, BusID         string
	DepartureAt, ArrivalAt string
	Price                  string
}

// TripAdminUsecase serves the Admin's bus and trip lists and creates
// one-off trips (the route list is CatalogueAdminUsecase.ListRoutes).
// Callers check the Admin role; IDs are public IDs.
type TripAdminUsecase interface {
	// Buses lists buses ordered by plate (Thai collation), with conflicts
	// when q has a probe, and the status counts (Q and Type applied, Status
	// not). Setting both probes, or a malformed one, is VALIDATION_FAILED.
	Buses(ctx context.Context, q BusQuery) ([]AdminBusView, repository.StatusCounts, error)
	// BusUsage lists every bus, inactive included, with its slots.
	BusUsage(ctx context.Context) ([]BusUsageView, error)
	// TripsForDay lists the trips departing on q.Date, any status: all of
	// them, or one page when q.Page is set.
	TripsForDay(ctx context.Context, q TripDayQuery) (*TripDayResult, error)
	// CreateTrip creates a one-off trip with its seats.
	CreateTrip(ctx context.Context, in CreateTripInput) (*AdminTripListItem, error)
}

// TripAdminDeps are the trip admin usecase's collaborators.
type TripAdminDeps struct {
	Tx        TxRunner
	Trips     repository.TripRepository
	Buses     repository.BusRepository
	Routes    repository.RouteRepository
	Schedules repository.TripScheduleRepository
	Access    repository.StaffAccessRepository
	Clock     clock.Clock
}

func NewTripAdminUsecase(d TripAdminDeps) TripAdminUsecase {
	return &tripAdminUsecase{d: d}
}
