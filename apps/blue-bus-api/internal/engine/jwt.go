package engine

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Roles carried in Claims.Role. Add your own.
const (
	RoleNormal uint = 1
	RoleAdmin  uint = 2
)

// Claims are the JWT claims issued and verified by JWT.
// Subject holds the user ID.
type Claims struct {
	jwt.RegisteredClaims
	Role uint `json:"role,omitempty"`
}

// JWT issues and verifies HMAC-signed tokens with one secret and TTL.
// Use separate instances (and secrets) for access and refresh tokens:
//
//	access := engine.NewJWT(cfg.AccessSecret, 15*time.Minute)
//	refresh := engine.NewJWT(cfg.RefreshSecret, 7*24*time.Hour)
type JWT struct {
	secret []byte
	ttl    time.Duration
	method *jwt.SigningMethodHMAC
	now    func() time.Time
}

// NewJWT returns a JWT using HS512. secret must not be empty.
func NewJWT(secret string, ttl time.Duration) *JWT {
	if secret == "" {
		panic("engine: NewJWT with empty secret")
	}
	return &JWT{secret: []byte(secret), ttl: ttl, method: jwt.SigningMethodHS512, now: time.Now}
}

// Issue signs a token for subject (user ID) with role.
func (j *JWT) Issue(subject string, role uint) (string, error) {
	now := j.now()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.ttl)),
		},
		Role: role,
	}
	return jwt.NewWithClaims(j.method, claims).SignedString(j.secret)
}

// IssueSession signs a token for subject whose jti is sessionID. It carries
// no role. It returns the token and its expiry.
func (j *JWT) IssueSession(subject, sessionID string) (string, time.Time, error) {
	now := j.now()
	exp := now.Add(j.ttl)
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			ID:        sessionID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	token, err := jwt.NewWithClaims(j.method, claims).SignedString(j.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return token, exp, nil
}

// Parse verifies token (signature, algorithm, expiry) and returns its claims.
func (j *JWT) Parse(token string) (*Claims, error) {
	var claims Claims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return j.secret, nil },
		jwt.WithValidMethods([]string{j.method.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(j.now),
	)
	if err != nil {
		return nil, err
	}
	return &claims, nil
}

const claimsKey = "engine.claims"

// ErrNoBearer is returned by BearerToken when the header is missing or malformed.
var ErrNoBearer = errors.New("missing bearer token")

// BearerToken extracts the token from "Authorization: Bearer <token>".
func BearerToken(header string) (string, error) {
	scheme, token, ok := strings.Cut(strings.TrimSpace(header), " ")
	token = strings.TrimSpace(token)
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return "", ErrNoBearer
	}
	return token, nil
}

// Middleware requires a valid Bearer token; otherwise it aborts with
// 401 UNAUTHORIZED. Claims are available via c.Claims().
func (j *JWT) Middleware() HandlerFunc {
	return func(c *Context) {
		token, err := BearerToken(c.GetHeader("Authorization"))
		if err != nil {
			c.Fail(http.StatusUnauthorized, ErrUnauthorized, "")
			return
		}
		claims, err := j.Parse(token)
		if err != nil {
			c.Fail(http.StatusUnauthorized, ErrUnauthorized, "")
			return
		}
		c.Set(claimsKey, claims)
		c.Next()
	}
}

// Claims returns the claims set by JWT.Middleware.
func (c *Context) Claims() (*Claims, bool) {
	v, ok := c.Get(claimsKey)
	if !ok {
		return nil, false
	}
	claims, ok := v.(*Claims)
	return claims, ok
}

// RequireRole allows only requests whose claims have one of roles
// (403 FORBIDDEN otherwise; 401 if unauthenticated). Use after
// JWT.Middleware.
func RequireRole(roles ...uint) HandlerFunc {
	return func(c *Context) {
		claims, ok := c.Claims()
		if !ok {
			c.Fail(http.StatusUnauthorized, ErrUnauthorized, "")
			return
		}
		if !slices.Contains(roles, claims.Role) {
			c.Fail(http.StatusForbidden, ErrForbidden, "")
			return
		}
		c.Next()
	}
}
