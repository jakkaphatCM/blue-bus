package usecase

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	"go.uber.org/zap"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/timetable"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

const dateLayout = "2006-01-02"

type tripScheduleUsecase struct {
	d TripScheduleDeps
}

// slotOf derives the timetable slot of a stored row.
func slotOf(s models.TripSchedule) (timetable.Slot, error) {
	m, err := timetable.ParseClock(s.DepartureTime)
	if err != nil {
		return timetable.Slot{}, err
	}
	return timetable.Slot{DepartureMinute: m, DurationMinutes: s.DurationMinutes, Weekdays: timetable.Weekdays(s.Weekdays)}, nil
}

// endClock is the slot's arrival minute of day and whether it falls on a
// later day than the departure.
func endClock(s timetable.Slot) (minute int, nextDay bool) {
	end := s.DepartureMinute + s.DurationMinutes
	return end % 1440, end >= 1440
}

// tripDay is the trip's service date as YYYY-MM-DD. It reads back as UTC
// midnight, so it is formatted without a zone conversion.
func tripDay(t models.Trip) string {
	if t.ServiceDate == nil {
		return ""
	}
	return t.ServiceDate.Format(dateLayout)
}

// mismatch lists how a trip of slot s differs from the slot's occurrence on
// the trip's service date; empty means the trip matches.
func mismatch(t models.Trip, s models.TripSchedule, spec timetable.Slot) []enums.OutdatedReason {
	var out []enums.OutdatedReason
	if t.BusID != s.BusID {
		out = append(out, enums.OutdatedBus)
	}
	date, err := time.ParseInLocation(dateLayout, tripDay(t), clock.Bangkok)
	occ, ok := timetable.OccurrenceOn(spec, date)
	ok = ok && err == nil
	if ok && (!t.DepartureAt.Equal(occ.DepartureAt) || !t.ArrivalAt.Equal(occ.ArrivalAt)) {
		out = append(out, enums.OutdatedTime)
	}
	if !t.Price.Equal(s.Price) {
		out = append(out, enums.OutdatedPrice)
	}
	if !ok {
		out = append(out, enums.OutdatedWeekday)
	}
	if !s.Active {
		out = append(out, enums.OutdatedInactive)
	}
	return out
}

func newSyncReport() *SyncReport {
	return &SyncReport{Kept: []KeptTrip{}, Skipped: []Gap{}, Unassigned: []UnassignedStaff{}}
}

func (u *tripScheduleUsecase) List(ctx context.Context, routeID string) ([]ScheduleView, error) {
	var out []ScheduleView
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		var rid *uint
		if routeID != "" {
			rr, err := u.d.Routes.FindByPublicID(ctx, routeID)
			switch {
			case errors.Is(err, repository.ErrNotFound):
				return apperror.ErrRouteNotFound
			case err != nil:
				return err
			}
			rid = &rr.Route.ID
		}
		var err error
		out, err = u.views(ctx, rid, u.d.Clock())
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

func (u *tripScheduleUsecase) Create(ctx context.Context, adminID uint, in ScheduleInput) (*ScheduleView, *SyncReport, error) {
	spec, err := validateScheduleInput(in, "")
	if err != nil {
		return nil, nil, err
	}
	var slot models.TripSchedule
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		// Lock order: route FOR SHARE, then buses. The share lock holds the
		// route's status until commit, so a deactivation cannot pass between
		// checkSave and the insert.
		rr, err := u.d.Routes.FindByPublicIDForShare(ctx, in.RouteID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrRouteNotFound
		case err != nil:
			return err
		}
		bus, err := u.lockBuses(ctx, in.BusID, 0)
		if err != nil {
			return err
		}
		if err := u.checkSave(ctx, 0, spec, rr, bus); err != nil {
			return err
		}
		slot = models.TripSchedule{PublicID: id.New(), RouteID: rr.Route.ID}
		applySpec(&slot, spec, bus.ID)
		if adminID != 0 {
			slot.CreatedBy = &adminID
		}
		return u.d.Schedules.Create(ctx, &slot)
	})
	if err != nil {
		return nil, nil, keepAppError(err)
	}
	return u.afterSave(ctx, slot, newSyncReport())
}

