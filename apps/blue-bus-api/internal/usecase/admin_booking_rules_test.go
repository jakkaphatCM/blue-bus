package usecase

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestAdminCancelEligibility(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	future := now.Add(3 * time.Hour)
	cases := []struct {
		name   string
		f      AdminCancelFacts
		allow  bool
		reason enums.AdminCancelBlock
	}{
		{"pending", AdminCancelFacts{enums.BookingStatusPendingPayment, enums.TripStatusScheduled, future, false}, false, enums.AdminCancelBlockNotConfirmed},
		{"cancelled", AdminCancelFacts{enums.BookingStatusCancelled, enums.TripStatusScheduled, future, false}, false, enums.AdminCancelBlockNotConfirmed},
		{"trip cancelled", AdminCancelFacts{enums.BookingStatusConfirmed, enums.TripStatusCancelled, future, false}, false, enums.AdminCancelBlockTripCancelled},
		{"trip departed", AdminCancelFacts{enums.BookingStatusConfirmed, enums.TripStatusDeparted, future, false}, false, enums.AdminCancelBlockDeparted},
		{"departure now", AdminCancelFacts{enums.BookingStatusConfirmed, enums.TripStatusScheduled, now, false}, false, enums.AdminCancelBlockDeparted},
		{"checked in", AdminCancelFacts{enums.BookingStatusConfirmed, enums.TripStatusScheduled, future, true}, false, enums.AdminCancelBlockCheckedIn},
		{"order of checks", AdminCancelFacts{enums.BookingStatusPendingPayment, enums.TripStatusCancelled, now, true}, false, enums.AdminCancelBlockNotConfirmed},
		{"allowed", AdminCancelFacts{enums.BookingStatusConfirmed, enums.TripStatusScheduled, future, false}, true, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ok, reason := AdminCancelEligibility(c.f, now)
			if ok != c.allow {
				t.Fatalf("allowed = %v, want %v", ok, c.allow)
			}
			if c.allow {
				if reason != nil {
					t.Fatalf("reason = %v, want nil", *reason)
				}
				return
			}
			if reason == nil || *reason != c.reason {
				t.Fatalf("reason = %v, want %v", reason, c.reason)
			}
		})
	}
}

func tp(t time.Time) *time.Time { return &t }

func kinds(evs []TimelineEvent) []enums.TimelineEventKind {
	out := make([]enums.TimelineEventKind, len(evs))
	for i, e := range evs {
		out[i] = e.Kind
	}
	return out
}

func assertKinds(t *testing.T, evs []TimelineEvent, want ...enums.TimelineEventKind) {
	t.Helper()
	got := kinds(evs)
	if len(got) != len(want) {
		t.Fatalf("kinds = %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("kinds = %v, want %v", got, want)
		}
	}
}

