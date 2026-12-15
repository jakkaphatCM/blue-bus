package models

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type Bus struct {
	ID             uint   `gorm:"primaryKey" json:"-"`
	PublicID       string `gorm:"column:public_id"`
	PlateNumber    string
	BusType        enums.BusType
	LayoutTemplate enums.LayoutTemplate
	RowCount       int
	Capacity       int
	Status         enums.CatalogueStatus
	// ShowImages is the Admin switch: customers see the bus images only when on.
	ShowImages bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (Bus) TableName() string { return "buses" }
