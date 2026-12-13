package usecase

import (
	"strings"
	"unicode/utf8"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repository"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/thaiprovince"
)

// Limits in code points.
const (
	stationNameMaxRunes    = 100
	stationAddressMaxRunes = 500
	catalogueQMaxRunes     = 100
)

// checkText trims *v in place and reports an empty or too long value.
func checkText(fields []apperror.FieldError, field string, v *string, max int) []apperror.FieldError {
	*v = strings.TrimSpace(*v)
	switch {
	case *v == "":
		return append(fields, apperror.Required(field))
	case utf8.RuneCountInString(*v) > max:
		return append(fields, apperror.TooLong(field, max))
	}
	return fields
}

// checkProvince trims *v and reports an empty, too long or unknown province.
func checkProvince(fields []apperror.FieldError, v *string) []apperror.FieldError {
	n := len(fields)
	fields = checkText(fields, "province", v, stationNameMaxRunes)
	if len(fields) == n && !thaiprovince.Valid(*v) {
		fields = append(fields, apperror.InvalidValue("province"))
	}
	return fields
}

// validateStationInput trims every field and reports all problems at once.
func validateStationInput(in StationInput) (StationInput, error) {
	var fields []apperror.FieldError
	fields = checkText(fields, "nameTh", &in.NameTH, stationNameMaxRunes)
	if in.NameEN != nil {
		en := *in.NameEN
		fields = checkText(fields, "nameEn", &en, stationNameMaxRunes)
		in.NameEN = &en
	}
	fields = checkProvince(fields, &in.Province)
	fields = checkText(fields, "address", &in.Address, stationAddressMaxRunes)
	if len(fields) > 0 {
		return StationInput{}, apperror.Validation(fields...)
	}
	return in, nil
}

// applyStationPatch returns s with p applied, every given field trimmed and
// checked; all problems are reported at once. The province list is checked
// only when the trimmed province differs from the stored one, so a station
// whose stored province predates the list can still be edited.
func applyStationPatch(s models.Station, p StationPatch) (models.Station, error) {
	var fields []apperror.FieldError
	if p.NameTH != nil {
		v := *p.NameTH
		fields = checkText(fields, "nameTh", &v, stationNameMaxRunes)
		s.NameTH = v
	}
	if p.NameEN != nil {
		if *p.NameEN == nil {
			s.NameEN = nil
		} else {
			v := **p.NameEN
			fields = checkText(fields, "nameEn", &v, stationNameMaxRunes)
			s.NameEN = &v
		}
	}
	if p.Province != nil {
		v := strings.TrimSpace(*p.Province)
		if v != strings.TrimSpace(s.Province) {
			fields = checkProvince(fields, &v)
		}
		s.Province = v
	}
	if p.Address != nil {
		v := *p.Address
		fields = checkText(fields, "address", &v, stationAddressMaxRunes)
		s.Address = v
	}
	if len(fields) > 0 {
		return models.Station{}, apperror.Validation(fields...)
	}
	return s, nil
}

// validateCatalogueList turns the raw list query into a repository query.
func validateCatalogueList(in CatalogueListInput) (repository.CatalogueQuery, error) {
	var fields []apperror.FieldError
	q := repository.CatalogueQuery{Q: strings.TrimSpace(in.Q)}
	if utf8.RuneCountInString(q.Q) > catalogueQMaxRunes {
		fields = append(fields, apperror.TooLong("q", catalogueQMaxRunes))
	}
	if in.Status != "" {
		st := enums.CatalogueStatus(in.Status)
		if st.Valid() {
			q.Status = &st
		} else {
			fields = append(fields, apperror.InvalidValue("status"))
		}
	}
	if len(fields) > 0 {
		return repository.CatalogueQuery{}, apperror.Validation(fields...)
	}
	return q, nil
}

// validateRouteStations trims both station IDs and reports a missing one or a
// destination equal to the origin.
func validateRouteStations(in RouteStationsInput) (RouteStationsInput, error) {
	var fields []apperror.FieldError
	in.OriginID, in.DestinationID = strings.TrimSpace(in.OriginID), strings.TrimSpace(in.DestinationID)
	if in.OriginID == "" {
		fields = append(fields, apperror.Required("originId"))
	}
	if in.DestinationID == "" {
		fields = append(fields, apperror.Required("destinationId"))
	} else if in.DestinationID == in.OriginID {
		fields = append(fields, apperror.SameAsOrigin("destinationId"))
	}
	if len(fields) > 0 {
		return RouteStationsInput{}, apperror.Validation(fields...)
	}
	return in, nil
}
