package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCreateUserCmd_RequiresRoleEmailName(t *testing.T) {
	cmd := newCreateUserCmd()
	cmd.SetArgs([]string{})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected an error when required flags are missing")
	}
	for _, name := range []string{"role", "email", "name"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q should name %q", err.Error(), name)
		}
	}
}
