// Package apperror defines transport-independent application errors. It must
// not import engine or gin so usecases can use it without depending on HTTP.
package apperror

import (
	"errors"
	"net/http"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// FieldError describes one invalid field. Code is a stable machine-readable
// string; the frontend translates it.
type FieldError struct {
	Field  string
	Code   string
	Params map[string]any
}

// AppError is an error with an HTTP status, a stable code and optional
// field errors. errors.Is matches by Code.
type AppError struct {
	Status  int
	Code    string
	Message string
	Fields  []FieldError
	Err     error
	// RetryAfter, when positive, is how long the caller should wait
	// (written as the Retry-After header).
	RetryAfter time.Duration
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Err.Error()
	}
	return e.Code
}

func (e *AppError) Unwrap() error { return e.Err }

// Is reports whether target is an *AppError with the same Code.
func (e *AppError) Is(target error) bool {
	var t *AppError
	if !errors.As(target, &t) {
		return false
	}
	return t.Code == e.Code
}

// New builds an AppError with the given status and code.
func New(status int, code string) *AppError {
	return &AppError{Status: status, Code: code}
}

// Validation builds a 400 VALIDATION_FAILED error with field errors.
func Validation(fields ...FieldError) *AppError {
	return &AppError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Fields: fields}
}

// RateLimited is a copy of ErrRateLimited that asks the caller to wait
// retryAfter (SEC-08).
func RateLimited(retryAfter time.Duration) *AppError {
	e := *ErrRateLimited
	e.RetryAfter = retryAfter
	return &e
}

// Internal wraps an unexpected error as a 500. err is kept for logging only.
func Internal(err error) *AppError {
	return &AppError{Status: http.StatusInternalServerError, Code: "INTERNAL_SERVER_ERROR", Err: err}
}

