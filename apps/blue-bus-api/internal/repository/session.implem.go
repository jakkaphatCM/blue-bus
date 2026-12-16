package repository

import (
	"context"
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/repo"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models/composeModel"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
)

type sessionRepository struct {
	db       *repo.DB
	sessions *repo.Repository[models.Session]
}

// NewSessionRepository returns a transaction-aware SessionRepository.
func NewSessionRepository(db *repo.DB) SessionRepository {
	return &sessionRepository{db: db, sessions: repo.New[models.Session](db)}
}

func (r *sessionRepository) Create(ctx context.Context, s *models.Session) error {
	return mapErr(r.sessions.Create(ctx, s))
}

// authContextSelect joins a session to its user. Columns are aliased so the
// flat authContextRow can be scanned in one round trip.
const authContextSelect = `
SELECT
  s.id                  AS s_id,
  s.public_id           AS s_public_id,
  s.user_id             AS s_user_id,
  s.refresh_token_hash  AS s_refresh_token_hash,
  s.expires_at          AS s_expires_at,
  s.absolute_expires_at AS s_absolute_expires_at,
  s.revoked_at          AS s_revoked_at,
  s.last_used_at        AS s_last_used_at,
  s.user_agent          AS s_user_agent,
  s.ip                  AS s_ip,
  s.created_at          AS s_created_at,
  u.id                  AS u_id,
  u.public_id           AS u_public_id,
  u.name                AS u_name,
  u.email               AS u_email,
  u.password_hash       AS u_password_hash,
  u.google_sub          AS u_google_sub,
  u.role                AS u_role,
  u.status              AS u_status,
  u.staff_preset        AS u_staff_preset,
  u.phone               AS u_phone,
  u.language            AS u_language,
  u.created_at          AS u_created_at,
  u.updated_at          AS u_updated_at
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.revoked_at IS NULL
  AND s.expires_at > @now
  AND s.absolute_expires_at > @now
`

type authContextRow struct {
	SID                uint       `gorm:"column:s_id"`
	SPublicID          string     `gorm:"column:s_public_id"`
	SUserID            uint       `gorm:"column:s_user_id"`
	SRefreshTokenHash  []byte     `gorm:"column:s_refresh_token_hash"`
	SExpiresAt         time.Time  `gorm:"column:s_expires_at"`
	SAbsoluteExpiresAt time.Time  `gorm:"column:s_absolute_expires_at"`
	SRevokedAt         *time.Time `gorm:"column:s_revoked_at"`
	SLastUsedAt        time.Time  `gorm:"column:s_last_used_at"`
	SUserAgent         string     `gorm:"column:s_user_agent"`
	SIP                string     `gorm:"column:s_ip"`
	SCreatedAt         time.Time  `gorm:"column:s_created_at"`
	UID                uint       `gorm:"column:u_id"`
	UPublicID          string     `gorm:"column:u_public_id"`
	UName              string     `gorm:"column:u_name"`
	UEmail             string     `gorm:"column:u_email"`
	UPasswordHash      *string    `gorm:"column:u_password_hash"`
	UGoogleSub         *string    `gorm:"column:u_google_sub"`
	URole              string     `gorm:"column:u_role"`
	UStatus            string     `gorm:"column:u_status"`
	UStaffPreset       *string    `gorm:"column:u_staff_preset"`
	UPhone             *string    `gorm:"column:u_phone"`
	ULanguage          *string    `gorm:"column:u_language"`
	UCreatedAt         time.Time  `gorm:"column:u_created_at"`
	UUpdatedAt         time.Time  `gorm:"column:u_updated_at"`
}

