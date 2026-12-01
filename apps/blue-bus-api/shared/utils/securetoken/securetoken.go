// Package securetoken creates opaque random tokens stored only as SHA-256 hashes.
package securetoken

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// New returns a base64url (no padding) token of 32 random bytes and its SHA-256 hash.
func New() (plain string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", nil, err
	}
	plain = base64.RawURLEncoding.EncodeToString(b)
	return plain, Hash(plain), nil
}

// Hash returns the SHA-256 of plain.
func Hash(plain string) []byte {
	sum := sha256.Sum256([]byte(plain))
	return sum[:]
}
