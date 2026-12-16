package usecase

import "time"

// Rate limits (SEC-08), kept in this process by shared/utils/ratelimit.
// Login, registration and reset requests are keyed by the normalized email as typed, so an
// unknown email is limited exactly like a real one and a refusal reveals no
// account. Login arrives from the Next server's IP, so there is no per-IP
// limit until trusted proxies forward the client's address.
const (
	// LoginFailureLimit INVALID_CREDENTIALS answers per email within
	// LoginFailureWindow block that email's logins, a correct password too.
	LoginFailureLimit  = 5
	LoginFailureWindow = 15 * time.Minute

	// PasswordChangeFailureLimit wrong current passwords per user within
	// PasswordChangeFailureWindow block that user's password changes, a
	// correct one too. Keyed by the user's public ID.
	PasswordChangeFailureLimit  = 5
	PasswordChangeFailureWindow = 15 * time.Minute

	// PasswordResetRequestLimit reset requests per email within
	// PasswordResetRequestWindow; the D16 cooldown still applies inside it.
	PasswordResetRequestLimit  = 5
	PasswordResetRequestWindow = time.Hour

	// RegisterLimit registrations per email within RegisterWindow. Only a
	// valid request counts: it is checked after validation and before the
	// argon2 hash, so a burst on one email cannot keep the API hashing.
	RegisterLimit  = 5
	RegisterWindow = time.Hour

	// HoldCreateLimit hold requests per user within HoldCreateWindow.
	HoldCreateLimit  = 20
	HoldCreateWindow = 10 * time.Minute
)
