package responseForm

import "github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"

// HoldLegResponse is the seats held on one trip. Price is per seat; Subtotal
// is Price times the number of seats. Money is a decimal string in THB.
type HoldLegResponse struct {
	Trip     TripResponse `json:"trip"`
	SeatNos  []string     `json:"seatNos" example:"[\"1A\",\"1B\"]"`
	Price    string       `json:"price" example:"650.00"`
	Subtotal string       `json:"subtotal" example:"1300.00"`
}

// HoldResponse is a customer's live seat hold. Times are RFC 3339 in UTC;
// ServerTime is the now the hold was judged against.
type HoldResponse struct {
	ID         string            `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	ExpiresAt  string            `json:"expiresAt" example:"2026-12-02T18:40:00Z"`
	ServerTime string            `json:"serverTime" example:"2026-12-02T18:30:00Z"`
	Legs       []HoldLegResponse `json:"legs"`
	Total      string            `json:"total" example:"1300.00"`
}

func NewHoldResponse(v *usecase.HoldView) HoldResponse {
	legs := make([]HoldLegResponse, len(v.Legs))
	for i, l := range v.Legs {
		legs[i] = HoldLegResponse{
			Trip:     NewTripResponse(l.Trip),
			SeatNos:  l.SeatNos,
			Price:    l.Price.StringFixed(2),
			Subtotal: l.Subtotal.StringFixed(2),
		}
	}
	return HoldResponse{
		ID:         v.PublicID,
		ExpiresAt:  formatTime(v.ExpiresAt),
		ServerTime: formatTime(v.ServerTime),
		Legs:       legs,
		Total:      v.Total.StringFixed(2),
	}
}

// CurrentHoldResponse wraps the caller's live hold; Hold is null when there is
// none (the envelope's item is omitted when nil, so it cannot carry that).
type CurrentHoldResponse struct {
	Hold *HoldResponse `json:"hold"`
}

type HoldData struct {
	Kind string       `json:"kind" example:"hold"`
	Item HoldResponse `json:"item"`
}

// HoldEnvelope documents POST /api/v1/holds.
type HoldEnvelope struct {
	APIVersion string   `json:"apiVersion" example:"1.0.0"`
	Data       HoldData `json:"data"`
}

type CurrentHoldData struct {
	Kind string              `json:"kind" example:"hold.current"`
	Item CurrentHoldResponse `json:"item"`
}

// CurrentHoldEnvelope documents GET /api/v1/holds/current.
type CurrentHoldEnvelope struct {
	APIVersion string          `json:"apiVersion" example:"1.0.0"`
	Data       CurrentHoldData `json:"data"`
}
