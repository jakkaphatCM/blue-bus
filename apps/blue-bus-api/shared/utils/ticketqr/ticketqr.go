// Package ticketqr signs and verifies ticket QR tokens:
// "BBT1." + ticket public ID + "." + base32 of the first 16 bytes of
// HMAC-SHA256(secret, "BBT1.<id>"). A token carries no expiry and no status.
package ticketqr

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"regexp"
	"strings"
)

// Prefix is the token version marker.
const Prefix = "BBT1"

const (
	idLen  = 26
	sigLen = 26 // 16 bytes in unpadded base32
	sigRaw = 16
)

// ErrInvalid is the only error Verify returns.
var ErrInvalid = errors.New("ticketqr: invalid token")

var (
	idShape  = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{26}$`)
	sigShape = regexp.MustCompile(`^[A-Z2-7]{26}$`)
	enc      = base32.StdEncoding.WithPadding(base32.NoPadding)
)

func mac(secret []byte, signed string) []byte {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(signed))
	return h.Sum(nil)[:sigRaw]
}

// Sign returns the QR token for a ticket public ID.
func Sign(secret []byte, ticketPublicID string) string {
	signed := Prefix + "." + ticketPublicID
	return signed + "." + enc.EncodeToString(mac(secret, signed))
}

// Verify checks the shape and signature of token and returns the ticket
// public ID. Every failure is ErrInvalid.
func Verify(secret []byte, token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != Prefix || !idShape.MatchString(parts[1]) || !sigShape.MatchString(parts[2]) {
		return "", ErrInvalid
	}
	got, err := enc.DecodeString(parts[2])
	if err != nil || len(got) != sigRaw {
		return "", ErrInvalid
	}
	if !hmac.Equal(got, mac(secret, parts[0]+"."+parts[1])) {
		return "", ErrInvalid
	}
	return parts[1], nil
}
