package usecase

import (
	"context"
	"errors"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func (u *catalogueAdminUsecase) ListStations(ctx context.Context, in CatalogueListInput) ([]AdminStationView, repository.StatusCounts, error) {
	q, err := validateCatalogueList(in)
	if err != nil {
		return nil, repository.StatusCounts{}, err
	}
	rows, counts, err := u.d.Stations.ListAdmin(ctx, q)
	if err != nil {
		return nil, repository.StatusCounts{}, apperror.Internal(err)
	}
	out := make([]AdminStationView, len(rows))
	for i, r := range rows {
		out[i] = adminStationView(r.Station, r.ActiveRouteCount)
	}
	return out, counts, nil
}

func (u *catalogueAdminUsecase) GetStation(ctx context.Context, publicID string) (*AdminStationDetail, error) {
	var out *AdminStationDetail
	err := u.d.Tx.InReadSnapshot(ctx, func(ctx context.Context) error {
		s, err := u.d.Stations.FindByPublicID(ctx, publicID)
		if err != nil {
			return stationLookupErr(err)
		}
		out, err = u.stationDetail(ctx, s)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

func (u *catalogueAdminUsecase) CreateStation(ctx context.Context, in StationInput) (*AdminStationDetail, error) {
	in, err := validateStationInput(in)
	if err != nil {
		return nil, err
	}
	var out *AdminStationDetail
	err = u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		s := &models.Station{
			PublicID: id.New(), NameTH: in.NameTH, NameEN: in.NameEN, Province: in.Province, Address: in.Address,
			Status: enums.CatalogueStatusActive,
		}
		if err := u.d.Stations.Create(ctx, s); err != nil {
			return stationWriteErr(err)
		}
		out, err = u.stationDetail(ctx, s)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

func (u *catalogueAdminUsecase) UpdateStation(ctx context.Context, publicID string, p StationPatch) (*AdminStationDetail, error) {
	var out *AdminStationDetail
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		s, err := u.d.Stations.FindByPublicIDForUpdate(ctx, publicID)
		if err != nil {
			return stationLookupErr(err)
		}
		next, err := applyStationPatch(*s, p)
		if err != nil {
			return err
		}
		if err := u.d.Stations.Update(ctx, &next); err != nil {
			return stationWriteErr(err)
		}
		out, err = u.stationDetail(ctx, &next)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// SetStationActive locks the station row FOR UPDATE before counting its
// active routes: a route activation holds both stations FOR SHARE until it
// commits, so the count sees any route activated concurrently.
func (u *catalogueAdminUsecase) SetStationActive(ctx context.Context, publicID string, active bool) (*AdminStationDetail, error) {
	want := enums.CatalogueStatusInactive
	if active {
		want = enums.CatalogueStatusActive
	}
	var out *AdminStationDetail
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		s, err := u.d.Stations.FindByPublicIDForUpdate(ctx, publicID)
		if err != nil {
			return stationLookupErr(err)
		}
		if s.Status != want {
			if !active {
				usage, err := u.d.Stations.Usage(ctx, s.ID)
				if err != nil {
					return err
				}
				if reason, blocked := StationDeactivateBlock(usage.ActiveRoutes); blocked {
					return catalogueRefusal(apperror.ErrStationNotDeactivatable, "station", reason)
				}
			}
			s.Status = want
			if err := u.d.Stations.Update(ctx, s); err != nil {
				return stationWriteErr(err)
			}
		}
		out, err = u.stationDetail(ctx, s)
		return err
	})
	if err != nil {
		return nil, keepAppError(err)
	}
	return out, nil
}

// DeleteStation locks the station row FOR UPDATE, then checks the delete
// rule; the foreign keys are the backstop (ErrReferenced reads as has_routes).
func (u *catalogueAdminUsecase) DeleteStation(ctx context.Context, publicID string) error {
	err := u.d.Tx.InTx(ctx, func(ctx context.Context) error {
		s, err := u.d.Stations.FindByPublicIDForUpdate(ctx, publicID)
		if err != nil {
			return stationLookupErr(err)
		}
		usage, err := u.d.Stations.Usage(ctx, s.ID)
		if err != nil {
			return err
		}
		if reason, blocked := StationDeleteBlock(usage.AllRoutes, len(usage.HomeStaff)); blocked {
			return catalogueRefusal(apperror.ErrStationNotDeletable, "station", reason)
		}
		switch err := u.d.Stations.Delete(ctx, s.ID); {
		case errors.Is(err, repository.ErrReferenced):
			return catalogueRefusal(apperror.ErrStationNotDeletable, "station", enums.HasRoutes)
		case err != nil:
			return stationLookupErr(err)
		}
		return nil
	})
	return keepAppErrorNil(err)
}

// stationDetail reads what refers to s and judges deactivate and delete.
func (u *catalogueAdminUsecase) stationDetail(ctx context.Context, s *models.Station) (*AdminStationDetail, error) {
	usage, err := u.d.Stations.Usage(ctx, s.ID)
	if err != nil {
		return nil, err
	}
	routes := make([]AdminRouteView, len(usage.Routes))
	for i, r := range usage.Routes {
		routes[i] = adminRouteView(r)
	}
	homeStaff := usage.HomeStaff
	if homeStaff == nil {
		homeStaff = []repository.StaffRef{}
	}
	counts := reasonCounts{
		enums.HasActiveRoutes: usage.ActiveRoutes,
		enums.HasRoutes:       usage.AllRoutes,
		enums.HomeStation:     len(homeStaff),
	}
	return &AdminStationDetail{
		AdminStationView: adminStationView(*s, usage.ActiveRoutes),
		Routes:           routes,
		Deactivate:       counts.verdict(StationDeactivateBlock(usage.ActiveRoutes)),
		Delete: StationDeleteVerdict{
			Verdict:    counts.verdict(StationDeleteBlock(usage.AllRoutes, len(homeStaff))),
			RouteCount: usage.AllRoutes,
			HomeStaff:  homeStaff,
		},
	}, nil
}

// reasonCounts is the number of rows behind each refusal reason.
type reasonCounts map[enums.CatalogueBlockReason]int

// verdict turns a rule result into a Verdict whose Count is the count of its
// reason (0 when allowed).
func (c reasonCounts) verdict(reason enums.CatalogueBlockReason, blocked bool) Verdict {
	if !blocked {
		return Verdict{Allowed: true}
	}
	return Verdict{Reason: &reason, Count: c[reason]}
}

// catalogueRefusal is a copy of base naming reason on field.
func catalogueRefusal(base *apperror.AppError, field string, reason enums.CatalogueBlockReason) error {
	e := *base
	e.Fields = []apperror.FieldError{apperror.CatalogueBlocked(field, reason)}
	return &e
}

func stationLookupErr(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return apperror.ErrStationNotFound
	}
	return err
}

// stationWriteErr maps a name clash to STATION_NAME_TAKEN on its field.
func stationWriteErr(err error) error {
	field := ""
	switch {
	case errors.Is(err, repository.ErrStationNameTHTaken):
		field = "nameTh"
	case errors.Is(err, repository.ErrStationNameENTaken):
		field = "nameEn"
	default:
		return err
	}
	e := *apperror.ErrStationNameTaken
	e.Fields = []apperror.FieldError{apperror.NameTaken(field)}
	return &e
}

func adminStationView(s models.Station, activeRoutes int) AdminStationView {
	return AdminStationView{
		PublicID: s.PublicID, NameTH: s.NameTH, NameEN: s.NameEN, Province: s.Province, Address: s.Address,
		Status: s.Status, ActiveRouteCount: activeRoutes,
	}
}

func adminRouteView(r repository.RouteRow) AdminRouteView {
	return AdminRouteView{
		PublicID: r.Route.PublicID, Origin: stationRef(r.Origin), Destination: stationRef(r.Destination),
		Status: r.Route.Status, Usable: r.Usable(),
	}
}
