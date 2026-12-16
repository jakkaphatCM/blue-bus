package responseForm

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/thaiprovince"
)

// StationResponse is an active station for the search form.
type StationResponse struct {
	ID       string  `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	NameTh   string  `json:"nameTh" example:"เอกมัย"`
	NameEn   *string `json:"nameEn" example:"Ekkamai"`
	Province string  `json:"province" example:"กรุงเทพมหานคร"`
	// ProvinceEn is null when the province is not one of the 77 known names.
	ProvinceEn *string `json:"provinceEn" example:"Bangkok"`
}

func NewStationResponse(s usecase.StationView) StationResponse {
	return StationResponse{ID: s.PublicID, NameTh: s.NameTH, NameEn: s.NameEN, Province: s.Province, ProvinceEn: provinceEn(s.Province)}
}

// StationRefResponse names a trip's origin or destination. Station names do
// not repeat the city, so clients show them with the province.
type StationRefResponse struct {
	ID       string  `json:"id"`
	NameTh   string  `json:"nameTh" example:"หมอชิต 2"`
	NameEn   *string `json:"nameEn" example:"Mo Chit 2"`
	Province string  `json:"province" example:"กรุงเทพมหานคร"`
	// ProvinceEn is null when the province is not one of the 77 known names.
	ProvinceEn *string `json:"provinceEn" example:"Bangkok"`
	Address    string  `json:"address" example:"999 ถนนกำแพงเพชร 2 แขวงจตุจักร เขตจตุจักร"`
}

func newStationRefResponse(s usecase.StationRef) StationRefResponse {
	return StationRefResponse{ID: s.PublicID, NameTh: s.NameTH, NameEn: s.NameEN, Province: s.Province, ProvinceEn: provinceEn(s.Province), Address: s.Address}
}

// provinceEn is the English name of a Thai province, nil when unknown.
func provinceEn(th string) *string {
	if e, ok := thaiprovince.English(th); ok {
		return &e
	}
	return nil
}

// TripResponse is one trip in search results, the seat map and holds.
// Times are RFC 3339 in UTC; price is a decimal string in THB.
type TripResponse struct {
	ID          string             `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	DepartureAt string             `json:"departureAt" example:"2026-12-03T01:00:00Z"`
	ArrivalAt   string             `json:"arrivalAt" example:"2026-12-03T03:00:00Z"`
	Price       string             `json:"price" example:"650.00"`
	BusType     string             `json:"busType" enum:"standard,vip" example:"standard"`
	Layout      string             `json:"layout" enum:"2-2,2-1" example:"2-2"`
	Origin      StationRefResponse `json:"origin"`
	Destination StationRefResponse `json:"destination"`
	SeatsLeft   int                `json:"seatsLeft" example:"37" description:"Seats available at the time of the read"`
	Capacity    int                `json:"capacity" example:"40"`
}

func NewTripResponse(t usecase.TripSummary) TripResponse {
	return TripResponse{
		ID:          t.PublicID,
		DepartureAt: formatTime(t.DepartureAt),
		ArrivalAt:   formatTime(t.ArrivalAt),
		Price:       t.Price.StringFixed(2),
		BusType:     string(t.BusType),
		Layout:      string(t.Layout),
		Origin:      newStationRefResponse(t.Origin),
		Destination: newStationRefResponse(t.Destination),
		SeatsLeft:   t.SeatsLeft,
		Capacity:    t.Capacity,
	}
}

// SeatResponse is one seat of the seat map. Row is 1-based; Col is 0-based
// across seats, not counting the aisle.
type SeatResponse struct {
	SeatNo  string `json:"seatNo" example:"1A"`
	Row     int    `json:"row" example:"1"`
	Col     int    `json:"col" example:"0"`
	Status  string `json:"status" enum:"available,held,booked,blocked" example:"available"`
	Version int64  `json:"version" example:"0" description:"Increases on every change of the seat; drop SSE events older than this"`
}

// SeatMapResponse is a trip's live seat map.
type SeatMapResponse struct {
	Trip          TripResponse           `json:"trip"`
	Bookable      bool                   `json:"bookable" description:"False when the trip exists but seats cannot be held now"`
	Layout        string                 `json:"layout" enum:"2-2,2-1" example:"2-2"`
	Rows          int                    `json:"rows" example:"10"`
	AisleAfterCol int                    `json:"aisleAfterCol" example:"1" description:"0-based column after which the aisle runs"`
	Seats         []SeatResponse         `json:"seats"`
	ServerTime    string                 `json:"serverTime" example:"2026-12-02T18:30:00Z"`
	BusImages     []SeatMapImageResponse `json:"busImages" description:"Photos of the bus in position order; [] when the bus has none or its show_images switch is off"`
}

// SeatMapImageResponse is one bus photo on the public seat map.
type SeatMapImageResponse struct {
	ID  string `json:"id"`
	URL string `json:"url" description:"Anonymous URL of the photo"`
}

func NewSeatMapResponse(v *usecase.SeatMapView) SeatMapResponse {
	seats := make([]SeatResponse, len(v.Seats))
	for i, s := range v.Seats {
		seats[i] = SeatResponse{SeatNo: s.SeatNo, Row: s.RowNo, Col: s.ColNo, Status: string(s.State), Version: s.Version}
	}
	images := make([]SeatMapImageResponse, len(v.BusImages))
	for i, im := range v.BusImages {
		images[i] = SeatMapImageResponse{ID: im.PublicID, URL: im.URL}
	}
	return SeatMapResponse{
		Trip:          NewTripResponse(v.Trip),
		Bookable:      v.Bookable,
		Layout:        string(v.Layout),
		Rows:          v.Rows,
		AisleAfterCol: v.AisleAfterCol,
		Seats:         seats,
		ServerTime:    formatTime(v.ServerTime),
		BusImages:     images,
	}
}

func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

type StationListData struct {
	Kind  string            `json:"kind" example:"station.list"`
	Items []StationResponse `json:"items"`
}

// StationListEnvelope documents GET /api/v1/stations.
type StationListEnvelope struct {
	APIVersion string          `json:"apiVersion" example:"1.0.0"`
	Data       StationListData `json:"data"`
}

type TripListData struct {
	Kind  string         `json:"kind" example:"trip.list"`
	Items []TripResponse `json:"items"`
}

// TripListEnvelope documents GET /api/v1/trips.
type TripListEnvelope struct {
	APIVersion string       `json:"apiVersion" example:"1.0.0"`
	Data       TripListData `json:"data"`
}

type SeatMapData struct {
	Kind string          `json:"kind" example:"trip.seatMap"`
	Item SeatMapResponse `json:"item"`
}

// SeatMapEnvelope documents GET /api/v1/trips/{tripId}/seats.
type SeatMapEnvelope struct {
	APIVersion string      `json:"apiVersion" example:"1.0.0"`
	Data       SeatMapData `json:"data"`
}
