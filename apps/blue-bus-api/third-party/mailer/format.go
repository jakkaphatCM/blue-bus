package mailer

import (
	"fmt"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/clock"
)

// Thai weekday and month abbreviations and en-GB short months, as the client
// and the ticket PDF print them.
var (
	thWeekdays = [7]string{"อา.", "จ.", "อ.", "พ.", "พฤ.", "ศ.", "ส."}
	thMonths   = [12]string{"ม.ค.", "ก.พ.", "มี.ค.", "เม.ย.", "พ.ค.", "มิ.ย.", "ก.ค.", "ส.ค.", "ก.ย.", "ต.ค.", "พ.ย.", "ธ.ค."}
	enMonths   = [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sept", "Oct", "Nov", "Dec"}
)

// buddhistEraOffset turns a Gregorian year into the Thai Buddhist year.
const buddhistEraOffset = 543

// DateTimeTH is the Bangkok date and time for the Thai half of an email:
// "ส. 12 ธ.ค. 2569 08:00 น.".
func DateTimeTH(t time.Time) string {
	b := t.In(clock.Bangkok)
	return fmt.Sprintf("%s %d %s %d %s น.", thWeekdays[b.Weekday()], b.Day(), thMonths[b.Month()-1],
		b.Year()+buddhistEraOffset, b.Format("15:04"))
}

// DateTimeEN is the Bangkok date and time for the English half of an email:
// "Sat, 12 Dec 2026 08:00".
func DateTimeEN(t time.Time) string {
	b := t.In(clock.Bangkok)
	return fmt.Sprintf("%s, %d %s %d %s", b.Weekday().String()[:3], b.Day(), enMonths[b.Month()-1], b.Year(), b.Format("15:04"))
}

// DateTime is the Bangkok date and time in a form both halves of an email
// share: "2026-12-12 08:00".
func DateTime(t time.Time) string {
	return t.In(clock.Bangkok).Format("2006-01-02 15:04")
}
