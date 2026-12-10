package apperror_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
)

func TestAppError_IsMatchesWrappedSentinel(t *testing.T) {
	if !errors.Is(fmt.Errorf("x: %w", apperror.ErrEmailTaken), apperror.ErrEmailTaken) {
		t.Fatal("wrapped sentinel should match")
	}
	if errors.Is(apperror.ErrEmailTaken, apperror.ErrForbidden) {
		t.Fatal("different codes must not match")
	}
}

func TestAppError_IsMatchesCopyByCode(t *testing.T) {
	cp := apperror.New(409, "EMAIL_TAKEN")
	if !errors.Is(cp, apperror.ErrEmailTaken) {
		t.Fatal("same code should match")
	}
}

func TestInternal_DoesNotMutateSentinelsAndWraps(t *testing.T) {
	cause := errors.New("db")
	e := apperror.Internal(cause)
	if e.Status != 500 || e.Code != "INTERNAL_SERVER_ERROR" || !errors.Is(e, cause) {
		t.Fatalf("bad internal: %+v", e)
	}
}

func TestFieldHelpers(t *testing.T) {
	f := apperror.TooShort("password", 8)
	if f.Field != "password" || f.Code != "TOO_SHORT" || f.Params["min"] != 8 {
		t.Fatalf("%+v", f)
	}
	v := apperror.Validation(apperror.Required("name"))
	if v.Status != 400 || v.Code != "VALIDATION_FAILED" || len(v.Fields) != 1 {
		t.Fatalf("%+v", v)
	}
	if apperror.TooLong("n", 5).Params["max"] != 5 || apperror.InvalidEmail("e").Code != "INVALID_EMAIL" || apperror.InvalidValue("e").Code != "INVALID_VALUE" {
		t.Fatal("helpers")
	}
}

func TestPaymentErrors(t *testing.T) {
	for _, c := range []struct {
		e      *apperror.AppError
		status int
		code   string
	}{
		{apperror.ErrBookingNotPayable, 409, "BOOKING_NOT_PAYABLE"},
		{apperror.ErrPaymentInProgress, 409, "PAYMENT_IN_PROGRESS"},
		{apperror.ErrInvalidSignature, 401, "INVALID_SIGNATURE"},
		{apperror.ErrTicketsNotAvailable, 409, "TICKETS_NOT_AVAILABLE"},
	} {
		if c.e.Status != c.status || c.e.Code != c.code {
			t.Fatalf("%+v", c.e)
		}
	}
	f := apperror.PaymentInProgress("o1", []string{"AAAAAA", "BBBBBB"})
	if refs, _ := f.Params["references"].([]string); f.Field != "replaceOrderId" || f.Code != "PAYMENT_IN_PROGRESS" ||
		f.Params["orderId"] != "o1" || !slices.Equal(refs, []string{"AAAAAA", "BBBBBB"}) {
		t.Fatalf("%+v", f)
	}
}

func TestOrderErrors(t *testing.T) {
	if e := apperror.ErrOrderNotFound; e.Status != 404 || e.Code != "ORDER_NOT_FOUND" {
		t.Fatalf("%+v", e)
	}
	f := apperror.PendingOrderExists("o1", []string{"AAAAAA", "BBBBBB"})
	if refs, _ := f.Params["references"].([]string); f.Field != "replaceOrderId" || f.Code != "PENDING_BOOKING_EXISTS" ||
		f.Params["orderId"] != "o1" || !slices.Equal(refs, []string{"AAAAAA", "BBBBBB"}) || len(f.Params) != 2 {
		t.Fatalf("%+v", f)
	}
}

func TestCancellationErrors(t *testing.T) {
	for _, c := range []struct {
		e      *apperror.AppError
		status int
		code   string
	}{
		{apperror.ErrCancellationNotAllowed, 409, "CANCELLATION_NOT_ALLOWED"},
		{apperror.ErrCancellationRequiresRequest, 409, "CANCELLATION_REQUIRES_REQUEST"},
		{apperror.ErrCancellationRequestExists, 409, "CANCELLATION_REQUEST_EXISTS"},
		{apperror.ErrCancellationRequestNotPending, 409, "CANCELLATION_REQUEST_NOT_PENDING"},
		{apperror.ErrCancellationRequestNotFound, 404, "CANCELLATION_REQUEST_NOT_FOUND"},
	} {
		if c.e.Status != c.status || c.e.Code != c.code {
			t.Fatalf("%+v", c.e)
		}
	}
	f := apperror.CancellationBlockedOn("booking", "past_cutoff")
	if f.Field != "booking" || f.Code != "CANCELLATION_BLOCKED" || f.Params["reason"] != "past_cutoff" {
		t.Fatalf("%+v", f)
	}
	f = apperror.CancellationBlockedOn("order", "payment_in_progress")
	if f.Field != "order" || f.Code != "CANCELLATION_BLOCKED" || f.Params["reason"] != "payment_in_progress" {
		t.Fatalf("%+v", f)
	}
}

