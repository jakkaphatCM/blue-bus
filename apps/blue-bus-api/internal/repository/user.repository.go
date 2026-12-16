package repository

import (
	"context"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

// UserRepository reads and writes users. Lookups that match nothing return
// ErrNotFound; unique violations return ErrEmailTaken or ErrGoogleSubTaken.
type UserRepository interface {
	Create(ctx context.Context, u *models.User) error
	FindByID(ctx context.Context, id uint) (*models.User, error)
	// FindByIDForUpdate reads the user and locks the row (SELECT ... FOR
	// UPDATE) until the surrounding transaction ends. Call it only with a ctx
	// from InTx; outside one the lock is released as soon as the read ends.
	FindByIDForUpdate(ctx context.Context, id uint) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByGoogleSub(ctx context.Context, sub string) (*models.User, error)
	SetPasswordHash(ctx context.Context, userID uint, hash *string) error
	// SetStatus writes the account status; ErrNotFound when no row has userID.
	SetStatus(ctx context.Context, userID uint, status enums.UserStatus) error
	// SetName writes the display name; ErrNotFound when no row has userID.
	SetName(ctx context.Context, userID uint, name string) error
	// UpdateProfile writes name, phone (nil clears it) and language in one
	// UPDATE; ErrNotFound when no row has userID.
	UpdateProfile(ctx context.Context, userID uint, name string, phone *string, language string) error
	// UpdateLanguage writes only the language; ErrNotFound when no row has userID.
	UpdateLanguage(ctx context.Context, userID uint, language string) error
	// LinkGoogle sets google_sub and clears password_hash, but only for an
	// active customer that has no Google account yet; otherwise it changes
	// nothing and returns ErrLinkRefused.
	LinkGoogle(ctx context.Context, userID uint, sub string) error
}
