package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

type staffAdminUsecase struct {
	d StaffAdminDeps
}

// tripAssignability says whether a trip may be given to a staff member as an
// extra trip: scheduled or departed, departing no earlier than the start of
// today (Bangkok). Status is judged first, so a cancelled past trip is
// "cancelled". reason is cancelled, completed or past when ok is false.
func tripAssignability(t models.Trip, now time.Time) (ok bool, reason string) {
	switch t.Status {
	case enums.TripStatusCancelled:
		return false, "cancelled"
	case enums.TripStatusCompleted:
		return false, "completed"
	}
	if t.DepartureAt.Before(clock.StartOfDay(now)) {
		return false, "past"
	}
	return true, ""
}

func (u *staffAdminUsecase) List(ctx context.Context, status enums.UserStatus, page, perPage int) ([]StaffView, int64, error) {
	var out []StaffView
	var total int64
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		from := clock.StartOfDay(u.d.Clock())
		rows, n, err := u.d.Access.ListStaff(ctx, status, from, (page-1)*perPage, perPage)
		if err != nil {
			return err
		}
		total = n
		out, err = u.staffViews(ctx, rows)
		return err
	})
	if err != nil {
		return nil, 0, keepAppError(err)
	}
	return out, total, nil
}

func (u *staffAdminUsecase) Get(ctx context.Context, staffID string) (*StaffView, error) {
	var v *StaffView
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		var err error
		v, err = u.staffView(ctx, staffID, clock.StartOfDay(u.d.Clock()))
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return v, nil
}

func (u *staffAdminUsecase) SetPreset(ctx context.Context, staffID string, preset enums.StaffPreset) (*StaffView, error) {
	if !preset.Valid() {
		return nil, apperror.Validation(apperror.InvalidValue("preset"))
	}
	var v *StaffView
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		from := clock.StartOfDay(u.d.Clock())
		row, err := u.findStaff(ctx, staffID, from)
		if err != nil {
			return err
		}
		if err := u.d.Access.SetPreset(ctx, row.User.ID, preset); err != nil {
			return err
		}
		v, err = u.staffView(ctx, staffID, from)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return v, nil
}

func (u *staffAdminUsecase) AddHomeStation(ctx context.Context, adminID uint, staffID, stationID string) (*HomeStationView, error) {
	var v *HomeStationView
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		now := u.d.Clock()
		staff, err := u.lockActiveStaff(ctx, staffID, now)
		if err != nil {
			return err
		}
		st, err := u.d.Stations.FindByPublicID(ctx, stationID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrStationNotFound
		case err != nil:
			return err
		case st.Status != enums.CatalogueStatusActive:
			return apperror.ErrStationNotAssignable
		}
		if err := u.d.Access.AddHomeStation(ctx, staff.ID, st.ID, adminID, now); err != nil {
			return err
		}
		homes, err := u.d.Access.HomeStations(ctx, []uint{staff.ID})
		if err != nil {
			return err
		}
		for _, h := range homes[staff.ID] {
			if h.Station.ID == st.ID {
				hv := homeStationView(h)
				v = &hv
				return nil
			}
		}
		return errors.New("home station missing after insert")
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return v, nil
}

func (u *staffAdminUsecase) RemoveHomeStation(ctx context.Context, staffID, stationID string) error {
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		row, err := u.findStaff(ctx, staffID, clock.StartOfDay(u.d.Clock()))
		if err != nil {
			return err
		}
		st, err := u.d.Stations.FindByPublicID(ctx, stationID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil // already gone
		case err != nil:
			return err
		}
		return u.d.Access.RemoveHomeStation(ctx, row.User.ID, st.ID)
	})
	return keepAppErrorNil(err)
}

