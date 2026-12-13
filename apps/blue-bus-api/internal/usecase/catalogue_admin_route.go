package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func (u *catalogueAdminUsecase) ListRoutes(ctx context.Context, in CatalogueListInput) ([]AdminRouteListItem, repository.StatusCounts, error) {
	q, err := validateCatalogueList(in)
	if err != nil {
		return nil, repository.StatusCounts{}, err
	}
	rows, counts, err := u.d.Routes.ListAdmin(ctx, q, u.d.Clock())
	if err != nil {
		return nil, repository.StatusCounts{}, apperror.Internal(err)
	}
	out := make([]AdminRouteListItem, len(rows))
	for i, r := range rows {
		out[i] = AdminRouteListItem{
			AdminRouteView: adminRouteView(r.RouteRow), HasReverse: r.HasReverse,
			ActiveScheduleCount: r.ActiveScheduleCount, UpcomingTripCount: r.UpcomingTripCount,
		}
	}
	return out, counts, nil
}

func (u *catalogueAdminUsecase) GetRoute(ctx context.Context, publicID string) (*AdminRouteDetail, error) {
	now := u.d.Clock()
	var out *AdminRouteDetail
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		row, err := u.d.Routes.FindByPublicID(ctx, publicID)
		if err != nil {
			return routeLookupErr(err)
		}
		out, err = u.routeDetail(ctx, *row, now)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// CreateRoute resolves both stations, locks them FOR SHARE in id order and
// checks they are active, then inserts the route and, when asked and still
// missing, its reverse in the same transaction. A taken pair creates nothing.
func (u *catalogueAdminUsecase) CreateRoute(ctx context.Context, in RouteInput) (*RouteCreated, error) {
	st, err := validateRouteStations(RouteStationsInput{OriginID: in.OriginID, DestinationID: in.DestinationID})
	if err != nil {
		return nil, err
	}
	var out *RouteCreated
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		originID, destID, err := u.resolveStations(ctx, st)
		if err != nil {
			return err
		}
		if err := u.lockActiveStations(ctx, originID, destID); err != nil {
			return err
		}
		now := u.d.Clock() // after the station locks, for the detail
		route := &models.Route{
			PublicID: id.New(), OriginStationID: originID, DestinationStationID: destID, Status: enums.CatalogueStatusActive,
		}
		if err := u.d.Routes.Create(ctx, route); err != nil {
			return routeWriteErr(err)
		}
		var reverse *RouteCreatedReverse
		if in.CreateReverse {
			existing, err := u.d.Routes.FindByStations(ctx, destID, originID)
			switch {
			case errors.Is(err, repository.ErrNotFound):
				rv := &models.Route{
					PublicID: id.New(), OriginStationID: destID, DestinationStationID: originID, Status: enums.CatalogueStatusActive,
				}
				if err := u.d.Routes.Create(ctx, rv); err != nil {
					return routeWriteErr(err)
				}
				reverse = &RouteCreatedReverse{PublicID: rv.PublicID, Created: true}
			case err != nil:
				return err
			default:
				reverse = &RouteCreatedReverse{PublicID: existing.PublicID}
			}
		}
		detail, err := u.routeDetailByID(ctx, route.ID, now)
		if err != nil {
			return err
		}
		out = &RouteCreated{Route: *detail, Reverse: reverse}
		return nil
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// UpdateRouteStations locks the route FOR UPDATE, refuses a route with any
// trip or slot (RouteHistoryBlock), then locks the new stations FOR SHARE and
// checks they are active.
func (u *catalogueAdminUsecase) UpdateRouteStations(ctx context.Context, publicID string, in RouteStationsInput) (*AdminRouteDetail, error) {
	st, err := validateRouteStations(in)
	if err != nil {
		return nil, err
	}
	var out *AdminRouteDetail
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		row, err := u.d.Routes.FindByPublicIDForUpdate(ctx, publicID)
		if err != nil {
			return routeLookupErr(err)
		}
		now := u.d.Clock() // after the route lock: a wait must not judge a stale instant
		usage, err := u.d.Routes.Usage(ctx, row.Route.ID, now)
		if err != nil {
			return err
		}
		if reason, blocked := RouteHistoryBlock(usage.AllTrips, usage.AllSchedules); blocked {
			return catalogueRefusal(apperror.ErrRouteStationsLocked, "route", reason)
		}
		originID, destID, err := u.resolveStations(ctx, st)
		if err != nil {
			return err
		}
		if err := u.lockActiveStations(ctx, originID, destID); err != nil {
			return err
		}
		row.Route.OriginStationID, row.Route.DestinationStationID = originID, destID
		if err := u.d.Routes.Update(ctx, &row.Route); err != nil {
			return routeWriteErr(err)
		}
		out, err = u.routeDetailByID(ctx, row.Route.ID, now)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// SetRouteActive locks the route FOR UPDATE. Activation then locks both
// stations FOR SHARE and needs them active; deactivation counts the route's
// active slots and upcoming trips (no lock): every write that adds one takes
// the route FOR SHARE first, so the count sees it.
func (u *catalogueAdminUsecase) SetRouteActive(ctx context.Context, publicID string, active bool) (*AdminRouteDetail, error) {
	want := enums.CatalogueStatusInactive
	if active {
		want = enums.CatalogueStatusActive
	}
	var out *AdminRouteDetail
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		row, err := u.d.Routes.FindByPublicIDForUpdate(ctx, publicID)
		if err != nil {
			return routeLookupErr(err)
		}
		now := u.d.Clock() // after the route lock: a wait must not judge a stale instant
		if row.Route.Status != want {
			if active {
				if err := u.lockActiveStations(ctx, row.Route.OriginStationID, row.Route.DestinationStationID); err != nil {
					return err
				}
			} else {
				usage, err := u.d.Routes.Usage(ctx, row.Route.ID, now)
				if err != nil {
					return err
				}
				if reason, blocked := RouteDeactivateBlock(len(usage.ActiveSchedules), len(usage.UpcomingTrips)); blocked {
					return catalogueRefusal(apperror.ErrRouteNotDeactivatable, "route", reason)
				}
			}
			row.Route.Status = want
			if err := u.d.Routes.Update(ctx, &row.Route); err != nil {
				return routeWriteErr(err)
			}
		}
		out, err = u.routeDetailByID(ctx, row.Route.ID, now)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// DeleteRoute locks the route FOR UPDATE, then checks RouteHistoryBlock; the
// foreign keys are the backstop (ErrReferenced reads as has_trips).
func (u *catalogueAdminUsecase) DeleteRoute(ctx context.Context, publicID string) error {
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		row, err := u.d.Routes.FindByPublicIDForUpdate(ctx, publicID)
		if err != nil {
			return routeLookupErr(err)
		}
		now := u.d.Clock() // after the route lock: a wait must not judge a stale instant
		usage, err := u.d.Routes.Usage(ctx, row.Route.ID, now)
		if err != nil {
			return err
		}
		if reason, blocked := RouteHistoryBlock(usage.AllTrips, usage.AllSchedules); blocked {
			return catalogueRefusal(apperror.ErrRouteNotDeletable, "route", reason)
		}
		switch err := u.d.Routes.Delete(ctx, row.Route.ID); {
		case errors.Is(err, repository.ErrReferenced):
			return catalogueRefusal(apperror.ErrRouteNotDeletable, "route", enums.HasTrips)
		case err != nil:
			return routeLookupErr(err)
		}
		return nil
	})
	return keepAppErrorNil(err)
}

// resolveStations finds both stations by public ID (no lock); an unknown one
// is STATION_NOT_FOUND on its field.
func (u *catalogueAdminUsecase) resolveStations(ctx context.Context, in RouteStationsInput) (originID, destID uint, err error) {
	o, err := u.d.Stations.FindByPublicID(ctx, in.OriginID)
	if err != nil {
		return 0, 0, stationLookupErrOn(err, "originId")
	}
	d, err := u.d.Stations.FindByPublicID(ctx, in.DestinationID)
	if err != nil {
		return 0, 0, stationLookupErrOn(err, "destinationId")
	}
	return o.ID, d.ID, nil
}

// lockActiveStations locks both stations FOR SHARE in id order and needs
// them active: ROUTE_STATION_INACTIVE names the first inactive one (origin
// first). A concurrent station deactivation waits on the lock and then sees
// the route this transaction commits.
func (u *catalogueAdminUsecase) lockActiveStations(ctx context.Context, originID, destID uint) error {
	locked, err := u.d.Stations.LockForShare(ctx, []uint{originID, destID})
	if err != nil {
		return err
	}
	byID := make(map[uint]models.Station, len(locked))
	for _, s := range locked {
		byID[s.ID] = s
	}
	for _, f := range []struct {
		id    uint
		field string
	}{{originID, "originId"}, {destID, "destinationId"}} {
		s, ok := byID[f.id]
		if !ok {
			return stationLookupErrOn(repository.ErrNotFound, f.field)
		}
		if s.Status != enums.CatalogueStatusActive {
			e := *apperror.ErrRouteStationInactive
			e.Fields = []apperror.FieldError{apperror.StationInactive(f.field)}
			return &e
		}
	}
	return nil
}

func (u *catalogueAdminUsecase) routeDetailByID(ctx context.Context, routeID uint, now time.Time) (*AdminRouteDetail, error) {
	row, err := u.d.Routes.FindByID(ctx, routeID)
	if err != nil {
		return nil, err
	}
	return u.routeDetail(ctx, *row, now)
}

// routeDetail reads what refers to the route and judges station change,
// deactivate and delete.
func (u *catalogueAdminUsecase) routeDetail(ctx context.Context, row repository.RouteRow, now time.Time) (*AdminRouteDetail, error) {
	usage, err := u.d.Routes.Usage(ctx, row.Route.ID, now)
	if err != nil {
		return nil, err
	}
	var reverse *RouteReverseRef
	rv, err := u.d.Routes.FindByStations(ctx, row.Route.DestinationStationID, row.Route.OriginStationID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
	case err != nil:
		return nil, err
	default:
		reverse = &RouteReverseRef{PublicID: rv.PublicID, Status: rv.Status}
	}
	deactivate := RouteDeactivateVerdict{
		Allowed: true, ActiveSchedules: usage.ActiveSchedules, UpcomingTrips: usage.UpcomingTrips,
	}
	if reason, blocked := RouteDeactivateBlock(len(usage.ActiveSchedules), len(usage.UpcomingTrips)); blocked {
		deactivate.Allowed, deactivate.Reason = false, &reason
	}
	del := RouteDeleteVerdict{Allowed: true, TripCount: usage.AllTrips, ScheduleCount: usage.AllSchedules}
	if reason, blocked := RouteHistoryBlock(usage.AllTrips, usage.AllSchedules); blocked {
		del.Allowed, del.Reason = false, &reason
	}
	return &AdminRouteDetail{
		AdminRouteView:   adminRouteView(row),
		Reverse:          reverse,
		StationsEditable: del.Allowed, // RouteHistoryBlock guards both
		Deactivate:       deactivate,
		Delete:           del,
	}, nil
}

func routeLookupErr(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.ErrRouteNotFound
	}
	return err
}

// stationLookupErrOn maps an unknown station to STATION_NOT_FOUND on field.
func stationLookupErrOn(err error, field string) error {
	if !errors.Is(err, repository.ErrNotFound) {
		return err
	}
	e := *apperror.ErrStationNotFound
	e.Fields = []apperror.FieldError{apperror.StationNotFound(field)}
	return &e
}

// routeWriteErr maps a taken origin/destination pair to ROUTE_EXISTS on
// destinationId.
func routeWriteErr(err error) error {
	if !errors.Is(err, repository.ErrRouteExists) {
		return err
	}
	e := *apperror.ErrRouteExists
	e.Fields = []apperror.FieldError{apperror.RouteExists("destinationId")}
	return &e
}
