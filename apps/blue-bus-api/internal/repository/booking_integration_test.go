//go:build integration

package repository_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// bookingFor builds (does not insert) a booking of the given status on a new
// order of the matching status (see orderStatusFor), so each booking fixture
// is its own one-booking order.
func bookingFor(t *testing.T, db *repo.DB, userID uint, ref string, status enums.BookingStatus, expiresAt time.Time) *models.Booking {
	t.Helper()
	return bookingOn(newOrder(t, db, userID, orderStatusFor(status), expiresAt), ref, status)
}

func fixedRef(refs ...string) func() string {
	i := 0
	return func() string {
		r := refs[min(i, len(refs)-1)]
		i++
		return r
	}
}

func TestBookingRepo_ReferenceCollisionRetries(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	r := repository.NewBookingRepository(db)

	first := bookingFor(t, db, u.ID, "AAAAAA", enums.BookingStatusCancelled, time.Now().Add(time.Hour))
	if err := r.CreateWithReference(ctx, first, fixedRef("AAAAAA"), 3); err != nil {
		t.Fatalf("first: %v", err)
	}

	second := bookingFor(t, db, u.ID, "", enums.BookingStatusPendingPayment, time.Now().Add(time.Hour))
	if err := r.CreateWithReference(ctx, second, fixedRef("AAAAAA", "BBBBBB"), 3); err != nil {
		t.Fatalf("second: %v", err)
	}
	if second.Reference != "BBBBBB" || second.ID == 0 {
		t.Fatalf("second = ref %q id %d, want BBBBBB and an id", second.Reference, second.ID)
	}

	third := bookingFor(t, db, u.ID, "", enums.BookingStatusCancelled, time.Now().Add(time.Hour))
	err := db.InTx(ctx, func(ctx context.Context) error {
		if err := r.CreateWithReference(ctx, third, fixedRef("AAAAAA"), 3); !errors.Is(err, repository.ErrReferenceExhausted) {
			t.Fatalf("exhausted: err = %v", err)
		}
		// The failed conflicts must not have aborted the transaction.
		return db.Conn(ctx).Exec("SELECT 1").Error
	})
	if err != nil {
		t.Fatalf("transaction aborted: %v", err)
	}
}

func TestBookingRepo_FindOwnedOtherUser(t *testing.T) {
	db, ctx := setup(t)
	owner := newUser(t, db, "a@example.com")
	other := newUser(t, db, "b@example.com")
	r := repository.NewBookingRepository(db)
	b := bookingFor(t, db, owner.ID, "", enums.BookingStatusPendingPayment, time.Now().Add(time.Hour))
	if err := r.CreateWithReference(ctx, b, fixedRef("AAAAAA"), 3); err != nil {
		t.Fatalf("create: %v", err)
	}

	if got, err := r.FindOwnedByPublicID(ctx, b.PublicID, owner.ID); err != nil || got.ID != b.ID {
		t.Fatalf("owner: %v, %v", got, err)
	}
	if _, err := r.FindOwnedByPublicID(ctx, b.PublicID, other.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("other user: err = %v, want ErrNotFound", err)
	}
}

func TestTripRepo_IsStillScheduled(t *testing.T) {
	db, ctx := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	r := repository.NewTripRepository(db)
	dep := time.Now().Add(5 * time.Minute)

	open := cat.Trip(t, cat.RouteAB, dep)
	closed := cat.Trip(t, cat.RouteAB, dep, func(tr *models.Trip) { tr.BookingOpen = false })
	cancelled := cat.Trip(t, cat.RouteAB, dep, func(tr *models.Trip) { tr.Status = enums.TripStatusCancelled })

	for _, c := range []struct {
		name string
		trip *models.Trip
		want bool
	}{{"open, departs in 5m", open, true}, {"booking closed", closed, true}, {"cancelled", cancelled, false}} {
		got, err := r.IsStillScheduled(ctx, c.trip.ID)
		if err != nil || got != c.want {
			t.Errorf("%s: got %v, %v; want %v", c.name, got, err, c.want)
		}
	}
}

type legSpec struct {
	route     *models.Route
	departure time.Time
	arrival   time.Time
}

