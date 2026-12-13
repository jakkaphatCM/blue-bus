package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type stationRepository struct {
	db       *repo.DB
	stations *repo.Repository[models.Station]
}

// NewStationRepository returns a transaction-aware StationRepository.
func NewStationRepository(db *repo.DB) StationRepository {
	return &stationRepository{db: db, stations: repo.New[models.Station](db)}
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
		return q.Where("status = ?", enums.CatalogueStatusActive).Order("name_th " + ThaiCollate + ", id")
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

// stationSearch applies q to the stations table: name_th, name_en or
// province contains it, case-insensitively and literally.
func stationSearch(db *gorm.DB, q string) *gorm.DB {
	if q == "" {
		return db
	}
	p := containsPattern(q)
	return db.Where(`(stations.name_th ILIKE ? ESCAPE '\' OR stations.name_en ILIKE ? ESCAPE '\' OR stations.province ILIKE ? ESCAPE '\')`, p, p, p)
}

func (r *stationRepository) ListAdmin(ctx context.Context, q CatalogueQuery) ([]StationListRow, StatusCounts, error) {
	var counts StatusCounts
	err := stationSearch(r.db.Conn(ctx).Table("stations"), q.Q).
		Select(statusCountsSelect("stations.status")).Scan(&counts).Error
	if err != nil {
		return nil, StatusCounts{}, mapErr(err)
	}
	query := stationSearch(r.db.Conn(ctx).Table("stations"), q.Q).
		Select(`stations.*, (SELECT count(*) FROM routes
			WHERE routes.status = 'active'
			  AND (routes.origin_station_id = stations.id OR routes.destination_station_id = stations.id)) AS active_route_count`)
	if q.Status != nil {
		query = query.Where("stations.status = ?", *q.Status)
	}
	var scans []struct {
		models.Station
		ActiveRouteCount int `gorm:"column:active_route_count"`
	}
	if err := query.Order("stations.province " + ThaiCollate + ", stations.name_th " + ThaiCollate + ", stations.id").Scan(&scans).Error; err != nil {
		return nil, StatusCounts{}, mapErr(err)
	}
	out := make([]StationListRow, len(scans))
	for i, s := range scans {
		out[i] = StationListRow{Station: s.Station, ActiveRouteCount: s.ActiveRouteCount}
	}
	return out, counts, nil
}

func (r *stationRepository) Usage(ctx context.Context, stationID uint) (StationUsage, error) {
	routes, err := loadRouteRows(r.db.Conn(ctx),
		"(routes.origin_station_id = ? OR routes.destination_station_id = ?)", stationID, stationID)
	if err != nil {
		return StationUsage{}, mapErr(err)
	}
	u := StationUsage{Routes: routes, AllRoutes: len(routes), HomeStaff: []StaffRef{}}
	for _, rt := range routes {
		if rt.Route.Status == enums.CatalogueStatusActive {
			u.ActiveRoutes++
		}
	}
	err = r.db.Conn(ctx).Table("staff_home_stations h").
		Joins("JOIN users ON users.id = h.user_id").
		Where("h.station_id = ?", stationID).
		Select("users.public_id, users.name").
		Order("users.name, users.id").Scan(&u.HomeStaff).Error
	if err != nil {
		return StationUsage{}, mapErr(err)
	}
	return u, nil
}

func (r *stationRepository) FindByPublicIDForUpdate(ctx context.Context, publicID string) (*models.Station, error) {
	var s models.Station
	err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("public_id = ?", publicID).First(&s).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &s, nil
}

func (r *stationRepository) LockForShare(ctx context.Context, ids []uint) ([]models.Station, error) {
	out := []models.Station{}
	if len(ids) == 0 {
		return out, nil
	}
	err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "SHARE"}).
		Where("id IN ?", ids).Order("id").Find(&out).Error
	return out, mapErr(err)
}

func (r *stationRepository) Update(ctx context.Context, s *models.Station) error {
	// GORM's autoUpdateTime sets updated_at (and s.UpdatedAt) to now.
	return mapErr(r.db.Conn(ctx).Model(s).
		Select("name_th", "name_en", "province", "address", "status", "updated_at").Updates(s).Error)
}

func (r *stationRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.Conn(ctx).Where("id = ?", id).Delete(&models.Station{})
	if res.Error != nil {
		return mapErr(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
