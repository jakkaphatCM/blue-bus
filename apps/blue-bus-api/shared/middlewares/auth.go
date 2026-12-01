// Package middlewares holds HTTP guards shared by every feature's routes.
package middlewares

import (
	"slices"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// principalKey is the private gin context key holding *usecase.Principal.
type principalKey struct{}

// Authenticator resolves the caller of a request from its access token.
type Authenticator struct {
	jwt *engine.JWT
	uc  usecase.AuthUsecase
}

func NewAuthenticator(jwt *engine.JWT, uc usecase.AuthUsecase) *Authenticator {
	return &Authenticator{jwt: jwt, uc: uc}
}

// Require admits a request only with a valid access token whose session is
// live, whose user is active and owns the session (sub = user public ID,
// jti = session public ID). The token's signature and expiry are checked
// first; then the session and user are loaded from the database on every
// request (D2), so logout, password reset and deactivation take effect
// immediately. A rejected token is 401 UNAUTHORIZED with no detail; a
// database failure while loading the session is 500, so the frontends do not
// sign the user out on a blip.
func (a *Authenticator) Require() engine.HandlerFunc {
	return func(c *engine.Context) {
		token, err := engine.BearerToken(c.GetHeader("Authorization"))
		if err != nil {
			response.WriteError(c, apperror.ErrUnauthorized)
			return
		}
		claims, err := a.jwt.Parse(token)
		if err != nil || claims.ID == "" {
			response.WriteError(c, apperror.ErrUnauthorized)
			return
		}
		p, err := a.uc.Authenticate(c.Request.Context(), claims.ID)
		if err != nil {
			// A database failure is a 500, not a sign-out.
			response.WriteError(c, err)
			return
		}
		if claims.Subject != p.User.PublicID {
			response.WriteError(c, apperror.ErrUnauthorized)
			return
		}
		c.Set(principalKey{}, p)
		c.Next()
	}
}

// RequireRoles admits only principals whose role is listed: 403 FORBIDDEN
// otherwise, 401 if Require() did not run first. The role comes from the
// database, never from the token (D4).
func RequireRoles(roles ...enums.Role) engine.HandlerFunc {
	return func(c *engine.Context) {
		p, ok := PrincipalFrom(c)
		if !ok {
			response.WriteError(c, apperror.ErrUnauthorized)
			return
		}
		if !slices.Contains(roles, p.User.Role) {
			response.WriteError(c, apperror.ErrForbidden)
			return
		}
		c.Next()
	}
}

// PrincipalFrom returns the caller stored by Require().
func PrincipalFrom(c *engine.Context) (*usecase.Principal, bool) {
	v, ok := c.Get(principalKey{})
	if !ok {
		return nil, false
	}
	p, ok := v.(*usecase.Principal)
	return p, ok && p != nil
}
