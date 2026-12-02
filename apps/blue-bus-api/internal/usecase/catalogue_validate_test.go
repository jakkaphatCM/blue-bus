package usecase

import "testing"

func TestNormalizePlate(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"trims", "  10-1001 กรุงเทพมหานคร ", "10-1001 กรุงเทพมหานคร"},
		{"tabs", "10-1001\t\tกรุงเทพมหานคร", "10-1001 กรุงเทพมหานคร"},
		{"clean", "10-1001 กรุงเทพมหานคร", "10-1001 กรุงเทพมหานคร"},
		{"nbsp", "10-1001  กรุงเทพมหานคร", "10-1001 กรุงเทพมหานคร"},
		{"empty", "", ""},
		{"only space", " \t ", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizePlate(tt.in); got != tt.want {
				t.Fatalf("NormalizePlate(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
