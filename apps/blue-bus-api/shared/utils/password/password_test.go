package password_test

import (
	"strings"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/password"
)

func TestHash_VerifyRoundTrip(t *testing.T) {
	h, err := password.Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	ok, err := password.Verify("correct horse", h)
	if err != nil || !ok {
		t.Fatalf("want true,nil got %v,%v", ok, err)
	}
	ok, err = password.Verify("wrong", h)
	if err != nil || ok {
		t.Fatalf("want false,nil got %v,%v", ok, err)
	}
}

func TestHash_IsSaltedAndPHC(t *testing.T) {
	a, _ := password.Hash("same")
	b, _ := password.Hash("same")
	if a == b {
		t.Fatal("hashes must differ")
	}
	for _, h := range []string{a, b} {
		if !strings.HasPrefix(h, "$argon2id$v=19$m=65536,t=3,p=2$") {
			t.Fatalf("bad prefix: %s", h)
		}
	}
}

func TestVerify_RejectsMalformedEncoding(t *testing.T) {
	for _, enc := range []string{
		"not-a-hash",
		"$argon2i$v=19$m=65536,t=3,p=2$AAAA$AAAA",
		"$argon2id$v=18$m=65536,t=3,p=2$AAAA$AAAA",
		"$argon2id$v=19$m=65536,t=3,p=2$!!!$AAAA",
		"$argon2id$v=19$m=65536,t=3,p=2$AAAA",
		"$argon2id$v=19$m=x,t=3,p=2$AAAA$AAAA",
	} {
		if _, err := password.Verify("x", enc); err == nil {
			t.Errorf("expected error for %q", enc)
		}
	}
}

func TestVerifyDummy_DoesNotPanic(t *testing.T) {
	password.VerifyDummy("anything")
}
