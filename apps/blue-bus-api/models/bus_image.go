package models

import "time"

// BusImage is one photo of a bus; the bytes live in the object store under
// ObjectKey.
type BusImage struct {
	ID          uint   `gorm:"primaryKey" json:"-"`
	PublicID    string `gorm:"column:public_id"`
	BusID       uint
	Position    int16
	ObjectKey   string
	ContentType string
	SizeBytes   int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (BusImage) TableName() string { return "bus_images" }
