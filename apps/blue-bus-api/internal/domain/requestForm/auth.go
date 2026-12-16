// Package requestForm holds HTTP request bodies. Only routers and handlers
// import it.
package requestForm

// Binding rules only reject absent fields. Email format, name and password
// length are checked by the usecase after the email is trimmed and
// lowercased (D22), so "  Foo@Example.COM " is accepted and every field
// error is reported with the same codes.

type RegisterRequest struct {
	Name     string `json:"name" binding:"required" required:"true" example:"Somchai Jaidee"`
	Email    string `json:"email" binding:"required" required:"true" example:"somchai@example.com"`
	Password string `json:"password" binding:"required" required:"true" description:"8 to 128 characters" example:"correct horse battery"`
	Language string `json:"language,omitempty" enum:"th,en" description:"Optional: the page language, stored on a new account"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required" required:"true" example:"somchai@example.com"`
	Password string `json:"password" binding:"required" required:"true" example:"correct horse battery"`
	App      string `json:"app" binding:"required,oneof=client backoffice" required:"true" enum:"client,backoffice" description:"The frontend signing in. Customers may use only client, admins and staff only backoffice."`
}

type GoogleLoginRequest struct {
	IDToken  string `json:"idToken" binding:"required" required:"true" description:"Google ID token from the client app's OAuth flow"`
	Language string `json:"language,omitempty" enum:"th,en" description:"Optional: the page language, stored on a new account"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required" required:"true"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required" required:"true" example:"somchai@example.com"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" binding:"required" required:"true" description:"Token from the reset link"`
	Password string `json:"password" binding:"required" required:"true" description:"8 to 128 characters"`
}

// UpdateProfileRequest replaces the caller's editable profile. The usecase
// reports every field error with its own code, so binding requires nothing.
type UpdateProfileRequest struct {
	Name     string `json:"name" example:"Somchai Jaidee"`
	Phone    string `json:"phone" description:"Optional; empty clears it" example:"0812345678"`
	Language string `json:"language" enum:"th,en" example:"th"`
}

// SetLanguageRequest writes only the caller's language.
type SetLanguageRequest struct {
	Language string `json:"language" required:"true" enum:"th,en" example:"en"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" example:"correct horse battery"`
	NewPassword     string `json:"newPassword" description:"8 to 128 characters"`
}

// BearerAuth documents the Authorization header of a protected route. It is
// not bound; the auth middleware reads the header.
type BearerAuth struct {
	Authorization string `header:"Authorization" required:"true" description:"Bearer <access token>"`
}
