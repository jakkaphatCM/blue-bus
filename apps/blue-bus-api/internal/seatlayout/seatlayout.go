// Package seatlayout holds the fixed seat layout templates and generates seats.
package seatlayout

import (
	"errors"
	"strconv"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

const (
	MinRows = 1
	MaxRows = 15
)

var (
	ErrUnknownTemplate = errors.New("seatlayout: unknown template")
	ErrRowsOutOfRange  = errors.New("seatlayout: rows out of range")
)

// Seat is one seat. Row is 1-based; Col is 0-based across seats (the aisle is
// not counted).
type Seat struct {
	SeatNo string
	Row    int
	Col    int
}

// Template describes a row: Left seats, the aisle, then Right seats.
type Template struct {
	Code        enums.LayoutTemplate
	Left, Right int
}

func (t Template) SeatsPerRow() int { return t.Left + t.Right }

var templates = map[enums.LayoutTemplate]Template{
	enums.Layout22: {Code: enums.Layout22, Left: 2, Right: 2},
	enums.Layout21: {Code: enums.Layout21, Left: 2, Right: 1},
}

func Lookup(code enums.LayoutTemplate) (Template, bool) {
	t, ok := templates[code]
	return t, ok
}

// Generate returns the seats row by row, left to right, numbered like 1A..10D.
func Generate(code enums.LayoutTemplate, rows int) ([]Seat, error) {
	t, ok := Lookup(code)
	if !ok {
		return nil, ErrUnknownTemplate
	}
	if rows < MinRows || rows > MaxRows {
		return nil, ErrRowsOutOfRange
	}
	per := t.SeatsPerRow()
	seats := make([]Seat, 0, rows*per)
	for r := 1; r <= rows; r++ {
		for c := 0; c < per; c++ {
			seats = append(seats, Seat{SeatNo: strconv.Itoa(r) + string(rune('A'+c)), Row: r, Col: c})
		}
	}
	return seats, nil
}
