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
		LegIndex:    0,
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
		txt := passengerText(fam, name, false)
		b := txt.Bounds()
		if b.W() > leftColumnWidth+1e-6 {
			t.Errorf("%q: width %.2fmm exceeds the left column (%.2fmm)", name, b.W(), leftColumnWidth)
		}
		if b.X0 < -1e-6 {
			t.Errorf("%q: starts left of the column (x0 = %.2f)", name, b.X0)
		}
	}
	long := passengerText(fam, names[0], false)
	if long.Lines() < 2 {
		t.Errorf("60-char name laid out on %d line(s), want it wrapped", long.Lines())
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
