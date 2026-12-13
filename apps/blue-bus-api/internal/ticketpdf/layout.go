package ticketpdf

import (
	"fmt"
	"image/color"
	"strings"
	"time"
	"unicode"

	"github.com/skip2/go-qrcode"
	"github.com/tdewolff/canvas"
)

// The page follows the e-ticket mockup's P1/P2 frames, which are drawn on a
// 595 x 842 px page: A4 in points. Lengths below are mockup px, converted with
// px; font sizes are mockup px, which are points on A4.

// px converts a mockup length to millimetres.
func px(v float64) float64 { return v * pageW / 595 }

var (
	colInk     = canvas.Hex("#0F172A")
	colLabel   = canvas.Hex("#475569")
	colMeta    = canvas.Hex("#334155")
	colMuted   = canvas.Hex("#64748B") // footer text, and a void ticket's dimmed facts
	colBrand   = canvas.Hex("#2F62D6")
	colVoid    = canvas.Hex("#B91C1C")
	colTripBox = canvas.Hex("#CBD5E1")
	colDivider = canvas.Hex("#94A3B8")
	colRule    = canvas.Hex("#E2E8F0")
)

var (
	marginX    = px(44)
	marginTop  = px(40)
	contentW   = pageW - 2*marginX
	blockGap   = px(18)
	mainBorder = px(1.5)
	// The main box's right column (QR or stamp): 190px content + 14px padding.
	rightColPad   = px(14)
	rightColW     = px(190)
	leftColPadX   = px(20)
	leftColPadY   = px(18)
	tripPadX      = px(20)
	tripPadY      = px(16)
	tripW         = contentW - 2*tripPadX - 2*px(1)
	factGapX      = px(12)
	noteIndent    = px(18)
	qrBox         = px(180) // QR including its 4-module quiet zone: ~50 mm symbol
	stampBox      = px(156)
	cornerRadius  = px(10)
	footRuleSpace = px(10)
)

// leftColumnWidth is the width the seat, passenger and status lines wrap in.
var leftColumnWidth = contentW - 2*mainBorder - (rightColW + 2*rightColPad) - 2*leftColPadX - mainBorder

type pageInfo struct {
	lang         Lang
	reference    string
	issuedAt     time.Time
	index, count int
}

// fit is one step of the shrink ladder: when a page's content would run into
// the footer (long station names and passenger names are each allowed 100
// characters, a station's address 500), the addresses are set smaller first,
// then the route and the name. Only when that is not enough are the addresses
// cut to addressMaxLines (0: no limit), ending in an ellipsis.
type fit struct {
	routeSize, nameMaxSize, addressSize float64
	addressMaxLines                     int
}

var fits = []fit{
	{17, 21, 14, 0}, {17, 21, 12, 0}, {17, 21, 10, 0}, {17, 21, 8, 0},
	{15, 21, 8, 0}, {13, 18, 8, 0}, {11, 15, 8, 0}, {10, 13, 8, 0}, {9, 11, 8, 0}, {8, 10, 8, 0},
	{8, 10, 7, 0}, {8, 10, 6, 0}, {8, 10, 6, 6}, {8, 10, 6, 4}, {8, 10, 6, 2},
}

// rect is an area on the page in top-down millimetres.
type rect struct{ x0, y0, x1, y1 float64 }

// pageLayout records where the variable-length parts of a page landed.
type pageLayout struct {
	fit           fit  // the shrink-ladder step the page was drawn at
	leftColumn    rect // the main box's left column, inside its padding
	passenger     rect
	tripInner     rect // the trip box, inside its padding
	route         rect
	addresses     [2]rect // the boarding and drop-off columns, label and value
	rightColumn   rect    // the QR or stamp column, from the dashed divider to the box's right edge
	contentBottom float64 // the bottom of the last note
	footerRule    float64 // the top of the footer rule
}

// drawnRect is where text t lands when drawn with its top-left at (x, top).
func drawnRect(t *canvas.Text, x, top float64) rect {
	b := t.Bounds()
	return rect{x + b.X0, top, x + b.X1, top + b.H()}
}

// writer draws on one page in top-down millimetres (CartesianIV).
type writer struct {
	ctx *canvas.Context
	fam *canvas.FontFamily
}

