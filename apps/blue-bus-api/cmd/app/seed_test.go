package main

import "testing"

func TestSeedCmd_DefaultDays(t *testing.T) {
	cmd := newSeedCmd()
	f := cmd.Flags().Lookup("days")
	if f == nil {
		t.Fatal("seed command should define --days")
	}
	if f.DefValue != "14" {
		t.Errorf("--days default = %q, want 14", f.DefValue)
	}
}
