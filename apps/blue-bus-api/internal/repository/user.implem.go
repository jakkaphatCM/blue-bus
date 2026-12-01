package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

type userRepository struct {
	db    *repo.DB
	users *repo.Repository[models.User]
}

// NewUserRepository returns a transaction-aware UserRepository.
func NewUserRepository(db *repo.DB) UserRepository {
	return &userRepository{db: db, users: repo.New[models.User](db)}
}

func (r *userRepository) Create(ctx context.Context, u *models.User) error {
	return mapErr(r.users.Create(ctx, u))
}

func (r *userRepository) FindByID(ctx context.Context, id uint) (*models.User, error) {
	u, err := r.users.FindByID(ctx, id)
	return u, mapErr(err)
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	u, err := r.users.First(ctx, func(q *gorm.DB) *gorm.DB { return q.Where("email = ?", email) })
	return u, mapErr(err)
}

func (r *userRepository) FindByGoogleSub(ctx context.Context, sub string) (*models.User, error) {
	u, err := r.users.First(ctx, func(q *gorm.DB) *gorm.DB { return q.Where("google_sub = ?", sub) })
	return u, mapErr(err)
}

func (r *userRepository) SetPasswordHash(ctx context.Context, userID uint, hash *string) error {
	return r.update(ctx, userID, map[string]any{"password_hash": hash})
}

func (r *userRepository) LinkGoogle(ctx context.Context, userID uint, sub string) error {
	return r.update(ctx, userID, map[string]any{"google_sub": sub, "password_hash": nil})
}

// update writes cols plus updated_at = now() and reports ErrNotFound when no
// row has userID.
func (r *userRepository) update(ctx context.Context, userID uint, cols map[string]any) error {
	cols["updated_at"] = gorm.Expr("now()")
	res := r.db.Conn(ctx).Model(&models.User{}).Where("id = ?", userID).UpdateColumns(cols)
	if res.Error != nil {
		return mapErr(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