func (w writer) face(size float64, col color.Color, style canvas.FontStyle) *canvas.FontFace {
	return w.fam.Face(size, col, style, canvas.FontNormal)
}

// line draws a single line with its CSS line box top at top; it returns the
// line box height. halign Right puts the line's right edge at x.
func (w writer) line(f *canvas.FontFace, s string, x, top float64, halign canvas.TextAlign) float64 {
	m := f.Metrics()
	w.ctx.DrawText(x, top+m.Ascent, canvas.NewTextLine(f, s, halign))
	return m.Ascent + m.Descent
}

// box draws text wrapped to width with its top-left at (x, top) and returns
// its height.
func (w writer) box(t *canvas.Text, x, top float64) float64 {
	w.ctx.DrawText(x, top, t)
	return t.Bounds().H()
}

func (w writer) fillPath(x, y float64, col color.Color, p *canvas.Path) {
	w.ctx.Push()
	w.ctx.SetFillColor(col)
	w.ctx.SetStroke(canvas.Transparent)
	w.ctx.DrawPath(x, y, p)
	w.ctx.Pop()
}

func (w writer) strokePath(x, y, width float64, col color.Color, p *canvas.Path, dashes ...float64) {
	w.ctx.Push()
	w.ctx.SetFill(canvas.Transparent)
	w.ctx.SetStrokeColor(col)
	w.ctx.SetStrokeWidth(width)
	if len(dashes) > 0 {
		w.ctx.SetDashes(0, dashes...)
	}
	w.ctx.DrawPath(x, y, p)
	w.ctx.Pop()
}

func (w writer) hline(x, y, length, width float64, col color.Color) {
	w.fillPath(x, y-width/2, col, canvas.Rectangle(length, width))
}

// wrapped lays s out in a box of the given width, breaking lines at spaces.
// The breaks are chosen here rather than by canvas, which breaks Thai between
// any two clusters ("อยุธย|า"). A word wider than the box (a long name with
// no space) is cut between clusters, so nothing ever runs past the edge.
//
// lineHeight is the CSS line-height in em; 0 keeps the font's own (1.65 em
// for IBM Plex Sans Thai).
func wrapped(f *canvas.FontFace, s string, width, lineHeight float64) *canvas.Text {
	opts := &canvas.TextOptions{}
	if lineHeight > 0 {
		opts.LineStretch = lineHeight/(f.Metrics().LineHeight/f.Size) - 1
	}
	return canvas.NewTextBox(f, strings.Join(wrapLines(f, s, width), "\n"), 0, 0, canvas.Left, canvas.Top, opts)
}

// wrappedMax is wrapped cut to at most maxLines lines (0: no limit); a cut
// text ends in an ellipsis.
func wrappedMax(f *canvas.FontFace, s string, width, lineHeight float64, maxLines int) *canvas.Text {
	lines := wrapLines(f, s, width)
	if maxLines > 0 && len(lines) > maxLines {
		lines = lines[:maxLines]
		lines[maxLines-1] = withEllipsis(f, lines[maxLines-1], width)
	}
	return wrapped(f, strings.Join(lines, "\n"), width, lineHeight)
}

// withEllipsis appends "…" to line, dropping clusters from its end until the
// result fits width.
func withEllipsis(f *canvas.FontFace, line string, width float64) string {
	cls := clusters(line)
	for len(cls) > 0 && f.TextWidth(strings.Join(cls, "")+"…") > width {
		cls = cls[:len(cls)-1]
	}
	return strings.TrimRight(strings.Join(cls, ""), " ") + "…"
}

// wrapLines breaks s greedily into lines no wider than width. A "\n" in s is
// kept as a line break.
func wrapLines(f *canvas.FontFace, s string, width float64) []string {
	var lines []string
	for _, para := range strings.Split(s, "\n") {
		lines = append(lines, wrapParagraph(f, para, width)...)
	}
	return lines
}