// Sentinels. Never mutate these; copy before adding Err or Fields.
var (
	ErrEmailTaken              = New(http.StatusConflict, "EMAIL_TAKEN")
	ErrInvalidCredentials      = New(http.StatusUnauthorized, "INVALID_CREDENTIALS")
	ErrRateLimited             = New(http.StatusTooManyRequests, "RATE_LIMITED")
	ErrAccountDisabled         = New(http.StatusForbidden, "ACCOUNT_DISABLED")
	ErrCurrentPasswordInvalid  = New(http.StatusUnprocessableEntity, "CURRENT_PASSWORD_INVALID")
	ErrPasswordNotSet          = New(http.StatusConflict, "PASSWORD_NOT_SET")
	ErrGoogleTokenInvalid      = New(http.StatusUnauthorized, "GOOGLE_TOKEN_INVALID")
	ErrGoogleNotAllowedForRole = New(http.StatusForbidden, "GOOGLE_NOT_ALLOWED_FOR_ROLE")
	ErrGoogleAccountConflict   = New(http.StatusConflict, "GOOGLE_ACCOUNT_CONFLICT")
	ErrRefreshTokenInvalid     = New(http.StatusUnauthorized, "REFRESH_TOKEN_INVALID")
	ErrResetTokenInvalid       = New(http.StatusBadRequest, "RESET_TOKEN_INVALID")
	ErrUnauthorized            = New(http.StatusUnauthorized, "UNAUTHORIZED")
	ErrForbidden               = New(http.StatusForbidden, "FORBIDDEN")
	ErrTripNotFound            = New(http.StatusNotFound, "TRIP_NOT_FOUND")
	ErrTripNotBookable         = New(http.StatusConflict, "TRIP_NOT_BOOKABLE")
	ErrSeatsUnavailable        = New(http.StatusConflict, "SEATS_UNAVAILABLE")
	ErrHoldNotFound            = New(http.StatusNotFound, "HOLD_NOT_FOUND")
	ErrHoldExpired             = New(http.StatusConflict, "HOLD_EXPIRED")
	ErrBookingNotFound         = New(http.StatusNotFound, "BOOKING_NOT_FOUND")
	ErrOrderNotFound           = New(http.StatusNotFound, "ORDER_NOT_FOUND")
	ErrPendingBookingExists    = New(http.StatusConflict, "PENDING_BOOKING_EXISTS")
	ErrBookingNotPayable       = New(http.StatusConflict, "BOOKING_NOT_PAYABLE")
	ErrPaymentInProgress       = New(http.StatusConflict, "PAYMENT_IN_PROGRESS")
	ErrTicketsNotAvailable     = New(http.StatusConflict, "TICKETS_NOT_AVAILABLE")
	ErrInvalidSignature        = New(http.StatusUnauthorized, "INVALID_SIGNATURE")

	// ErrCancellationNotAllowed carries one CancellationBlockedOn field naming why.
	ErrCancellationNotAllowed        = New(http.StatusConflict, "CANCELLATION_NOT_ALLOWED")
	ErrCancellationRequiresRequest   = New(http.StatusConflict, "CANCELLATION_REQUIRES_REQUEST")
	ErrCancellationRequestExists     = New(http.StatusConflict, "CANCELLATION_REQUEST_EXISTS")
	ErrCancellationRequestNotPending = New(http.StatusConflict, "CANCELLATION_REQUEST_NOT_PENDING")
	ErrCancellationRequestNotFound   = New(http.StatusNotFound, "CANCELLATION_REQUEST_NOT_FOUND")

	ErrStaffNotFound        = New(http.StatusNotFound, "STAFF_NOT_FOUND")
	ErrStaffInactive        = New(http.StatusConflict, "STAFF_INACTIVE")
	ErrStationNotFound      = New(http.StatusNotFound, "STATION_NOT_FOUND")
	ErrStationNotAssignable = New(http.StatusConflict, "STATION_NOT_ASSIGNABLE")
	// ErrTripNotAssignable carries one TripNotAssignable field naming why.
	ErrTripNotAssignable = New(http.StatusConflict, "TRIP_NOT_ASSIGNABLE")

	ErrScheduleNotFound = New(http.StatusNotFound, "SCHEDULE_NOT_FOUND")
	// ErrScheduleBusConflict carries one ScheduleBusConflict field naming the
	// other slot.
	ErrScheduleBusConflict = New(http.StatusConflict, "SCHEDULE_BUS_CONFLICT")
	ErrRouteNotFound       = New(http.StatusNotFound, "ROUTE_NOT_FOUND")
	ErrRouteInactive       = New(http.StatusConflict, "ROUTE_INACTIVE")
	ErrBusNotFound         = New(http.StatusNotFound, "BUS_NOT_FOUND")
	ErrBusInactive         = New(http.StatusConflict, "BUS_INACTIVE")
	ErrTripBusOverlap      = New(http.StatusConflict, "TRIP_BUS_OVERLAP")

	// Trip operations (feature 20 part 2).
	ErrTripNotEditable = New(http.StatusConflict, "TRIP_NOT_EDITABLE")
	// ErrTripStatusInvalid carries one TripStatusStep field naming the steps allowed.
	ErrTripStatusInvalid  = New(http.StatusConflict, "TRIP_STATUS_INVALID")
	ErrTripNotCancellable = New(http.StatusConflict, "TRIP_NOT_CANCELLABLE")
	// ErrTripNotDeletable carries one TripNotDeletable field naming why.
	ErrTripNotDeletable = New(http.StatusConflict, "TRIP_NOT_DELETABLE")

	// Catalogue admin (stations and routes). ErrStationNameTaken carries one
	// NameTaken field; the NOT_* refusals and ErrRouteStationsLocked carry one
	// CatalogueBlocked field naming the reason.
	ErrStationNameTaken        = New(http.StatusConflict, "STATION_NAME_TAKEN")
	ErrStationNotDeactivatable = New(http.StatusConflict, "STATION_NOT_DEACTIVATABLE")
	ErrStationNotDeletable     = New(http.StatusConflict, "STATION_NOT_DELETABLE")
	ErrRouteExists             = New(http.StatusConflict, "ROUTE_EXISTS")
	ErrRouteStationInactive    = New(http.StatusConflict, "ROUTE_STATION_INACTIVE")
	ErrRouteNotDeactivatable   = New(http.StatusConflict, "ROUTE_NOT_DEACTIVATABLE")
	ErrRouteNotDeletable       = New(http.StatusConflict, "ROUTE_NOT_DELETABLE")
	ErrRouteStationsLocked     = New(http.StatusConflict, "ROUTE_STATIONS_LOCKED")

	// Bus admin (feature 17). ErrBusPlateTaken carries one PlateTaken field;
	// ErrBusLayoutLocked and ErrBusNotDeletable carry one CatalogueBlocked
	// field on "bus" naming the reason.
	ErrBusPlateTaken   = New(http.StatusConflict, "BUS_PLATE_TAKEN")
	ErrBusLayoutLocked = New(http.StatusConflict, "BUS_LAYOUT_LOCKED")
	ErrBusNotDeletable = New(http.StatusConflict, "BUS_NOT_DELETABLE")

	// Bus images. ErrBusImageLimit carries one LimitReached field on
	// "images", ErrBusImageInvalid one ContentMismatch field on "file".
	ErrBusImageLimit          = New(http.StatusConflict, "BUS_IMAGE_LIMIT")
	ErrBusImageNotFound       = New(http.StatusNotFound, "BUS_IMAGE_NOT_FOUND")
	ErrBusImageUploadNotFound = New(http.StatusConflict, "BUS_IMAGE_UPLOAD_NOT_FOUND")
	ErrBusImageInvalid        = New(http.StatusUnprocessableEntity, "BUS_IMAGE_INVALID")
	ErrStorageUnavailable     = New(http.StatusServiceUnavailable, "STORAGE_UNAVAILABLE")
)

