package mailer

import (
	"strings"
	"testing"
)

func TestRenderTripCancelled_PaidBilingual(t *testing.T) {
	m := RenderTripCancelled(TripCancelledData{
		Reference: "ABC123", Route: "A - B", DepartureTH: "8 ธ.ค. 2569 08:00", DepartureEN: "8 Dec 2026 08:00",
		Paid: true, Refund: "2,000.00", Link: "http://c/bookings/X",
	})
	if m.Subject != "เที่ยวรถของคุณถูกยกเลิก · Your trip was cancelled" {
		t.Errorf("subject = %q", m.Subject)
	}
	for _, want := range []string{"คืนเงินเต็มจำนวน ฿2,000.00", "refunded in full", "http://c/bookings/X", "ABC123"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body missing %q", want)
		}
	}
	if strings.Index(m.Body, "เที่ยวรถ") > strings.Index(m.Body, "Dear") {
		t.Error("Thai block must come before Dear")
	}
}

func TestRenderTripCancelled_PendingSaysIfCharged(t *testing.T) {
	m := RenderTripCancelled(TripCancelledData{PaymentPending: true})
	for _, want := range []string{"ถ้ามีการตัดเงิน จะคืนเต็มจำนวน", "if you were charged"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}

func TestRenderTripCancelled_AlsoCancelled(t *testing.T) {
	lines := []string{"การจอง DEF456 ที่ซื้อพร้อมกันถูกยกเลิกด้วย", "Booking DEF456, bought in the same checkout, was cancelled too."}
	m := RenderTripCancelled(TripCancelledData{Reference: "ABC123", PaymentPending: true, AlsoCancelled: []string{"DEF456"}})
	for _, want := range lines {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body missing %q", want)
		}
	}
	m = RenderTripCancelled(TripCancelledData{Reference: "ABC123", AlsoCancelled: []string{"DEF456", "GHI789"}})
	if !strings.Contains(m.Body, "การจอง DEF456, GHI789 ที่ซื้อพร้อมกัน") || !strings.Contains(m.Body, "Booking DEF456, GHI789, bought") {
		t.Errorf("references not joined with \", \":\n%s", m.Body)
	}
	m = RenderTripCancelled(TripCancelledData{Reference: "ABC123", PaymentPending: true})
	for _, line := range []string{"ที่ซื้อพร้อมกันถูกยกเลิกด้วย", "was cancelled too"} {
		if strings.Contains(m.Body, line) {
			t.Errorf("empty list printed %q", line)
		}
	}
}

// A booking not on the cancelled trip, cancelled with its order: the notice
// names the booking whose trip was cancelled, keeps the payment line and
// does not claim its own trip was cancelled.
func TestRenderTripCancelled_CancelledWithOrder(t *testing.T) {
	m := RenderTripCancelled(TripCancelledData{
		Reference: "DEF456", CancelledWith: "ABC123", Route: "A - B",
		DepartureTH: "8 ธ.ค. 2569 08:00", DepartureEN: "8 Dec 2026 08:00", PaymentPending: true, Link: "http://c/bookings/Y",
	})
	for _, want := range []string{
		"การจอง DEF456 ถูกยกเลิกพร้อมคำสั่งซื้อ เพราะเที่ยวรถของการจอง ABC123 ที่ซื้อพร้อมกันถูกยกเลิก",
		"Booking DEF456 was cancelled with its order, because the trip of booking ABC123, bought in the same checkout, was cancelled.",
		"A - B", "8 ธ.ค. 2569 08:00", "8 Dec 2026 08:00", "ถ้ามีการตัดเงิน จะคืนเต็มจำนวน", "if you were charged", "http://c/bookings/Y",
	} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body missing %q", want)
		}
	}
	for _, not := range []string{"เที่ยวรถตามการจอง DEF456 ถูกยกเลิก", "The trip for booking DEF456 has been cancelled"} {
		if strings.Contains(m.Body, not) {
			t.Errorf("body says %q", not)
		}
	}
	// Its own trip still runs: the subject speaks of the booking, not the trip.
	if m.Subject != "การจองของคุณถูกยกเลิก · Your booking was cancelled" {
		t.Errorf("subject = %q", m.Subject)
	}
}

