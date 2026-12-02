package models

import "time"

type BusSeat struct {
	ID        uint `gorm:"primaryKey"`
	BusID     uint
	SeatNo    string
	RowNo     int
	ColNo     int
	CreatedAt time.Time
}

func (BusSeat) TableName() string { return "bus_seats" }