var legBusSeq int

// legTrip creates a trip on a fresh bus, so tests can place any number of
// overlapping trips (the catalogue only has four buses).
func legTrip(t *testing.T, db *repo.DB, route *models.Route, dep, arr time.Time) *models.Trip {
	t.Helper()
	legBusSeq++
	seats, err := seatlayout.Generate(enums.Layout22, 2)
	if err != nil {
		t.Fatalf("seats: %v", err)
	}
	bus := &models.Bus{
		PublicID: id.New(), PlateNumber: fmt.Sprintf("20-%04d", legBusSeq), BusType: enums.BusTypeStandard,
		LayoutTemplate: enums.Layout22, RowCount: 2, Status: enums.CatalogueStatusActive,
	}
	if err := repository.NewBusRepository(db).CreateWithSeats(t.Context(), bus, seats); err != nil {
		t.Fatalf("bus: %v", err)
	}
	trip := &models.Trip{
		PublicID: id.New(), RouteID: route.ID, BusID: bus.ID, DepartureAt: dep, ArrivalAt: arr,
		Price: decimal.RequireFromString("650.00"), Status: enums.TripStatusScheduled, BookingOpen: true,
	}
	if err := repository.NewTripRepository(db).Create(t.Context(), trip); err != nil {
		t.Fatalf("trip: %v", err)
	}
	return trip
}

// bookingWithLeg inserts a booking on a new order of the matching status (see
// bookingFor), with one passenger per seat and a booking_item per passenger on
// a new trip with the leg's times.
func bookingWithLeg(t *testing.T, db *repo.DB, cat *testsupport.Catalogue, userID uint, ref string,
	status enums.BookingStatus, expiresAt time.Time, createdAt time.Time, seats int, leg legSpec) *models.Booking {
	t.Helper()
	return bookingInOrder(t, db, cat, newOrder(t, db, userID, orderStatusFor(status), expiresAt), ref, status, createdAt, seats, leg)
}

// bookingInOrder inserts a booking of order o (a round trip is two of them),
// one passenger per seat and a booking_item per passenger on a new trip with
// the leg's times, on its own bus.
func bookingInOrder(t *testing.T, db *repo.DB, _ *testsupport.Catalogue, o *models.Order, ref string,
	status enums.BookingStatus, createdAt time.Time, seats int, leg legSpec) *models.Booking {
	t.Helper()
	ctx := t.Context()
	b := bookingOn(o, ref, status)
	if !createdAt.IsZero() {
		b.CreatedAt = createdAt
	}
	if err := repository.NewBookingRepository(db).CreateWithReference(ctx, b, fixedRef(ref), 1); err != nil {
		t.Fatalf("create booking: %v", err)
	}
	var ps []*models.BookingPassenger
	for i := range seats {
		ps = append(ps, &models.BookingPassenger{BookingID: b.ID, Position: i + 1, FullName: "P", IDType: enums.IDDocNationalID, IDNumber: "1234567890123"})
	}
	if err := repository.NewBookingRepository(db).AddPassengers(ctx, ps); err != nil {
		t.Fatalf("passengers: %v", err)
	}
	trip := legTrip(t, db, leg.route, leg.departure, leg.arrival)
	var tseats []models.TripSeat
	if err := db.Conn(ctx).Where("trip_id = ?", trip.ID).Order("id").Limit(seats).Find(&tseats).Error; err != nil {
		t.Fatalf("trip seats: %v", err)
	}
	var items []models.BookingItem
	for i, p := range ps {
		items = append(items, models.BookingItem{
			BookingID: b.ID, PassengerID: p.ID, TripID: trip.ID, TripSeatID: tseats[i].ID,
			SeatNo: tseats[i].SeatNo, Price: decimal.RequireFromString("650.00"),
		})
	}
	if err := repository.NewBookingRepository(db).AddItems(ctx, items); err != nil {
		t.Fatalf("items: %v", err)
	}
	return b
}

func listIDs(t *testing.T, repo repository.BookingRepository, userID uint, tab enums.BookingTab, now time.Time) []uint {
	t.Helper()
	rows, err := repo.ListByUser(t.Context(), userID, tab, now, 50, 0)
	if err != nil {
		t.Fatalf("ListByUser %s: %v", tab, err)
	}
	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	return ids
}

