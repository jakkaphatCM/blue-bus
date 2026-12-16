package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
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
	// users_staff_preset_matches_role: staff always has a preset (default
	// checker), every other role has none.
	if u.Role == enums.RoleStaff {
		if u.StaffPreset == nil {
			def := enums.StaffPresetChecker
			u.StaffPreset = &def
		}
	} else {
		u.StaffPreset = nil
	}
	return mapErr(r.users.Create(ctx, u))
}

func (r *userRepository) FindByID(ctx context.Context, id uint) (*models.User, error) {
	u, err := r.users.FindByID(ctx, id)
	return u, mapErr(err)
}

func (r *userRepository) FindByIDForUpdate(ctx context.Context, id uint) (*models.User, error) {
	var u models.User
	err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&u).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &u, nil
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

func (r *userRepository) SetStatus(ctx context.Context, userID uint, status enums.UserStatus) error {
	return r.update(ctx, userID, map[string]any{"status": status})
}

func (r *userRepository) SetName(ctx context.Context, userID uint, name string) error {
	return r.update(ctx, userID, map[string]any{"name": name})
}

func (r *userRepository) UpdateProfile(ctx context.Context, userID uint, name string, phone *string, language string) error {
	return r.update(ctx, userID, map[string]any{"name": name, "phone": phone, "language": language})
}

func (r *userRepository) UpdateLanguage(ctx context.Context, userID uint, language string) error {
	return r.update(ctx, userID, map[string]any{"language": language})
}

// LinkGoogle checks the guard in the UPDATE itself, so a deactivation, role
// change or other link that commits after the caller's lookup is still seen.
// The UPDATE also takes the row lock, which serializes it with
// FindByIDForUpdate in Login and ResetPassword.
func (r *userRepository) LinkGoogle(ctx context.Context, userID uint, sub string) error {
	res := r.db.Conn(ctx).Model(&models.User{}).
		Where("id = ? AND google_sub IS NULL AND role = ? AND status = ?",
			userID, enums.RoleCustomer, enums.UserStatusActive).
		UpdateColumns(map[string]any{
			"google_sub":    sub,
			"password_hash": nil,
			"updated_at":    gorm.Expr("now()"),
		})
	if res.Error != nil {
		return mapErr(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrLinkRefused
	}
	return nil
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