func (u *tripScheduleUsecase) Update(ctx context.Context, scheduleID string, in ScheduleInput) (*ScheduleView, *SyncReport, error) {
	found, err := u.d.Schedules.FindByPublicID(ctx, scheduleID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, nil, apperror.ErrScheduleNotFound
	case err != nil:
		return nil, nil, apperror.Internal(err)
	}
	// A slot's route never changes, so its public ID can be read before the
	// lock; the status that checkSave judges is read again under the lock.
	rr, err := u.d.Routes.FindByID(ctx, found.RouteID)
	if err != nil {
		return nil, nil, apperror.Internal(err)
	}
	spec, err := validateScheduleInput(in, rr.Route.PublicID)
	if err != nil {
		return nil, nil, err
	}

	var slot models.TripSchedule
	rep := newSyncReport()
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		cur, err := u.lockSlot(ctx, found.ID)
		if err != nil {
			return err
		}
		// Lock order: slot, route FOR SHARE, then buses.
		if rr, err = u.d.Routes.FindByIDForShare(ctx, cur.RouteID); err != nil {
			return err
		}
		bus, err := u.lockBuses(ctx, in.BusID, cur.BusID)
		if err != nil {
			return err
		}
		if err := u.checkSave(ctx, cur.ID, spec, rr, bus); err != nil {
			return err
		}
		applySpec(cur, spec, bus.ID)
		if err := u.d.Schedules.Save(ctx, cur); err != nil {
			return err
		}
		slot = *cur
		return u.reconcile(ctx, *cur, u.d.Clock(), rep)
	})
	if err != nil {
		return nil, nil, keepAppError(err)
	}
	return u.afterSave(ctx, slot, rep)
}

func (u *tripScheduleUsecase) Delete(ctx context.Context, scheduleID string) (*SyncReport, error) {
	found, err := u.d.Schedules.FindByPublicID(ctx, scheduleID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, apperror.ErrScheduleNotFound
	case err != nil:
		return nil, apperror.Internal(err)
	}
	rep := newSyncReport()
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		cur, err := u.lockSlot(ctx, found.ID)
		if err != nil {
			return err
		}
		if err := u.d.Buses.LockNoKeyUpdate(ctx, []uint{cur.BusID}); err != nil {
			return err
		}
		// Reconcile as a disable: every unbooked future trip goes.
		cur.Active = false
		if err := u.reconcile(ctx, *cur, u.d.Clock(), rep); err != nil {
			return err
		}
		if err := u.d.Trips.DetachSchedule(ctx, cur.ID); err != nil {
			return err
		}
		return u.d.Schedules.Delete(ctx, cur.ID)
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return rep, nil
}

// lockSlot locks the slot row FOR UPDATE; a slot deleted meanwhile is
// ErrScheduleNotFound.
func (u *tripScheduleUsecase) lockSlot(ctx context.Context, id uint) (*models.TripSchedule, error) {
	s, err := u.d.Schedules.FindByIDForUpdate(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.ErrScheduleNotFound
	}
	return s, err
}

// lockBuses locks the slot's new bus and its previous one (oldBusID, 0 on
// create) FOR NO KEY UPDATE in id order, then re-reads the new bus under the
// lock.
func (u *tripScheduleUsecase) lockBuses(ctx context.Context, busPublicID string, oldBusID uint) (*models.Bus, error) {
	bus, err := u.d.Buses.FindByPublicID(ctx, busPublicID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, apperror.ErrBusNotFound
	case err != nil:
		return nil, err
	}
	ids := []uint{bus.ID}
	if oldBusID != 0 && oldBusID != bus.ID {
		ids = append(ids, oldBusID)
	}
	if err := u.d.Buses.LockNoKeyUpdate(ctx, ids); err != nil {
		return nil, err
	}
	return u.d.Buses.FindByID(ctx, bus.ID)
}