func (row authContextRow) toModel() *composeModel.AuthContext {
	ac := &composeModel.AuthContext{
		Session: models.Session{
			ID:                row.SID,
			PublicID:          row.SPublicID,
			UserID:            row.SUserID,
			RefreshTokenHash:  row.SRefreshTokenHash,
			ExpiresAt:         row.SExpiresAt,
			AbsoluteExpiresAt: row.SAbsoluteExpiresAt,
			RevokedAt:         row.SRevokedAt,
			LastUsedAt:        row.SLastUsedAt,
			UserAgent:         row.SUserAgent,
			IP:                row.SIP,
			CreatedAt:         row.SCreatedAt,
		},
		User: models.User{
			ID:           row.UID,
			PublicID:     row.UPublicID,
			Name:         row.UName,
			Email:        row.UEmail,
			PasswordHash: row.UPasswordHash,
			GoogleSub:    row.UGoogleSub,
			Role:         enums.Role(row.URole),
			Status:       enums.UserStatus(row.UStatus),
			Phone:        row.UPhone,
			Language:     row.ULanguage,
			CreatedAt:    row.UCreatedAt,
			UpdatedAt:    row.UUpdatedAt,
		},
	}
	if row.UStaffPreset != nil {
		preset := enums.StaffPreset(*row.UStaffPreset)
		ac.User.StaffPreset = &preset
	}
	return ac
}

func (r *sessionRepository) findAuthContext(ctx context.Context, where string, arg any, now time.Time) (*composeModel.AuthContext, error) {
	var rows []authContextRow
	err := r.db.Conn(ctx).
		Raw(authContextSelect+"  AND "+where+"\nLIMIT 1", map[string]any{"now": now, "arg": arg}).
		Scan(&rows).Error
	if err != nil {
		return nil, mapErr(err)
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return rows[0].toModel(), nil
}

func (r *sessionRepository) FindAuthContext(ctx context.Context, sessionPublicID string, now time.Time) (*composeModel.AuthContext, error) {
	return r.findAuthContext(ctx, "s.public_id = @arg", sessionPublicID, now)
}

func (r *sessionRepository) FindActiveByRefreshHash(ctx context.Context, hash []byte, now time.Time) (*composeModel.AuthContext, error) {
	return r.findAuthContext(ctx, "s.refresh_token_hash = @arg", hash, now)
}

func (r *sessionRepository) Rotate(ctx context.Context, sessionID uint, oldHash, newHash []byte, newExpiresAt, now time.Time) (bool, error) {
	res := r.db.Conn(ctx).Exec(
		`UPDATE sessions SET refresh_token_hash = ?, previous_refresh_token_hash = refresh_token_hash,
		        rotated_at = ?, expires_at = ?, last_used_at = ?
		 WHERE id = ? AND refresh_token_hash = ? AND revoked_at IS NULL`,
		newHash, now, newExpiresAt, now, sessionID, oldHash,
	)
	if res.Error != nil {
		return false, mapErr(res.Error)
	}
	return res.RowsAffected == 1, nil
}

func (r *sessionRepository) RevokeReused(ctx context.Context, previousHash []byte, rotatedBefore, now time.Time) (*models.Session, error) {
	var rows []models.Session
	err := r.db.Conn(ctx).Raw(
		`UPDATE sessions SET revoked_at = ?
		 WHERE previous_refresh_token_hash = ? AND rotated_at < ? AND revoked_at IS NULL
		 RETURNING id, public_id, user_id`,
		now, previousHash, rotatedBefore,
	).Scan(&rows).Error
	if err != nil {
		return nil, mapErr(err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return &rows[0], nil
}

func (r *sessionRepository) Revoke(ctx context.Context, sessionID uint, now time.Time) error {
	return mapErr(r.db.Conn(ctx).Exec(
		`UPDATE sessions SET revoked_at = ? WHERE id = ? AND revoked_at IS NULL`, now, sessionID,
	).Error)
}

func (r *sessionRepository) RevokeAllForUser(ctx context.Context, userID uint, now time.Time) error {
	return mapErr(r.db.Conn(ctx).Exec(
		`UPDATE sessions SET revoked_at = ? WHERE user_id = ? AND revoked_at IS NULL`, now, userID,
	).Error)
}

func (r *sessionRepository) RevokeAllForUserExcept(ctx context.Context, userID, keepSessionID uint, now time.Time) error {
	return mapErr(r.db.Conn(ctx).Exec(
		`UPDATE sessions SET revoked_at = ? WHERE user_id = ? AND id <> ? AND revoked_at IS NULL`, now, userID, keepSessionID,
	).Error)
}
