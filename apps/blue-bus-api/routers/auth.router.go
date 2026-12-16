package routers

import (
	"net/http"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/requestForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/domain/responseForm"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/handler"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/middlewares"
)

// RegisterAuthRoutes mounts the auth endpoints under /api/v1/auth. Only
// logout, me, profile update, language and password change require a session; the rest are public.
func RegisterAuthRoutes(e *engine.Engine, h *handler.AuthHandler, authn *middlewares.Authenticator) {
	g := e.Group("/api/v1/auth")
	tags := engine.Tags("auth")
	errorOut := func(status int) engine.RouteOption { return engine.Out[engine.ErrorResponse](status) }

	g.POST("/register", h.Register).Doc(
		engine.Summary("Register a customer account"),
		engine.Description("Creates a customer with a password and signs them in. Field errors come back as VALIDATION_FAILED with fields[]; a used email is EMAIL_TAKEN. An optional language other than th or en is INVALID_VALUE."),
		tags,
		engine.In[requestForm.RegisterRequest](),
		engine.Out[responseForm.AuthSessionEnvelope](http.StatusCreated),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusConflict),
	)
	g.POST("/login", h.Login).Doc(
		engine.Summary("Sign in with email and password"),
		engine.Description("A wrong password, an unknown email and a role that may not use the given app are all INVALID_CREDENTIALS. A deactivated account is ACCOUNT_DISABLED. After 5 INVALID_CREDENTIALS for one email within 15 minutes that email is RATE_LIMITED (429, Retry-After) until the oldest expires, a correct password too."),
		tags,
		engine.In[requestForm.LoginRequest](),
		engine.Out[responseForm.AuthSessionEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusTooManyRequests),
	)
	g.POST("/google", h.Google).Doc(
		engine.Summary("Sign in with a Google ID token"),
		engine.Description("Customers only. Errors: GOOGLE_TOKEN_INVALID, GOOGLE_NOT_ALLOWED_FOR_ROLE, GOOGLE_ACCOUNT_CONFLICT, ACCOUNT_DISABLED, VALIDATION_FAILED (INVALID_VALUE on language)."),
		tags,
		engine.In[requestForm.GoogleLoginRequest](),
		engine.Out[responseForm.AuthSessionEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusForbidden),
		errorOut(http.StatusConflict),
	)
	g.POST("/refresh", h.Refresh).Doc(
		engine.Summary("Rotate the refresh token"),
		engine.Description("Returns a new access token and a new refresh token; the old refresh token stops working. An unknown, used or expired token is REFRESH_TOKEN_INVALID."),
		tags,
		engine.In[requestForm.RefreshRequest](),
		engine.Out[responseForm.AuthSessionEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
	)
	g.POST("/logout", authn.Require(), h.Logout).Doc(
		engine.Summary("Sign out of the current session"),
		engine.Description("Revokes only the session of the access token used."),
		tags,
		engine.In[requestForm.BearerAuth](),
		engine.Out[responseForm.KindEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
	)
	g.POST("/forgot-password", h.ForgotPassword).Doc(
		engine.Summary("Request a password reset mail"),
		engine.Description("Always 202 with the same body, whether or not the email has an account. More than 5 requests for one email within an hour are RATE_LIMITED (429, Retry-After), whether or not it has an account."),
		tags,
		engine.In[requestForm.ForgotPasswordRequest](),
		engine.Out[responseForm.KindEnvelope](http.StatusAccepted),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusTooManyRequests),
	)
	g.POST("/reset-password", h.ResetPassword).Doc(
		engine.Summary("Set a new password with a reset token"),
		engine.Description("Ends every session of the account. A used, replaced or expired token is RESET_TOKEN_INVALID."),
		tags,
		engine.In[requestForm.ResetPasswordRequest](),
		engine.Out[responseForm.KindEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
	)
	g.GET("/me", authn.Require(), h.Me).Doc(
		engine.Summary("Get the signed-in user"),
		tags,
		engine.In[requestForm.BearerAuth](),
		engine.Out[responseForm.UserEnvelope](http.StatusOK),
		errorOut(http.StatusUnauthorized),
	)
	g.PATCH("/me", authn.Require(), h.UpdateProfile).Doc(
		engine.Summary("Update the signed-in user's profile"),
		engine.Description("Replaces name, phone and language for any role. Field errors come back as VALIDATION_FAILED with fields[] (REQUIRED, TOO_LONG, INVALID_PHONE, INVALID_VALUE). An empty phone clears it."),
		tags,
		engine.In[requestForm.UpdateProfileRequest](),
		engine.Out[responseForm.UserEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
	)
	g.PUT("/me/language", authn.Require(), h.SetLanguage).Doc(
		engine.Summary("Set the signed-in user's language"),
		engine.Description("Writes only the language (th or en) for any role; name and phone are untouched. Field errors: REQUIRED, INVALID_VALUE."),
		tags,
		engine.In[requestForm.SetLanguageRequest](),
		engine.Out[responseForm.UserEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
	)
	g.POST("/me/password", authn.Require(), h.ChangePassword).Doc(
		engine.Summary("Change the signed-in user's password"),
		engine.Description("Needs the current password; ends every other session of the account and keeps the caller's. Errors: CURRENT_PASSWORD_INVALID (422), PASSWORD_NOT_SET (409, Google-only account), RATE_LIMITED (429, Retry-After) after repeated wrong current passwords."),
		tags,
		engine.In[requestForm.ChangePasswordRequest](),
		engine.Out[responseForm.UserEnvelope](http.StatusOK),
		errorOut(http.StatusBadRequest),
		errorOut(http.StatusUnauthorized),
		errorOut(http.StatusConflict),
		errorOut(http.StatusUnprocessableEntity),
		errorOut(http.StatusTooManyRequests),
	)
}