// checkSave refuses an active slot on an unusable route or inactive bus, or
// one that overlaps another active slot of the bus. An inactive slot always
// passes. selfID is the slot being edited (0 on create).
func (u *tripScheduleUsecase) checkSave(ctx context.Context, selfID uint, spec scheduleSpec, rr *repository.RouteRow, bus *models.Bus) error {
	if !spec.active {
		return nil
	}
	if !rr.Usable() {
		return apperror.ErrRouteInactive
	}
	if bus.Status != enums.CatalogueStatusActive {
		return apperror.ErrBusInactive
	}
	others, err := u.d.Schedules.ListActiveByBus(ctx, bus.ID)
	if err != nil {
		return err
	}
	for _, o := range others {
		if o.ID == selfID {
			continue
		}
		other, err := slotOf(o)
		if err != nil {
			return err
		}
		if !timetable.Conflicts(spec.slot, other) {
			continue
		}
		route, err := u.d.Routes.FindByID(ctx, o.RouteID)
		if err != nil {
			return err
		}
		end, _ := endClock(other)
		e := *apperror.ErrScheduleBusConflict
		e.Fields = []apperror.FieldError{apperror.ScheduleBusConflict(map[string]any{
			"scheduleId":    o.PublicID,
			"origin":        stationParam(route.Origin),
			"destination":   stationParam(route.Destination),
			"departureTime": timetable.FormatClock(other.DepartureMinute),
			"arrivalTime":   timetable.FormatClock(end),
			"weekdays":      other.Weekdays.ISO(),
		})}
		return &e
	}
	return nil
}

func stationParam(s models.Station) map[string]any {
	return map[string]any{"id": s.PublicID, "nameTh": s.NameTH, "nameEn": s.NameEN, "province": s.Province}
}

// applySpec writes the validated fields onto the slot row.
func applySpec(s *models.TripSchedule, spec scheduleSpec, busID uint) {
	s.BusID = busID
	s.DepartureTime = timetable.FormatClock(spec.slot.DepartureMinute) + ":00"
	s.DurationMinutes = spec.slot.DurationMinutes
	s.Weekdays = int16(spec.slot.Weekdays)
	s.Price = spec.price
	s.Active = spec.active
}

// afterSave runs once the slot write has committed: it generates the slot's
// trips, then reads its view. Generation must not join the write's
// transaction (InTx has no savepoints). The write has persisted by now, so
// nothing here may turn the answer into an error: failures are logged and
// the view falls back to what the saved row alone can tell. It detaches from
// the request's cancellation: a client that aborts after the commit must not
// leave the slot's window half generated until the hourly worker.
func (u *tripScheduleUsecase) afterSave(ctx context.Context, slot models.TripSchedule, rep *SyncReport) (*ScheduleView, *SyncReport, error) {
	ctx = context.WithoutCancel(ctx)
	now := u.d.Clock()
	res, err := u.GenerateSchedule(ctx, slot.ID, now, repository.ScheduleHorizonDays)
	if err != nil {
		u.d.Log.Error("generate trips after slot save", zap.String("scheduleId", slot.PublicID), zap.Error(err))
	}
	rep.Created = res.Created
	var v *ScheduleView
	err = u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		views, err := u.views(ctx, &slot.RouteID, now)
		if err != nil {
			return err
		}
		for i := range views {
			if views[i].PublicID == slot.PublicID {
				v = &views[i]
				return nil
			}
		}
		return errors.New("saved slot missing from its route's list")
	})
	if err != nil {
		u.d.Log.Error("read slot view after save", zap.String("scheduleId", slot.PublicID), zap.Error(err))
		return u.savedView(ctx, slot), rep, nil
	}
	rep.Skipped = v.Gaps
	return v, rep, nil
}

