package ticketqr

import (
	"errors"
	"regexp"
	"strings"
	"testing"
)

const testID = "01JEZ8T6Q4W1N9V3K5M7P2R8XA"

var tokenShape = regexp.MustCompile(`^BBT1\.[0-9A-HJKMNP-TV-Z]{26}\.[A-Z2-7]{26}$`)

func TestSignVerify(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	token := Sign(secret, testID)
	if len(token) != 58 || !tokenShape.MatchString(token) {
		t.Fatalf("token = %q (len %d), bad shape", token, len(token))
	}
	got, err := Verify(secret, token)
	if err != nil || got != testID {
		t.Fatalf("Verify = %q, %v; want %q", got, err, testID)
	}

	flip := func(s string, i int) string {
		b := []byte(s)
		if b[i] == 'A' {
			b[i] = 'B'
		} else {
			b[i] = 'A'
		}
		return string(b)
	}
	parts := strings.Split(token, ".")
	tests := []struct {
		name   string
		secret []byte
		token  string
	}{
		{"changed id char", secret, flip(token, 6)},
		{"changed signature char", secret, flip(token, 40)},
		{"other secret", []byte("another-secret-another-secret-xx"), token},
		{"prefix BBT2", secret, "BBT2." + parts[1] + "." + parts[2]},
		{"two parts", secret, parts[0] + "." + parts[1]},
		{"four parts", secret, token + ".AAAA"},
		{"lowercase", secret, strings.ToLower(token)},
		{"empty", secret, ""},
		{"25-char id", secret, Sign(secret, testID[:25])},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := Verify(tt.secret, tt.token)
			if !errors.Is(err, ErrInvalid) || id != "" {
				t.Fatalf("Verify = %q, %v; want ErrInvalid", id, err)
			}
		})
	}
}

// The 26th base32 character carries 2 unused bits; every variant of it that
// decodes to the same bytes must still be refused.
func TestVerify_RejectsNonCanonicalLastChar(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	token := Sign(secret, testID)
	last := token[len(token)-1]
	for _, c := range []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") {
		if c == last {
			continue
		}
		alt := token[:len(token)-1] + string(c)
		if id, err := Verify(secret, alt); !errors.Is(err, ErrInvalid) || id != "" {
			t.Errorf("Verify(%q) = %q, %v; want ErrInvalid", alt, id, err)
		}
	}
}
