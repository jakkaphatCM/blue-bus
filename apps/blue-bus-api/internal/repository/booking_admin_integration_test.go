//go:build integration

package repository_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/testsupport"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

// adminFixture builds bookings for the Admin list tests.
type adminFixture struct {
	t   *testing.T
	db  *repo.DB
	cat *testsupport.Catalogue
	seq int
}

func newAdminFixture(t *testing.T) (*adminFixture, repository.BookingRepository) {
	db, _ := setup(t)
	return &adminFixture{t: t, db: db, cat: testsupport.NewCatalogue(t, db)}, repository.NewBookingRepository(db)
}

// user inserts a customer with that account name (a fresh email when email is "").
func (f *adminFixture) user(name, email string) *models.User {
	f.t.Helper()
	f.seq++
	if email == "" {
		email = fmt.Sprintf("admin-list-%d@example.com", f.seq)
	}
	u := newUser(f.t, f.db, email)
	mustExec(f.t, f.db, "UPDATE users SET name = ? WHERE id = ?", name, u.ID)
	u.Name = name
	return u
}

// booking inserts a one-booking order of the booking status's order status
// (orderStatusFor) for u, one passenger, on a new trip [dep, dep+2h].
func (f *adminFixture) booking(u *models.User, ref string, status enums.BookingStatus, expiresAt, dep time.Time) *models.Booking {
	f.t.Helper()
	return bookingWithLeg(f.t, f.db, f.cat, u.ID, ref, status, expiresAt, time.Time{}, 1,
		legSpec{f.cat.RouteAB, dep, dep.Add(2 * time.Hour)})
}

// inOrder inserts a booking of o with one passenger per name, on a new trip [dep, dep+2h].
func (f *adminFixture) inOrder(o *models.Order, ref string, status enums.BookingStatus, createdAt, dep time.Time, names ...string) *models.Booking {
	f.t.Helper()
	b := bookingInOrder(f.t, f.db, f.cat, o, ref, status, createdAt, max(len(names), 1),
		legSpec{f.cat.RouteAB, dep, dep.Add(2 * time.Hour)})
	for i, n := range names {
		mustExec(f.t, f.db, "UPDATE booking_passengers SET full_name = ? WHERE booking_id = ? AND position = ?", n, b.ID, i+1)
	}
	return b
}

// attempt inserts a payment attempt on o with the given stored status.
func (f *adminFixture) attempt(o *models.Order, status enums.PaymentStatus, createdAt time.Time) *models.Payment {
	f.t.Helper()
	p := newPayment(o.ID, o.UserID, id.New(), createdAt)
	p.Status, p.CreatedAt = status, createdAt
	if err := repository.NewPaymentRepository(f.db).Create(f.t.Context(), p); err != nil {
		f.t.Fatalf("payment: %v", err)
	}
	return p
}

func (f *adminFixture) tripOf(b *models.Booking) models.Trip {
	f.t.Helper()
	var tr models.Trip
	if err := f.db.Conn(f.t.Context()).
		Where("id = (SELECT trip_id FROM booking_items WHERE booking_id = ? LIMIT 1)", b.ID).
		First(&tr).Error; err != nil {
		f.t.Fatalf("trip of %s: %v", b.Reference, err)
	}
	return tr
}

func adminList(t *testing.T, r repository.BookingRepository, f repository.AdminBookingFilter, now time.Time) []repository.AdminBookingRow {
	t.Helper()
	rows, err := r.AdminList(t.Context(), f, now, 100, 0)
	if err != nil {
		t.Fatalf("AdminList %+v: %v", f, err)
	}
	n, err := r.AdminCount(t.Context(), f, now)
	if err != nil {
		t.Fatalf("AdminCount %+v: %v", f, err)
	}
	if n != int64(len(rows)) {
		t.Fatalf("AdminCount %+v = %d, AdminList gave %d rows", f, n, len(rows))
	}
	return rows
}

func sortedRefs(rows []repository.AdminBookingRow) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Reference)
	}
	slices.Sort(out)
	return out
}