func eqIDs(a, b []uint) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestBookingRepo_ListByUser_Tabs(t *testing.T) {
	db, _ := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	repo := repository.NewBookingRepository(db)
	u := newUser(t, db, "tabs@example.com")
	now := fixedNow
	dep := now.Add(24 * time.Hour)
	leg := func(arr time.Time) legSpec { return legSpec{cat.RouteAB, arr.Add(-2 * time.Hour), arr} }
	far := now.Add(-48 * time.Hour)

	pending := bookingWithLeg(t, db, cat, u.ID, "AAAAA1", enums.BookingStatusPendingPayment, now.Add(5*time.Minute), time.Time{}, 1, leg(dep))
	expiredAtNow := bookingWithLeg(t, db, cat, u.ID, "AAAAA2", enums.BookingStatusExpired, now, time.Time{}, 1, leg(dep))
	confirmedLive := bookingWithLeg(t, db, cat, u.ID, "AAAAA3", enums.BookingStatusConfirmed, far, time.Time{}, 1, leg(now.Add(time.Minute)))
	confirmedAtNow := bookingWithLeg(t, db, cat, u.ID, "AAAAA4", enums.BookingStatusConfirmed, far, time.Time{}, 1, leg(now))
	expired := bookingWithLeg(t, db, cat, u.ID, "AAAAA5", enums.BookingStatusExpired, far, time.Time{}, 1, leg(dep))
	cancelled := bookingWithLeg(t, db, cat, u.ID, "AAAAA6", enums.BookingStatusCancelled, far, time.Time{}, 1, leg(dep))
	completed := bookingWithLeg(t, db, cat, u.ID, "AAAAA7", enums.BookingStatusCompleted, far, time.Time{}, 1, leg(now.Add(-time.Hour)))
	// A pending_payment booking whose deadline is exactly now is history (the
	// stored status is not rewritten yet). One pending per user, so another user.
	u2 := newUser(t, db, "tabs2@example.com")
	pendingDue := bookingWithLeg(t, db, cat, u2.ID, "AAAAA8", enums.BookingStatusPendingPayment, now, time.Time{}, 1, leg(dep))
	if got := listIDs(t, repo, u2.ID, enums.BookingTabHistory, now); !eqIDs(got, []uint{pendingDue.ID}) {
		t.Errorf("pending at deadline: history = %v, want [%d]", got, pendingDue.ID)
	}
	if got := listIDs(t, repo, u2.ID, enums.BookingTabUpcoming, now); len(got) != 0 {
		t.Errorf("pending at deadline: upcoming = %v, want none", got)
	}

	up := listIDs(t, repo, u.ID, enums.BookingTabUpcoming, now)
	hist := listIDs(t, repo, u.ID, enums.BookingTabHistory, now)

	wantUp := map[uint]bool{pending.ID: true, confirmedLive.ID: true}
	if len(up) != len(wantUp) {
		t.Fatalf("upcoming = %v, want %v", up, wantUp)
	}
	for _, id := range up {
		if !wantUp[id] {
			t.Errorf("upcoming has unexpected %d", id)
		}
	}
	wantHist := map[uint]bool{expiredAtNow.ID: true, confirmedAtNow.ID: true, expired.ID: true, cancelled.ID: true, completed.ID: true}
	if len(hist) != len(wantHist) {
		t.Fatalf("history = %v, want %v", hist, wantHist)
	}
	for _, id := range hist {
		if !wantHist[id] {
			t.Errorf("history has unexpected %d", id)
		}
	}
	if n := len(up) + len(hist); n != 7 {
		t.Errorf("partition covers %d bookings, want 7", n)
	}
	upN, _ := repo.CountByUser(t.Context(), u.ID, enums.BookingTabUpcoming, now)
	histN, _ := repo.CountByUser(t.Context(), u.ID, enums.BookingTabHistory, now)
	if upN != 2 || histN != 5 {
		t.Errorf("counts = %d/%d, want 2/5", upN, histN)
	}
}

