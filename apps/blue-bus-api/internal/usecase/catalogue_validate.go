package usecase

import (
	"strings"
	"unicode"
)

// NormalizePlate trims a plate number and collapses every run of Unicode
// whitespace (tabs and NBSP included) to one ASCII space.
func NormalizePlate(s string) string {
	return strings.Join(strings.FieldsFunc(s, unicode.IsSpace), " ")
}
