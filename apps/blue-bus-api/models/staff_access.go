package models

import "time"

// StaffHomeStation grants a checker every trip departing from the station.
type StaffHomeStation struct {
	UserID     uint `gorm:"primaryKey"`
	StationID  uint `gorm:"primaryKey"`
	AssignedBy *uint
	CreatedAt  time.Time
}

func (StaffHomeStation) TableName() string { return "staff_home_stations" }

// TripStaffAssignment grants a checker one extra trip.
type TripStaffAssignment struct {
	TripID     uint `gorm:"primaryKey"`
	UserID     uint `gorm:"primaryKey"`
	AssignedBy *uint
	CreatedAt  time.Time
}

func (TripStaffAssignment) TableName() string { return "trip_staff_assignments" }