func TestScheduleErrors(t *testing.T) {
	for _, c := range []struct {
		e      *apperror.AppError
		status int
		code   string
	}{
		{apperror.ErrScheduleNotFound, 404, "SCHEDULE_NOT_FOUND"},
		{apperror.ErrScheduleBusConflict, 409, "SCHEDULE_BUS_CONFLICT"},
		{apperror.ErrRouteNotFound, 404, "ROUTE_NOT_FOUND"},
		{apperror.ErrRouteInactive, 409, "ROUTE_INACTIVE"},
		{apperror.ErrBusNotFound, 404, "BUS_NOT_FOUND"},
		{apperror.ErrBusInactive, 409, "BUS_INACTIVE"},
		{apperror.ErrTripBusOverlap, 409, "TRIP_BUS_OVERLAP"},
	} {
		if c.e.Status != c.status || c.e.Code != c.code {
			t.Errorf("%s = %d %s, want %d %s", c.code, c.e.Status, c.e.Code, c.status, c.code)
		}
	}
	f := apperror.ScheduleBusConflict(map[string]any{"scheduleId": "X"})
	if f.Field != "busId" || f.Code != "SCHEDULE_BUS_CONFLICT" || f.Params["scheduleId"] != "X" {
		t.Fatalf("%+v", f)
	}
}

func TestTripOpsErrors(t *testing.T) {
	for _, c := range []struct {
		e      *apperror.AppError
		status int
		code   string
	}{
		{apperror.ErrTripNotEditable, 409, "TRIP_NOT_EDITABLE"},
		{apperror.ErrTripStatusInvalid, 409, "TRIP_STATUS_INVALID"},
		{apperror.ErrTripNotCancellable, 409, "TRIP_NOT_CANCELLABLE"},
		{apperror.ErrTripNotDeletable, 409, "TRIP_NOT_DELETABLE"},
	} {
		if c.e.Status != c.status || c.e.Code != c.code {
			t.Errorf("%s = %d %s", c.code, c.e.Status, c.e.Code)
		}
	}
	for _, f := range []struct {
		got         apperror.FieldError
		field, code string
	}{
		{apperror.FieldLocked("busId"), "busId", "FIELD_LOCKED"},
		{apperror.DateMoveLocked("departureAt"), "departureAt", "DATE_MOVE_LOCKED"},
		{apperror.ReturnOrder("arrivalAt"), "arrivalAt", "RETURN_ORDER"},
	} {
		if f.got.Field != f.field || f.got.Code != f.code {
			t.Errorf("%+v", f.got)
		}
	}
	d := time.Date(2026, 12, 10, 1, 0, 0, 0, time.UTC)
	if f := apperror.BeforeHoldDeadline("departureAt", d); f.Code != "BEFORE_HOLD_DEADLINE" || f.Params["deadline"] != "2026-12-10T01:00:00Z" {
		t.Errorf("%+v", f)
	}
	if f := apperror.TripStatusStep([]string{"departed"}); f.Field != "status" || f.Code != "TRIP_STATUS_STEP" || f.Params["allowed"].([]string)[0] != "departed" {
		t.Errorf("%+v", f)
	}
	if f := apperror.TripNotDeletable("held"); f.Code != "TRIP_NOT_DELETABLE" || f.Params["reason"] != "held" {
		t.Errorf("%+v", f)
	}
}

func TestRateLimited(t *testing.T) {
	e := apperror.RateLimited(90 * time.Second)
	if e.Status != 429 || e.Code != "RATE_LIMITED" || e.RetryAfter != 90*time.Second || !errors.Is(e, apperror.ErrRateLimited) {
		t.Fatalf("%+v", e)
	}
	if apperror.ErrRateLimited.RetryAfter != 0 {
		t.Fatal("RateLimited mutated the sentinel")
	}
}
