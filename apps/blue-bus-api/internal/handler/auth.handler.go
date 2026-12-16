package handler

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/usecase"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/response"
)

// Response kinds of the auth endpoints.
const (
	KindAuthSession            = "auth.session"
	KindAuthUser               = "auth.user"
	KindAuthLogout             = "auth.logout"
	KindPasswordResetRequested = "auth.passwordResetRequested"
	KindPasswordReset          = "auth.passwordReset"
)

// AuthHandler maps the auth endpoints onto the auth usecase.
type AuthHandler struct {
	uc usecase.AuthUsecase
}

func NewAuthHandler(uc usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

func (h *AuthHandler) Register(c *engine.Context) {
	var req requestForm.RegisterRequest
	if !bind(c, &req) {
		return
	}
	res, err := h.uc.Register(c.Request.Context(), usecase.RegisterInput{
		Name:      req.Name,
		Email:     req.Email,
		Password:  req.Password,
		Language:  req.Language,
		UserAgent: c.Request.UserAgent(),
		IP:        c.ClientIP(),
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.Created(engine.Data{Kind: KindAuthSession, Item: sessionResponse(res)})
}

func (h *AuthHandler) Login(c *engine.Context) {
	var req requestForm.LoginRequest
	if !bind(c, &req) {
		return
	}
	res, err := h.uc.Login(c.Request.Context(), usecase.LoginInput{
		Email:     req.Email,
		Password:  req.Password,
		App:       enums.App(req.App),
		UserAgent: c.Request.UserAgent(),
		IP:        c.ClientIP(),
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAuthSession, Item: sessionResponse(res)})
}

func (h *AuthHandler) Google(c *engine.Context) {
	var req requestForm.GoogleLoginRequest
	if !bind(c, &req) {
		return
	}
	res, err := h.uc.LoginWithGoogle(c.Request.Context(), usecase.GoogleLoginInput{
		IDToken:   req.IDToken,
		Language:  req.Language,
		UserAgent: c.Request.UserAgent(),
		IP:        c.ClientIP(),
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAuthSession, Item: sessionResponse(res)})
}

func (h *AuthHandler) Refresh(c *engine.Context) {
	var req requestForm.RefreshRequest
	if !bind(c, &req) {
		return
	}
	res, err := h.uc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAuthSession, Item: sessionResponse(res)})
}

// Logout revokes the caller's current session only (D24).
func (h *AuthHandler) Logout(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	if err := h.uc.Logout(c.Request.Context(), p); err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAuthLogout})
}

// ForgotPassword always answers 202 with the same body, whether or not the
// email belongs to an account (AUTH-05).
func (h *AuthHandler) ForgotPassword(c *engine.Context) {
	var req requestForm.ForgotPasswordRequest
	if !bind(c, &req) {
		return
	}
	if err := h.uc.RequestPasswordReset(c.Request.Context(), req.Email); err != nil {
		response.WriteError(c, err)
		return
	}
	c.SuccessStatus(http.StatusAccepted, engine.Data{Kind: KindPasswordResetRequested})
}

func (h *AuthHandler) ResetPassword(c *engine.Context) {
	var req requestForm.ResetPasswordRequest
	if !bind(c, &req) {
		return
	}
	if err := h.uc.ResetPassword(c.Request.Context(), req.Token, req.Password); err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindPasswordReset})
}

// Me returns the caller loaded by the auth middleware.
func (h *AuthHandler) Me(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	c.OK(engine.Data{Kind: KindAuthUser, Item: responseForm.NewUserResponse(&p.User)})
}

// bind decodes the JSON body into req. A failure is written as an error
// envelope (field codes for validation failures, BAD_REQUEST otherwise).
func bind(c *engine.Context, req any) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		response.WriteError(c, response.FromBinding(err))
		return false
	}
	return true
}

func sessionResponse(r *usecase.AuthResult) responseForm.AuthSessionResponse {
	return responseForm.AuthSessionResponse{
		AccessToken:           r.AccessToken,
		AccessTokenExpiresAt:  r.AccessTokenExpiresAt,
		RefreshToken:          r.RefreshToken,
		RefreshTokenExpiresAt: r.RefreshTokenExpiresAt,
		User:                  responseForm.NewUserResponse(&r.User),
	}
}

// UpdateProfile replaces the caller's name, phone and language.
func (h *AuthHandler) UpdateProfile(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.UpdateProfileRequest
	if !bind(c, &req) {
		return
	}
	user, err := h.uc.UpdateProfile(c.Request.Context(), p, usecase.UpdateProfileInput{
		Name: req.Name, Phone: req.Phone, Language: req.Language,
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAuthUser, Item: responseForm.NewUserResponse(user)})
}

// SetLanguage writes only the caller's language.
func (h *AuthHandler) SetLanguage(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.SetLanguageRequest
	if !bind(c, &req) {
		return
	}
	user, err := h.uc.SetLanguage(c.Request.Context(), p, req.Language)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAuthUser, Item: responseForm.NewUserResponse(user)})
}

// ChangePassword sets a new password and ends the caller's other sessions.
func (h *AuthHandler) ChangePassword(c *engine.Context) {
	p, ok := middlewares.PrincipalFrom(c)
	if !ok {
		response.WriteError(c, apperror.ErrUnauthorized)
		return
	}
	var req requestForm.ChangePasswordRequest
	if !bind(c, &req) {
		return
	}
	user, err := h.uc.ChangePassword(c.Request.Context(), p, usecase.ChangePasswordInput{
		CurrentPassword: req.CurrentPassword, NewPassword: req.NewPassword,
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	c.OK(engine.Data{Kind: KindAuthUser, Item: responseForm.NewUserResponse(user)})
}
