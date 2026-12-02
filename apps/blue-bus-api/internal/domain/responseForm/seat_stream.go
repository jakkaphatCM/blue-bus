package responseForm

import (
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// SeatEventResponse is the data of a seat stream `event: seat` frame. It
// names no trip and no user (TECH-01).
type SeatEventResponse struct {
	SeatNo  string          `json:"seatNo"`
	Status  enums.SeatState `json:"status"`
	Version int64           `json:"version"`
}

func NewSeatEventResponse(e usecase.SeatEvent) SeatEventResponse {
	return SeatEventResponse{SeatNo: e.SeatNo, Status: e.Status, Version: e.Version}
}
