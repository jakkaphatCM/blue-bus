package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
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

func TestCreateUserCmd_PresetFlag(t *testing.T) {
	run := func(t *testing.T, extra ...string) usecase.CreateUserInput {
		t.Helper()
		var got usecase.CreateUserInput
		cmd := newCreateUserCmdWith(func(_ *cobra.Command, in usecase.CreateUserInput) error {
			got = in
			return nil
		})
		cmd.SetArgs(append([]string{"--role", "staff", "--email", "a@b.c", "--name", "A", "--password-stdin"}, extra...))
		cmd.SetIn(strings.NewReader("secret-pass-123\n"))
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("Execute: %v", err)
		}
		return got
	}

	if in := run(t, "--preset", "supervisor"); in.StaffPreset == nil || *in.StaffPreset != enums.StaffPresetSupervisor {
		t.Errorf("StaffPreset = %v, want supervisor", in.StaffPreset)
	}
	if in := run(t); in.StaffPreset != nil {
		t.Errorf("StaffPreset = %v, want nil without the flag", *in.StaffPreset)
	}
}
