package clock

import (
	"time"
	_ "time/tzdata" // embed the zone database so Asia/Bangkok loads on any host
)

// Bangkok is the operating time zone of the service.
var Bangkok = mustLoad("Asia/Bangkok")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic("clock: load " + name + ": " + err.Error())
	}
	return loc
}

// DayNumber returns the days since 1970-01-01 of t's calendar date in Bangkok.
func DayNumber(t time.Time) int {
	y, m, d := t.In(Bangkok).Date()
	return int(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

// StartOfDay returns midnight in Bangkok of t's Bangkok calendar date.
func StartOfDay(t time.Time) time.Time {
	y, m, d := t.In(Bangkok).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, Bangkok)
}