func TestRenderTripTimeChanged_ShowsOldAndNew(t *testing.T) {
	m := RenderTripTimeChanged(TripTimeChangedData{
		OldDepartureTH: "08:00", NewDepartureTH: "09:30", OldDepartureEN: "08:00", NewDepartureEN: "09:30",
		OldArrival: "12:00", NewArrival: "13:30",
	})
	if m.Subject != "เวลาเดินทางเปลี่ยน · Your departure time changed" {
		t.Errorf("subject = %q", m.Subject)
	}
	for _, want := range []string{"08:00", "09:30", "12:00", "13:30"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}

func TestRenderBookingCancelledByAdmin(t *testing.T) {
	m := RenderBookingCancelledByAdmin(BookingCancelledByAdminData{
		Reference: "ABC123", Route: "กรุงเทพมหานคร (หมอชิต 2) → ชลบุรี (บขส. 2)",
		DepartureTH: "8 ธ.ค. 2569 08:00", DepartureEN: "8 Dec 2026 08:00", Refund: "1,300.00", Link: "http://c/bookings/X",
	})
	if m.Subject != "การจองของคุณถูกยกเลิกโดยเจ้าหน้าที่ · Your booking was cancelled by our staff" {
		t.Errorf("subject = %q", m.Subject)
	}
	for _, want := range []string{
		"ABC123", "กรุงเทพมหานคร (หมอชิต 2) → ชลบุรี (บขส. 2)", "8 ธ.ค. 2569 08:00", "8 Dec 2026 08:00",
		"คืนเงินเต็มจำนวน ฿1,300.00", "refunded in full: THB 1,300.00", "http://c/bookings/X",
	} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body missing %q:\n%s", want, m.Body)
		}
	}
	if th, en := strings.Index(m.Body, "ถูกยกเลิกโดยเจ้าหน้าที่"), strings.Index(m.Body, "Dear"); th < 0 || th > en {
		t.Error("Thai block must come before Dear")
	}
	// The payload has no note field at all: nothing an Admin typed can
	// reach the customer.
	for _, banned := range []string{"note", "Note", "หมายเหตุ"} {
		if strings.Contains(m.Body, banned) {
			t.Errorf("body contains %q", banned)
		}
	}
}

// routeHalves returns the route line of the Thai half and of the English half.
func routeHalves(t *testing.T, body string) (th, en string) {
	t.Helper()
	parts := strings.SplitN(body, bilingualBodyDivider, 2)
	if len(parts) != 2 {
		t.Fatalf("no divider in body:\n%s", body)
	}
	line := func(half, prefix string) string {
		for _, l := range strings.Split(half, "\n") {
			if _, rest, ok := strings.Cut(l, prefix); ok {
				return rest
			}
		}
		t.Fatalf("no %q line in:\n%s", prefix, half)
		return ""
	}
	return line(parts[0], "เส้นทาง"), line(parts[1], "oute: ")
}

// The English half names the route in English (RouteEN); the Thai half keeps
// Route. A payload queued before RouteEN existed shows Route in both.
func TestRender_RouteInEachLanguage(t *testing.T) {
	const th, en = "กรุงเทพมหานคร (หมอชิต 2) → ชลบุรี (บขส. 2)", "Bangkok (Mo Chit 2) → Chon Buri (บขส. 2)"
	bodies := map[string]func(routeEN string) string{
		"trip cancelled": func(routeEN string) string {
			return RenderTripCancelled(TripCancelledData{Reference: "A", Route: th, RouteEN: routeEN}).Body
		},
		"cancelled with": func(routeEN string) string {
			return RenderTripCancelled(TripCancelledData{Reference: "A", CancelledWith: "B", Route: th, RouteEN: routeEN}).Body
		},
		"time changed": func(routeEN string) string {
			return RenderTripTimeChanged(TripTimeChangedData{Reference: "A", Route: th, RouteEN: routeEN}).Body
		},
		"cancelled by admin": func(routeEN string) string {
			return RenderBookingCancelledByAdmin(BookingCancelledByAdminData{Reference: "A", Route: th, RouteEN: routeEN}).Body
		},
	}
	for name, render := range bodies {
		gotTH, gotEN := routeHalves(t, render(en))
		if !strings.HasSuffix(gotTH, th) || gotEN != en {
			t.Errorf("%s: th %q, en %q", name, gotTH, gotEN)
		}
		if _, gotEN := routeHalves(t, render("")); gotEN != th {
			t.Errorf("%s without RouteEN: en %q, want %q", name, gotEN, th)
		}
	}
}