// savedView builds a slot's view from its saved row, adding the route and
// bus when they can still be read. It has no gaps or outdated trips.
func (u *tripScheduleUsecase) savedView(ctx context.Context, s models.TripSchedule) *ScheduleView {
	v := &ScheduleView{
		PublicID: s.PublicID, DurationMinutes: s.DurationMinutes, Price: s.Price, Active: s.Active,
		Weekdays: timetable.Weekdays(s.Weekdays).ISO(), TripsPerWeek: timetable.Weekdays(s.Weekdays).Count(),
		Gaps: []Gap{}, OutdatedTrips: []OutdatedTrip{},
	}
	if spec, err := slotOf(s); err == nil {
		end, nextDay := endClock(spec)
		v.DepartureTime, v.ArrivalTime, v.ArrivesNextDay = timetable.FormatClock(spec.DepartureMinute), timetable.FormatClock(end), nextDay
	}
	if rr, err := u.d.Routes.FindByID(ctx, s.RouteID); err == nil {
		v.Route = RouteRef{PublicID: rr.Route.PublicID, Origin: stationRef(rr.Origin), Destination: stationRef(rr.Destination), Active: rr.Usable()}
	}
	if b, err := u.d.Buses.FindByID(ctx, s.BusID); err == nil {
		v.Bus = BusRef{PublicID: b.PublicID, Plate: b.PlateNumber, Type: b.BusType, Capacity: b.Capacity, Status: b.Status}
	}
	return v
}

// reconcile brings the slot's future scheduled trips in line with s (its new
// state), under the seat and trip locks. Per trip, the first rule that
// applies wins: live business keeps it, a price-only difference updates it
// in place, history or a blocked seat cancels and detaches it, anything else deletes it.
// Matching trips are not touched, and while s is active a trip with
// schedule_override set is skipped too (a disabled or deleted slot still
// applies the rules to it).
//
// The first read only picks which trips to lock. Trip operations (edit,
// booking close, cancel, status) do not take the slot lock, so after the
// locks the trips are read again and judged as they are now: one cancelled,
// departed, hand-edited or detached meanwhile is left alone.
func (u *tripScheduleUsecase) reconcile(ctx context.Context, s models.TripSchedule, now time.Time, rep *SyncReport) error {
	spec, err := slotOf(s)
	if err != nil {
		return err
	}
	type candidate struct {
		trip    models.Trip
		reasons []enums.OutdatedReason
	}
	// pick reads the slot's future scheduled trips and returns the outdated
	// ones; locked, when not nil, limits them to those already locked.
	pick := func(locked map[uint]bool) ([]candidate, error) {
		trips, err := u.d.Trips.ScheduleTripsAfter(ctx, s.ID, now)
		if err != nil {
			return nil, err
		}
		var out []candidate
		for _, t := range trips {
			if locked != nil && !locked[t.ID] {
				continue
			}
			// A hand edit survives a save; turning the slot off or deleting
			// it (not Active) still applies the normal rules.
			if s.Active && t.ScheduleOverride {
				continue
			}
			if r := mismatch(t, s, spec); len(r) > 0 {
				out = append(out, candidate{t, r})
			}
		}
		return out, nil
	}
	cands, err := pick(nil)
	if err != nil || len(cands) == 0 {
		return err
	}
	ids := make([]uint, len(cands))
	locked := make(map[uint]bool, len(cands))
	for i, c := range cands {
		ids[i], locked[c.trip.ID] = c.trip.ID, true
	}
	// Seats first, then trips: CreateOrder holds seat locks and then takes
	// FOR KEY SHARE on the trip, so the reverse order could deadlock.
	if err := u.d.Seats.LockByTrips(ctx, ids); err != nil {
		return err
	}
	if err := u.d.Trips.LockByIDs(ctx, ids); err != nil {
		return err
	}
	// Re-read under the locks (READ COMMITTED: this statement sees every
	// write committed before the locks were granted).
	if cands, err = pick(locked); err != nil || len(cands) == 0 {
		return err
	}
	ids = ids[:0]
	for _, c := range cands {
		ids = append(ids, c.trip.ID)
	}
	acts, err := u.d.Trips.Activity(ctx, ids, now)
	if err != nil {
		return err
	}
	for _, c := range cands {
		a, date := acts[c.trip.ID], tripDay(c.trip)
		switch {
		case a.Live:
			rep.Kept = append(rep.Kept, KeptTrip{
				TripID: c.trip.PublicID, Date: date, DepartureAt: c.trip.DepartureAt, SeatsSold: a.SeatsSold, Reasons: c.reasons,
			})
		case slices.Equal(c.reasons, []enums.OutdatedReason{enums.OutdatedPrice}):
			if err := u.d.Trips.UpdatePrice(ctx, c.trip.ID, s.Price); err != nil {
				return err
			}
			rep.Repriced++
		case a.History || a.Blocked:
			if err := u.d.Trips.CancelAndDetach(ctx, c.trip.ID); err != nil {
				return err
			}
			rep.Removed++
			for _, name := range a.Staff {
				rep.Unassigned = append(rep.Unassigned, UnassignedStaff{Date: date, TripID: c.trip.PublicID, StaffName: name})
			}
		default:
			if err := u.d.Trips.Delete(ctx, c.trip.ID); err != nil {
				return err
			}
			rep.Removed++
		}
	}
	return nil
}