func TestBookingTimeline(t *testing.T) {
	base := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	at := func(m int) time.Time { return base.Add(time.Duration(m) * time.Minute) }
	customer := models.User{ID: 1, Name: "Somchai", Role: enums.RoleCustomer}
	admin := models.User{ID: 2, Name: "Admin A", Role: enums.RoleAdmin}
	staff := models.User{ID: 3, Name: "Staff S", Role: enums.RoleStaff}
	reason := enums.FailureCardDeclined
	deciders := map[uint]models.User{2: admin, 3: staff}

	t.Run("paid round trip full history", func(t *testing.T) {
		adm := uint(2)
		in := TimelineInput{
			Booking: models.Booking{Status: enums.BookingStatusCancelled, ExpiresAt: at(10), ConfirmedAt: tp(at(5)),
				CancelledAt: tp(at(60)), CancellationReason: ptr(enums.CancellationReasonAdmin), CancelledBy: &adm,
				CancellationNote: ptr("duplicate")},
			Order:    models.Order{CreatedAt: at(0), Total: decimal.RequireFromString("1300")},
			Customer: customer,
			Attempts: []models.Payment{
				{CreatedAt: at(1), Status: enums.PaymentStatusFailed, FailureReason: &reason, ResolvedAt: tp(at(2))},
				{CreatedAt: at(3), Status: enums.PaymentStatusSucceeded, ResolvedAt: tp(at(5)), LateCallback: false},
			},
			Requests: []models.CancellationRequest{
				{CreatedAt: at(10), Status: enums.CancellationRequestStatusWithdrawn, DecidedAt: tp(at(12)), Reason: enums.CancellationRequestReasonOther},
				{CreatedAt: at(20), Status: enums.CancellationRequestStatusApproved, DecidedBy: &adm, DecidedAt: tp(at(60)), Reason: enums.CancellationRequestReasonWrongBooking, Note: ptr("oops")},
			},
			Deciders:    deciders,
			TicketCount: 2,
			CheckIns:    nil,
			Refund:      &models.BookingRefund{Amount: decimal.RequireFromString("650"), CreatedAt: at(60)},
			Departure:   at(600),
			Others:      []string{"Q4TN8C"},
			Now:         at(100),
		}
		evs := bookingTimeline(in)
		assertKinds(t, evs,
			enums.TimelineEventCreated, enums.TimelineEventPaymentSubmitted, enums.TimelineEventPaymentResult,
			enums.TimelineEventPaymentSubmitted, enums.TimelineEventPaymentResult, enums.TimelineEventConfirmed,
			enums.TimelineEventRequestCreated, enums.TimelineEventRequestWithdrawn, enums.TimelineEventRequestCreated,
			enums.TimelineEventRequestApproved, enums.TimelineEventCancelled, enums.TimelineEventRefunded)
		if a := evs[0].Actor; a.Kind != enums.TimelineActorPerson || a.Name != "Somchai" || a.Role != enums.RoleCustomer {
			t.Fatalf("created actor = %+v", a)
		}
		if evs[2].Actor.Kind != enums.TimelineActorSystem || evs[2].Data["status"] != enums.PaymentStatusFailed ||
			evs[2].Data["failureReason"] != reason || evs[2].Data["late"] != false ||
			evs[2].Data["orderTotal"] != "1300.00" || evs[2].Data["others"].([]string)[0] != "Q4TN8C" {
			t.Fatalf("payment_result = %+v", evs[2])
		}
		if evs[5].Data["tickets"] != 2 || evs[5].Actor.Kind != enums.TimelineActorSystem {
			t.Fatalf("confirmed = %+v", evs[5])
		}
		if evs[7].Actor.Kind != enums.TimelineActorPerson || evs[7].Actor.Role != enums.RoleCustomer {
			t.Fatalf("withdrawn actor = %+v", evs[7])
		}
		if a := evs[9].Actor; a.Name != "Admin A" || a.Role != enums.RoleAdmin {
			t.Fatalf("approved actor = %+v", a)
		}
		c := evs[10]
		if c.Actor.Name != "Admin A" || c.Data["reason"] != enums.CancellationReasonAdmin || c.Data["note"] != "duplicate" {
			t.Fatalf("cancelled = %+v", c)
		}
		r := evs[11]
		if r.Actor.Kind != enums.TimelineActorSystem || r.Data["amount"] != "650.00" {
			t.Fatalf("refunded = %+v", r)
		}
	})

	t.Run("legacy cancel has unknown actor and no note", func(t *testing.T) {
		in := TimelineInput{
			Booking: models.Booking{Status: enums.BookingStatusCancelled, ExpiresAt: at(10), ConfirmedAt: tp(at(5)),
				CancelledAt: tp(at(60)), CancellationReason: ptr(enums.CancellationReasonTripCancelled)},
			Order: models.Order{CreatedAt: at(0), Total: decimal.RequireFromString("650")}, Customer: customer,
			Departure: at(600), Now: at(100),
		}
		evs := bookingTimeline(in)
		last := evs[len(evs)-1]
		if last.Kind != enums.TimelineEventCancelled || last.Actor.Kind != enums.TimelineActorUnknown {
			t.Fatalf("cancelled = %+v", last)
		}
		if _, has := last.Data["note"]; has {
			t.Fatal("note must be present only for reason admin")
		}
		// a decider id missing from the map is also unknown
		gone := uint(99)
		in.Booking.CancelledBy = &gone
		evs = bookingTimeline(in)
		if evs[len(evs)-1].Actor.Kind != enums.TimelineActorUnknown {
			t.Fatal("unmapped cancelled_by must be unknown")
		}
	})

	t.Run("lapsed request at departure", func(t *testing.T) {
		in := TimelineInput{
			Booking: models.Booking{Status: enums.BookingStatusConfirmed, ExpiresAt: at(10), ConfirmedAt: tp(at(5))},
			Order:   models.Order{CreatedAt: at(0)}, Customer: customer,
			Requests:  []models.CancellationRequest{{CreatedAt: at(20), Status: enums.CancellationRequestStatusPending}},
			Departure: at(600), Now: at(700),
		}
		evs := bookingTimeline(in)
		assertKinds(t, evs, enums.TimelineEventCreated, enums.TimelineEventConfirmed,
			enums.TimelineEventRequestCreated, enums.TimelineEventRequestLapsed)
		l := evs[3]
		if !l.At.Equal(at(600)) || l.Actor.Kind != enums.TimelineActorSystem {
			t.Fatalf("lapsed = %+v", l)
		}
		// before departure: still pending, no lapsed event
		in.Now = at(500)
		assertKinds(t, bookingTimeline(in), enums.TimelineEventCreated, enums.TimelineEventConfirmed, enums.TimelineEventRequestCreated)
	})

	t.Run("equal timestamps follow kind order", func(t *testing.T) {
		in := TimelineInput{
			Booking: models.Booking{Status: enums.BookingStatusCancelled, ExpiresAt: at(10), ConfirmedAt: tp(at(5)),
				CancelledAt: tp(at(5)), CancellationReason: ptr(enums.CancellationReasonAdmin)},
			Order: models.Order{CreatedAt: at(5)}, Customer: customer,
			Attempts:  []models.Payment{{CreatedAt: at(5), Status: enums.PaymentStatusSucceeded, ResolvedAt: tp(at(5))}},
			Refund:    &models.BookingRefund{CreatedAt: at(5)},
			Departure: at(600), Now: at(100),
		}
		assertKinds(t, bookingTimeline(in), enums.TimelineEventCreated, enums.TimelineEventPaymentSubmitted,
			enums.TimelineEventPaymentResult, enums.TimelineEventConfirmed, enums.TimelineEventCancelled, enums.TimelineEventRefunded)
	})

	t.Run("checked in by staff", func(t *testing.T) {
		in := TimelineInput{
			Booking: models.Booking{Status: enums.BookingStatusConfirmed, ExpiresAt: at(10), ConfirmedAt: tp(at(5))},
			Order:   models.Order{CreatedAt: at(0)}, Customer: customer,
			CheckIns:  []TimelineCheckIn{{At: at(300), Method: enums.CheckInMethodQR, StaffName: "Staff S", PassengerName: "Ann", SeatNo: "3A"}},
			Departure: at(600), Now: at(400),
		}
		evs := bookingTimeline(in)
		c := evs[len(evs)-1]
		if c.Kind != enums.TimelineEventCheckedIn || c.Actor.Name != "Staff S" || c.Actor.Role != enums.RoleStaff ||
			c.Data["seatNo"] != "3A" || c.Data["passengerName"] != "Ann" || c.Data["method"] != enums.CheckInMethodQR {
			t.Fatalf("checked_in = %+v", c)
		}
	})

	t.Run("expired pending booking ends with expired", func(t *testing.T) {
		in := TimelineInput{
			Booking:   models.Booking{Status: enums.BookingStatusPendingPayment, ExpiresAt: at(10)},
			Order:     models.Order{CreatedAt: at(0)},
			Customer:  customer,
			Attempts:  []models.Payment{{CreatedAt: at(2), Status: enums.PaymentStatusPending}},
			Departure: at(600), Now: at(20),
		}
		evs := bookingTimeline(in)
		assertKinds(t, evs, enums.TimelineEventCreated, enums.TimelineEventPaymentSubmitted, enums.TimelineEventExpired)
		if !evs[2].At.Equal(at(10)) || evs[2].Actor.Kind != enums.TimelineActorSystem {
			t.Fatalf("expired = %+v", evs[2])
		}
		in.Now = at(5)
		assertKinds(t, bookingTimeline(in), enums.TimelineEventCreated, enums.TimelineEventPaymentSubmitted)
	})
}

