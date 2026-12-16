package usecase

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

const (
	nameMaxRunes     = 100
	passwordMinRunes = 8
	passwordMaxRunes = 128
)

// normalizeEmail trims and lowercases an email (D22). Every lookup and every
// write goes through it; repositories store and match the value as given.
func normalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// validateName checks an already trimmed name: 1..100 characters.
func validateName(name string) []apperror.FieldError {
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		return []apperror.FieldError{apperror.Required("name")}
	case n > nameMaxRunes:
		return []apperror.FieldError{apperror.TooLong("name", nameMaxRunes)}
	}
	return nil
}

// validateEmail checks an already normalized email. It must parse as a bare
// address: display names and angle brackets are rejected.
func validateEmail(email string) []apperror.FieldError {
	return validateEmailField("email", email)
}

// validateEmailField is validateEmail for a named request field.
func validateEmailField(field, email string) []apperror.FieldError {
	if email == "" {
		return []apperror.FieldError{apperror.Required(field)}
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return []apperror.FieldError{apperror.InvalidEmail(field)}
	}
	return nil
}

// validatePassword counts characters (runes), not bytes (D15): 8..128.
func validatePassword(plain string) []apperror.FieldError {
	return validatePasswordField("password", plain)
}

// validatePasswordField is validatePassword for a named request field.
func validatePasswordField(field, plain string) []apperror.FieldError {
	switch n := utf8.RuneCountInString(plain); {
	case n == 0:
		return []apperror.FieldError{apperror.Required(field)}
	case n < passwordMinRunes:
		return []apperror.FieldError{apperror.TooShort(field, passwordMinRunes)}
	case n > passwordMaxRunes:
		return []apperror.FieldError{apperror.TooLong(field, passwordMaxRunes)}
	}
	return nil
}

func validRole(r enums.Role) bool {
	return r == enums.RoleCustomer || r == enums.RoleAdmin || r == enums.RoleStaff
}

// validateProfile trims and checks a profile edit, reporting every bad field
// at once. It returns the trimmed input and the normalized phone (nil when
// empty).
func validateProfile(in UpdateProfileInput) (UpdateProfileInput, *string, []apperror.FieldError) {
	in.Name = strings.TrimSpace(in.Name)
	fields := validateName(in.Name)
	var phone *string
	if p := normalizePhone(strings.TrimSpace(in.Phone)); p != "" {
		if phonePattern.MatchString(p) {
			phone = &p
		} else {
			fields = append(fields, apperror.InvalidPhone("phone"))
		}
	}
	if !validLanguage(in.Language) {
		fields = append(fields, apperror.InvalidValue("language"))
	}
	return in, phone, fields
}

// validateLanguage checks a language on its own: empty is REQUIRED, anything
// but th or en is INVALID_VALUE.
func validateLanguage(language string) []apperror.FieldError {
	if validLanguage(language) {
		return nil
	}
	if language == "" {
		return []apperror.FieldError{apperror.Required("language")}
	}
	return []apperror.FieldError{apperror.InvalidValue("language")}
}

// validLanguage is the one definition of a storable page language.
func validLanguage(s string) bool { return s == "th" || s == "en" }
