package models

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type Route struct {
	ID                   uint   `gorm:"primaryKey" json:"-"`
	PublicID             string `gorm:"column:public_id"`
	OriginStationID      uint   `gorm:"column:origin_station_id"`
	DestinationStationID uint   `gorm:"column:destination_station_id"`
	Status               enums.CatalogueStatus
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (Route) TableName() string { return "routes" }