func TestShownPaymentStatusSQL_AgreesWithGo(t *testing.T) {
	f, r := newAdminFixture(t)
	ctx := t.Context()
	now := time.Now().UTC().Truncate(time.Microsecond)
	dep := now.Add(48 * time.Hour)
	ago := func(m int) time.Time { return now.Add(-time.Duration(m) * time.Minute) }
	order := func(status enums.OrderStatus, expiresAt time.Time) *models.Order {
		return newOrder(t, f.db, f.user("Pay Case", "").ID, status, expiresAt)
	}

	// One case per branch of models.ShownPaymentStatus, in its order.
	type payCase struct {
		name string
		b    *models.Booking
		want enums.PaymentStatus
	}
	var cases []payCase

	// Booking refund: a round trip whose first booking was refunded on its
	// own; the other booking of the order still reads succeeded.
	paid := order(enums.OrderStatusPaid, ago(30))
	refundedLeg := f.inOrder(paid, "PAY001", enums.BookingStatusCancelled, time.Time{}, dep)
	keptLeg := f.inOrder(paid, "PAY002", enums.BookingStatusConfirmed, time.Time{}, dep.Add(24*time.Hour))
	pay := f.attempt(paid, enums.PaymentStatusSucceeded, ago(40))
	mustExec(t, f.db, "INSERT INTO booking_refunds (booking_id, payment_id, amount) VALUES (?, ?, 650)", refundedLeg.ID, pay.ID)
	cases = append(cases, payCase{"booking refund", refundedLeg, enums.PaymentStatusRefunded},
		payCase{"other booking of a refunded round trip", keptLeg, enums.PaymentStatusSucceeded})

	// Any succeeded attempt, even after a failed one.
	o := order(enums.OrderStatusPaid, ago(30))
	f.attempt(o, enums.PaymentStatusFailed, ago(45))
	f.attempt(o, enums.PaymentStatusSucceeded, ago(40))
	cases = append(cases, payCase{"succeeded", f.inOrder(o, "PAY003", enums.BookingStatusConfirmed, time.Time{}, dep), enums.PaymentStatusSucceeded})

	// Any refunded attempt (a late success on a cancelled order).
	o = order(enums.OrderStatusCancelled, ago(30))
	f.attempt(o, enums.PaymentStatusRefunded, ago(40))
	f.attempt(o, enums.PaymentStatusFailed, ago(35))
	cases = append(cases, payCase{"refunded attempt", f.inOrder(o, "PAY004", enums.BookingStatusCancelled, time.Time{}, dep), enums.PaymentStatusRefunded})

	// Any refund_required attempt.
	o = order(enums.OrderStatusExpired, ago(30))
	f.attempt(o, enums.PaymentStatusRefundRequired, ago(40))
	cases = append(cases, payCase{"refund required", f.inOrder(o, "PAY005", enums.BookingStatusExpired, time.Time{}, dep), enums.PaymentStatusRefundRequired})

	// Order expired or cancelled at now.
	o = order(enums.OrderStatusPendingPayment, ago(1))
	cases = append(cases, payCase{"pending order past its deadline, no attempts", f.inOrder(o, "PAY006", enums.BookingStatusPendingPayment, time.Time{}, dep), enums.PaymentStatusExpired})
	o = order(enums.OrderStatusPendingPayment, now)
	f.attempt(o, enums.PaymentStatusFailed, ago(2))
	cases = append(cases, payCase{"deadline equal to now beats a failed attempt", f.inOrder(o, "PAY007", enums.BookingStatusPendingPayment, time.Time{}, dep), enums.PaymentStatusExpired})
	o = order(enums.OrderStatusExpired, ago(30))
	f.attempt(o, enums.PaymentStatusPending, ago(40))
	cases = append(cases, payCase{"stored expired order with a pending attempt", f.inOrder(o, "PAY008", enums.BookingStatusExpired, time.Time{}, dep), enums.PaymentStatusExpired})
	o = order(enums.OrderStatusCancelled, ago(30))
	cases = append(cases, payCase{"cancelled order", f.inOrder(o, "PAY009", enums.BookingStatusCancelled, time.Time{}, dep), enums.PaymentStatusExpired})

	// Newest attempt failed, before the deadline.
	o = order(enums.OrderStatusPendingPayment, now.Add(10*time.Minute))
	f.attempt(o, enums.PaymentStatusFailed, ago(3))
	f.attempt(o, enums.PaymentStatusFailed, ago(2))
	cases = append(cases, payCase{"newest attempt failed", f.inOrder(o, "PAY010", enums.BookingStatusPendingPayment, time.Time{}, dep), enums.PaymentStatusFailed})

	// Otherwise pending.
	o = order(enums.OrderStatusPendingPayment, now.Add(10*time.Minute))
	f.attempt(o, enums.PaymentStatusFailed, ago(3))
	f.attempt(o, enums.PaymentStatusPending, ago(2))
	cases = append(cases, payCase{"newest attempt pending after a failed one", f.inOrder(o, "PAY011", enums.BookingStatusPendingPayment, time.Time{}, dep), enums.PaymentStatusPending})
	o = order(enums.OrderStatusPendingPayment, now.Add(10*time.Minute))
	cases = append(cases, payCase{"no attempts before the deadline", f.inOrder(o, "PAY012", enums.BookingStatusPendingPayment, time.Time{}, dep), enums.PaymentStatusPending})

	// The Go rule, at the same now.
	goStatus := map[uint]enums.PaymentStatus{}
	for _, c := range cases {
		var ord models.Order
		if err := f.db.Conn(ctx).First(&ord, c.b.OrderID).Error; err != nil {
			t.Fatal(err)
		}
		ps, err := repository.NewPaymentRepository(f.db).ListByOrder(ctx, ord.ID)
		if err != nil {
			t.Fatal(err)
		}
		refunded := countRows(t, f.db, "SELECT count(*) FROM booking_refunds WHERE booking_id = ?", c.b.ID) > 0
		got := models.ShownPaymentStatus(ord, ps, refunded, now)
		if got != c.want {
			t.Fatalf("%s: Go rule = %s, fixture meant %s", c.name, got, c.want)
		}
		goStatus[c.b.ID] = got
	}

	all := []enums.PaymentStatus{enums.PaymentStatusPending, enums.PaymentStatusFailed, enums.PaymentStatusSucceeded,
		enums.PaymentStatusRefundRequired, enums.PaymentStatusRefunded, enums.PaymentStatusExpired}
	for _, ps := range all {
		rows := adminList(t, r, repository.AdminBookingFilter{PaymentStatus: &ps}, now)
		got := map[uint]bool{}
		for _, row := range rows {
			got[row.ID] = true
			if row.ShownPaymentStatus != ps {
				t.Errorf("filter %s: row %s shows %s", ps, row.Reference, row.ShownPaymentStatus)
			}
		}
		for _, c := range cases {
			if want := goStatus[c.b.ID] == ps; got[c.b.ID] != want {
				t.Errorf("filter %s: %s (%s) listed = %v, want %v", ps, c.name, c.b.Reference, got[c.b.ID], want)
			}
		}
	}

	// Unfiltered, every row carries the Go status.
	for _, row := range adminList(t, r, repository.AdminBookingFilter{}, now) {
		if row.ShownPaymentStatus != goStatus[row.ID] {
			t.Errorf("%s: SQL %s, Go %s", row.Reference, row.ShownPaymentStatus, goStatus[row.ID])
		}
	}
}

