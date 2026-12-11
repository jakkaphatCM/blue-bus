package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// AdminBookingFilter narrows the Admin booking list. Zero values filter
// nothing.
type AdminBookingFilter struct {
	// Q is matched against the reference (exactly, any case), passenger
	// names, the account's name and email and the contact email (as
	// substrings, % _ and \ taken literally). Trimmed; "" is no search.
	Q             string
	Status        *enums.AdminBookingStatus
	PaymentStatus *enums.PaymentStatus
	// TripPublicID is the booking's trip; "" is any. An unknown ID matches nothing.
	TripPublicID string
	// From and To bound the trip's departure: From inclusive, To exclusive
	// (Bangkok midnights; the caller passes the day after an inclusive to).
	From, To *time.Time
}

// AdminBookingRow is one booking of the Admin list with its customer, trip
// aggregates and derived columns.
type AdminBookingRow struct {
	models.Booking
	CustomerName  string `gorm:"column:customer_name"`
	CustomerEmail string `gorm:"column:customer_email"`
	// ShownPaymentStatus is ShownPaymentStatusSQL at now.
	ShownPaymentStatus enums.PaymentStatus `gorm:"column:shown_payment_status"`
	FirstDepartureAt   time.Time           `gorm:"column:first_departure_at"`
	LastArrivalAt      time.Time           `gorm:"column:last_arrival_at"`
	// MatchedPassenger is the lowest-position passenger whose name matched Q
	// and differs from the account name; nil without Q.
	MatchedPassenger *string `gorm:"column:matched_passenger"`
	// HasPendingRequest is a cancellation request still pending at now (the
	// CancellationRequest.ShownStatus rule, as PendingBookingIDs).
	HasPendingRequest bool `gorm:"column:has_pending_request"`
}

// ShownPaymentStatusSQL is the SQL of models.ShownPaymentStatus for the
// booking aliased "bookings" at @now; the two must agree, branch by branch
// (an integration test pins it). The newest attempt is the PaymentRepository
// ListByOrder order (created_at DESC, id DESC), and an order is expired at now
// as Order.StatusAt has it (expires_at <= now).
const ShownPaymentStatusSQL = `CASE
	WHEN EXISTS (SELECT 1 FROM booking_refunds br WHERE br.booking_id = bookings.id) THEN 'refunded'
	WHEN EXISTS (SELECT 1 FROM payments p WHERE p.order_id = bookings.order_id AND p.status = 'succeeded') THEN 'succeeded'
	WHEN EXISTS (SELECT 1 FROM payments p WHERE p.order_id = bookings.order_id AND p.status = 'refunded') THEN 'refunded'
	WHEN EXISTS (SELECT 1 FROM payments p WHERE p.order_id = bookings.order_id AND p.status = 'refund_required') THEN 'refund_required'
	WHEN EXISTS (SELECT 1 FROM orders o WHERE o.id = bookings.order_id
		AND (o.status IN ('expired', 'cancelled') OR (o.status = 'pending_payment' AND o.expires_at <= @now))) THEN 'expired'
	WHEN (SELECT p.status FROM payments p WHERE p.order_id = bookings.order_id
		ORDER BY p.created_at DESC, p.id DESC LIMIT 1) = 'failed' THEN 'failed'
	ELSE 'pending'
END`

// adminStatusPredicates is the shown status of the Admin filter: StatusAt
// (expires_at <= now is expired) with a confirmed booking whose last arrival
// is at or before now as travelled, the My Booking rule of upcomingPredicate.
// It must agree with usecase adminBookingStatus, the Go definition;
// TestAdminBookingStatusSQL_AgreesWithGo pins the two together.
var adminStatusPredicates = map[enums.AdminBookingStatus]string{
	enums.AdminBookingStatusPendingPayment: `bookings.status = 'pending_payment' AND bookings.expires_at > @now`,
	enums.AdminBookingStatusExpired: `(bookings.status = 'expired'
		OR (bookings.status = 'pending_payment' AND bookings.expires_at <= @now))`,
	enums.AdminBookingStatusConfirmed: `bookings.status = 'confirmed' AND agg.last_arrival_at > @now`,
	enums.AdminBookingStatusTravelled: `bookings.status = 'confirmed' AND agg.last_arrival_at <= @now`,
	enums.AdminBookingStatusCancelled: `bookings.status = 'cancelled'`,
}

