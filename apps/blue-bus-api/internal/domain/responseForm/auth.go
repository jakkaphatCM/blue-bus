// Package responseForm holds HTTP response items. Only routers and handlers
// import it.
package responseForm

import (
	"time"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/models"
)

// UserResponse is the public view of a user. ID is the public ULID; the
// internal ID, password hash and Google subject are never serialized.
type UserResponse struct {
	ID          string  `json:"id" example:"01JDX3M8Q5Z7K2V9W4Y6T1R0PA"`
	Name        string  `json:"name" example:"Somchai Jaidee"`
	Email       string  `json:"email" example:"somchai@example.com"`
	Role        string  `json:"role" enum:"customer,staff,admin" example:"customer"`
	HasPassword bool    `json:"hasPassword" description:"False for a Google-only account"`
	Phone       *string `json:"phone" description:"Contact phone; null when not set"`
	Language    *string `json:"language" enum:"th,en" description:"Preferred language; null when not chosen"`
}

// NewUserResponse maps a user to its public view.
func NewUserResponse(u *models.User) UserResponse {
	return UserResponse{
		ID:          u.PublicID,
		Name:        u.Name,
		Email:       u.Email,
		Role:        string(u.Role),
		HasPassword: u.PasswordHash != nil,
		Phone:       u.Phone,
		Language:    u.Language,
	}
}

// AuthSessionResponse is a freshly issued session.
type AuthSessionResponse struct {
	AccessToken           string       `json:"accessToken"`
	AccessTokenExpiresAt  time.Time    `json:"accessTokenExpiresAt"`
	RefreshToken          string       `json:"refreshToken"`
	RefreshTokenExpiresAt time.Time    `json:"refreshTokenExpiresAt"`
	User                  UserResponse `json:"user"`
}

// The envelopes below exist only to type the OpenAPI spec: the handlers
// respond through engine.Context.OK/Created with engine.Data.

type AuthSessionData struct {
	Kind string              `json:"kind" example:"auth.session"`
	Item AuthSessionResponse `json:"item"`
}

// AuthSessionEnvelope documents a response carrying an AuthSessionResponse.
type AuthSessionEnvelope struct {
	APIVersion string          `json:"apiVersion" example:"1.0.0"`
	Data       AuthSessionData `json:"data"`
}

type UserData struct {
	Kind string       `json:"kind" example:"auth.user"`
	Item UserResponse `json:"item"`
}

// UserEnvelope documents a response carrying a UserResponse.
type UserEnvelope struct {
	APIVersion string   `json:"apiVersion" example:"1.0.0"`
	Data       UserData `json:"data"`
}

type KindData struct {
	Kind string `json:"kind"`
}

// KindEnvelope documents a response with a kind and no item.
type KindEnvelope struct {
	APIVersion string   `json:"apiVersion" example:"1.0.0"`
	Data       KindData `json:"data"`
}
