package usecase

import (
	"crypto/rand"
	"math/big"
)

// bookingReferenceAlphabet leaves out the look-alikes 0 O 1 I L.
const bookingReferenceAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

const bookingReferenceLen = 6

// newBookingReference draws a 6 character reference, each character from
// crypto/rand. Uniqueness is enforced by the database; callers retry.
func newBookingReference() string {
	alphabetLen := big.NewInt(int64(len(bookingReferenceAlphabet)))
	b := make([]byte, bookingReferenceLen)
	for i := range b {
		n, err := rand.Int(rand.Reader, alphabetLen)
		if err != nil {
			panic(err) // crypto/rand failure is unrecoverable
		}
		b[i] = bookingReferenceAlphabet[n.Int64()]
	}
	return string(b)
}
