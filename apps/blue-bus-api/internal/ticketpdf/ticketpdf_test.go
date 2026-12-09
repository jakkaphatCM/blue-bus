package ticketpdf

import (
	"bytes"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers/rasterizer"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/ticketqr"
)

// sampleToken is a real token: 58 chars, the shape the QR must carry.
var sampleToken = ticketqr.Sign([]byte("test-secret-test-secret-test-secret!"), "01JF0Z8Q6W4N3T5V7X9Y2B4C6D")

func sampleTicket() Ticket {
	en := "Mo Chit 2"
	return Ticket{
		Seat:        "6A",
		Passenger:   "สมชาย ใจดี",
		Status:      enums.TicketStatusValid,
		QRToken:     sampleToken,
		Origin:      Station{NameTH: "หมอชิต 2", NameEN: &en, Province: "กรุงเทพมหานคร"},
		Destination: Station{NameTH: "อาเขต", Province: "เชียงใหม่"},
		DepartureAt: time.Date(2026, 12, 12, 13, 0, 0, 0, time.UTC),
		ArrivalAt:   time.Date(2026, 12, 12, 23, 0, 0, 0, time.UTC),
		BusType:     enums.BusTypeVIP,
		Layout:      enums.Layout21,
	}
}

func sampleDocument(tickets ...Ticket) Document {
	return Document{
		Lang:      LangTH,
		Reference: "BX7K2M",
		IssuedAt:  time.Date(2026, 12, 5, 7, 30, 0, 0, time.UTC),
		Tickets:   tickets,
	}
}

// decodeQR rasterizes the page at 8 dots/mm and looks for a QR code in it.
func decodeQR(t *testing.T, c *canvas.Canvas, pageErr error) (string, error) {
	t.Helper()
	if pageErr != nil {
		t.Fatalf("page: %v", pageErr)
	}
	img := rasterizer.Draw(c, canvas.DPMM(8), canvas.DefaultColorSpace)
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		t.Fatalf("bitmap: %v", err)
	}
	hints := map[gozxing.DecodeHintType]any{gozxing.DecodeHintType_TRY_HARDER: true}
	res, err := qrcode.NewQRCodeReader().Decode(bmp, hints)
	if err != nil {
		return "", err
	}
	return res.GetText(), nil
}

func mustFonts(t *testing.T) *canvas.FontFamily {
	t.Helper()
	fam, err := loadFonts()
	if err != nil {
		t.Fatalf("load fonts: %v", err)
	}
	return fam
}

func TestRender_OnePagePerTicket(t *testing.T) {
	a, b, c := sampleTicket(), sampleTicket(), sampleTicket()
	b.Seat, c.Seat = "6B", "6C"
	out, err := Render(sampleDocument(a, b, c))
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF")) {
		t.Fatalf("output does not start with %%PDF: %q", out[:min(len(out), 16)])
	}
	pages := regexp.MustCompile(`/Type\s*/Page\b`).FindAll(out, -1)
	if len(pages) != 3 {
		t.Fatalf("got %d page objects, want 3", len(pages))
	}
}

func TestRender_NoTickets(t *testing.T) {
	if _, err := Render(sampleDocument()); err == nil {
		t.Fatal("Render with no tickets: want an error")
	}
}

func TestRender_QRDecodes(t *testing.T) {
	tk := sampleTicket()
	c, pageErr := page(tk, pageInfo{lang: LangTH, reference: "BX7K2M", issuedAt: time.Now(), index: 0, count: 1}, mustFonts(t))
	got, err := decodeQR(t, c, pageErr)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got != tk.QRToken {
		t.Fatalf("decoded %q, want %q", got, tk.QRToken)
	}
}

func TestRender_CancelledHasNoQR(t *testing.T) {
	tk := sampleTicket()
	tk.Status = enums.TicketStatusCancelled
	tk.QRToken = ""
	c, pageErr := page(tk, pageInfo{lang: LangTH, reference: "BX7K2M", issuedAt: time.Now(), index: 0, count: 1}, mustFonts(t))
	got, err := decodeQR(t, c, pageErr)
	if err == nil {
		t.Fatalf("decoded %q from a cancelled ticket, want no QR", got)
	}
	var notFound gozxing.NotFoundException
	if !errors.As(err, &notFound) {
		t.Fatalf("decode error = %v, want NotFound", err)
	}
}

