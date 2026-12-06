package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type stationRepository struct {
	stations *repo.Repository[models.Station]
}

// NewStationRepository returns a transaction-aware StationRepository.
func NewStationRepository(db *repo.DB) StationRepository {
	return &stationRepository{stations: repo.New[models.Station](db)}
}

func (r *stationRepository) Create(ctx context.Context, s *models.Station) error {
	return mapErr(r.stations.Create(ctx, s))
}

func (r *stationRepository) FindByName(ctx context.Context, province, nameTH string) (*models.Station, error) {
	s, err := r.stations.First(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("lower(btrim(province)) = lower(btrim(?)) AND lower(btrim(name_th)) = lower(btrim(?))", province, nameTH)
	})
	return s, mapErr(err)
}

func (r *stationRepository) Rename(ctx context.Context, s *models.Station, nameTH string, nameEN *string) error {
	err := r.stations.Updates(ctx, s, map[string]any{"name_th": nameTH, "name_en": nameEN})
	if err != nil {
		return mapErr(err)
	}
	s.NameTH, s.NameEN = nameTH, nameEN
	return nil
}

func (r *stationRepository) ListActive(ctx context.Context) ([]models.Station, error) {
	out, err := r.stations.Find(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("status = ?", enums.CatalogueStatusActive).Order("name_th, id")
	})
	return out, mapErr(err)
}

func (r *stationRepository) FindActiveByPublicID(ctx context.Context, publicID string) (*models.Station, error) {
	s, err := r.stations.First(ctx, func(q *gorm.DB) *gorm.DB {
		return q.Where("public_id = ? AND status = ?", publicID, enums.CatalogueStatusActive)
	})
	return s, mapErr(err)
}

func (r *stationRepository) FindByPublicID(ctx context.Context, publicID string) (*models.Station, error) {
	s, err := r.stations.First(ctx, func(q *gorm.DB) *gorm.DB { return q.Where("public_id = ?", publicID) })
	return s, mapErr(err)
}