// adminSearchPredicate is the Q match; @like is the escaped '%q%'.
const adminSearchPredicate = `(bookings.reference = upper(@q)
	OR users.name ILIKE @like ESCAPE '\'
	OR users.email ILIKE @like ESCAPE '\'
	OR bookings.contact_email ILIKE @like ESCAPE '\'
	OR EXISTS (SELECT 1 FROM booking_passengers bp
		WHERE bp.booking_id = bookings.id AND bp.full_name ILIKE @like ESCAPE '\'))`

const adminMatchedPassenger = `(SELECT bp.full_name FROM booking_passengers bp
	WHERE bp.booking_id = bookings.id AND bp.full_name ILIKE @like ESCAPE '\' AND bp.full_name <> users.name
	ORDER BY bp.position LIMIT 1)`

// adminPendingRequest agrees with CancellationRequestRepository.PendingBookingIDs.
const adminPendingRequest = `EXISTS (SELECT 1 FROM cancellation_requests cr
	WHERE cr.booking_id = bookings.id AND cr.status = 'pending' AND agg.first_departure_at > @now)`

// likeContains is the ILIKE pattern that finds q anywhere, with the LIKE
// metacharacters of q taken literally (ESCAPE '\').
func likeContains(q string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q) + "%"
}

func (r *bookingRepository) adminScope(ctx context.Context, f AdminBookingFilter, now time.Time) (*gorm.DB, []any) {
	q := strings.TrimSpace(f.Q)
	args := []any{sql.Named("now", now), sql.Named("q", q), sql.Named("like", likeContains(q))}
	db := r.db.Conn(ctx).Table("bookings").
		Joins(bookingAggregateJoin).
		Joins("JOIN users ON users.id = bookings.user_id")
	if q != "" {
		db = db.Where(adminSearchPredicate, args...)
	}
	if f.Status != nil {
		pred, ok := adminStatusPredicates[*f.Status]
		switch {
		case !ok:
			db = db.Where("false") // not a shown status: matches nothing
		case strings.Contains(pred, "@now"):
			db = db.Where(pred, sql.Named("now", now))
		default:
			// gorm appends args to a condition with no placeholder.
			db = db.Where(pred)
		}
	}
	if f.PaymentStatus != nil {
		db = db.Where("("+ShownPaymentStatusSQL+") = @ps", append(args, sql.Named("ps", string(*f.PaymentStatus)))...)
	}
	if f.TripPublicID != "" {
		db = db.Where(`EXISTS (SELECT 1 FROM booking_items bi JOIN trips t ON t.id = bi.trip_id
			WHERE bi.booking_id = bookings.id AND t.public_id = @trip)`, sql.Named("trip", f.TripPublicID))
	}
	if f.From != nil {
		db = db.Where("agg.first_departure_at >= @from", sql.Named("from", *f.From))
	}
	if f.To != nil {
		db = db.Where("agg.first_departure_at < @to", sql.Named("to", *f.To))
	}
	return db, args
}