func TestAdminList_StatusFilter(t *testing.T) {
	f, r := newAdminFixture(t)
	now := fixedNow
	ahead := now.Add(24 * time.Hour)

	pending := f.booking(f.user("A", ""), "STA001", enums.BookingStatusPendingPayment, now.Add(5*time.Minute), ahead)
	lapsed := f.booking(f.user("B", ""), "STA002", enums.BookingStatusPendingPayment, now.Add(-time.Minute), ahead)
	atDeadline := f.booking(f.user("C", ""), "STA003", enums.BookingStatusPendingPayment, now, ahead)
	storedExpired := f.booking(f.user("D", ""), "STA004", enums.BookingStatusExpired, now.Add(-time.Hour), ahead)
	u := f.user("E", "")
	confirmed := f.booking(u, "STA005", enums.BookingStatusConfirmed, now.Add(-time.Hour), ahead)
	// Arrives exactly at now: travelled (arrival <= now).
	travelled := f.booking(u, "STA006", enums.BookingStatusConfirmed, now.Add(-72*time.Hour), now.Add(-2*time.Hour))
	cancelled := f.booking(u, "STA007", enums.BookingStatusCancelled, now.Add(-time.Hour), ahead)

	for _, c := range []struct {
		status enums.AdminBookingStatus
		want   []*models.Booking
	}{
		{enums.AdminBookingStatusPendingPayment, []*models.Booking{pending}},
		{enums.AdminBookingStatusExpired, []*models.Booking{lapsed, atDeadline, storedExpired}},
		{enums.AdminBookingStatusConfirmed, []*models.Booking{confirmed}},
		{enums.AdminBookingStatusTravelled, []*models.Booking{travelled}},
		{enums.AdminBookingStatusCancelled, []*models.Booking{cancelled}},
	} {
		var want []string
		for _, b := range c.want {
			want = append(want, b.Reference)
		}
		slices.Sort(want)
		if got := sortedRefs(adminList(t, r, repository.AdminBookingFilter{Status: &c.status}, now)); !slices.Equal(got, want) {
			t.Errorf("status %s = %v, want %v", c.status, got, want)
		}
	}
	if got := adminList(t, r, repository.AdminBookingFilter{}, now); len(got) != 7 {
		t.Errorf("no filter = %d rows, want 7", len(got))
	}
}

