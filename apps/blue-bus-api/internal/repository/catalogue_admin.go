package repository

import (
	"strings"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// UpcomingTripPredicate is the only definition of "an upcoming trip", for
// routes and for buses alike: not cancelled, and departing after now. A departed or completed trip
// whose departure is still ahead (an early depart within DepartWindow) counts,
// because one-step undos (completed -> departed -> scheduled) would put it
// back to scheduled. It qualifies its columns with trips. and needs the named
// argument now (sql.Named("now", now)).
const UpcomingTripPredicate = "trips.status <> 'cancelled' AND trips.departure_at > @now"

// CatalogueQuery filters the admin station and route lists. Q is already
// trimmed and capped by the caller; empty means no search. A nil Status lists
// both statuses.
type CatalogueQuery struct {
	Q      string
	Status *enums.CatalogueStatus
}

// StatusCounts are the list's tab counts: Q applies, Status does not.
type StatusCounts struct {
	Active, Inactive int
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

// containsPattern is the ILIKE pattern matching q literally anywhere; use it
// with `ILIKE ? ESCAPE '\'`.
func containsPattern(q string) string {
	return "%" + likeEscaper.Replace(q) + "%"
}

// statusCountsSelect counts rows by the status column col.
func statusCountsSelect(col string) string {
	return "count(*) FILTER (WHERE " + col + " = 'active') AS active, count(*) FILTER (WHERE " + col + " = 'inactive') AS inactive"
}
