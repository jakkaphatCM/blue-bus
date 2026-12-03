package usecase

import (
	"strings"
	"testing"
)

func TestBookingReference(t *testing.T) {
	for i := 0; i < 1000; i++ {
		r := newBookingReference()
		if len([]rune(r)) != 6 {
			t.Fatalf("len %q", r)
		}
		for _, c := range r {
			if !strings.ContainsRune(bookingReferenceAlphabet, c) || strings.ContainsRune("0O1IL", c) {
				t.Fatalf("bad char %q in %q", c, r)
			}
		}
	}
}
