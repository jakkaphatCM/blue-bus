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

func TestStationRefResponse_ProvinceEn(t *testing.T) {
	m := toJSON(t, newStationRefResponse(usecase.StationRef{PublicID: "S1", NameTH: "หมอชิต 2", Province: "กรุงเทพมหานคร"}))
	if m["provinceEn"] != "Bangkok" {
		t.Errorf("provinceEn = %v, want Bangkok", m["provinceEn"])
	}
	m = toJSON(t, newStationRefResponse(usecase.StationRef{PublicID: "S2", NameTH: "x", Province: "Atlantis"}))
	if v, ok := m["provinceEn"]; !ok || v != nil {
		t.Errorf("unknown province: provinceEn = %v (present %v), want null", v, ok)
	}
	m = toJSON(t, NewStationResponse(usecase.StationView{PublicID: "S3", NameTH: "x", Province: "เชียงใหม่"}))
	if m["provinceEn"] != "Chiang Mai" {
		t.Errorf("station response provinceEn = %v", m["provinceEn"])
	}
	m = toJSON(t, NewAdminStationResponse(usecase.AdminStationView{PublicID: "S4", NameTH: "x", Province: "ภูเก็ต"}))
	if m["provinceEn"] != "Phuket" {
		t.Errorf("admin station provinceEn = %v", m["provinceEn"])
	}
}
