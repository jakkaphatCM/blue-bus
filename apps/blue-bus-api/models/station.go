package models

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type Station struct {
	ID        uint    `gorm:"primaryKey" json:"-"`
	PublicID  string  `gorm:"column:public_id"`
	NameTH    string  `gorm:"column:name_th"`
	NameEN    *string `gorm:"column:name_en"`
	Province  string
	Address   string
	Status    enums.CatalogueStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Station) TableName() string { return "stations" }
