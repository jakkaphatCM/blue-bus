package repository

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// BusRepository reads and writes buses and their generated seat rows.
type BusRepository interface {
	// CreateWithSeats sets b.Capacity to len(seats), then inserts the bus and
	// all its seats in one transaction (joining an outer one). An empty seats
	// slice returns ErrNoSeats without touching the database; a plate clash
	// returns ErrPlateTaken.
	CreateWithSeats(ctx context.Context, b *models.Bus, seats []seatlayout.Seat) error
	// FindByPlate matches the exact, already normalized plate and returns
	// ErrNotFound when no bus matches.
	FindByPlate(ctx context.Context, plate string) (*models.Bus, error)
}
