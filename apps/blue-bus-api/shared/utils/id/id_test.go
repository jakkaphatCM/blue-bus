package id_test

import (
	"strings"
	"testing"

	"github.com/oklog/ulid/v2"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/utils/id"
)

func TestID_New_IsULID(t *testing.T) {
	v := id.New()
	if len(v) != 26 {
		t.Fatalf("len %d", len(v))
	}
	if _, err := ulid.Parse(v); err != nil {
		t.Fatal(err)
	}
}

func TestID_Valid(t *testing.T) {
	if !id.Valid(id.New()) {
		t.Error("Valid(New()) = false")
	}
	for _, s := range []string{"", "../../bus-images/x", "01ARZ3NDEKTSV4RRFFQ69G5FA", strings.ToLower(id.New()), id.New() + "/x"} {
		if id.Valid(s) {
			t.Errorf("Valid(%q) = true", s)
		}
	}
}