func newGenerateResult() GenerateResult {
	return GenerateResult{Skipped: map[enums.ScheduleGapReason]int{}}
}

// window is today..today+horizonDays as Bangkok midnights.
func window(now time.Time, horizonDays int) (first, last time.Time) {
	first = clock.StartOfDay(now)
	return first, first.AddDate(0, 0, horizonDays)
}

func (u *tripScheduleUsecase) Generate(ctx context.Context, now time.Time, horizonDays int) (GenerateResult, error) {
	res := newGenerateResult()
	slots, err := u.d.Schedules.ListActive(ctx)
	if err != nil || len(slots) == 0 {
		return res, err
	}
	ids := make([]uint, len(slots))
	for i, s := range slots {
		ids[i] = s.ID
	}
	first, last := window(now, horizonDays)
	filled, err := u.d.Trips.ScheduleDays(ctx, ids, first, last)
	if err != nil {
		return res, err
	}
	for _, s := range slots {
		// This read may be stale; every insert re-reads the slot under lock.
		spec, err := slotOf(s)
		if err != nil {
			res.Failed++
			u.d.Log.Error("read timetable slot", zap.String("scheduleId", s.PublicID), zap.Error(err))
			continue
		}
		var dates []time.Time
		for _, occ := range timetable.Occurrences(spec, now, horizonDays) {
			if _, ok := filled[s.ID][occ.ServiceDate.Format(dateLayout)]; !ok {
				dates = append(dates, occ.ServiceDate)
			}
		}
		if err := u.generateDates(ctx, s.ID, dates, now, &res); err != nil {
			return res, err
		}
	}
	return res, nil
}

func (u *tripScheduleUsecase) GenerateSchedule(ctx context.Context, scheduleID uint, now time.Time, horizonDays int) (GenerateResult, error) {
	res := newGenerateResult()
	first, last := window(now, horizonDays)
	filled, err := u.d.Trips.ScheduleDays(ctx, []uint{scheduleID}, first, last)
	if err != nil {
		return res, err
	}
	// Every unfilled date is tried; the slot itself is read only under its
	// lock, so a concurrent save cannot leave an outdated trip behind.
	var dates []time.Time
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		if _, ok := filled[scheduleID][d.Format(dateLayout)]; !ok {
			dates = append(dates, d)
		}
	}
	err = u.generateDates(ctx, scheduleID, dates, now, &res)
	return res, err
}

// generateDates tries one trip per date, each in its own transaction, so one
// failure does not stop the rest. It stops only when ctx is done.
func (u *tripScheduleUsecase) generateDates(ctx context.Context, scheduleID uint, dates []time.Time, now time.Time, res *GenerateResult) error {
	for _, d := range dates {
		if err := ctx.Err(); err != nil {
			return err
		}
		created, skip, err := u.generateOne(ctx, scheduleID, d, now)
		switch {
		case err != nil:
			res.Failed++
			u.d.Log.Error("generate trip", zap.Uint("scheduleId", scheduleID), zap.String("date", d.Format(dateLayout)), zap.Error(err))
		case created:
			res.Created++
		case skip != "":
			res.Skipped[skip]++
		}
	}
	return nil
}

