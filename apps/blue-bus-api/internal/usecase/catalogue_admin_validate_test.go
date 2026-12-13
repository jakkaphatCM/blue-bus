package usecase

import (
	"reflect"
	"strings"
	"testing"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// validationCodes lists err's field errors as "field:CODE", failing unless
// err is a VALIDATION_FAILED AppError. (fieldCodes is the same helper, but
// only in the integration build.)
func validationCodes(t *testing.T, err error) []string {
	t.Helper()
	ae := asAppError(t, err)
	if ae.Code != "VALIDATION_FAILED" {
		t.Fatalf("code = %s, want VALIDATION_FAILED", ae.Code)
	}
	out := make([]string, len(ae.Fields))
	for i, f := range ae.Fields {
		out[i] = f.Field + ":" + f.Code
	}
	return out
}

func TestValidateStation(t *testing.T) {
	// "ก" is one code point but three bytes, so these limits count runes.
	thai := func(n int) string { return strings.Repeat("ก", n) }
	valid := StationInput{NameTH: "หมอชิต 2", Province: "กรุงเทพมหานคร", Address: "999 ถนนกำแพงเพชร 2"}

	t.Run("create trims every field", func(t *testing.T) {
		in := StationInput{NameTH: "  หมอชิต 2 ", NameEN: ptr(" Mo Chit 2  "), Province: " กรุงเทพมหานคร ", Address: "\t999 ถนน\n"}
		got, err := validateStationInput(in)
		if err != nil {
			t.Fatalf("validate: %v", err)
		}
		want := StationInput{NameTH: "หมอชิต 2", NameEN: ptr("Mo Chit 2"), Province: "กรุงเทพมหานคร", Address: "999 ถนน"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v (nameEn %v), want %+v", got, *got.NameEN, want)
		}
	})

	t.Run("create boundaries", func(t *testing.T) {
		in := valid
		in.NameTH, in.NameEN, in.Address = thai(100), ptr(thai(100)), thai(500)
		if _, err := validateStationInput(in); err != nil {
			t.Fatalf("at the limits: %v", err)
		}
		in.NameTH, in.NameEN, in.Province, in.Address = thai(101), ptr(thai(101)), thai(101), thai(501)
		_, err := validateStationInput(in)
		want := []string{"nameTh:TOO_LONG", "nameEn:TOO_LONG", "province:TOO_LONG", "address:TOO_LONG"}
		if got := validationCodes(t, err); !reflect.DeepEqual(got, want) {
			t.Fatalf("fields = %v, want %v", got, want)
		}
	})

	t.Run("create reports every problem at once", func(t *testing.T) {
		_, err := validateStationInput(StationInput{NameTH: "  ", NameEN: ptr("   "), Province: "Atlantis", Address: ""})
		want := []string{"nameTh:REQUIRED", "nameEn:REQUIRED", "province:INVALID_VALUE", "address:REQUIRED"}
		if got := validationCodes(t, err); !reflect.DeepEqual(got, want) {
			t.Fatalf("fields = %v, want %v", got, want)
		}
		_, err = validateStationInput(StationInput{})
		want = []string{"nameTh:REQUIRED", "province:REQUIRED", "address:REQUIRED"}
		if got := validationCodes(t, err); !reflect.DeepEqual(got, want) {
			t.Fatalf("empty fields = %v, want %v", got, want)
		}
	})

	t.Run("create without nameEn", func(t *testing.T) {
		got, err := validateStationInput(valid)
		if err != nil || got.NameEN != nil {
			t.Fatalf("got %+v, %v", got, err)
		}
	})

	stored := models.Station{NameTH: "A", NameEN: ptr("A-en"), Province: "Chonburi", Address: "1 Main Road", Status: enums.CatalogueStatusActive}

	t.Run("patch keeps an unchanged out-of-list province", func(t *testing.T) {
		got, err := applyStationPatch(stored, StationPatch{Address: ptr(" 2 Side Road "), Province: ptr(" Chonburi ")})
		if err != nil {
			t.Fatalf("patch: %v", err)
		}
		if got.Address != "2 Side Road" || got.Province != "Chonburi" || got.NameTH != "A" || *got.NameEN != "A-en" {
			t.Fatalf("got %+v", got)
		}
	})

	t.Run("patch checks a changed province", func(t *testing.T) {
		_, err := applyStationPatch(stored, StationPatch{Province: ptr("Rayong")})
		if got := validationCodes(t, err); !reflect.DeepEqual(got, []string{"province:INVALID_VALUE"}) {
			t.Fatalf("fields = %v", got)
		}
		got, err := applyStationPatch(stored, StationPatch{Province: ptr(" ระยอง ")})
		if err != nil || got.Province != "ระยอง" {
			t.Fatalf("got %+v, %v", got, err)
		}
	})

	t.Run("patch nameEn: null clears, empty is required", func(t *testing.T) {
		var cleared *string
		got, err := applyStationPatch(stored, StationPatch{NameEN: &cleared})
		if err != nil || got.NameEN != nil {
			t.Fatalf("clear: %+v, %v", got, err)
		}
		empty := ptr("  ")
		_, err = applyStationPatch(stored, StationPatch{NameEN: &empty})
		if got := validationCodes(t, err); !reflect.DeepEqual(got, []string{"nameEn:REQUIRED"}) {
			t.Fatalf("fields = %v", got)
		}
		if stored.NameEN == nil || *stored.NameEN != "A-en" {
			t.Fatalf("stored station changed: %+v", stored)
		}
	})

	t.Run("patch boundaries and all errors at once", func(t *testing.T) {
		long := ptr(thai(101))
		_, err := applyStationPatch(stored, StationPatch{NameTH: ptr(" "), NameEN: &long, Province: ptr(thai(101)), Address: ptr(thai(501))})
		want := []string{"nameTh:REQUIRED", "nameEn:TOO_LONG", "province:TOO_LONG", "address:TOO_LONG"}
		if got := validationCodes(t, err); !reflect.DeepEqual(got, want) {
			t.Fatalf("fields = %v, want %v", got, want)
		}
		ok := ptr(thai(100))
		got, err := applyStationPatch(stored, StationPatch{NameTH: ptr(thai(100)), NameEN: &ok, Address: ptr(thai(500))})
		if err != nil || got.NameTH != thai(100) || got.Address != thai(500) {
			t.Fatalf("at the limits: %v", err)
		}
	})

	t.Run("patch with no fields changes nothing", func(t *testing.T) {
		got, err := applyStationPatch(stored, StationPatch{})
		if err != nil || !reflect.DeepEqual(got, stored) {
			t.Fatalf("got %+v, %v", got, err)
		}
	})
}

func TestValidateCatalogueList(t *testing.T) {
	q, err := validateCatalogueList(CatalogueListInput{Q: "  หมอ ", Status: "inactive"})
	if err != nil || q.Q != "หมอ" || q.Status == nil || *q.Status != enums.CatalogueStatusInactive {
		t.Fatalf("got %+v, %v", q, err)
	}
	q, err = validateCatalogueList(CatalogueListInput{Q: strings.Repeat("ก", 100)})
	if err != nil || q.Status != nil {
		t.Fatalf("100 runes, no status: %+v, %v", q, err)
	}
	_, err = validateCatalogueList(CatalogueListInput{Q: strings.Repeat("ก", 101), Status: "deleted"})
	want := []string{"q:TOO_LONG", "status:INVALID_VALUE"}
	if got := validationCodes(t, err); !reflect.DeepEqual(got, want) {
		t.Fatalf("fields = %v, want %v", got, want)
	}
	if _, ok := any(err).(*apperror.AppError); !ok {
		t.Fatalf("err %T is not *apperror.AppError", err)
	}
}
