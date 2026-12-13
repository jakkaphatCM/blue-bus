package responseForm

import (
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
)

// Every station ref on the wire carries the station's address.
func TestNewStationRefResponse_Address(t *testing.T) {
	m := toJSON(t, newStationRefResponse(usecase.StationRef{PublicID: "S1", NameTH: "อาเขต", Province: "เชียงใหม่", Address: "ถนนแก้วนวรัฐ"}))
	if m["address"] != "ถนนแก้วนวรัฐ" {
		t.Errorf("address = %v, want ถนนแก้วนวรัฐ", m["address"])
	}
}