func (u *staffAdminUsecase) ListTrips(ctx context.Context, staffID string, scope enums.StaffTripScope, page, perPage int) ([]TripAssignmentView, int64, error) {
	var out []TripAssignmentView
	var total int64
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		from := clock.StartOfDay(u.d.Clock())
		row, err := u.findStaff(ctx, staffID, from)
		if err != nil {
			return err
		}
		rows, n, err := u.d.Access.ListTripAssignments(ctx, row.User.ID, scope, from, (page-1)*perPage, perPage)
		if err != nil {
			return err
		}
		total = n
		out = make([]TripAssignmentView, len(rows))
		for i := range rows {
			out[i] = tripAssignmentView(rows[i])
		}
		return nil
	})
	if err != nil {
		return nil, 0, keepAppError(err)
	}
	return out, total, nil
}

func (u *staffAdminUsecase) AssignTrip(ctx context.Context, adminID uint, staffID, tripID string) (*TripAssignmentView, error) {
	var v *TripAssignmentView
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		now := u.d.Clock()
		staff, err := u.lockActiveStaff(ctx, staffID, now)
		if err != nil {
			return err
		}
		trip, err := u.d.Trips.FindByPublicID(ctx, tripID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return apperror.ErrTripNotFound
		case err != nil:
			return err
		}
		if ok, reason := tripAssignability(*trip, now); !ok {
			e := *apperror.ErrTripNotAssignable
			e.Fields = []apperror.FieldError{apperror.TripNotAssignable(reason)}
			return &e
		}
		if err := u.d.Access.AssignTrip(ctx, staff.ID, trip.ID, adminID, now); err != nil {
			return err
		}
		row, err := u.d.Access.FindTripAssignment(ctx, staff.ID, trip.ID)
		if err != nil {
			return err
		}
		tv := tripAssignmentView(*row)
		v = &tv
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return v, nil
}

func (u *staffAdminUsecase) UnassignTrip(ctx context.Context, staffID, tripID string) error {
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		row, err := u.findStaff(ctx, staffID, clock.StartOfDay(u.d.Clock()))
		if err != nil {
			return err
		}
		trip, err := u.d.Trips.FindByPublicID(ctx, tripID)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil // already gone
		case err != nil:
			return err
		}
		return u.d.Access.UnassignTrip(ctx, row.User.ID, trip.ID)
	})
	return keepAppErrorNil(err)
}

func (u *staffAdminUsecase) TripsForDay(ctx context.Context, date string, staffID string) ([]PickerTripView, error) {
	var day time.Time
	switch d, err := time.ParseInLocation(searchDateLayout, date, clock.Bangkok); {
	case date == "":
		return nil, apperror.Validation(apperror.Required("date"))
	case err != nil:
		return nil, apperror.Validation(apperror.InvalidValue("date"))
	default:
		day = d
	}
	var out []PickerTripView
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		now := u.d.Clock()
		var staffUserID uint
		if staffID != "" {
			row, err := u.findStaff(ctx, staffID, clock.StartOfDay(now))
			if err != nil {
				return err
			}
			staffUserID = row.User.ID
		}
		rows, err := u.d.Trips.ListDepartingBetween(ctx, day, day.AddDate(0, 0, 1))
		if err != nil {
			return err
		}
		out, err = pickerViews(ctx, u.d.Access, staffUserID, rows, now)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// pickerViews turns trip rows into picker items. With a staff user it also
// marks the trips they are assigned to and the ones their home stations
// cover; without one those flags stay false.
func pickerViews(ctx context.Context, access repository.StaffAccessRepository, staffUserID uint,
	rows []repository.TripDetailRow, now time.Time) ([]PickerTripView, error) {
	var assigned, homes map[uint]bool
	if staffUserID != 0 && len(rows) > 0 {
		ids := make([]uint, len(rows))
		for i := range rows {
			ids[i] = rows[i].Trip.ID
		}
		var err error
		if assigned, err = access.AssignedTripIDs(ctx, staffUserID, ids); err != nil {
			return nil, err
		}
		if homes, err = access.HomeStationIDs(ctx, staffUserID); err != nil {
			return nil, err
		}
	}
	out := make([]PickerTripView, len(rows))
	for i := range rows {
		r := rows[i]
		ok, reason := tripAssignability(r.Trip, now)
		p := PickerTripView{
			Trip: adminTripView(r), Assignable: ok,
			Assigned: assigned[r.Trip.ID], CoveredByHomeStation: homes[r.Origin.ID],
		}
		if !ok {
			p.NotAssignableReason = &reason
		}
		out[i] = p
	}
	return out, nil
}

// findStaff returns the staff user or ErrStaffNotFound for an unknown or
// non-staff user.
func (u *staffAdminUsecase) findStaff(ctx context.Context, staffID string, from time.Time) (*repository.StaffRow, error) {
	row, err := u.d.Access.FindStaffByPublicID(ctx, staffID, from)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.ErrStaffNotFound
	}
	return row, err
}

