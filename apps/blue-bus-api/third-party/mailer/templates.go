package mailer

import (
	"fmt"
	"strings"
)

const resetSubject = "รีเซ็ตรหัสผ่าน Blue Bus / Reset your Blue Bus password"

// resetBody renders the bilingual plain-text body (Thai first, then English).
func resetBody(name, link string) string {
	return fmt.Sprintf(`สวัสดี %[1]s

เราได้รับคำขอรีเซ็ตรหัสผ่านบัญชี Blue Bus ของคุณ
กรุณาเปิดลิงก์ด้านล่างเพื่อตั้งรหัสผ่านใหม่:

%[2]s

ลิงก์นี้หมดอายุใน 30 นาที และใช้ได้เพียงครั้งเดียว
หากคุณไม่ได้เป็นผู้ขอ โปรดละเว้นอีเมลนี้

------------------------------------------------------------

Hello %[1]s

We received a request to reset the password for your Blue Bus account.
Open the link below to choose a new password:

%[2]s

This link expires in 30 minutes and works only once.
If you did not request this, you can safely ignore this email.
`, name, link)
}

const (
	tripCancelledSubject = "เที่ยวรถของคุณถูกยกเลิก · Your trip was cancelled"
	// cancelledWithSubject is for a booking cancelled with its order: its own
	// trip still runs.
	cancelledWithSubject           = "การจองของคุณถูกยกเลิก · Your booking was cancelled"
	tripTimeChangedSubject         = "เวลาเดินทางเปลี่ยน · Your departure time changed"
	bookingCancelledByAdminSubject = "การจองของคุณถูกยกเลิกโดยเจ้าหน้าที่ · Your booking was cancelled by our staff"
	bilingualBodyDivider           = "------------------------------------------------------------"
)

// TripCancelledData is the frozen payload of a trip_cancelled email. Route and
// the departures are the cancelled trip's; Route is named in Thai for the
// Thai half and RouteEN in English for the English half (englishRoute), as in
// every payload here. Refund is the amount as "2,000.00"
// (FormatBaht) and is set only when the booking was paid; PaymentPending
// marks a booking whose order's payment attempt was still open.
//
// An unpaid order with a booking on the cancelled trip is cancelled whole,
// and each of its bookings gets its own email: the one on the trip lists the
// others in AlsoCancelled; each other one sets CancelledWith to the
// reference of the booking on the trip (its own trip was not cancelled).
type TripCancelledData struct {
	Reference      string
	Route          string
	RouteEN        string `json:",omitempty"`
	DepartureTH    string
	DepartureEN    string
	Paid           bool
	Refund         string
	PaymentPending bool
	AlsoCancelled  []string `json:",omitempty"`
	CancelledWith  string   `json:",omitempty"`
	Link           string
}

// TripTimeChangedData is the frozen payload of a trip_time_changed email.
// Arrival values are shown in the same form for both languages.
type TripTimeChangedData struct {
	Reference      string
	Route          string
	RouteEN        string `json:",omitempty"`
	OldDepartureTH string
	NewDepartureTH string
	OldDepartureEN string
	NewDepartureEN string
	OldArrival     string
	NewArrival     string
	Link           string
}

// BookingCancelledByAdminData is the frozen payload of a
// booking_cancelled_by_admin email: the booking's trip and the refund of its
// total as "1,300.00" (FormatBaht). It has no field for the Admin's note,
// which is never sent to the customer.
type BookingCancelledByAdminData struct {
	Reference   string
	Route       string
	RouteEN     string `json:",omitempty"`
	DepartureTH string
	DepartureEN string
	Refund      string
	Link        string
}

// englishRoute is the route of an email's English half: routeEN, or route
// for a payload queued before RouteEN existed. Route is the Thai half's.
func englishRoute(route, routeEN string) string {
	if routeEN != "" {
		return routeEN
	}
	return route
}

// paidRefundLines are the Thai and English lines promising a paid booking's
// full refund, shared by every cancellation notice.
func paidRefundLines(refund string) (th, en string) {
	return fmt.Sprintf("คุณได้ชำระเงินแล้ว เราจะคืนเงินเต็มจำนวน ฿%s", refund),
		fmt.Sprintf("You had paid for this booking. It will be refunded in full: THB %s.", refund)
}