func TestRender_LongNameWraps(t *testing.T) {
	fam := mustFonts(t)
	names := []string{
		"Maximilian Alexander Bartholomew Montgomery-Fitzgerald Smith", // 60 chars
		"นางสาวปิ่นฟ้าประภาพรรณ ศรีสุขใจเจริญรุ่งเรืองวงศ์ตระกูลไทยแท้", // long Thai, one space
		strings.Repeat("W", 60), // no break opportunity at all
	}
	for _, name := range names {
		for _, void := range []bool{false, true} {
			tk := sampleTicket()
			tk.Passenger = name
			if void {
				tk.Status, tk.QRToken = enums.TicketStatusCancelled, ""
			}
			_, l, err := fitPage(tk, pageInfo{lang: LangEN, reference: "BX7K2M", index: 0, count: 1}, fam)
			if err != nil {
				t.Fatalf("page: %v", err)
			}
			if l.passenger.x0 < l.leftColumn.x0-1e-6 || l.passenger.x1 > l.leftColumn.x1+1e-6 {
				t.Errorf("%q: name spans x %.2f-%.2f, outside the left column %.2f-%.2f",
					name, l.passenger.x0, l.passenger.x1, l.leftColumn.x0, l.leftColumn.x1)
			}
			if l.passenger.x1 >= l.rightColumn.x0 {
				t.Errorf("%q: name reaches x %.2f, under the QR column from %.2f", name, l.passenger.x1, l.rightColumn.x0)
			}
			if l.contentBottom > l.footerRule {
				t.Errorf("%q: content ends at %.2f, below the footer rule at %.2f", name, l.contentBottom, l.footerRule)
			}
		}
	}
	if long := passengerText(fam, names[0], false, 21); long.Lines() < 2 {
		t.Errorf("60-char name laid out on %d line(s), want it wrapped", long.Lines())
	}
}

func TestRender_LongRouteWraps(t *testing.T) {
	fam := mustFonts(t)
	tk := sampleTicket()
	tk.Destination = Station{NameTH: "บขส. ใหม่ อยุธยา", Province: "พระนครศรีอยุธยา"}
	for _, lang := range []Lang{LangTH, LangEN} {
		_, l, err := fitPage(tk, pageInfo{lang: lang, reference: "BX7K2M", index: 0, count: 1}, fam)
		if err != nil {
			t.Fatalf("page: %v", err)
		}
		if l.route.x0 < l.tripInner.x0-1e-6 || l.route.x1 > l.tripInner.x1+1e-6 {
			t.Errorf("%s: route spans x %.2f-%.2f, outside the trip box %.2f-%.2f",
				lang, l.route.x0, l.route.x1, l.tripInner.x0, l.tripInner.x1)
		}
	}
	// The route alone, in a box narrower than its one-line width, wraps at a
	// space and never inside "อยุธยา".
	face := fam.Face(17, canvas.Black, canvas.FontBold, canvas.FontNormal)
	route := StationLabel(sampleTicket().Origin, LangTH) + " → " + StationLabel(tk.Destination, LangTH)
	lines := wrapLines(face, route, tripW*0.6)
	if len(lines) < 2 {
		t.Fatalf("route on %d line(s) at 60%% width, want it wrapped", len(lines))
	}
	for _, ln := range lines {
		if face.TextWidth(ln) > tripW*0.6+1e-6 {
			t.Errorf("line %q is wider than the box", ln)
		}
		if strings.HasPrefix(ln, "า") || strings.HasSuffix(ln, "อยุธย") {
			t.Errorf("line %q breaks inside a word", ln)
		}
	}
}

// The DB allows 100 characters for a station's province, name_th and name_en
// and for a passenger's name; a ticket at all those limits must still keep its
// notes above the footer.
func TestRender_WorstCaseStaysAboveFooter(t *testing.T) {
	fam := mustFonts(t)
	fill := func(word string) string {
		r := []rune(strings.Repeat(word+" ", 100))
		return strings.TrimSpace(string(r[:100]))
	}
	variants := map[string]func(string) string{
		"words":    fill,
		"no-space": func(w string) string { return string([]rune(strings.Repeat(w, 100))[:100]) },
	}
	for vname, mk := range variants {
		en1, en2 := mk("Wolfeschlegelstein"), mk("Montgomery")
		origin := Station{NameTH: mk("กรุงเทพมหานคร"), NameEN: &en1, Province: mk("พระนครศรีอยุธยา")}
		dest := Station{NameTH: mk("เชียงใหม่อาเขต"), NameEN: &en2, Province: mk("Nakhon")}
		for _, lang := range []Lang{LangTH, LangEN} {
			for _, void := range []bool{false, true} {
				tk := sampleTicket()
				tk.Origin, tk.Destination = origin, dest
				tk.Passenger = mk("Wolfeschlegelsteinhausen")
				if void {
					tk.Status, tk.QRToken = enums.TicketStatusExpired, ""
				}
				_, l, err := fitPage(tk, pageInfo{lang: lang, reference: "BX7K2M", index: 9, count: 10}, fam)
				if err != nil {
					t.Fatalf("page: %v", err)
				}
				if l.contentBottom > l.footerRule {
					t.Errorf("%s/%s/void=%v: content ends at %.2fmm, below the footer rule at %.2fmm",
						vname, lang, void, l.contentBottom, l.footerRule)
				}
				if l.route.x1 > l.tripInner.x1+1e-6 || l.passenger.x1 >= l.rightColumn.x0 {
					t.Errorf("%s/%s/void=%v: text runs past its column", vname, lang, void)
				}
			}
		}
	}
}