// A round trip is two bookings under one order; mid-journey the travelled
// outbound booking is history while the return booking is still upcoming.
func TestBookingRepo_ListByUser_RoundTripMidJourney(t *testing.T) {
	db, _ := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	repo := repository.NewBookingRepository(db)
	u := newUser(t, db, "rt@example.com")
	now := fixedNow
	outDep, outArr := now.Add(-6*time.Hour), now.Add(-4*time.Hour)
	retDep, retArr := now.Add(time.Hour), now.Add(3*time.Hour)
	o := newOrder(t, db, u.ID, enums.OrderStatusPaid, now.Add(-48*time.Hour))
	out := bookingInOrder(t, db, cat, o, "RTRIP1", enums.BookingStatusConfirmed, time.Time{}, 1, legSpec{cat.RouteAB, outDep, outArr})
	ret := bookingInOrder(t, db, cat, o, "RTRIP2", enums.BookingStatusConfirmed, time.Time{}, 1, legSpec{cat.RouteBA, retDep, retArr})

	rows, err := repo.ListByUser(t.Context(), u.ID, enums.BookingTabUpcoming, now, 10, 0)
	if err != nil || len(rows) != 1 || rows[0].ID != ret.ID {
		t.Fatalf("upcoming = %v, err %v, want only the return booking", rows, err)
	}
	if !rows[0].FirstDepartureAt.Equal(retDep) || !rows[0].LastArrivalAt.Equal(retArr) || rows[0].PassengerCount != 1 {
		t.Errorf("return row = dep %v arr %v pax %d, want %v / %v / 1", rows[0].FirstDepartureAt, rows[0].LastArrivalAt, rows[0].PassengerCount, retDep, retArr)
	}
	if got := listIDs(t, repo, u.ID, enums.BookingTabHistory, now); !eqIDs(got, []uint{out.ID}) {
		t.Errorf("history = %v, want only the outbound booking %d", got, out.ID)
	}
}

func TestBookingRepo_ListByUser_Order(t *testing.T) {
	db, _ := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	repo := repository.NewBookingRepository(db)
	u := newUser(t, db, "order@example.com")
	now := fixedNow
	leg := func(dep time.Time) legSpec { return legSpec{cat.RouteAB, dep, dep.Add(2 * time.Hour)} }

	soon := bookingWithLeg(t, db, cat, u.ID, "ORD001", enums.BookingStatusConfirmed, now.Add(-time.Hour), time.Time{}, 1, leg(now.Add(2*time.Hour)))
	later := bookingWithLeg(t, db, cat, u.ID, "ORD002", enums.BookingStatusConfirmed, now.Add(-time.Hour), time.Time{}, 1, leg(now.Add(30*time.Hour)))
	pend := bookingWithLeg(t, db, cat, u.ID, "ORD003", enums.BookingStatusPendingPayment, now.Add(5*time.Minute), time.Time{}, 1, leg(now.Add(72*time.Hour)))
	if got, want := listIDs(t, repo, u.ID, enums.BookingTabUpcoming, now), []uint{pend.ID, soon.ID, later.ID}; !eqIDs(got, want) {
		t.Errorf("upcoming order = %v, want %v", got, want)
	}

	u2 := newUser(t, db, "order2@example.com")
	past := leg(now.Add(-72 * time.Hour))
	old := bookingWithLeg(t, db, cat, u2.ID, "ORD004", enums.BookingStatusCancelled, now, now.Add(-3*time.Hour), 1, past)
	tieA := bookingWithLeg(t, db, cat, u2.ID, "ORD005", enums.BookingStatusCancelled, now, now.Add(-time.Hour), 1, past)
	tieB := bookingWithLeg(t, db, cat, u2.ID, "ORD006", enums.BookingStatusCancelled, now, now.Add(-time.Hour), 1, past)
	if got, want := listIDs(t, repo, u2.ID, enums.BookingTabHistory, now), []uint{tieB.ID, tieA.ID, old.ID}; !eqIDs(got, want) {
		t.Errorf("history order = %v, want %v", got, want)
	}
}

