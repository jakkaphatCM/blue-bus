package usecase

import (
	"strings"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

func TestNormalizeName(t *testing.T) {
	if got := normalizeName("  ณัฐพงศ์   ศรีสุข "); got != "ณัฐพงศ์ ศรีสุข" || !validName(got) {
		t.Fatalf("got %q valid=%v", got, validName(got))
	}
	for _, ok := range []string{"เกื้อกูล", "Jane O'Neil-Smith", "J. Doe"} {
		if !validName(normalizeName(ok)) {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"A", "Somchai 2", "สมชาย😀", "สมชาย ๑", strings.Repeat("ก", 101)} {
		if validName(normalizeName(bad)) {
			t.Errorf("%q should be invalid", bad)
		}
	}
	if !validName(strings.Repeat("ก", 100)) {
		t.Error("100 runes should be valid")
	}
}

func TestNormalizePhone(t *testing.T) {
	if got := normalizePhone("081-234-5678"); got != "0812345678" {
		t.Errorf("got %q", got)
	}
	if got := normalizePhone("02 123 4567"); got != "021234567" {
		t.Errorf("got %q", got)
	}
	for _, bad := range []string{"81234", "+66812345678", "08123456789"} {
		if phonePattern.MatchString(normalizePhone(bad)) {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestNormalizeIDNumber(t *testing.T) {
	got := normalizeIDNumber(enums.IDDocNationalID, "1-1037-01234-52-1")
	if got != "1103701234521" || !validThaiNationalID(got) {
		t.Errorf("got %q", got)
	}
	if validThaiNationalID("1103701234529") {
		t.Error("bad check digit accepted")
	}
	if validThaiNationalID("110370123452") {
		t.Error("12 digits accepted")
	}
	p := normalizeIDNumber(enums.IDDocPassport, "aa 1234567")
	if p != "AA1234567" || !passportPattern.MatchString(p) {
		t.Errorf("got %q", p)
	}
	for _, bad := range []string{"AB12", "AB-123456"} {
		if passportPattern.MatchString(normalizeIDNumber(enums.IDDocPassport, bad)) {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func fieldCodeMap(fs []apperror.FieldError) map[string]string {
	m := map[string]string{}
	for _, f := range fs {
		m[f.Field] = f.Code
	}
	return m
}

func TestValidateBookingRequest_Fields(t *testing.T) {
	_, fs := ValidateBookingRequest(CreateBookingInput{})
	m := fieldCodeMap(fs)
	for _, f := range []string{"holdId", "contact.phone", "contact.email", "passengers"} {
		if m[f] != "REQUIRED" {
			t.Errorf("%s = %q", f, m[f])
		}
	}

	_, fs = ValidateBookingRequest(CreateBookingInput{HoldPublicID: "h", Phone: "0812345678", Email: "a@b.co",
		Passengers: make([]BookingPassengerInput, 7)})
	if fieldCodeMap(fs)["passengers"] != "TOO_LONG" {
		t.Errorf("got %v", fs)
	}

	seat := []BookingSeatInput{{TripPublicID: "t", SeatNo: "1A"}}
	out, fs := ValidateBookingRequest(CreateBookingInput{HoldPublicID: "h", Phone: "081-234-5678", Email: " A@B.co ",
		Passengers: []BookingPassengerInput{
			{FullName: " Jane  Doe ", IDType: "visa", IDNumber: "x", Seats: seat},
			{FullName: "A", IDType: enums.IDDocNationalID, IDNumber: "1103701234529"},
			{FullName: "Jane Doe", IDType: enums.IDDocPassport, IDNumber: "aa 1234567", Seats: seat},
		}})
	m = fieldCodeMap(fs)
	want := map[string]string{
		"passengers[0].idType":   "INVALID_VALUE",
		"passengers[1].fullName": "INVALID_NAME",
		"passengers[1].idNumber": "INVALID_ID_NUMBER",
		"passengers[1].seats":    "REQUIRED",
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %q want %q (all %v)", k, m[k], v, fs)
		}
	}
	if len(fs) != len(want) {
		t.Errorf("extra errors: %v", fs)
	}
	if out.Phone != "0812345678" || out.Email != "a@b.co" || out.Passengers[0].FullName != "Jane Doe" ||
		out.Passengers[2].IDNumber != "AA1234567" {
		t.Errorf("not normalized: %+v", out)
	}
}

func TestIDLast4(t *testing.T) {
	if IDLast4("1103701234523") != "4523" || IDLast4("AB12") != "AB12" {
		t.Error("IDLast4")
	}
}
