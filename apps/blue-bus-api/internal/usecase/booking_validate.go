package usecase

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

const (
	maxBookingPassengers = 6
	nameMinRunes         = 2
)

var (
	phonePattern    = regexp.MustCompile(`^0\d{8,9}$`)
	passportPattern = regexp.MustCompile(`^[A-Z0-9]{6,9}$`)
	nationalIDDigit = regexp.MustCompile(`^\d{13}$`)
)

// BookingSeatInput is one seat a passenger will occupy.
type BookingSeatInput struct{ TripPublicID, SeatNo string }

type BookingPassengerInput struct {
	FullName string
	IDType   enums.IDDocType
	IDNumber string
	Seats    []BookingSeatInput
}

type CreateBookingInput struct {
	UserID       uint
	HoldPublicID string
	Phone, Email string
	Passengers   []BookingPassengerInput
}

// ValidateBookingRequest normalizes the request and reports every field
// problem at once. Whether the seats cover the hold is checked by the usecase,
// not here. Identity numbers are never copied into errors.
func ValidateBookingRequest(in CreateBookingInput) (CreateBookingInput, []apperror.FieldError) {
	var fields []apperror.FieldError
	out := in
	out.HoldPublicID = strings.TrimSpace(in.HoldPublicID)
	out.Phone = normalizePhone(in.Phone)
	out.Email = normalizeEmail(in.Email)

	if out.HoldPublicID == "" {
		fields = append(fields, apperror.Required("holdId"))
	}
	switch {
	case out.Phone == "":
		fields = append(fields, apperror.Required("contact.phone"))
	case !phonePattern.MatchString(out.Phone):
		fields = append(fields, apperror.InvalidPhone("contact.phone"))
	}
	fields = append(fields, validateEmailField("contact.email", out.Email)...)

	switch {
	case len(in.Passengers) == 0:
		return out, append(fields, apperror.Required("passengers"))
	case len(in.Passengers) > maxBookingPassengers:
		return out, append(fields, apperror.TooLong("passengers", maxBookingPassengers))
	}

	out.Passengers = make([]BookingPassengerInput, len(in.Passengers))
	for i, p := range in.Passengers {
		p.FullName = normalizeName(p.FullName)
		p.IDType = enums.IDDocType(strings.TrimSpace(string(p.IDType)))
		prefix := fmt.Sprintf("passengers[%d].", i)

		if !validName(p.FullName) {
			fields = append(fields, apperror.InvalidName(prefix+"fullName"))
		}
		if !p.IDType.Valid() {
			fields = append(fields, apperror.InvalidValue(prefix+"idType"))
		} else {
			p.IDNumber = normalizeIDNumber(p.IDType, p.IDNumber)
			ok := passportPattern.MatchString(p.IDNumber)
			if p.IDType == enums.IDDocNationalID {
				ok = validThaiNationalID(p.IDNumber)
			}
			if !ok {
				fields = append(fields, apperror.InvalidIDNumber(prefix+"idNumber"))
			}
		}
		if len(p.Seats) == 0 {
			fields = append(fields, apperror.Required(prefix+"seats"))
		}
		out.Passengers[i] = p
	}
	return out, fields
}

// normalizeName trims and collapses inner whitespace to single spaces.
func normalizeName(s string) string { return strings.Join(strings.Fields(s), " ") }

// validName accepts a normalized name of 2..100 runes made of Thai letters and
// marks, Latin letters, space, '.', '-' and the apostrophe ('). Digits (Thai
// included) fail.
func validName(s string) bool {
	if n := utf8.RuneCountInString(s); n < nameMinRunes || n > nameMaxRunes {
		return false
	}
	for _, r := range s {
		switch {
		case r == ' ' || r == '.' || r == '-' || r == '\'':
		case unicode.Is(unicode.Thai, r) && (unicode.IsLetter(r) || unicode.IsMark(r)):
		case unicode.Is(unicode.Latin, r) && unicode.IsLetter(r):
		default:
			return false
		}
	}
	return true
}

// normalizePhone removes spaces and dashes.
func normalizePhone(s string) string {
	return strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(s))
}

// normalizeIDNumber removes separators; passports are also uppercased.
func normalizeIDNumber(t enums.IDDocType, s string) string {
	switch t {
	case enums.IDDocNationalID:
		return strings.NewReplacer(" ", "", "-", "").Replace(s)
	case enums.IDDocPassport:
		return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
	}
	return strings.TrimSpace(s)
}

// validThaiNationalID checks 13 digits and the mod-11 check digit.
func validThaiNationalID(d string) bool {
	if !nationalIDDigit.MatchString(d) {
		return false
	}
	sum := 0
	for i := 0; i < 12; i++ {
		sum += int(d[i]-'0') * (13 - i)
	}
	return (11-sum%11)%10 == int(d[12]-'0')
}

// IDLast4 is the only form of an identity number any view may return.
func IDLast4(number string) string {
	r := []rune(number)
	if len(r) <= 4 {
		return number
	}
	return string(r[len(r)-4:])
}
