package mailer

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestFormatBaht(t *testing.T) {
	for in, want := range map[string]string{
		"0":          "0.00",
		"5":          "5.00",
		"650":        "650.00",
		"999.99":     "999.99",
		"1000":       "1,000.00",
		"1300":       "1,300.00",
		"12345.6":    "12,345.60",
		"999999.99":  "999,999.99",
		"1000000":    "1,000,000.00",
		"12345678.9": "12,345,678.90",
		"0.005":      "0.01",
		"-1300":      "-1,300.00",
	} {
		if got := FormatBaht(decimal.RequireFromString(in)); got != want {
			t.Errorf("FormatBaht(%s) = %q, want %q", in, got, want)
		}
	}
}