func TestBookingRepo_ListByUser_PagingAndCount(t *testing.T) {
	db, _ := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	repo := repository.NewBookingRepository(db)
	u := newUser(t, db, "page@example.com")
	now := fixedNow
	past := legSpec{cat.RouteAB, now.Add(-72 * time.Hour), now.Add(-70 * time.Hour)}
	for i, ref := range []string{"PAG001", "PAG002", "PAG003"} {
		bookingWithLeg(t, db, cat, u.ID, ref, enums.BookingStatusCompleted, now, now.Add(-time.Duration(i)*time.Hour), 2, past)
	}
	rows, err := repo.ListByUser(t.Context(), u.ID, enums.BookingTabHistory, now, 2, 0)
	if err != nil || len(rows) != 2 {
		t.Fatalf("page 1 = %d rows, err %v", len(rows), err)
	}
	if rows[0].PassengerCount != 2 {
		t.Errorf("passenger count = %d, want 2", rows[0].PassengerCount)
	}
	rows, err = repo.ListByUser(t.Context(), u.ID, enums.BookingTabHistory, now, 2, 2)
	if err != nil || len(rows) != 1 {
		t.Fatalf("page 2 = %d rows, err %v", len(rows), err)
	}
	if n, err := repo.CountByUser(t.Context(), u.ID, enums.BookingTabHistory, now); err != nil || n != 3 {
		t.Errorf("count = %d, err %v, want 3", n, err)
	}
}

func TestBookingRepo_ListByUser_OtherUser(t *testing.T) {
	db, _ := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	repo := repository.NewBookingRepository(db)
	a := newUser(t, db, "a@example.com")
	b := newUser(t, db, "b@example.com")
	now := fixedNow
	past := legSpec{cat.RouteAB, now.Add(-72 * time.Hour), now.Add(-70 * time.Hour)}
	mine := bookingWithLeg(t, db, cat, a.ID, "OTH001", enums.BookingStatusCompleted, now, time.Time{}, 1, past)
	bookingWithLeg(t, db, cat, b.ID, "OTH002", enums.BookingStatusCompleted, now, time.Time{}, 1, past)
	if got := listIDs(t, repo, a.ID, enums.BookingTabHistory, now); !eqIDs(got, []uint{mine.ID}) {
		t.Errorf("A sees %v, want only %d", got, mine.ID)
	}
	if n, _ := repo.CountByUser(t.Context(), a.ID, enums.BookingTabHistory, now); n != 1 {
		t.Errorf("count A = %d, want 1", n)
	}
}

func TestBookingRepo_ListLegs(t *testing.T) {
	db, _ := setup(t)
	cat := testsupport.NewCatalogue(t, db)
	repo := repository.NewBookingRepository(db)
	u := newUser(t, db, "legs@example.com")
	now := fixedNow
	o := newOrder(t, db, u.ID, enums.OrderStatusPaid, now)
	out := bookingInOrder(t, db, cat, o, "LEG001", enums.BookingStatusConfirmed, time.Time{}, 2,
		legSpec{cat.RouteAB, now.Add(time.Hour), now.Add(3 * time.Hour)})
	ret := bookingInOrder(t, db, cat, o, "LEG002", enums.BookingStatusConfirmed, time.Time{}, 2,
		legSpec{cat.RouteBA, now.Add(24 * time.Hour), now.Add(26 * time.Hour)})
	other := bookingWithLeg(t, db, cat, u.ID, "LEG003", enums.BookingStatusConfirmed, now, time.Time{}, 1,
		legSpec{cat.RouteAB, now.Add(48 * time.Hour), now.Add(50 * time.Hour)})

	legs, err := repo.ListLegs(t.Context(), []uint{other.ID, ret.ID, out.ID})
	if err != nil {
		t.Fatalf("ListLegs: %v", err)
	}
	if len(legs) != 3 {
		t.Fatalf("legs = %d, want 3 (one per booking, whatever its passengers)", len(legs))
	}
	if legs[0].BookingID != out.ID || legs[1].BookingID != ret.ID || legs[2].BookingID != other.ID {
		t.Errorf("order = %+v", legs)
	}
	for _, l := range legs {
		if l.LegIndex != 0 {
			t.Errorf("leg index = %d, want 0 (one trip per booking)", l.LegIndex)
		}
	}
	l := legs[0]
	if l.OriginProvince != "Chonburi" || l.DestinationProvince != "Chonburi" || l.OriginNameTH != "A" || l.DestinationNameTH != "B" ||
		l.OriginAddress != "1 Main Road" || l.DestinationAddress != "1 Main Road" {
		t.Errorf("stations = %+v", l)
	}
	if legs[1].OriginNameTH != "B" || l.TripPublicID == "" || l.OriginPublicID == "" || !l.DepartureAt.Equal(now.Add(time.Hour)) {
		t.Errorf("leg fields = %+v / %+v", l, legs[1])
	}
}

