package repository

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// UserRepository reads and writes users. Lookups that match nothing return
// ErrNotFound; unique violations return ErrEmailTaken or ErrGoogleSubTaken.
type UserRepository interface {
	Create(ctx context.Context, u *models.User) error
	FindByID(ctx context.Context, id uint) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByGoogleSub(ctx context.Context, sub string) (*models.User, error)
	SetPasswordHash(ctx context.Context, userID uint, hash *string) error
	// LinkGoogle sets google_sub and clears password_hash.
	LinkGoogle(ctx context.Context, userID uint, sub string) error
}