// lockActiveStaff finds the staff user, locks their row and refuses an
// inactive one, judged on the locked row. Call it first in a write
// transaction, before touching stations or trips.
func (u *staffAdminUsecase) lockActiveStaff(ctx context.Context, staffID string, now time.Time) (*models.User, error) {
	row, err := u.findStaff(ctx, staffID, clock.StartOfDay(now))
	if err != nil {
		return nil, err
	}
	locked, err := u.d.Users.FindByIDForUpdate(ctx, row.User.ID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.ErrStaffNotFound
	}
	if err != nil {
		return nil, err
	}
	if locked.Status != enums.UserStatusActive {
		return nil, apperror.ErrStaffInactive
	}
	return locked, nil
}

func (u *staffAdminUsecase) staffView(ctx context.Context, staffID string, from time.Time) (*StaffView, error) {
	row, err := u.findStaff(ctx, staffID, from)
	if err != nil {
		return nil, err
	}
	views, err := u.staffViews(ctx, []repository.StaffRow{*row})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

func (u *staffAdminUsecase) staffViews(ctx context.Context, rows []repository.StaffRow) ([]StaffView, error) {
	out := make([]StaffView, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]uint, len(rows))
	for i := range rows {
		ids[i] = rows[i].User.ID
	}
	homes, err := u.d.Access.HomeStations(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		usr := rows[i].User
		preset := enums.StaffPresetChecker
		if usr.StaffPreset != nil {
			preset = *usr.StaffPreset
		}
		hs := make([]HomeStationView, len(homes[usr.ID]))
		for j, h := range homes[usr.ID] {
			hs[j] = homeStationView(h)
		}
		out[i] = StaffView{
			PublicID: usr.PublicID, Name: usr.Name, Email: usr.Email, Preset: preset, Status: usr.Status,
			HomeStations: hs, UpcomingTrips: rows[i].UpcomingTrips,
		}
	}
	return out, nil
}

func stationRef(s models.Station) StationRef {
	return StationRef{PublicID: s.PublicID, NameTH: s.NameTH, NameEN: s.NameEN, Province: s.Province}
}

func homeStationView(h repository.HomeStationRow) HomeStationView {
	return HomeStationView{Station: stationRef(h.Station), AssignedAt: h.AssignedAt, AssignedByName: h.AssignedByName}
}

func adminTripView(r repository.TripDetailRow) AdminTripView {
	return AdminTripView{
		PublicID: r.Trip.PublicID, DepartureAt: r.Trip.DepartureAt, ArrivalAt: r.Trip.ArrivalAt,
		Status: r.Trip.Status, Origin: stationRef(r.Origin), Destination: stationRef(r.Destination), BusPlate: r.BusPlate,
	}
}

func tripAssignmentView(r repository.TripAssignmentRow) TripAssignmentView {
	return TripAssignmentView{Trip: adminTripView(r.Trip), AssignedAt: r.AssignedAt, AssignedByName: r.AssignedByName}
}

// keepAppErrorNil is keepAppError that passes nil through.
func keepAppErrorNil(err error) error {
	if err == nil {
		return nil
	}
	return keepAppError(err)
}