// The harness cannot step versions, so this checks the end state the backfill
// leaves: a cancelled booking must carry a reason, and only a cancelled one may.
func TestMigration000015_CancellationReasonMatchesStatus(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	r := repository.NewBookingRepository(db)
	b := bookingFor(t, db, u.ID, "", enums.BookingStatusPendingPayment, time.Now().Add(time.Hour))
	if err := r.CreateWithReference(ctx, b, fixedRef("AAAAAA"), 3); err != nil {
		t.Fatalf("create: %v", err)
	}

	cases := []struct {
		name string
		sql  string
	}{
		{"cancelled without reason", "UPDATE bookings SET status = 'cancelled' WHERE id = ?"},
		{"reason without cancelled", "UPDATE bookings SET cancellation_reason = 'replaced' WHERE id = ?"},
		{"unknown reason", "UPDATE bookings SET status = 'cancelled', cancellation_reason = 'nope' WHERE id = ?"},
	}
	for _, c := range cases {
		err := db.Conn(ctx).Exec(c.sql, b.ID).Error
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
			t.Errorf("%s: err = %v, want a 23514 check violation", c.name, err)
		}
	}

	at := time.Now().UTC().Truncate(time.Microsecond)
	if err := r.MarkCancelled(ctx, b.ID, enums.CancellationReasonReplaced, &u.ID, at); err != nil {
		t.Fatalf("MarkCancelled: %v", err)
	}
	got, err := r.FindByID(ctx, b.ID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.Status != enums.BookingStatusCancelled || got.CancellationReason == nil ||
		*got.CancellationReason != enums.CancellationReasonReplaced ||
		got.CancelledAt == nil || !got.CancelledAt.Equal(at) || got.CancelledBy == nil || *got.CancelledBy != u.ID {
		t.Errorf("after MarkCancelled: %+v", got)
	}
}

// SetCancellationNote is only valid on an Admin-cancelled booking:
// bookings_cancellation_note_admin_only refuses it on any other reason.
func TestCancellationNote_AdminOnly(t *testing.T) {
	db, ctx := setup(t)
	u := newUser(t, db, "a@example.com")
	r := repository.NewBookingRepository(db)
	at := time.Now().UTC().Truncate(time.Microsecond)
	cancelled := func(ref string, reason enums.CancellationReason) *models.Booking {
		t.Helper()
		b := insertBooking(t, db, bookingFor(t, db, u.ID, ref, enums.BookingStatusConfirmed, at))
		if err := r.MarkCancelled(ctx, b.ID, reason, &u.ID, at); err != nil {
			t.Fatalf("MarkCancelled %s: %v", reason, err)
		}
		return b
	}

	requireNoteCheck := func(what string, err error) {
		t.Helper()
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23514" || pgErr.ConstraintName != "bookings_cancellation_note_admin_only" {
			t.Errorf("%s: err = %v, want a 23514 check violation of bookings_cancellation_note_admin_only", what, err)
		}
	}

	byCustomer := cancelled("AAAAA1", enums.CancellationReasonCustomer)
	requireNoteCheck("note on a customer cancel", r.SetCancellationNote(ctx, byCustomer.ID, "note"))

	byAdmin := cancelled("AAAAA2", enums.CancellationReasonAdmin)
	if err := r.SetCancellationNote(ctx, byAdmin.ID, "ลูกค้าโทรแจ้ง"); err != nil {
		t.Fatalf("note on an admin cancel: %v", err)
	}
	got, err := r.FindByID(ctx, byAdmin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.CancellationNote == nil || *got.CancellationNote != "ลูกค้าโทรแจ้ง" || got.CancelledBy == nil || *got.CancelledBy != u.ID {
		t.Errorf("admin cancel note %v by %v, want the note by %d", got.CancellationNote, got.CancelledBy, u.ID)
	}
	requireNoteCheck("501-character note", r.SetCancellationNote(ctx, byAdmin.ID, strings.Repeat("ก", 501)))
}

