//go:build integration

package usecase

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// deactivateBusDuring holds bus FOR UPDATE in a side transaction (the lock a
// bus write takes), runs call, asserts call waits on a lock, then sets the bus
// inactive inside the side transaction and commits. It returns call's error,
// so a path that locks the bus FOR KEY SHARE before judging it sees it
// inactive.
func deactivateBusDuring(t *testing.T, db *repo.DB, bus *models.Bus, call func() error) error {
	t.Helper()
	buses := repository.NewBusRepository(db)
	locked := make(chan struct{})
	deactivate := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(deactivate) }) }
	t.Cleanup(release)
	sideDone := make(chan error, 1)
	go func() {
		sideDone <- db.InTx(context.Background(), func(ctx context.Context) error {
			b, err := buses.FindByPublicIDForUpdate(ctx, bus.PublicID)
			if err != nil {
				return err
			}
			close(locked)
			<-deactivate
			return buses.SetStatus(ctx, b.ID, enums.CatalogueStatusInactive)
		})
	}()
	select {
	case <-locked:
	case err := <-sideDone:
		t.Fatalf("side tx ended before locking: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("side tx never locked the bus")
	}

	done := make(chan error, 1)
	go func() { done <- call() }()
	waiting := false
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		var n int64
		if err := db.Raw(`SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock' AND pid <> pg_backend_pid()`).Scan(&n).Error; err != nil {
			t.Fatalf("poll pg_stat_activity: %v", err)
		}
		if n > 0 {
			waiting = true
			break
		}
		select {
		case err := <-done:
			t.Fatalf("call returned while the bus was held FOR UPDATE: %v", err)
		default:
		}
	}
	if !waiting {
		t.Fatal("call never waited on the bus lock")
	}
	select {
	case err := <-done:
		t.Fatalf("call returned while the bus was held FOR UPDATE: %v", err)
	default:
	}

	release()
	if err := <-sideDone; err != nil {
		t.Fatalf("side tx: %v", err)
	}
	select {
	case err := <-done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("call did not finish after the side tx committed")
		return nil
	}
}

func TestCreateTrip_BusDeactivatedWhileWaiting(t *testing.T) {
	e := newTAEnv(t)
	bus := e.cat.Buses[0]
	in := CreateTripInput{
		RouteID: e.cat.RouteAB.PublicID, BusID: bus.PublicID,
		DepartureAt: rfc(bangkok(8, 8, 0)), ArrivalAt: rfc(bangkok(8, 10, 0)), Price: "650",
	}
	err := deactivateBusDuring(t, e.db, bus, func() error {
		_, err := e.ta.CreateTrip(context.Background(), in)
		return err
	})
	wantAppErr(t, err, apperror.ErrBusInactive)
	var n int64
	if err := e.db.Gorm().Model(&models.Trip{}).Count(&n).Error; err != nil || n != 0 {
		t.Fatalf("trips = %d, %v; want none", n, err)
	}
}

func TestEditTrip_NewBusDeactivatedWhileWaiting(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour)) // bus 0
	newBus := e.cat.Buses[3]
	in := e.editOf(t, trip)
	in.BusID = newBus.PublicID
	err := deactivateBusDuring(t, e.db, newBus, func() error {
		_, err := e.tripOps().EditTrip(context.Background(), trip.PublicID, in)
		return err
	})
	wantAppErr(t, err, apperror.ErrBusInactive)
	if got := e.tripRow(t, trip.ID); got.BusID != e.cat.Buses[0].ID {
		t.Fatalf("trip moved to bus %d, want it on bus %d", got.BusID, e.cat.Buses[0].ID)
	}
}

func TestEditTrip_TimeOnlyOnInactiveBusStillAllowed(t *testing.T) {
	e := newHoldEnv(t)
	trip := e.cat.Trip(t, e.cat.RouteAB, holdNow.Add(48*time.Hour)) // bus 0
	mustExecUC(t, e.db, "UPDATE buses SET status = 'inactive' WHERE id = ?", e.cat.Buses[0].ID)
	in := e.editOf(t, trip)
	dep := trip.DepartureAt.Add(time.Hour)
	in.DepartureAt, in.ArrivalAt = rfc(dep), rfc(trip.ArrivalAt.Add(time.Hour))
	if _, err := e.tripOps().EditTrip(t.Context(), trip.PublicID, in); err != nil {
		t.Fatalf("time-only edit on an inactive bus: %v", err)
	}
	if got := e.tripRow(t, trip.ID); !got.DepartureAt.Equal(dep) || got.BusID != e.cat.Buses[0].ID {
		t.Fatalf("trip = %+v", got)
	}
}

func TestGenerateSchedule_BusDeactivatedWhileWaiting(t *testing.T) {
	e := newTTEnv(t)
	bus := e.cat.Buses[0]
	s := e.cat.Schedule(t, e.cat.RouteAB, bus, "08:00", 120, everyDay, "850.00", true)
	var res GenerateResult
	err := deactivateBusDuring(t, e.db, bus, func() error {
		var err error
		res, err = e.uc.GenerateSchedule(context.Background(), s.ID, ttNow, 14)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Created != 0 || res.Skipped[enums.ScheduleGapBusInactive] != 14 || res.Failed != 0 {
		t.Fatalf("result = %+v; want 14 bus_inactive gaps and nothing created", res)
	}
	if n := len(e.slotTrips(t, s.ID)); n != 0 {
		t.Fatalf("trips = %d, want none", n)
	}
}