// Required reports a missing field.
func Required(field string) FieldError { return FieldError{Field: field, Code: "REQUIRED"} }

// InvalidEmail reports a malformed email.
func InvalidEmail(field string) FieldError { return FieldError{Field: field, Code: "INVALID_EMAIL"} }

// TooShort reports a value shorter than min characters.
func TooShort(field string, min int) FieldError {
	return FieldError{Field: field, Code: "TOO_SHORT", Params: map[string]any{"min": min}}
}

// TooLong reports a value longer than max characters.
func TooLong(field string, max int) FieldError {
	return FieldError{Field: field, Code: "TOO_LONG", Params: map[string]any{"max": max}}
}

// InvalidValue reports any other invalid value.
func InvalidValue(field string) FieldError { return FieldError{Field: field, Code: "INVALID_VALUE"} }

// SameAsOrigin reports a destination equal to the origin.
func SameAsOrigin(field string) FieldError { return FieldError{Field: field, Code: "SAME_AS_ORIGIN"} }

// StationNotFound reports an unknown or inactive station.
func StationNotFound(field string) FieldError {
	return FieldError{Field: field, Code: "STATION_NOT_FOUND"}
}

// DateInPast reports a date before today in Bangkok.
func DateInPast(field string) FieldError { return FieldError{Field: field, Code: "DATE_IN_PAST"} }

// SeatCountMismatch reports a return leg whose seat count differs from the
// outbound leg's (expected).
func SeatCountMismatch(field string, expected int) FieldError {
	return FieldError{Field: field, Code: "SEAT_COUNT_MISMATCH", Params: map[string]any{"expected": expected}}
}

// InvalidReturnTrip reports a return leg that is not the reverse route of
// the outbound leg, departs before it arrives, or is the same trip.
func InvalidReturnTrip(field string) FieldError {
	return FieldError{Field: field, Code: "INVALID_RETURN_TRIP"}
}

// SeatNotFound reports seat numbers that do not exist on the trip's bus.
func SeatNotFound(field string, seatNos []string) FieldError {
	return FieldError{Field: field, Code: "SEAT_NOT_FOUND", Params: map[string]any{"seatNos": seatNos}}
}

// SeatUnavailable reports the seats of one trip that are held, booked or
// blocked.
func SeatUnavailable(field, tripID string, seatNos []string) FieldError {
	return FieldError{Field: field, Code: "SEAT_UNAVAILABLE", Params: map[string]any{"tripId": tripID, "seatNos": seatNos}}
}

// InvalidName reports a passenger name that fails the name rules.
func InvalidName(field string) FieldError { return FieldError{Field: field, Code: "INVALID_NAME"} }

// InvalidPhone reports a phone number that is not a Thai 9-10 digit number.
func InvalidPhone(field string) FieldError { return FieldError{Field: field, Code: "INVALID_PHONE"} }

// InvalidIDNumber reports an identity number that fails its document type's
// rules. The value itself is never echoed.
func InvalidIDNumber(field string) FieldError {
	return FieldError{Field: field, Code: "INVALID_ID_NUMBER"}
}

// SeatsMismatch reports passenger seats that do not match the hold's seats.
func SeatsMismatch(field string) FieldError { return FieldError{Field: field, Code: "SEATS_MISMATCH"} }

// PendingOrderExists points at the caller's pending order that blocks a new
// hold; references are its bookings' references in departure order. The
// client offers to replace it (replaceOrderId).
func PendingOrderExists(orderID string, references []string) FieldError {
	return FieldError{Field: "replaceOrderId", Code: "PENDING_BOOKING_EXISTS",
		Params: map[string]any{"orderId": orderID, "references": references}}
}

// PaymentInProgress points at the caller's pending order that has a payment
// attempt in flight, so a new hold cannot replace it; references are its
// bookings' references in departure order.
func PaymentInProgress(orderID string, references []string) FieldError {
	return FieldError{Field: "replaceOrderId", Code: "PAYMENT_IN_PROGRESS",
		Params: map[string]any{"orderId": orderID, "references": references}}
}