// RenderTripCancelled renders the bilingual cancellation notice (Thai first).
// The caller sets To.
func RenderTripCancelled(d TripCancelledData) Message {
	th, en := "", ""
	switch {
	case d.Paid && d.Refund != "":
		th, en = paidRefundLines(d.Refund)
	case d.PaymentPending:
		th = "การชำระเงินของคุณยังไม่เสร็จสิ้น ถ้ามีการตัดเงิน จะคืนเต็มจำนวน"
		en = "Your payment was still in progress; if you were charged, you will be refunded in full."
	default:
		th = "การจองนี้ยังไม่มีการชำระเงิน จึงไม่มีค่าใช้จ่ายใด ๆ"
		en = "This booking was not paid, so there is nothing to refund."
	}
	if len(d.AlsoCancelled) > 0 {
		refs := strings.Join(d.AlsoCancelled, ", ")
		th = fmt.Sprintf("การจอง %s ที่ซื้อพร้อมกันถูกยกเลิกด้วย\n%s", refs, th)
		en = fmt.Sprintf("Booking %s, bought in the same checkout, was cancelled too.\n%s", refs, en)
	}

	headTH := fmt.Sprintf("เที่ยวรถตามการจอง %s ถูกยกเลิก\nเส้นทาง: ", d.Reference)
	headEN := fmt.Sprintf("The trip for booking %s has been cancelled.\nRoute: ", d.Reference)
	subject := tripCancelledSubject
	if d.CancelledWith != "" {
		subject = cancelledWithSubject
		headTH = fmt.Sprintf("การจอง %s ถูกยกเลิกพร้อมคำสั่งซื้อ เพราะเที่ยวรถของการจอง %s ที่ซื้อพร้อมกันถูกยกเลิก\nเส้นทางที่ถูกยกเลิก: ",
			d.Reference, d.CancelledWith)
		headEN = fmt.Sprintf("Booking %s was cancelled with its order, because the trip of booking %s, bought in the same checkout, was cancelled.\nCancelled route: ",
			d.Reference, d.CancelledWith)
	}
	body := fmt.Sprintf(`เรียน ลูกค้า Blue Bus

%[1]s%[2]s
เวลาออกเดินทางเดิม: %[3]s

%[5]s

ดูรายละเอียดการจอง: %[7]s

%[8]s

Dear Blue Bus customer,

%[9]s%[10]s
Original departure: %[4]s

%[6]s

View your booking: %[7]s
`, headTH, d.Route, d.DepartureTH, d.DepartureEN, th, en, d.Link, bilingualBodyDivider, headEN, englishRoute(d.Route, d.RouteEN))
	return Message{Subject: subject, Body: body}
}

// RenderTripTimeChanged renders the bilingual time-change notice (Thai first).
// The caller sets To.
func RenderTripTimeChanged(d TripTimeChangedData) Message {
	body := fmt.Sprintf(`เรียน ลูกค้า Blue Bus

เวลาเดินทางของการจอง %[1]s มีการเปลี่ยนแปลง
เส้นทาง: %[2]s
เวลาออกเดินทางเดิม: %[3]s
เวลาออกเดินทางใหม่: %[4]s
เวลาถึงเดิม: %[7]s
เวลาถึงใหม่: %[8]s

ตั๋วของคุณยังใช้ได้ตามเดิม หากเวลาใหม่ไม่สะดวก กรุณาติดต่อเจ้าหน้าที่

ดูรายละเอียดการจอง: %[9]s

%[10]s

Dear Blue Bus customer,

The departure time for booking %[1]s has changed.
Route: %[11]s
Old departure: %[5]s
New departure: %[6]s
Old arrival: %[7]s
New arrival: %[8]s

Your tickets remain valid. If the new time does not suit you, please contact us.

View your booking: %[9]s
`, d.Reference, d.Route, d.OldDepartureTH, d.NewDepartureTH, d.OldDepartureEN, d.NewDepartureEN, d.OldArrival, d.NewArrival, d.Link, bilingualBodyDivider,
		englishRoute(d.Route, d.RouteEN))
	return Message{Subject: tripTimeChangedSubject, Body: body}
}

// RenderBookingCancelledByAdmin renders the bilingual notice that our staff
// cancelled a paid booking (Thai first). The caller sets To.
func RenderBookingCancelledByAdmin(d BookingCancelledByAdminData) Message {
	th, en := paidRefundLines(d.Refund)
	body := fmt.Sprintf(`เรียน ลูกค้า Blue Bus

การจอง %[1]s ถูกยกเลิกโดยเจ้าหน้าที่
เส้นทาง: %[2]s
เวลาออกเดินทาง: %[3]s

%[5]s

ดูรายละเอียดการจอง: %[7]s

%[8]s

Dear Blue Bus customer,

Booking %[1]s has been cancelled by our staff.
Route: %[9]s
Departure: %[4]s

%[6]s

View your booking: %[7]s
`, d.Reference, d.Route, d.DepartureTH, d.DepartureEN, th, en, d.Link, bilingualBodyDivider,
		englishRoute(d.Route, d.RouteEN))
	return Message{Subject: bookingCancelledByAdminSubject, Body: body}
}