func TestWrapLines_KeepsExplicitBreak(t *testing.T) {
	face := mustFonts(t).Face(14, canvas.Black, canvas.FontBold, canvas.FontNormal)
	got := wrapLines(face, "ส. 12 ธ.ค. 2569\n20:00 น.", 200)
	if len(got) != 2 || got[0] != "ส. 12 ธ.ค. 2569" || got[1] != "20:00 น." {
		t.Fatalf("wide box: got %q, want the date and the time on their own lines", got)
	}
	// Narrow enough to wrap the date: the time still starts its own line.
	narrow := face.TextWidth("ส. 12 ธ.ค.") + 0.5
	got = wrapLines(face, "ส. 12 ธ.ค. 2569\n20:00 น.", narrow)
	if len(got) != 3 || got[2] != "20:00 น." {
		t.Fatalf("narrow box: got %q, want [date part, year, time]", got)
	}
}

func TestStationLabel_EnFallsBackToThai(t *testing.T) {
	s := Station{NameTH: "อาเขต", NameEN: nil, Province: "เชียงใหม่"}
	if got := StationLabel(s, LangEN); got != "เชียงใหม่ (อาเขต)" {
		t.Errorf("en without name_en = %q", got)
	}
	empty := ""
	s.NameEN = &empty
	if got := StationLabel(s, LangEN); got != "เชียงใหม่ (อาเขต)" {
		t.Errorf("en with empty name_en = %q", got)
	}
	arcade := "Arcade"
	s.NameEN = &arcade
	if got := StationLabel(s, LangEN); got != "เชียงใหม่ (Arcade)" {
		t.Errorf("en with name_en = %q", got)
	}
	if got := StationLabel(s, LangTH); got != "เชียงใหม่ (อาเขต)" {
		t.Errorf("th = %q", got)
	}
}

func TestFormatDate(t *testing.T) {
	at := time.Date(2026, 12, 12, 13, 0, 0, 0, time.UTC)
	cases := []struct {
		lang       Lang
		date, time string
	}{
		{LangTH, "ส. 12 ธ.ค. 2569", "20:00 น."},
		{LangEN, "Sat, 12 Dec 2026", "20:00"},
	}
	for _, c := range cases {
		if got := formatDate(at, c.lang); got != c.date {
			t.Errorf("%s date = %q, want %q", c.lang, got, c.date)
		}
		if got := formatTime(at, c.lang); got != c.time {
			t.Errorf("%s time = %q, want %q", c.lang, got, c.time)
		}
	}
	// Bangkok midnight rolls the date over: 17:05Z is 00:05 the next day.
	late := time.Date(2026, 9, 6, 17, 5, 0, 0, time.UTC)
	if got := formatDate(late, LangTH); got != "จ. 7 ก.ย. 2569" {
		t.Errorf("th after Bangkok midnight = %q", got)
	}
	if got := formatTime(late, LangEN); got != "00:05" {
		t.Errorf("en time after Bangkok midnight = %q", got)
	}
}

func TestStrings_Complete(t *testing.T) {
	for _, lang := range []Lang{LangTH, LangEN} {
		table, ok := labels[lang]
		if !ok {
			t.Fatalf("no label table for %s", lang)
		}
		for _, k := range allLabelKeys {
			if strings.TrimSpace(table[k]) == "" {
				t.Errorf("%s: label %q missing", lang, k)
			}
		}
		if len(table) != len(allLabelKeys) {
			t.Errorf("%s: %d labels, want %d (a key not in allLabelKeys)", lang, len(table), len(allLabelKeys))
		}
	}
}

// A booking has one trip, so a ticket names no leg: no label is a leg name,
// and a one-ticket document still renders.
func TestLabels_NoLegNames(t *testing.T) {
	legNames := []string{"ขาไป", "ขากลับ", "Outbound", "Return"}
	for _, lang := range []Lang{LangTH, LangEN} {
		for k, v := range labels[lang] {
			for _, n := range legNames {
				if v == n {
					t.Errorf("%s: label %q is the leg name %q", lang, k, n)
				}
			}
		}
	}
	out, err := Render(sampleDocument(sampleTicket()))
	if err != nil || !bytes.HasPrefix(out, []byte("%PDF")) {
		t.Fatalf("Render = %d bytes, %v", len(out), err)
	}
}

func TestParseLang(t *testing.T) {
	cases := []struct {
		in   string
		want Lang
		ok   bool
	}{
		{"", LangTH, true},
		{"th", LangTH, true},
		{"en", LangEN, true},
		{"EN", "", false},
		{"fr", "", false},
	}
	for _, c := range cases {
		got, ok := ParseLang(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("ParseLang(%q) = %q, %v; want %q, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}