func wrapParagraph(f *canvas.FontFace, s string, width float64) []string {
	var lines []string
	cur := ""
	for _, word := range strings.Fields(s) {
		if f.TextWidth(word) > width {
			if cur != "" {
				lines = append(lines, cur)
			}
			pieces := cutToWidth(f, word, width)
			lines = append(lines, pieces[:len(pieces)-1]...)
			cur = pieces[len(pieces)-1]
			continue
		}
		if cur == "" {
			cur = word
		} else if next := cur + " " + word; f.TextWidth(next) <= width {
			cur = next
		} else {
			lines = append(lines, cur)
			cur = word
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

// cutToWidth cuts one over-wide word into pieces at cluster boundaries.
func cutToWidth(f *canvas.FontFace, word string, width float64) []string {
	var pieces []string
	cur := ""
	for _, cl := range clusters(word) {
		if cur != "" && f.TextWidth(cur+cl) > width {
			pieces = append(pieces, cur)
			cur = ""
		}
		cur += cl
	}
	return append(pieces, cur)
}

// clusters splits s before every character that does not attach to the one
// before it: never before a combining mark or sara am, never after a Thai
// leading vowel. Each piece shapes on its own as it would inside the word.
func clusters(s string) []string {
	var out []string
	prev := rune(0)
	for i, r := range s {
		attached := unicode.In(r, unicode.Mn, unicode.Mc, unicode.Me) || r == 'ำ' || (prev >= 'เ' && prev <= 'ไ')
		if i == 0 || !attached {
			out = append(out, "")
		}
		out[len(out)-1] += string(r)
		prev = r
	}
	return out
}

// passengerText is the passenger name as laid out in the left column: the
// mockup's 21pt (or maxSize when the page has to shrink), set smaller while
// the name needs more than three lines.
func passengerText(fam *canvas.FontFamily, name string, dim bool, maxSize float64) *canvas.Text {
	col := colInk
	if dim {
		col = colMuted
	}
	var t *canvas.Text
	for _, size := range []float64{21, 18, 15, 13, 11, 10} {
		if size > maxSize {
			continue
		}
		t = wrapped(fam.Face(size, col, canvas.FontBold, canvas.FontNormal), name, leftColumnWidth, 1.35)
		if t.Lines() <= 3 {
			break
		}
	}
	return t
}

// page draws ticket t as one A4 page.
func page(t Ticket, p pageInfo, fam *canvas.FontFamily) (*canvas.Canvas, error) {
	c, _, err := fitPage(t, p, fam)
	return c, err
}

// fitPage lays the page out at the largest fit whose content stays above the
// footer rule, and reports where things landed.
func fitPage(t Ticket, p pageInfo, fam *canvas.FontFamily) (*canvas.Canvas, pageLayout, error) {
	var qr *qrcode.QRCode
	if t.QRToken != "" {
		var err error
		if qr, err = qrcode.New(t.QRToken, qrcode.Medium); err != nil {
			return nil, pageLayout{}, fmt.Errorf("ticketpdf: qr: %w", err)
		}
	}
	var c *canvas.Canvas
	var l pageLayout
	for _, f := range fits {
		c, l = layoutPage(t, p, fam, qr, f)
		if l.contentBottom <= l.footerRule-footClearance {
			break
		}
	}
	return c, l, nil
}

// footClearance is the least space kept between the last note and the footer rule.
var footClearance = px(12)

// layoutPage draws the page once at fit f.
func layoutPage(t Ticket, p pageInfo, fam *canvas.FontFamily, qr *qrcode.QRCode, f fit) (*canvas.Canvas, pageLayout) {
	l := pageLayout{fit: f}
	c := canvas.New(pageW, pageH)
	ctx := canvas.NewContext(c)
	ctx.SetCoordSystem(canvas.CartesianIV)
	w := writer{ctx: ctx, fam: fam}
	lang := p.lang
	void := qr == nil

	w.fillPath(0, 0, canvas.White, canvas.Rectangle(pageW, pageH))

	// Header: wordmark left; title and "ticket i/n" right.
	y := marginTop
	right := marginX + contentW
	titleH := w.line(w.face(20, colInk, canvas.FontBold), label(lang, keyTitle), right, y, canvas.Right)
	subH := w.line(w.face(14, colLabel, canvas.FontRegular),
		labelf(lang, keyTicketOf, p.index+1, p.count), right, y+titleH, canvas.Right)
	brand := w.face(18, colInk, canvas.FontBold)
	brandH := brand.Metrics().Ascent + brand.Metrics().Descent
	logo := px(28)
	w.fillPath(marginX, y+(brandH-logo)/2, colBrand, canvas.RoundedRectangle(logo, logo, px(8)))
	w.line(brand, "Blue Bus", marginX+logo+px(8), y, canvas.Left)
	y += max(titleH+subH, brandH) + px(12)
	w.hline(marginX, y+px(1), contentW, px(2), colInk)
	y += px(2) + blockGap

	// Meta row: reference left, issue time right, on one baseline.
	refFace := w.face(14, colInk, canvas.FontBold)
	metaFace := w.face(12, colMeta, canvas.FontRegular)
	base := y + refFace.Metrics().Ascent
	refLabel := label(lang, keyReference) + " "
	w.ctx.DrawText(marginX, base, canvas.NewTextLine(metaFace, refLabel, canvas.Left))
	spaced(w.ctx, refFace, p.reference, marginX+metaFace.TextWidth(refLabel), base, 0.08*refFace.Size)
	issued := label(lang, keyIssuedAt) + " " + formatDate(p.issuedAt, lang) + " " + formatTime(p.issuedAt, lang)
	w.ctx.DrawText(right, base, canvas.NewTextLine(metaFace, issued, canvas.Right))
	y += refFace.Metrics().Ascent + refFace.Metrics().Descent + blockGap

	y += drawMain(w, t, lang, qr, y, f, &l) + blockGap
	y += drawTrip(w, t, lang, void, y, f, &l) + blockGap

	// Notes.
	noteFace := w.face(12.5, colMeta, canvas.FontRegular)
	for _, k := range []labelKey{keyNoteShow, keyNoteScan} {
		txt := wrapped(noteFace, label(lang, k), contentW-noteIndent, 1.7)
		m := noteFace.Metrics()
		dot := px(2.5)
		w.fillPath(marginX+px(7)-dot, y+m.Ascent-m.XHeight/2-dot, colMeta, canvas.Circle(dot).Translate(dot, dot))
		y += w.box(txt, marginX+noteIndent, y)
	}
	l.contentBottom = y

	// Footer pinned to the bottom margin.
	foot := w.face(11, colMuted, canvas.FontRegular)
	footH := foot.Metrics().Ascent + foot.Metrics().Descent
	footTop := pageH - marginTop - footH
	l.footerRule = footTop - footRuleSpace - px(1)
	w.hline(marginX, l.footerRule+px(0.5), contentW, px(1), colRule)
	w.line(foot, "Blue Bus", marginX, footTop, canvas.Left)
	w.line(foot, labelf(lang, keyPageOf, p.index+1, p.count), right, footTop, canvas.Right)
	return c, l
}

// drawMain draws the seat, passenger, status and QR (or void stamp) box with
// its top at y and returns its height.
func drawMain(w writer, t Ticket, lang Lang, qr *qrcode.QRCode, y float64, f fit, l *pageLayout) float64 {
	void := qr == nil
	ink := colInk
	if void {
		ink = colMuted
	}
	lbl := w.face(13, colLabel, canvas.FontRegular)

	// Left column, laid out first so the box can grow with a long name.
	x := marginX + mainBorder + leftColPadX
	ly := y + mainBorder + leftColPadY
	ly += w.line(lbl, label(lang, keySeat), x, ly, canvas.Left) + px(4)
	// The seat's line box is its font size (CSS line-height: 1).
	seat := w.face(64, ink, canvas.FontBold)
	sm := seat.Metrics()
	seatBox := px(64)
	w.ctx.DrawText(x, ly+(seatBox-(sm.Ascent+sm.Descent))/2+sm.Ascent, canvas.NewTextLine(seat, t.Seat, canvas.Left))
	ly += seatBox + px(10)
	ly += w.line(lbl, label(lang, keyPassenger), x, ly, canvas.Left)
	name := passengerText(w.fam, t.Passenger, void, f.nameMaxSize)
	l.passenger = drawnRect(name, x, ly)
	ly += w.box(name, x, ly) + px(10)
	ly += w.line(lbl, label(lang, keyStatusAtIssue), x, ly, canvas.Left)
	statusCol := colInk
	if void {
		statusCol = colVoid
	}
	ly += w.line(w.face(16, statusCol, canvas.FontBold), statusLabel(lang, t.Status), x, ly, canvas.Left)
	leftH := ly + leftColPadY + mainBorder - y
	l.leftColumn = rect{x, y + mainBorder + leftColPadY, x + leftColumnWidth, ly}

	// Right column: QR with its scan hint, or the stamp, centred vertically.
	hint := w.face(13, colLabel, canvas.FontRegular)
	rightContent := stampBox
	if !void {
		rightContent = qrBox + px(6) + hint.Metrics().Ascent + hint.Metrics().Descent
	}
	h := max(leftH, rightContent+2*rightColPad+2*mainBorder)

	rx := marginX + contentW - mainBorder - rightColPad - rightColW
	cx := rx + rightColW/2
	ry := y + (h-rightContent)/2
	if void {
		drawStamp(w, statusLabel(lang, t.Status), label(lang, keyVoidHint), cx, ry+stampBox/2)
	} else {
		drawQR(w, qr, cx-qrBox/2, ry, qrBox)
		w.line(hint, label(lang, keyScanHint), cx, ry+qrBox+px(6), canvas.Center)
	}

	// Frame and the dashed divider between the columns.
	divX := rx - rightColPad - mainBorder/2
	l.rightColumn = rect{divX - mainBorder/2, y, marginX + contentW, y + h}
	w.strokePath(divX, y+mainBorder, mainBorder, colDivider, vline(h-2*mainBorder), px(4), px(3))
	w.strokePath(marginX+mainBorder/2, y+mainBorder/2, mainBorder, colInk,
		canvas.RoundedRectangle(contentW-mainBorder, h-mainBorder, cornerRadius))
	return h
}

// drawTrip draws the route and the departure, arrival and bus facts.
func drawTrip(w writer, t Ticket, lang Lang, void bool, y float64, f fit, l *pageLayout) float64 {
	ink := colInk
	if void {
		ink = colMuted
	}
	x := marginX + px(1) + tripPadX
	ty := y + px(1) + tripPadY
	route := StationLabel(t.Origin, lang) + " → " + StationLabel(t.Destination, lang)
	routeText := wrapped(w.face(f.routeSize, ink, canvas.FontBold), route, tripW, 1.45)
	l.route = drawnRect(routeText, x, ty)
	ty += w.box(routeText, x, ty) + px(12)

	key := w.face(13, colLabel, canvas.FontRegular)
	val := w.face(14, ink, canvas.FontBold)
	colW := (tripW - 2*factGapX) / 3
	facts := [3][2]string{
		{label(lang, keyDeparture), formatDate(t.DepartureAt, lang) + "\n" + formatTime(t.DepartureAt, lang)},
		{label(lang, keyArrival), formatDate(t.ArrivalAt, lang) + "\n" + formatTime(t.ArrivalAt, lang)},
		{label(lang, keyBus), busLabel(lang, t.BusType, t.Layout)},
	}
	factsH := 0.0
	for i, fact := range facts {
		fx := x + float64(i)*(colW+factGapX)
		fh := w.line(key, fact[0], fx, ty, canvas.Left) + px(1)
		fh += w.box(wrapped(val, fact[1], colW, 0), fx, ty+fh)
		factsH = max(factsH, fh)
	}
	ty += factsH + px(12)

	// Boarding and drop-off addresses, side by side under the facts.
	addrVal := w.face(f.addressSize, ink, canvas.FontRegular)
	addrW := (tripW - factGapX) / 2
	addrH := 0.0
	for i, fact := range addressFacts(t, lang) {
		fx := x + float64(i)*(addrW+factGapX)
		ah := w.line(key, fact[0], fx, ty, canvas.Left) + px(1)
		txt := wrappedMax(addrVal, fact[1], addrW, 1.3, f.addressMaxLines)
		v := drawnRect(txt, fx, ty+ah)
		ah += w.box(txt, fx, ty+ah)
		l.addresses[i] = rect{fx, ty, max(v.x1, fx+key.TextWidth(fact[0])), ty + ah}
		addrH = max(addrH, ah)
	}
	l.tripInner = rect{x, y + px(1) + tripPadY, x + tripW, ty + addrH}
	ty += addrH + tripPadY + px(1)
	h := ty - y
	w.strokePath(marginX+px(0.5), y+px(0.5), px(1), colTripBox, canvas.RoundedRectangle(contentW-px(1), h-px(1), cornerRadius))
	return h
}

// addressFacts is the trip box's address row: the boarding point (the
// origin's address) and the drop-off point (the destination's), each as
// {label, address}.
func addressFacts(t Ticket, lang Lang) [2][2]string {
	return [2][2]string{
		{label(lang, keyBoarding), t.Origin.Address},
		{label(lang, keyDropOff), t.Destination.Address},
	}
}

// drawQR draws the code's modules, quiet zone included, as one vector path
// filling a size x size square at (x, y).
func drawQR(w writer, qr *qrcode.QRCode, x, y, size float64) {
	bits := qr.Bitmap() // includes the 4-module quiet zone
	n := len(bits)
	mod := size / float64(n)
	p := &canvas.Path{}
	for r, row := range bits {
		for c := 0; c < n; {
			if !row[c] {
				c++
				continue
			}
			start := c
			for c < n && row[c] {
				c++
			}
			p = p.Append(canvas.Rectangle(float64(c-start)*mod, mod).Translate(float64(start)*mod, float64(r)*mod))
		}
	}
	w.fillPath(x, y, canvas.White, canvas.Rectangle(size, size))
	w.fillPath(x, y, canvas.Black, p)
}

// drawStamp draws the red "cancelled"/"expired" stamp, tilted like a rubber
// stamp, centred on (cx, cy).
func drawStamp(w writer, title, sub string, cx, cy float64) {
	w.ctx.Push()
	defer w.ctx.Pop()
	w.ctx.RotateAbout(-8, cx, cy) // CartesianIV: negative turns counter-clockwise on the page
	border := px(3)
	w.strokePath(cx-stampBox/2+border/2, cy-stampBox/2+border/2, border, colVoid,
		canvas.RoundedRectangle(stampBox-border, stampBox-border, cornerRadius))
	// 34pt like the mockup, smaller when the word does not fit ("Cancelled").
	avail := stampBox - 2*px(14)
	big := w.face(34, colVoid, canvas.FontBold)
	if tw := trackedWidth(big, title, 0.06*big.Size); tw > avail {
		big = w.face(34*avail/tw, colVoid, canvas.FontBold)
	}
	small := w.face(13, colVoid, canvas.FontBold)
	if sw := small.TextWidth(sub); sw > avail {
		small = w.face(13*avail/sw, colVoid, canvas.FontBold)
	}
	bigH := big.Metrics().Ascent + big.Metrics().Descent
	smallH := small.Metrics().Ascent + small.Metrics().Descent
	top := cy - (bigH+smallH)/2
	spacedCentered(w.ctx, big, title, cx, top+big.Metrics().Ascent, 0.06*big.Size)
	w.line(small, sub, cx, top+bigH, canvas.Center)
}

func vline(length float64) *canvas.Path {
	p := &canvas.Path{}
	p.MoveTo(0, 0)
	p.LineTo(0, length)
	return p
}

// spaced draws s with extra tracking (CSS letter-spacing) from x on the
// baseline. It shapes cluster by cluster, so Thai marks stay on their base.
func spaced(ctx *canvas.Context, f *canvas.FontFace, s string, x, baseline, tracking float64) {
	for _, cl := range clusters(s) {
		ctx.DrawText(x, baseline, canvas.NewTextLine(f, cl, canvas.Left))
		x += f.TextWidth(cl) + tracking
	}
}

func spacedCentered(ctx *canvas.Context, f *canvas.FontFace, s string, cx, baseline, tracking float64) {
	spaced(ctx, f, s, cx-trackedWidth(f, s, tracking)/2, baseline, tracking)
}

func trackedWidth(f *canvas.FontFace, s string, tracking float64) float64 {
	cls := clusters(s)
	width := tracking * float64(len(cls)-1)
	for _, cl := range cls {
		width += f.TextWidth(cl)
	}
	return width
}