func TestAdminList_Search(t *testing.T) {
	f, r := newAdminFixture(t)
	now := fixedNow
	dep := now.Add(24 * time.Hour)
	paidOrder := func(u *models.User) *models.Order {
		return newOrder(t, f.db, u.ID, enums.OrderStatusPaid, now.Add(-time.Hour))
	}

	somchai := f.user("Somchai Jaidee", "somchai.j@example.com")
	bx := f.inOrder(paidOrder(somchai), "BX7K2M", enums.BookingStatusConfirmed, time.Time{}, dep, "Somchai Jaidee", "Malee Srisuk")
	kanya := f.user("Kanya Wong", "kanya.w@example.com")
	kw := f.inOrder(paidOrder(kanya), "KANYA1", enums.BookingStatusConfirmed, time.Time{}, dep, "Kanya Wong")
	third := f.user("Third Person", "third@example.com")
	desk := f.inOrder(paidOrder(third), "CNTCT1", enums.BookingStatusConfirmed, time.Time{}, dep, "Room 500", "axb")
	mustExec(t, f.db, "UPDATE bookings SET contact_email = 'front.desk@hotel.test' WHERE id = ?", desk.ID)
	fourth := f.user("Fourth Person", "fourth@example.com")
	literal := f.inOrder(paidOrder(fourth), "LITRL1", enums.BookingStatusConfirmed, time.Time{}, dep, "Promo 50% off", "a_b")
	fifth := f.user("Fifth Person", "fifth@example.com")
	slash := f.inOrder(paidOrder(fifth), "BSLSH1", enums.BookingStatusConfirmed, time.Time{}, dep, `back\slash`)

	for _, c := range []struct {
		name, q string
		want    *models.Booking
		matched *string
	}{
		{"reference, any case", "bx7k2m", bx, nil},
		{"partial passenger name", "malee", bx, ptr("Malee Srisuk")},
		{"account name; the matching passenger is the holder", "somchai", bx, nil},
		{"partial account email, trimmed", "  kanya.w@  ", kw, nil},
		{"contact email", "front.desk", desk, nil},
		{"percent is literal", "50%", literal, ptr("Promo 50% off")},
		{"underscore is literal", "a_b", literal, ptr("a_b")},
		{"backslash is literal", `k\s`, slash, ptr(`back\slash`)},
	} {
		rows := adminList(t, r, repository.AdminBookingFilter{Q: c.q}, now)
		if len(rows) != 1 || rows[0].ID != c.want.ID {
			t.Errorf("%s: q %q = %v, want [%s]", c.name, c.q, sortedRefs(rows), c.want.Reference)
			continue
		}
		got := rows[0].MatchedPassenger
		if (got == nil) != (c.matched == nil) || (got != nil && *got != *c.matched) {
			t.Errorf("%s: MatchedPassenger = %v, want %v", c.name, deref(got), deref(c.matched))
		}
		if rows[0].CustomerName == "" || rows[0].CustomerEmail == "" {
			t.Errorf("%s: customer = %q %q", c.name, rows[0].CustomerName, rows[0].CustomerEmail)
		}
	}

	// No search: every booking, MatchedPassenger always nil.
	rows := adminList(t, r, repository.AdminBookingFilter{Q: "   "}, now)
	if len(rows) != 5 {
		t.Fatalf("blank q = %v, want 5 rows", sortedRefs(rows))
	}
	for _, row := range rows {
		if row.MatchedPassenger != nil {
			t.Errorf("blank q: %s MatchedPassenger = %q", row.Reference, *row.MatchedPassenger)
		}
	}
	if got := adminList(t, r, repository.AdminBookingFilter{Q: "nobody-matches"}, now); len(got) != 0 {
		t.Errorf("unmatched q = %v, want none", sortedRefs(got))
	}
}

