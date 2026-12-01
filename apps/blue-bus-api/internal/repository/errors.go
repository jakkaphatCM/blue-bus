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
)

const pgUniqueViolation = "23505"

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
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		switch pgErr.ConstraintName {
		case "users_email_key":
			return ErrEmailTaken
		case "users_google_sub_key":
			return ErrGoogleSubTaken
		}
	}
	return err
}
