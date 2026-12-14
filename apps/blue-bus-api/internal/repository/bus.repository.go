package repository

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/seatlayout"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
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
	// Rename sets the bus's plate (already normalized) in place, keeping its
	// ID and trips. A plate clash returns ErrPlateTaken.
	Rename(ctx context.Context, b *models.Bus, plate string) error
	// FindByID returns ErrNotFound for an unknown bus.
	FindByID(ctx context.Context, id uint) (*models.Bus, error)
	// FindByPublicID returns ErrNotFound for an unknown bus.
	FindByPublicID(ctx context.Context, id string) (*models.Bus, error)
	// ListAll returns every bus (only those with status, when set) ordered
	// by plate.
	ListAll(ctx context.Context, status *enums.CatalogueStatus) ([]models.Bus, error)
	// LockNoKeyUpdate locks the bus rows FOR NO KEY UPDATE in id order. Call
	// it only with a ctx from InTx.
	LockNoKeyUpdate(ctx context.Context, ids []uint) error
	// LockKeyShare locks one bus row FOR KEY SHARE and returns it, or
	// ErrNotFound. Call it only with a ctx from InTx.
	LockKeyShare(ctx context.Context, id uint) (*models.Bus, error)
	// FindByPublicIDForUpdate locks the bus row FOR UPDATE and returns it, or
	// ErrNotFound. Call it only with a ctx from InTx.
	FindByPublicIDForUpdate(ctx context.Context, publicID string) (*models.Bus, error)
}