// generateOne creates the slot's trip on the Bangkok date if it is due and
// missing. It locks the slot FOR SHARE and re-derives the occurrence from
// that fresh row, so a save that committed meanwhile wins. skip names a gap
// reason when the trip could not be made.
func (u *tripScheduleUsecase) generateOne(ctx context.Context, scheduleID uint, date, now time.Time) (created bool, skip enums.ScheduleGapReason, err error) {
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		s, err := u.d.Schedules.FindByIDForShare(ctx, scheduleID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil
		case err != nil:
			return err
		case !s.Active:
			return nil
		}
		spec, err := slotOf(*s)
		if err != nil {
			return err
		}
		occ, ok := timetable.OccurrenceOn(spec, date)
		if !ok || !occ.DepartureAt.After(now) {
			return nil
		}
		exists, err := u.d.Trips.ExistsScheduleDay(ctx, s.ID, occ.ServiceDate)
		if err != nil || exists {
			return err
		}
		// Slot FOR SHARE, then bus FOR KEY SHARE, then route FOR SHARE: the
		// bus and the route stay usable (their deactivations wait) until the
		// trip is inserted, and each is judged on the locked row.
		bus, err := u.d.Buses.LockKeyShare(ctx, s.BusID)
		if err != nil {
			return err
		}
		if bus.Status != enums.CatalogueStatusActive {
			skip = enums.ScheduleGapBusInactive
			return nil
		}
		rr, err := u.d.Routes.FindByIDForShare(ctx, s.RouteID)
		if err != nil {
			return err
		}
		if !rr.Usable() {
			skip = enums.ScheduleGapRouteInactive
			return nil
		}
		// Look first so an expected clash is not a failed (and logged) INSERT;
		// the ErrTripBusOverlap case below still covers a concurrent insert.
		busy, err := u.d.Trips.OverlappingTrips(ctx, []uint{s.BusID}, occ.DepartureAt, occ.ArrivalAt)
		if err != nil {
			return err
		}
		if len(busy) > 0 {
			// A concurrent run may just have made this very trip: then the
			// day is filled, not a gap.
			if taken, err := u.d.Trips.ExistsScheduleDay(ctx, s.ID, occ.ServiceDate); err != nil || taken {
				return err
			}
			skip = enums.ScheduleGapBusBusy
			return nil
		}
		y, m, d := occ.ServiceDate.Date()
		serviceDate := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
		trip := &models.Trip{
			PublicID: id.New(), RouteID: s.RouteID, BusID: s.BusID,
			DepartureAt: occ.DepartureAt, ArrivalAt: occ.ArrivalAt, Price: s.Price,
			Status: enums.TripStatusScheduled, BookingOpen: true,
			ScheduleID: &s.ID, ServiceDate: &serviceDate,
		}
		if err := u.d.Trips.Create(ctx, trip); err != nil {
			return err
		}
		created = true
		return nil
	})
	switch {
	case errors.Is(err, repository.ErrScheduleDayTaken):
		return false, "", nil
	case errors.Is(err, repository.ErrTripBusOverlap):
		// A concurrent run inserting this very trip trips the overlap
		// constraint too; that day is filled, not a gap.
		if taken, terr := u.d.Trips.ExistsScheduleDay(ctx, scheduleID, date); terr == nil && taken {
			return false, "", nil
		}
		return false, enums.ScheduleGapBusBusy, nil
	case err != nil:
		return false, "", err
	}
	return created, skip, nil
}

