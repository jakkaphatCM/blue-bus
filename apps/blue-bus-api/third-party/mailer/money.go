package mailer

import (
	"strings"

	"github.com/shopspring/decimal"
)

// FormatBaht is an amount as email text shows it: two decimals with comma
// thousand groups, "1,300.00". Only email text uses it; JSON on the wire
// stays StringFixed(2).
func FormatBaht(d decimal.Decimal) string {
	s := d.StringFixed(2)
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	whole, frac, _ := strings.Cut(s, ".")
	var b strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return sign + b.String() + "." + frac
}
