package thaiprovince

import (
	"strings"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seed"
)

func TestNames(t *testing.T) {
	got := Names()
	if len(got) != 77 {
		t.Fatalf("len = %d, want 77", len(got))
	}
	seen := map[string]bool{}
	for _, n := range got {
		if n != strings.TrimSpace(n) || n == "" {
			t.Errorf("%q is not trimmed", n)
		}
		if seen[n] {
			t.Errorf("duplicate %q", n)
		}
		seen[n] = true
	}
	for _, s := range seed.Stations {
		if !seen[s.Province] {
			t.Errorf("seed province %q missing", s.Province)
		}
	}
	got[0] = "x"
	if Names()[0] == "x" {
		t.Error("Names must return a copy")
	}
}

func TestValid(t *testing.T) {
	for in, want := range map[string]bool{
		"กรุงเทพมหานคร": true, " เชียงใหม่ ": true,
		"กรุงเทพฯ": false, "": false, "Chonburi": false,
	} {
		if Valid(in) != want {
			t.Errorf("Valid(%q) != %v", in, want)
		}
	}
}
