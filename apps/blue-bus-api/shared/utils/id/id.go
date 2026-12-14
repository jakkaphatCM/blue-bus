// Package id generates public identifiers.
package id

import "github.com/oklog/ulid/v2"

// New returns a new ULID string.
func New() string { return ulid.Make().String() }

// Valid reports whether s is a ULID as New makes it (26 Crockford base32
// characters, upper case).
func Valid(s string) bool {
	u, err := ulid.ParseStrict(s)
	return err == nil && u.String() == s
}
