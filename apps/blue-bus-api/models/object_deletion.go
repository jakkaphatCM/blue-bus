package models

import "time"

// ObjectDeletion is a stored object waiting to be deleted (also the guard row
// written before an upload).
type ObjectDeletion struct {
	ID          uint `gorm:"primaryKey"`
	ObjectKey   string
	NextAt      time.Time
	Attempts    int
	LeasedUntil *time.Time
	CreatedAt   time.Time
}

func (ObjectDeletion) TableName() string { return "object_deletions" }
