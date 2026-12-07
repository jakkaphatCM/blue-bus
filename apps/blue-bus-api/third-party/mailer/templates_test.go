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
