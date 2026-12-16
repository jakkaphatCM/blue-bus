package usecase

import (
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// emailRoute names each station with its province, in Thai and in English.
// English falls back to the Thai station name when it has no English one,
// and to the stored province outside the 77.
func TestEmailRoute_ThaiAndEnglish(t *testing.T) {
	moChit := "Mo Chit 2"
	origin := models.Station{Province: "กรุงเทพมหานคร", NameTH: "หมอชิต 2", NameEN: &moChit}
	dest := models.Station{Province: "ชลบุรี", NameTH: "บขส. 2"}
	th, en := emailRoute(origin, dest)
	if th != "กรุงเทพมหานคร (หมอชิต 2) → ชลบุรี (บขส. 2)" {
		t.Errorf("th = %q", th)
	}
	if en != "Bangkok (Mo Chit 2) → Chon Buri (บขส. 2)" {
		t.Errorf("en = %q", en)
	}
	empty := ""
	odd := models.Station{Province: "Atlantis", NameTH: "ท่า", NameEN: &empty}
	if _, en := emailRoute(odd, odd); en != "Atlantis (ท่า) → Atlantis (ท่า)" {
		t.Errorf("fallback en = %q", en)
	}
}
