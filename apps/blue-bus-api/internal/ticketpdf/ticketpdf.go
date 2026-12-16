// Package ticketpdf renders a booking's e-tickets as an A4 PDF, one ticket per
// page, with Thai text shaped correctly.
//
// Text is drawn as glyph outlines (see pathText): canvas shapes Thai through
// go-text's HarfBuzz, but its PDF text writer drops the glyph offsets that
// place stacked marks (the mai ek on "ปู่"). The cost is that the PDF text
// cannot be selected or copied.
package ticketpdf

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"time"

	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers/pdf"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/thaiprovince"
)

// Lang is the language the PDF's labels and dates are written in.
type Lang string

const (
	LangTH Lang = "th"
	LangEN Lang = "en"
)

// ParseLang reads the `lang` query value: empty means Thai, anything other
// than "th" or "en" is not accepted.
func ParseLang(s string) (Lang, bool) {
	switch Lang(s) {
	case "", LangTH:
		return LangTH, true
	case LangEN:
		return LangEN, true
	}
	return "", false
}

// Station is a trip's origin or destination.
type Station struct {
	NameTH   string
	NameEN   *string
	Province string
	// Address is where passengers board or leave the bus (1..500 characters).
	Address string
}

// StationLabel is "<province> (<name>)", the client's stationLabel: the
// English name when lang is en and the station has one, otherwise the Thai.
func StationLabel(s Station, lang Lang) string {
	name := s.NameTH
	if lang == LangEN && s.NameEN != nil && *s.NameEN != "" {
		name = *s.NameEN
	}
	province := s.Province
	if lang == LangEN {
		if e, ok := thaiprovince.English(province); ok {
			province = e
		}
	}
	return province + " (" + name + ")"
}

// Ticket is one page of the PDF. An empty QRToken means no QR: the page shows
// a void stamp instead. A booking has one trip, so a ticket names no leg.
type Ticket struct {
	Seat, Passenger        string
	Status                 enums.TicketStatus
	QRToken                string
	Origin, Destination    Station
	DepartureAt, ArrivalAt time.Time
	BusType                enums.BusType
	Layout                 enums.LayoutTemplate
}

// Document is a booking's tickets in page order.
type Document struct {
	Lang      Lang
	Reference string
	IssuedAt  time.Time
	Tickets   []Ticket
}

// A4 portrait in millimetres.
const pageW, pageH = 210.0, 297.0

// Render draws one A4 page per ticket, in slice order.
func Render(d Document) ([]byte, error) {
	if len(d.Tickets) == 0 {
		return nil, errors.New("ticketpdf: no tickets")
	}
	if _, ok := labels[d.Lang]; !ok {
		return nil, fmt.Errorf("ticketpdf: unsupported language %q", d.Lang)
	}
	// Fonts are loaded per call: a go-text shaping face is not safe for
	// concurrent use, and loading takes under a millisecond.
	fam, err := loadFonts()
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	w := pdf.New(&buf, pageW, pageH, nil)
	// No SetLang: canvas writes the creator into /Lang, and the text is
	// outlines, so a language tag would describe nothing.
	w.SetInfo(label(d.Lang, keyTitle)+" "+d.Reference, "", "", "Blue Bus", "Blue Bus")
	for i, t := range d.Tickets {
		if i > 0 {
			w.NewPage(pageW, pageH)
		}
		c, err := page(t, pageInfo{lang: d.Lang, reference: d.Reference, issuedAt: d.IssuedAt, index: i, count: len(d.Tickets)}, fam)
		if err != nil {
			return nil, err
		}
		c.RenderTo(pathText{w})
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("ticketpdf: write: %w", err)
	}
	return buf.Bytes(), nil
}

// pathText draws text as glyph outlines, so HarfBuzz mark offsets survive in
// the PDF; the PDF writer's own text operator would drop them.
type pathText struct{ *pdf.PDF }

func (p pathText) RenderText(t *canvas.Text, m canvas.Matrix) { t.RenderTo(p.PDF, m, 0) }

// The font licence (fonts/OFL.txt) ships inside the binary with the fonts.
//
//go:embed fonts
var fontFiles embed.FS

// loadFonts parses the embedded IBM Plex Sans Thai (SIL OFL, see fonts/OFL.txt).
func loadFonts() (*canvas.FontFamily, error) {
	fam := canvas.NewFontFamily("IBM Plex Sans Thai")
	for _, f := range []struct {
		file  string
		style canvas.FontStyle
	}{
		{"fonts/IBMPlexSansThai-Regular.ttf", canvas.FontRegular},
		{"fonts/IBMPlexSansThai-Bold.ttf", canvas.FontBold},
	} {
		b, err := fontFiles.ReadFile(f.file)
		if err != nil {
			return nil, fmt.Errorf("ticketpdf: read %s: %w", f.file, err)
		}
		if err := fam.LoadFont(b, 0, f.style); err != nil {
			return nil, fmt.Errorf("ticketpdf: load %s: %w", f.file, err)
		}
	}
	return fam, nil
}
