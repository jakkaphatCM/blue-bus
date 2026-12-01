package securetoken_test

import (
	"bytes"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/securetoken"
)

func TestSecureToken_HashMatches(t *testing.T) {
	plain, hash, err := securetoken.New()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(securetoken.Hash(plain), hash) {
		t.Fatal("hash mismatch")
	}
	if len(hash) != 32 || len(plain) != 43 {
		t.Fatalf("lens: hash=%d plain=%d", len(hash), len(plain))
	}
	p2, _, _ := securetoken.New()
	if p2 == plain {
		t.Fatal("tokens must differ")
	}
}
