// Package password hashes and verifies passwords with argon2id in PHC format.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"

	"golang.org/x/crypto/argon2"
)

const (
	memoryKiB uint32 = 65536
	timeCost  uint32 = 3
	threads   uint8  = 2
	saltLen          = 16
	keyLen           = 32
)

// ErrInvalidHash is returned when an encoded hash is malformed.
var ErrInvalidHash = errors.New("password: invalid encoded hash")

var b64 = base64.RawStdEncoding

// Hash returns a PHC string: $argon2id$v=19$m=65536,t=3,p=2$<salt>$<key>.
func Hash(plain string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(plain), salt, timeCost, memoryKiB, threads, keyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memoryKiB, timeCost, threads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// Verify checks plain against encoded in constant time. Parameters, salt and
// key length are read from encoded. A malformed encoding returns an error.
func Verify(plain, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, ErrInvalidHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, ErrInvalidHash
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil || m == 0 || t == 0 || p == 0 {
		return false, ErrInvalidHash
	}
	salt, err := b64.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return false, ErrInvalidHash
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false, ErrInvalidHash
	}
	got := argon2.IDKey([]byte(plain), salt, t, m, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

var (
	dummyOnce sync.Once
	dummyHash string
)

// VerifyDummy runs a verify against a lazily computed hash so a missing user
// costs the same as a real one. The result is discarded.
func VerifyDummy(plain string) {
	dummyOnce.Do(func() {
		dummyHash, _ = Hash("blue-bus-dummy-password")
	})
	_, _ = Verify(plain, dummyHash)
}
