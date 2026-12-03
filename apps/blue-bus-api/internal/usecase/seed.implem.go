package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seed"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func statusOf(active bool) enums.CatalogueStatus {
	if active {
		return enums.CatalogueStatusActive
	}
	return enums.CatalogueStatusInactive
}

func (u *seedUsecase) SeedCatalogue(ctx context.Context, in SeedInput) (SeedResult, error) {
	// Plan first so a bad window fails before any write.
	planned, err := seed.Plan(in.Now, in.Days)
	if err != nil {
		return SeedResult{}, err
	}
	var res SeedResult
	err = u.tx.InTx(ctx, func(ctx context.Context) error {
		res = SeedResult{}
		stationIDs, err := u.seedStations(ctx, &res)
		if err != nil {
			return err
		}
		if err := u.seedRoutes(ctx, stationIDs, &res); err != nil {
			return err
		}
		busIDs, err := u.seedBuses(ctx, &res)
		if err != nil {
			return err
		}
		return u.seedTrips(ctx, planned, stationIDs, busIDs, &res)
	})
	if err != nil {
		return SeedResult{}, err
	}
	return res, nil
}

// seedStations returns station IDs by fixture Key. A station is found by
// (province, name_th); failing that, a row under one of its former names is
// renamed in place, so older databases keep their rows and public IDs.
func (u *seedUsecase) seedStations(ctx context.Context, res *SeedResult) (map[string]uint, error) {
	ids := make(map[string]uint, len(seed.Stations))
	for _, f := range seed.Stations {
		var nameEN *string
		if f.NameEN != "" {
			en := f.NameEN
			nameEN = &en
		}
		s, current, err := u.findStation(ctx, f.Province, append([]string{f.NameTH}, f.FormerTH...))
		switch {
		case err == nil && current:
			// A matched row keeps its other fields, but a changed name_en is
			// refreshed (only when the row already has one).
			if s.NameEN != nil && nameEN != nil && *s.NameEN != *nameEN {
				if err := u.stations.Rename(ctx, s, f.NameTH, nameEN); err != nil {
					return nil, fmt.Errorf("seed station %q: update name_en: %w", f.Key, err)
				}
				res.StationsRenamed++
			}
		case err == nil:
			if err := u.stations.Rename(ctx, s, f.NameTH, nameEN); err != nil {
				return nil, fmt.Errorf("seed station %q: rename %q: %w", f.Key, s.NameTH, err)
			}
			res.StationsRenamed++
		case errors.Is(err, repository.ErrNotFound):
			s = &models.Station{
				PublicID: id.New(), NameTH: f.NameTH, NameEN: nameEN, Province: f.Province,
				Address: f.Address, Status: statusOf(f.Active),
			}
			if err := u.stations.Create(ctx, s); err != nil {
				return nil, fmt.Errorf("seed station %q: %w", f.Key, err)
			}
			res.StationsCreated++
		default:
			return nil, fmt.Errorf("seed station %q: %w", f.Key, err)
		}
		ids[f.Key] = s.ID
	}
	return ids, nil
}

// findStation returns the first station of the province matching one of
// names, in order, or ErrNotFound. current reports a match on names[0].
func (u *seedUsecase) findStation(ctx context.Context, province string, names []string) (s *models.Station, current bool, err error) {
	for i, n := range names {
		s, err := u.stations.FindByName(ctx, province, n)
		if err == nil {
			return s, i == 0, nil
		}
		if !errors.Is(err, repository.ErrNotFound) {
			return nil, false, err
		}
	}
	return nil, false, repository.ErrNotFound
}

func (u *seedUsecase) seedRoutes(ctx context.Context, stationIDs map[string]uint, res *SeedResult) error {
	for _, p := range seed.RoutePairs {
		for _, dir := range [][2]string{{p.A, p.B}, {p.B, p.A}} {
			from, to := stationIDs[dir[0]], stationIDs[dir[1]]
			_, err := u.routes.FindByStations(ctx, from, to)
			if err == nil {
				continue
			}
			if !errors.Is(err, repository.ErrNotFound) {
				return fmt.Errorf("seed route %q -> %q: %w", dir[0], dir[1], err)
			}
			r := &models.Route{
				PublicID: id.New(), OriginStationID: from, DestinationStationID: to,
				Status: enums.CatalogueStatusActive,
			}
			if err := u.routes.Create(ctx, r); err != nil {
				return fmt.Errorf("seed route %q -> %q: %w", dir[0], dir[1], err)
			}
			res.RoutesCreated++
		}
	}
	return nil
}

func (u *seedUsecase) seedBuses(ctx context.Context, res *SeedResult) (map[string]uint, error) {
	ids := make(map[string]uint, len(seed.Buses))
	for _, f := range seed.Buses {
		plate := NormalizePlate(f.Plate)
		b, err := u.buses.FindByPlate(ctx, plate)
		switch {
		case err == nil:
		case errors.Is(err, repository.ErrNotFound):
			seats, err := seatlayout.Generate(f.Layout, f.Rows)
			if err != nil {
				return nil, fmt.Errorf("seed bus %q: %w", plate, err)
			}
			b = &models.Bus{
				PublicID: id.New(), PlateNumber: plate, BusType: f.Type,
				LayoutTemplate: f.Layout, RowCount: f.Rows, Status: statusOf(f.Active),
			}
			if err := u.buses.CreateWithSeats(ctx, b, seats); err != nil {
				return nil, fmt.Errorf("seed bus %q: %w", plate, err)
			}
			res.BusesCreated++
		default:
			return nil, fmt.Errorf("seed bus %q: %w", plate, err)
		}
		ids[plate] = b.ID
	}
	return ids, nil
}

func (u *seedUsecase) seedTrips(ctx context.Context, planned []seed.PlannedTrip,
	stationIDs, busIDs map[string]uint, res *SeedResult) error {
	for _, p := range planned {
		plate := NormalizePlate(p.Plate)
		busID := busIDs[plate]
		label := fmt.Sprintf("%q %s", plate, p.DepartureAt.Format("2006-01-02 15:04"))
		exists, err := u.trips.ExistsForBusAt(ctx, busID, p.DepartureAt)
		if err != nil {
			return fmt.Errorf("seed trip %s: %w", label, err)
		}
		if exists {
			res.TripsSkipped++
			continue
		}
		route, err := u.routes.FindByStations(ctx, stationIDs[p.Origin], stationIDs[p.Destination])
		if err != nil {
			return fmt.Errorf("seed trip %s route: %w", label, err)
		}
		t := &models.Trip{
			PublicID: id.New(), RouteID: route.ID, BusID: busID,
			DepartureAt: p.DepartureAt, ArrivalAt: p.ArrivalAt, Price: p.Price,
			Status: enums.TripStatusScheduled, BookingOpen: p.BookingOpen,
		}
		if err := u.trips.Create(ctx, t); err != nil {
			return fmt.Errorf("seed trip %s: %w", label, err)
		}
		res.TripsCreated++
	}
	return nil
}