func ptr[T any](v T) *T { return &v }

// declaredTimelineKinds reads every TimelineEventKind constant from the enums
// source, in declaration order, so a kind added there is seen here too.
func declaredTimelineKinds(t *testing.T) []enums.TimelineEventKind {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "../../shared/enums/admin_booking_rules.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var out []enums.TimelineEventKind
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.CONST {
			continue
		}
		for _, sp := range g.Specs {
			vs := sp.(*ast.ValueSpec)
			if id, ok := vs.Type.(*ast.Ident); !ok || id.Name != "TimelineEventKind" {
				continue
			}
			for _, v := range vs.Values {
				lit, ok := v.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					t.Fatalf("TimelineEventKind constant %v is not a string literal", v)
				}
				s, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				out = append(out, enums.TimelineEventKind(s))
			}
		}
	}
	return out
}

// Every timeline kind has a tie-break rank, equal to its declaration order
// (the enums comment), and the table names nothing else.
func TestTimelineKindOrder_Complete(t *testing.T) {
	kinds := declaredTimelineKinds(t)
	if len(kinds) == 0 {
		t.Fatal("no TimelineEventKind constants found")
	}
	for i, k := range kinds {
		if !k.Valid() {
			t.Errorf("declared kind %q is not Valid", k)
		}
		rank, ok := timelineKindOrder[k]
		if !ok {
			t.Errorf("kind %q has no entry in timelineKindOrder", k)
		} else if rank != i {
			t.Errorf("kind %q ranks %d, want its declaration index %d", k, rank, i)
		}
	}
	if len(timelineKindOrder) != len(kinds) {
		t.Errorf("timelineKindOrder has %d entries, enums declare %d kinds", len(timelineKindOrder), len(kinds))
	}
}