func deref(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}

func TestAdminList_TripAndDates(t *testing.T) {
	f, r := newAdminFixture(t)
	now := fixedNow
	u := f.user("Trip Dates", "")
	late := time.Date(2026, 12, 20, 23, 30, 0, 0, clock.Bangkok)
	nextDay := time.Date(2026, 12, 21, 0, 30, 0, 0, clock.Bangkok)
	a := f.booking(u, "DATE01", enums.BookingStatusConfirmed, now, late)
	b := f.booking(u, "DATE02", enums.BookingStatusConfirmed, now, nextDay)

	trip := f.tripOf(a).PublicID
	if got := sortedRefs(adminList(t, r, repository.AdminBookingFilter{TripPublicID: trip}, now)); !slices.Equal(got, []string{a.Reference}) {
		t.Errorf("trip filter = %v, want [%s]", got, a.Reference)
	}
	if got := adminList(t, r, repository.AdminBookingFilter{TripPublicID: id.New()}, now); len(got) != 0 {
		t.Errorf("unknown trip = %v, want none", sortedRefs(got))
	}

	day := func(d int) *time.Time {
		v := time.Date(2026, 12, d, 0, 0, 0, 0, clock.Bangkok)
		return &v
	}
	for _, c := range []struct {
		name     string
		from, to *time.Time
		want     []string
	}{
		{"to 20th inclusive covers 23:30", day(20), day(21), []string{a.Reference}},
		{"from 21st", day(21), nil, []string{b.Reference}},
		{"to 21st inclusive", nil, day(22), []string{a.Reference, b.Reference}},
		{"before both", nil, day(20), nil},
	} {
		got := sortedRefs(adminList(t, r, repository.AdminBookingFilter{From: c.from, To: c.to}, now))
		if !slices.Equal(got, c.want) {
			t.Errorf("%s = %v, want %v", c.name, got, c.want)
		}
	}
	if got := adminList(t, r, repository.AdminBookingFilter{TripPublicID: trip, From: day(21), To: day(22)}, now); len(got) != 0 {
		t.Errorf("trip and other day = %v, want none", sortedRefs(got))
	}
}

