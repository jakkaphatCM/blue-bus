package usecase

import (
	"maps"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/infrastructure/omise"
)

func TestStringMetadata_KeepsOnlyStrings(t *testing.T) {
	got := stringMetadata(omise.Refund{Metadata: map[string]any{
		refundMetaKey: "01JOB", "ticket": float64(42), "note": map[string]any{"a": 1}, "gone": nil,
	}})
	if want := map[string]string{refundMetaKey: "01JOB"}; !maps.Equal(got, want) {
		t.Errorf("metadata = %v, want %v", got, want)
	}
}
