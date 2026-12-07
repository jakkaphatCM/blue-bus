package mailer

import "fmt"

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
	tripCancelledSubject   = "เที่ยวรถของคุณถูกยกเลิก · Your trip was cancelled"
	tripTimeChangedSubject = "เวลาเดินทางเปลี่ยน · Your departure time changed"
	bilingualBodyDivider   = "------------------------------------------------------------"
)

// TripCancelledData is the frozen payload of a trip_cancelled email. Refund
// is the amount as "2,000.00" (FormatBaht) and is set only when the booking
// was paid; PaymentPending marks a booking whose payment attempt was still open.
type TripCancelledData struct {
	Reference      string
	Route          string
	DepartureTH    string
	DepartureEN    string
	Paid           bool
	Refund         string
	PaymentPending bool
	Link           string
}

// TripTimeChangedData is the frozen payload of a trip_time_changed email.
// Arrival values are shown in the same form for both languages.
type TripTimeChangedData struct {
	Reference      string
	Route          string
	OldDepartureTH string
	NewDepartureTH string
	OldDepartureEN string
	NewDepartureEN string
	OldArrival     string
	NewArrival     string
	Link           string
}

// RenderTripCancelled renders the bilingual cancellation notice (Thai first).
// The caller sets To.
func RenderTripCancelled(d TripCancelledData) Message {
	th, en := "", ""
	switch {
	case d.Paid && d.Refund != "":
		th = fmt.Sprintf("คุณได้ชำระเงินแล้ว เราจะคืนเงินเต็มจำนวน ฿%s", d.Refund)
		en = fmt.Sprintf("You had paid for this booking. It will be refunded in full: THB %s.", d.Refund)
	case d.PaymentPending:
		th = "การชำระเงินของคุณยังไม่เสร็จสิ้น ถ้ามีการตัดเงิน จะคืนเต็มจำนวน"
		en = "Your payment was still in progress; if you were charged, you will be refunded in full."
	default:
		th = "การจองนี้ยังไม่มีการชำระเงิน จึงไม่มีค่าใช้จ่ายใด ๆ"
		en = "This booking was not paid, so there is nothing to refund."
	}
	body := fmt.Sprintf(`เรียน ลูกค้า Blue Bus

เที่ยวรถตามการจอง %[1]s ถูกยกเลิก
เส้นทาง: %[2]s
เวลาออกเดินทางเดิม: %[3]s

%[5]s

ดูรายละเอียดการจอง: %[7]s

%[8]s

Dear Blue Bus customer,

The trip for booking %[1]s has been cancelled.
Route: %[2]s
Original departure: %[4]s

%[6]s

View your booking: %[7]s
`, d.Reference, d.Route, d.DepartureTH, d.DepartureEN, th, en, d.Link, bilingualBodyDivider)
	return Message{Subject: tripCancelledSubject, Body: body}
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
Route: %[2]s
Old departure: %[5]s
New departure: %[6]s
Old arrival: %[7]s
New arrival: %[8]s

Your tickets remain valid. If the new time does not suit you, please contact us.

View your booking: %[9]s
`, d.Reference, d.Route, d.OldDepartureTH, d.NewDepartureTH, d.OldDepartureEN, d.NewDepartureEN, d.OldArrival, d.NewArrival, d.Link, bilingualBodyDivider)
	return Message{Subject: tripTimeChangedSubject, Body: body}
}
