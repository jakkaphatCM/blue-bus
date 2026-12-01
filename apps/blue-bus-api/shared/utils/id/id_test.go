package id_test

import (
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