// views builds the views of every slot (or only routeID's) at now, in the
// repository's order.
func (u *tripScheduleUsecase) views(ctx context.Context, routeID *uint, now time.Time) ([]ScheduleView, error) {
	rows, err := u.d.Schedules.ListAll(ctx, routeID)
	if err != nil {
		return nil, err
	}
	out := make([]ScheduleView, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	routes, err := u.d.Routes.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	routeByID := make(map[uint]repository.RouteRow, len(routes))
	for _, r := range routes {
		routeByID[r.Route.ID] = r
	}
	ids := make([]uint, len(rows))
	var busIDs []uint
	for i, r := range rows {
		ids[i] = r.Schedule.ID
		if r.Schedule.Active {
			busIDs = append(busIDs, r.Schedule.BusID)
		}
	}
	first, last := window(now, repository.ScheduleHorizonDays)
	days, err := u.d.Trips.ScheduleDays(ctx, ids, first, last)
	if err != nil {
		return nil, err
	}
	// Occurrences depart by the window's last day and last under a day.
	busy, err := u.d.Trips.OverlappingTrips(ctx, slices.Compact(slices.Sorted(slices.Values(busIDs))), first, last.AddDate(0, 0, 2))
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		v, err := scheduleView(r, routeByID[r.Schedule.RouteID], days[r.Schedule.ID], busy, now)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func scheduleView(r repository.ScheduleRow, route repository.RouteRow, days map[string]models.Trip,
	busy []repository.TripDetailRow, now time.Time) (ScheduleView, error) {
	s := r.Schedule
	spec, err := slotOf(s)
	if err != nil {
		return ScheduleView{}, err
	}
	end, nextDay := endClock(spec)
	v := ScheduleView{
		PublicID: s.PublicID,
		Route: RouteRef{
			PublicID: route.Route.PublicID, Origin: stationRef(r.Origin), Destination: stationRef(r.Destination),
			Active: route.Usable(),
		},
		DepartureTime: timetable.FormatClock(spec.DepartureMinute), ArrivalTime: timetable.FormatClock(end),
		DurationMinutes: s.DurationMinutes, ArrivesNextDay: nextDay,
		Weekdays: spec.Weekdays.ISO(), TripsPerWeek: spec.Weekdays.Count(),
		Bus: BusRef{
			PublicID: r.Bus.PublicID, Plate: r.Bus.PlateNumber, Type: r.Bus.BusType, Capacity: r.Bus.Capacity, Status: r.Bus.Status,
		},
		Price: s.Price, Active: s.Active,
		Gaps: []Gap{}, OutdatedTrips: []OutdatedTrip{},
	}
	if s.Active {
		for _, occ := range timetable.Occurrences(spec, now, repository.ScheduleHorizonDays) {
			date := occ.ServiceDate.Format(dateLayout)
			if _, ok := days[date]; ok {
				continue
			}
			v.Gaps = append(v.Gaps, Gap{Date: date, Reason: gapReason(r.Bus, route, busy, occ)})
		}
	}
	for _, date := range slices.Sorted(maps.Keys(days)) {
		t := days[date]
		if t.Status != enums.TripStatusScheduled || !t.DepartureAt.After(now) {
			continue
		}
		if s.Active && t.ScheduleOverride {
			continue
		}
		if reasons := mismatch(t, s, spec); len(reasons) > 0 {
			v.OutdatedTrips = append(v.OutdatedTrips, OutdatedTrip{Date: date, TripID: t.PublicID, Reasons: reasons})
		}
	}
	return v, nil
}

// gapReason says why generation leaves the occurrence without a trip, in the
// order generation checks: bus, route, then an overlapping trip of the bus.
func gapReason(bus models.Bus, route repository.RouteRow, busy []repository.TripDetailRow, occ timetable.Occurrence) enums.ScheduleGapReason {
	switch {
	case bus.Status != enums.CatalogueStatusActive:
		return enums.ScheduleGapBusInactive
	case !route.Usable():
		return enums.ScheduleGapRouteInactive
	}
	for _, b := range busy {
		if b.Trip.BusID == bus.ID && b.Trip.DepartureAt.Before(occ.ArrivalAt) && occ.DepartureAt.Before(b.Trip.ArrivalAt) {
			return enums.ScheduleGapBusBusy
		}
	}
	return enums.ScheduleGapPending
}
