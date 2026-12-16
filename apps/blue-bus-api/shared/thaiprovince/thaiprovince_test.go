package thaiprovince

import (
	"encoding/json"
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

func TestEnglish_All77(t *testing.T) {
	if len(namesEn(t)) != 77 || len(names) != 77 {
		t.Fatalf("lengths th=%d en=%d, want 77", len(names), len(namesEn(t)))
	}
	seen := map[string]bool{}
	for _, th := range names {
		e, ok := English(th)
		if !ok || e == "" {
			t.Errorf("no English name for %q", th)
		}
		if seen[e] {
			t.Errorf("duplicate English name %q", e)
		}
		seen[e] = true
	}
	for in, want := range map[string]string{
		"กรุงเทพมหานคร": "Bangkok", " เชียงใหม่ ": "Chiang Mai",
		"ชลบุรี": "Chon Buri", "นครราชสีมา": "Nakhon Ratchasima",
		"พังงา": "Phang Nga", "อุบลราชธานี": "Ubon Ratchathani",
	} {
		if got, ok := English(in); !ok || got != want {
			t.Errorf("English(%q) = %q, %v", in, got, ok)
		}
	}
	if got, ok := English("ไม่มี"); ok || got != "" {
		t.Errorf("English(unknown) = %q, %v", got, ok)
	}
}

func namesEn(t *testing.T) []string {
	t.Helper()
	var out []string
	if err := json.Unmarshal(rawEn, &out); err != nil {
		t.Fatal(err)
	}
	return out
}