func TestAdminList_OrderAndPaging(t *testing.T) {
	f, r := newAdminFixture(t)
	now := fixedNow
	dep := now.Add(24 * time.Hour)
	base := now.Add(-24 * time.Hour)
	u := f.user("Pager", "")
	one := func(ref string, created time.Time) {
		o := newOrder(t, f.db, u.ID, enums.OrderStatusPaid, now.Add(-time.Hour))
		f.inOrder(o, ref, enums.BookingStatusConfirmed, created, dep)
	}
	one("PAGE01", base.Add(1*time.Hour))
	one("PAGE02", base.Add(2*time.Hour))
	one("PAGE03", base.Add(3*time.Hour))
	one("PAGE04", base.Add(3*time.Hour)) // same created_at, larger id: first
	rt := newOrder(t, f.db, u.ID, enums.OrderStatusPaid, now.Add(-time.Hour))
	out := f.inOrder(rt, "RTOUT1", enums.BookingStatusConfirmed, base.Add(4*time.Hour), dep)
	ret := f.inOrder(rt, "RTRET1", enums.BookingStatusConfirmed, base.Add(4*time.Hour), dep.Add(48*time.Hour))
	want := []string{"RTRET1", "RTOUT1", "PAGE04", "PAGE03", "PAGE02", "PAGE01"}

	n, err := r.AdminCount(t.Context(), repository.AdminBookingFilter{}, now)
	if err != nil || n != int64(len(want)) {
		t.Fatalf("AdminCount = %d, %v; want %d", n, err, len(want))
	}
	var got []string
	for offset := 0; offset <= len(want); offset += 4 {
		rows, err := r.AdminList(t.Context(), repository.AdminBookingFilter{}, now, 4, offset)
		if err != nil {
			t.Fatal(err)
		}
		if wantLen := min(4, len(want)-offset); len(rows) != wantLen {
			t.Fatalf("offset %d: %d rows, want %d", offset, len(rows), wantLen)
		}
		for _, row := range rows {
			got = append(got, row.Reference)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}

	// The round trip is two rows of one order, each with its own trip.
	rows := adminList(t, r, repository.AdminBookingFilter{}, now)
	if rows[0].OrderID != rt.ID || rows[1].OrderID != rt.ID {
		t.Fatalf("round trip rows = %+v", rows[:2])
	}
	if !rows[0].FirstDepartureAt.Equal(f.tripOf(ret).DepartureAt) || !rows[1].FirstDepartureAt.Equal(f.tripOf(out).DepartureAt) {
		t.Errorf("round trip departures = %v, %v", rows[0].FirstDepartureAt, rows[1].FirstDepartureAt)
	}
	if !rows[0].LastArrivalAt.Equal(f.tripOf(ret).ArrivalAt) {
		t.Errorf("last arrival = %v, want %v", rows[0].LastArrivalAt, f.tripOf(ret).ArrivalAt)
	}
}

func TestAdminList_HasPendingRequest(t *testing.T) {
	f, r := newAdminFixture(t)
	now := fixedNow
	u := f.user("Requester", "")
	request := func(b *models.Booking, status string) {
		decision := "x"
		var note *string
		if status == "rejected" {
			note = &decision
		}
		mustExec(t, f.db, `INSERT INTO cancellation_requests (public_id, booking_id, user_id, reason, status, decision_note)
			VALUES (?, ?, ?, 'change_of_plans', ?, ?)`, id.New(), b.ID, u.ID, status, note)
	}
	open := f.booking(u, "REQ001", enums.BookingStatusConfirmed, now, now.Add(48*time.Hour))
	request(open, "pending")
	// Pending at its departure reads lapsed (ShownStatus).
	lapsed := f.booking(u, "REQ002", enums.BookingStatusConfirmed, now, now)
	request(lapsed, "pending")
	rejected := f.booking(u, "REQ003", enums.BookingStatusConfirmed, now, now.Add(48*time.Hour))
	request(rejected, "rejected")
	none := f.booking(u, "REQ004", enums.BookingStatusConfirmed, now, now.Add(48*time.Hour))

	ids := []uint{open.ID, lapsed.ID, rejected.ID, none.ID}
	pending, err := repository.NewCancellationRequestRepository(f.db).PendingBookingIDs(t.Context(), ids, now)
	if err != nil {
		t.Fatal(err)
	}
	rows := adminList(t, r, repository.AdminBookingFilter{}, now)
	if len(rows) != len(ids) {
		t.Fatalf("rows = %v", sortedRefs(rows))
	}
	for _, row := range rows {
		if want := row.ID == open.ID; row.HasPendingRequest != want || pending[row.ID] != want {
			t.Errorf("%s: HasPendingRequest = %v, PendingBookingIDs = %v, want %v", row.Reference, row.HasPendingRequest, pending[row.ID], want)
		}
	}
}
