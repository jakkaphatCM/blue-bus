package enums

import "testing"

func TestApp_Allows(t *testing.T) {
	tests := []struct {
		name string
		app  App
		role Role
		want bool
	}{
		{"client allows customer", AppClient, RoleCustomer, true},
		{"client refuses admin", AppClient, RoleAdmin, false},
		{"client refuses staff", AppClient, RoleStaff, false},
		{"backoffice allows admin", AppBackoffice, RoleAdmin, true},
		{"backoffice allows staff", AppBackoffice, RoleStaff, true},
		{"backoffice refuses customer", AppBackoffice, RoleCustomer, false},
		{"unknown app allows nothing", App("other"), RoleCustomer, false},
		{"unknown app refuses admin", App(""), RoleAdmin, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.app.Allows(tt.role); got != tt.want {
				t.Fatalf("Allows(%q) = %v, want %v", tt.role, got, tt.want)
			}
		})
	}
}

func TestApp_Valid(t *testing.T) {
	if !AppClient.Valid() || !AppBackoffice.Valid() {
		t.Fatal("known apps must be valid")
	}
	if App("x").Valid() || App("").Valid() {
		t.Fatal("unknown apps must be invalid")
	}
}