// CancellationBlockedOn says why a booking ("booking") or an unpaid order
// ("order") cannot be cancelled or a cancellation requested; reason is an
// enums.CancellationBlock value.
func CancellationBlockedOn(field, reason string) FieldError {
	return FieldError{Field: field, Code: "CANCELLATION_BLOCKED", Params: map[string]any{"reason": reason}}
}

// TripNotAssignable says why a trip cannot be assigned to a staff member;
// reason is cancelled, completed or past.
func TripNotAssignable(reason string) FieldError {
	return FieldError{Field: "trip", Code: "TRIP_NOT_ASSIGNABLE", Params: map[string]any{"reason": reason}}
}

// ScheduleBusConflict names the bus's other active slot that overlaps the one
// being saved. params holds scheduleId, origin, destination, departureTime,
// arrivalTime and weekdays.
func ScheduleBusConflict(params map[string]any) FieldError {
	return FieldError{Field: "busId", Code: "SCHEDULE_BUS_CONFLICT", Params: params}
}

// FieldLocked says the field cannot change while the trip has live business.
func FieldLocked(field string) FieldError { return FieldError{Field: field, Code: "FIELD_LOCKED"} }

// DateMoveLocked says the trip cannot move to another day while it has live
// business.
func DateMoveLocked(field string) FieldError {
	return FieldError{Field: field, Code: "DATE_MOVE_LOCKED"}
}

// BeforeHoldDeadline says the new departure falls before a live hold's
// deadline; deadline is that hold's latest expiry.
func BeforeHoldDeadline(field string, deadline time.Time) FieldError {
	return FieldError{Field: field, Code: "BEFORE_HOLD_DEADLINE", Params: map[string]any{"deadline": deadline.UTC().Format(time.RFC3339)}}
}

// ReturnOrder says a trip may not depart before the outbound leg of a booking
// arrives, or arrive after the return leg departs.
func ReturnOrder(field string) FieldError { return FieldError{Field: field, Code: "RETURN_ORDER"} }

// TripStatusStep says which status steps the trip may take; allowed holds the
// trip status values.
func TripStatusStep(allowed []string) FieldError {
	if allowed == nil {
		allowed = []string{}
	}
	return FieldError{Field: "status", Code: "TRIP_STATUS_STEP", Params: map[string]any{"allowed": allowed}}
}

// TripNotDeletable says why a trip cannot be deleted; reason is generated,
// has_bookings or held.
func TripNotDeletable(reason string) FieldError {
	return FieldError{Field: "trip", Code: "TRIP_NOT_DELETABLE", Params: map[string]any{"reason": reason}}
}

// UnknownSeat reports seat numbers the trip does not have (sorted).
func UnknownSeat(field string, seatNos []string) FieldError {
	return FieldError{Field: field, Code: "UNKNOWN_SEAT", Params: map[string]any{"seatNos": seatNos}}
}

// CatalogueBlocked says why a station, route or bus ("station" / "route" /
// "bus") cannot be deactivated, deleted, have its stations changed or (a
// bus) have its layout changed.
func CatalogueBlocked(field string, reason enums.CatalogueBlockReason) FieldError {
	return FieldError{Field: field, Code: "CATALOGUE_BLOCKED", Params: map[string]any{"reason": string(reason)}}
}

// NameTaken reports a name another row already uses.
func NameTaken(field string) FieldError { return FieldError{Field: field, Code: "NAME_TAKEN"} }

// PlateTaken reports a plate number another bus already uses.
func PlateTaken(field string) FieldError { return FieldError{Field: field, Code: "PLATE_TAKEN"} }

// RouteExists reports a route whose origin and destination pair is taken.
func RouteExists(field string) FieldError { return FieldError{Field: field, Code: "ROUTE_EXISTS"} }

// StationInactive reports an inactive station where an active one is needed.
func StationInactive(field string) FieldError {
	return FieldError{Field: field, Code: "STATION_INACTIVE"}
}

// UnsupportedType reports a content type that is not an accepted image type.
func UnsupportedType(field string) FieldError {
	return FieldError{Field: field, Code: "UNSUPPORTED_TYPE"}
}

// TooLarge reports a size over max bytes.
func TooLarge(field string, max int64) FieldError {
	return FieldError{Field: field, Code: "TOO_LARGE", Params: map[string]any{"max": max}}
}

// LimitReached reports a collection already holding max items.
func LimitReached(field string, max int) FieldError {
	return FieldError{Field: field, Code: "LIMIT_REACHED", Params: map[string]any{"max": max}}
}

// ContentMismatch reports a file whose bytes are not the declared image type.
func ContentMismatch(field string) FieldError {
	return FieldError{Field: field, Code: "CONTENT_MISMATCH"}
}