// TestMigration000022_Backfill runs 000022's down and then its up file inside
// a transaction that is rolled back, and checks the cancelled_by backfill and
// the new outbox kind. Postgres DDL is transactional, so the test database
// keeps its schema.
func TestMigration000022_Backfill(t *testing.T) {
	db, ctx := setup(t)
	customer, admin := newUser(t, db, "a@example.com"), newUser(t, db, "admin@example.com")
	exp := time.Now().Add(time.Hour)
	ins := func(ref string, status enums.BookingStatus, reason string) *models.Booking {
		t.Helper()
		b := insertBooking(t, db, bookingFor(t, db, customer.ID, ref, status, exp))
		if reason != "" {
			if err := db.Conn(ctx).Exec("UPDATE bookings SET cancellation_reason = ? WHERE id = ?", reason, b.ID).Error; err != nil {
				t.Fatal(err)
			}
		}
		return b
	}
	byCustomer := ins("AAAAA1", enums.BookingStatusCancelled, "customer")
	replaced := ins("AAAAA2", enums.BookingStatusCancelled, "replaced")
	approved := ins("AAAAA3", enums.BookingStatusCancelled, "request_approved")
	tripCancelled := ins("AAAAA4", enums.BookingStatusCancelled, "trip_cancelled")
	byAdmin := ins("AAAAA5", enums.BookingStatusCancelled, "admin")
	live := ins("AAAAA6", enums.BookingStatusPendingPayment, "")
	// An earlier withdrawn request, then the approved one.
	for _, q := range []struct {
		status    string
		decidedBy *uint
	}{{"withdrawn", nil}, {"approved", &admin.ID}} {
		if err := db.Conn(ctx).Exec(`INSERT INTO cancellation_requests
			(public_id, booking_id, user_id, reason, status, decided_by, decided_at)
			VALUES (?, ?, ?, 'change_of_plans', ?, ?, now())`,
			id.New(), approved.ID, customer.ID, q.status, q.decidedBy).Error; err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	up, down := read("000022_booking_admin.up.sql"), read("000022_booking_admin.down.sql")
	outbox := func(ctx context.Context) error {
		return db.Conn(ctx).Exec(`INSERT INTO email_outbox (public_id, kind, to_email, payload, next_at)
			VALUES (?, 'booking_cancelled_by_admin', 'a@example.com', '{}', now())`, id.New()).Error
	}

	rollback := errors.New("rollback")
	err := db.InTx(ctx, func(ctx context.Context) error {
		// A row of the new kind must not stop the down from restoring the CHECK.
		if err := outbox(ctx); err != nil {
			t.Fatalf("new outbox kind before down: %v", err)
		}
		if err := db.Conn(ctx).Exec(down).Error; err != nil {
			t.Fatalf("down: %v", err)
		}
		if err := db.Conn(ctx).Exec(up).Error; err != nil {
			t.Fatalf("up: %v", err)
		}
		want := map[uint]*uint{
			byCustomer.ID: &customer.ID, replaced.ID: &customer.ID, approved.ID: &admin.ID,
			tripCancelled.ID: nil, byAdmin.ID: nil, live.ID: nil,
		}
		for bookingID, w := range want {
			var got *uint
			if err := db.Conn(ctx).Raw("SELECT cancelled_by FROM bookings WHERE id = ?", bookingID).Scan(&got).Error; err != nil {
				t.Fatal(err)
			}
			if (got == nil) != (w == nil) || (got != nil && *got != *w) {
				t.Errorf("booking %d cancelled_by = %v, want %v", bookingID, got, w)
			}
		}
		if err := outbox(ctx); err != nil {
			t.Errorf("new outbox kind after up: %v", err)
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("InTx: %v", err)
	}
}
