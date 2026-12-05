package ticketpdf

import (
	"fmt"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// The PDF is the only place the API renders human text (CLAUDE.md records the
// exception). Wording follows the e-ticket mockup (frames P1/P2) and the
// client's messages, so a ticket reads the same on paper and on screen.

type labelKey string

const (
	keyTitle         labelKey = "title"
	keyTicketOf      labelKey = "ticketOf" // ticket i/n
	keyOutbound      labelKey = "outbound"
	keyReturn        labelKey = "return"
	keyReference     labelKey = "reference"
	keyIssuedAt      labelKey = "issuedAt"
	keySeat          labelKey = "seat"
	keyPassenger     labelKey = "passenger"
	keyStatusAtIssue labelKey = "statusAtIssue"
	keyValid         labelKey = "status.valid"
	keyUsed          labelKey = "status.used"
	keyCancelled     labelKey = "status.cancelled"
	keyExpired       labelKey = "status.expired"
	keyScanHint      labelKey = "scanHint"
	keyVoidHint      labelKey = "voidHint"
	keyDeparture     labelKey = "departure"
	keyArrival       labelKey = "arrival"
	keyBus           labelKey = "bus"
	keyBusLayout     labelKey = "busLayout" // bus type, layout
	keyStandard      labelKey = "busType.standard"
	keyVIP           labelKey = "busType.vip"
	keyNoteShow      labelKey = "note.show"
	keyNoteScan      labelKey = "note.scan"
	keyPageOf        labelKey = "pageOf" // page i/n
)

var allLabelKeys = []labelKey{
	keyTitle, keyTicketOf, keyOutbound, keyReturn, keyReference, keyIssuedAt,
	keySeat, keyPassenger, keyStatusAtIssue, keyValid, keyUsed, keyCancelled,
	keyExpired, keyScanHint, keyVoidHint, keyDeparture, keyArrival, keyBus,
	keyBusLayout, keyStandard, keyVIP, keyNoteShow, keyNoteScan, keyPageOf,
}

var labels = map[Lang]map[labelKey]string{
	LangTH: {
		keyTitle:         "ตั๋วโดยสาร",
		keyTicketOf:      "ตั๋ว %d/%d",
		keyOutbound:      "ขาไป",
		keyReturn:        "ขากลับ",
		keyReference:     "รหัสการจอง",
		keyIssuedAt:      "ออกเอกสารเมื่อ",
		keySeat:          "ที่นั่ง",
		keyPassenger:     "ผู้โดยสาร",
		keyStatusAtIssue: "สถานะเมื่อออกเอกสาร",
		keyValid:         "ใช้ได้",
		keyUsed:          "ใช้แล้ว",
		keyCancelled:     "ยกเลิก",
		keyExpired:       "หมดอายุ",
		keyScanHint:      "สแกนเพื่อตรวจตั๋ว",
		keyVoidHint:      "ใช้เดินทางไม่ได้",
		keyDeparture:     "ออกเดินทาง",
		keyArrival:       "ถึงปลายทาง",
		keyBus:           "รถ",
		keyBusLayout:     "%s ผัง %s",
		keyStandard:      "มาตรฐาน",
		keyVIP:           "VIP",
		keyNoteShow:      "แสดงตั๋วนี้ต่อพนักงานก่อนขึ้นรถ จะเป็นกระดาษหรือบนหน้าจอก็ได้",
		keyNoteScan:      "ระบบตรวจสถานะตั๋วตอนสแกน ถ้าการจองถูกยกเลิกหลังพิมพ์ ตั๋วใบนี้จะใช้ไม่ได้",
		keyPageOf:        "หน้า %d/%d",
	},
	LangEN: {
		keyTitle:         "Bus ticket",
		keyTicketOf:      "Ticket %d/%d",
		keyOutbound:      "Outbound",
		keyReturn:        "Return",
		keyReference:     "Booking reference",
		keyIssuedAt:      "Issued",
		keySeat:          "Seat",
		keyPassenger:     "Passenger",
		keyStatusAtIssue: "Status when issued",
		keyValid:         "Valid",
		keyUsed:          "Used",
		keyCancelled:     "Cancelled",
		keyExpired:       "Expired",
		keyScanHint:      "Scan to check the ticket",
		keyVoidHint:      "Not valid for travel",
		keyDeparture:     "Departs",
		keyArrival:       "Arrives",
		keyBus:           "Bus",
		keyBusLayout:     "%s layout %s",
		keyStandard:      "Standard",
		keyVIP:           "VIP",
		keyNoteShow:      "Show this ticket to staff before boarding, on paper or on screen.",
		keyNoteScan:      "The ticket's status is checked when it is scanned. If the booking is cancelled after printing, this ticket is no longer valid.",
		keyPageOf:        "Page %d/%d",
	},
}

// label returns the text of k in lang.
func label(lang Lang, k labelKey) string { return labels[lang][k] }

func labelf(lang Lang, k labelKey, args ...any) string {
	return fmt.Sprintf(label(lang, k), args...)
}

func statusLabel(lang Lang, s enums.TicketStatus) string {
	switch s {
	case enums.TicketStatusValid:
		return label(lang, keyValid)
	case enums.TicketStatusUsed:
		return label(lang, keyUsed)
	case enums.TicketStatusCancelled:
		return label(lang, keyCancelled)
	case enums.TicketStatusExpired:
		return label(lang, keyExpired)
	}
	return string(s)
}

func legLabel(lang Lang, legIndex int) string {
	if legIndex > 0 {
		return label(lang, keyReturn)
	}
	return label(lang, keyOutbound)
}

// busLabel is "VIP ผัง 2-1" / "VIP layout 2-1", as on the booking page.
func busLabel(lang Lang, b enums.BusType, l enums.LayoutTemplate) string {
	name := string(b)
	switch b {
	case enums.BusTypeStandard:
		name = label(lang, keyStandard)
	case enums.BusTypeVIP:
		name = label(lang, keyVIP)
	}
	return labelf(lang, keyBusLayout, name, string(l))
}

// Thai weekday and month abbreviations as the client prints them
// (bangkok-time.ts: TH_WEEKDAY_SHORT and Intl th-TH short months).
var (
	thWeekdays = [7]string{"อา.", "จ.", "อ.", "พ.", "พฤ.", "ศ.", "ส."}
	thMonths   = [12]string{"ม.ค.", "ก.พ.", "มี.ค.", "เม.ย.", "พ.ค.", "มิ.ย.", "ก.ค.", "ส.ค.", "ก.ย.", "ต.ค.", "พ.ย.", "ธ.ค."}
	// Intl en-GB short months, which write September as "Sept".
	enMonths = [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sept", "Oct", "Nov", "Dec"}
)

// buddhistEraOffset turns a Gregorian year into the Thai Buddhist year.
const buddhistEraOffset = 543

// formatDate matches the client's formatTripDate in Asia/Bangkok:
// th "ส. 12 ธ.ค. 2569" (Buddhist year), en "Sat, 12 Dec 2026".
func formatDate(t time.Time, lang Lang) string {
	b := t.In(clock.Bangkok)
	if lang == LangEN {
		return fmt.Sprintf("%s, %d %s %d", b.Weekday().String()[:3], b.Day(), enMonths[b.Month()-1], b.Year())
	}
	return fmt.Sprintf("%s %d %s %d", thWeekdays[b.Weekday()], b.Day(), thMonths[b.Month()-1], b.Year()+buddhistEraOffset)
}

// formatTime is the 24-hour Bangkok time: th "20:00 น.", en "20:00".
func formatTime(t time.Time, lang Lang) string {
	hm := t.In(clock.Bangkok).Format("15:04")
	if lang == LangEN {
		return hm
	}
	return hm + " น."
}