// AdminList pages the bookings matching f at now, newest created first, then
// by id. No lock: run it with AdminCount in one InReadSnapshot.
func (r *bookingRepository) AdminList(ctx context.Context, f AdminBookingFilter, now time.Time, limit, offset int) ([]AdminBookingRow, error) {
	db, args := r.adminScope(ctx, f, now)
	matched := "NULL::text"
	if strings.TrimSpace(f.Q) != "" {
		matched = adminMatchedPassenger
	}
	var out []AdminBookingRow
	err := db.Select(`bookings.*, users.name AS customer_name, users.email AS customer_email,
		agg.first_departure_at, agg.last_arrival_at,
		(`+ShownPaymentStatusSQL+`) AS shown_payment_status,
		`+matched+` AS matched_passenger,
		`+adminPendingRequest+` AS has_pending_request`, args...).
		Order("bookings.created_at DESC, bookings.id DESC").
		Limit(limit).Offset(offset).
		Scan(&out).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// AdminCount counts the bookings AdminList pages.
func (r *bookingRepository) AdminCount(ctx context.Context, f AdminBookingFilter, now time.Time) (int64, error) {
	db, _ := r.adminScope(ctx, f, now)
	var n int64
	if err := db.Count(&n).Error; err != nil {
		return 0, mapErr(err)
	}
	return n, nil
}

// AdminBookingSummary counts the bookings of an AdminBookingFilter (its
// Status ignored) in total and per shown status. ByStatus always holds all
// five statuses, zero when none.
type AdminBookingSummary struct {
	Total    int64
	ByStatus map[enums.AdminBookingStatus]int64
}

// adminSummaryStatuses fixes the column order of AdminSummary's one query.
var adminSummaryStatuses = []enums.AdminBookingStatus{
	enums.AdminBookingStatusPendingPayment, enums.AdminBookingStatusConfirmed,
	enums.AdminBookingStatusTravelled, enums.AdminBookingStatusCancelled, enums.AdminBookingStatusExpired,
}

// AdminSummary counts the bookings matching f at now, per shown status, on
// the same scope as AdminList and AdminCount (so each count equals AdminCount
// with that Status). f.Status is ignored. No lock.
func (r *bookingRepository) AdminSummary(ctx context.Context, f AdminBookingFilter, now time.Time) (AdminBookingSummary, error) {
	f.Status = nil
	db, _ := r.adminScope(ctx, f, now)
	cols := []string{"count(*) AS total"}
	for i, s := range adminSummaryStatuses {
		cols = append(cols, fmt.Sprintf("count(*) FILTER (WHERE %s) AS c%d", adminStatusPredicates[s], i))
	}
	// One named @now serves every predicate; no other arg may follow it.
	var row []int64
	rows, err := db.Select(strings.Join(cols, ", "), sql.Named("now", now)).Rows()
	if err != nil {
		return AdminBookingSummary{}, mapErr(err)
	}
	defer func() { _ = rows.Close() }()
	row = make([]int64, len(cols))
	ptrs := make([]any, len(cols))
	for i := range row {
		ptrs[i] = &row[i]
	}
	if rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return AdminBookingSummary{}, mapErr(err)
		}
	}
	if err := rows.Err(); err != nil {
		return AdminBookingSummary{}, mapErr(err)
	}
	out := AdminBookingSummary{Total: row[0], ByStatus: make(map[enums.AdminBookingStatus]int64, len(adminSummaryStatuses))}
	for i, s := range adminSummaryStatuses {
		out.ByStatus[s] = row[i+1]
	}
	return out, nil
}

// Revenue is the sum of confirmed and completed bookings' totals by
// confirmed_at in [from, to); the bookings' own totals, never the order's.
func (r *bookingRepository) Revenue(ctx context.Context, from, to *time.Time) (decimal.Decimal, error) {
	db := r.db.Conn(ctx).Table("bookings").
		Where("bookings.status IN ?", []string{string(enums.BookingStatusConfirmed), string(enums.BookingStatusCompleted)})
	if from != nil {
		db = db.Where("bookings.confirmed_at >= ?", *from)
	}
	if to != nil {
		db = db.Where("bookings.confirmed_at < ?", *to)
	}
	var sum decimal.Decimal
	if err := db.Select("COALESCE(SUM(bookings.total), 0)").Scan(&sum).Error; err != nil {
		return decimal.Zero, mapErr(err)
	}
	return sum, nil
}
