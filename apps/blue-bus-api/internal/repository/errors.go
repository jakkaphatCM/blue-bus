package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

var (
	// ErrNotFound means no row matched (missing, expired, revoked or used).
	ErrNotFound = errors.New("repository: not found")
	// ErrEmailTaken means users_email_key was violated.
	ErrEmailTaken = errors.New("repository: email taken")
	// ErrGoogleSubTaken means users_google_sub_key was violated.
	ErrGoogleSubTaken = errors.New("repository: google account already linked")
	// ErrLinkRefused means LinkGoogle's guarded UPDATE matched no row: the
	// user is missing, already has a Google account, is not a customer, or is
	// not active (checked at write time, not at lookup time).
	ErrLinkRefused = errors.New("repository: google link refused")
	// ErrStationNameTHTaken means stations_name_th_key was violated: the
	// province already has a station with that Thai name (names compare
	// ignoring case and surrounding spaces).
	ErrStationNameTHTaken = errors.New("repository: station name_th taken")
	// ErrStationNameENTaken means stations_name_en_key was violated: the
	// province already has a station with that English name.
	ErrStationNameENTaken = errors.New("repository: station name_en taken")
	// ErrRouteExists means routes_pair_key was violated.
	ErrRouteExists = errors.New("repository: route exists")
	// ErrPlateTaken means buses_plate_number_key was violated.
	ErrPlateTaken = errors.New("repository: plate number taken")
	// ErrNoSeats means CreateWithSeats got an empty seat list.
	ErrNoSeats = errors.New("repository: bus needs at least one seat")
	// ErrTripBusOverlap means trips_bus_no_overlap was violated: the bus has
	// another non-cancelled trip overlapping the same time range.
	ErrTripBusOverlap = errors.New("repository: bus already has an overlapping trip")
	// ErrReferenced means a foreign key (SQLSTATE 23503) blocked the write,
	// e.g. deleting a row that other rows still reference.
	ErrReferenced = errors.New("repository: referenced by other rows")
	// ErrReferenceExhausted means CreateWithReference met a booking reference
	// collision on every attempt.
	ErrReferenceExhausted = errors.New("repository: booking reference attempts exhausted")
	// ErrCancellationRequestExists means cancellation_requests_one_pending was
	// violated: the booking already has a pending request. The driver error
	// stays wrapped too.
	ErrCancellationRequestExists = errors.New("repository: cancellation request already pending")
	// ErrTicketCheckedIn means ticket_check_ins_ticket_id_key was violated: the
	// ticket already has a check-in. A backstop; the booking lock keeps the
	// usecase from reaching it.
	ErrTicketCheckedIn = errors.New("repository: ticket already checked in")
	// ErrScheduleDayTaken means trips_schedule_day_key was violated: the slot
	// already has a trip for that service date.
	ErrScheduleDayTaken = errors.New("repository: schedule already has a trip that day")
	// ErrImageKeyTaken means bus_images_object_key_key was violated.
	ErrImageKeyTaken = errors.New("repository: image key taken")
)

const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
	pgExclusionViolation  = "23P01"
)

// mapErr translates driver and GORM errors into repository sentinels.
// Errors it does not recognise are returned unchanged.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case pgUniqueViolation:
			switch pgErr.ConstraintName {
			case "users_email_key":
				return ErrEmailTaken
			case "users_google_sub_key":
				return ErrGoogleSubTaken
			case "stations_name_th_key":
				return ErrStationNameTHTaken
			case "stations_name_en_key":
				return ErrStationNameENTaken
			case "routes_pair_key":
				return ErrRouteExists
			case "buses_plate_number_key":
				return ErrPlateTaken
			case "ticket_check_ins_ticket_id_key":
				return ErrTicketCheckedIn
			case "trips_schedule_day_key":
				return ErrScheduleDayTaken
			case "bus_images_object_key_key":
				return ErrImageKeyTaken
			}
		case pgExclusionViolation:
			if pgErr.ConstraintName == "trips_bus_no_overlap" {
				return ErrTripBusOverlap
			}
		case pgForeignKeyViolation:
			return ErrReferenced
		}
	}
	return err
}
