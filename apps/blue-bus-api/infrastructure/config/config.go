// Package config loads application settings from environment variables.
// A .env file in the working directory is loaded first if present; real
// environment variables always win over it.
package config

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv string // "development" | "production"
	Port   string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	DBMaxConns int

	CORSAllowOrigins []string

	DocsEnabled bool

	JWTAccessSecret       string
	AccessTokenTTL        time.Duration
	RefreshTokenTTL       time.Duration
	SessionMaxAge         time.Duration
	PasswordResetTTL      time.Duration
	PasswordResetCooldown time.Duration

	ClientURL     string
	BackofficeURL string

	SMTPHost string
	SMTPPort string
	MailFrom string

	GoogleClientID string
}

func (c *Config) IsProduction() bool { return c.AppEnv == "production" }

// Load reads the configuration. It fails fast when a required value is missing.
func Load() (*Config, error) {
	_ = godotenv.Load() // optional; ignore "file not found"

	cfg := &Config{
		AppEnv: env("APP_ENV", "development"),
		Port:   env("PORT", "8080"),

		DBHost:     env("DB_HOST", "localhost"),
		DBPort:     env("DB_PORT", "5432"),
		DBUser:     os.Getenv("DB_USERNAME"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  env("DB_SSLMODE", "disable"),
		DBMaxConns: envInt("DB_MAX_CONNS", 20),

		CORSAllowOrigins: envList("CORS_ALLOW_ORIGINS", []string{"http://localhost:3000", "http://localhost:3001"}),

		DocsEnabled: envBool("DOCS_ENABLED", true),

		JWTAccessSecret:       os.Getenv("JWT_ACCESS_SECRET"),
		AccessTokenTTL:        envDuration("ACCESS_TOKEN_TTL", 24*time.Hour),
		RefreshTokenTTL:       envDuration("REFRESH_TOKEN_TTL", 168*time.Hour),
		SessionMaxAge:         envDuration("SESSION_MAX_AGE", 720*time.Hour),
		PasswordResetTTL:      envDuration("PASSWORD_RESET_TTL", 30*time.Minute),
		PasswordResetCooldown: envDuration("PASSWORD_RESET_COOLDOWN", time.Minute),

		ClientURL:     env("CLIENT_URL", "http://localhost:3000"),
		BackofficeURL: env("BACKOFFICE_URL", "http://localhost:3001"),

		SMTPHost: env("SMTP_HOST", "localhost"),
		SMTPPort: env("SMTP_PORT", "1025"),
		MailFrom: env("MAIL_FROM", "Blue Bus <no-reply@bluebus.local>"),

		GoogleClientID: os.Getenv("GOOGLE_CLIENT_ID"),
	}

	var missing []string
	for name, v := range map[string]string{
		"DB_USERNAME": cfg.DBUser,
		"DB_PASSWORD": cfg.DBPassword,
		"DB_NAME":     cfg.DBName,

		"JWT_ACCESS_SECRET": cfg.JWTAccessSecret,
		"GOOGLE_CLIENT_ID":  cfg.GoogleClientID,
	} {
		if v == "" {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		return nil, fmt.Errorf("config: missing required env: %s", strings.Join(missing, ", "))
	}
	return cfg, nil
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return n
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(os.Getenv(key)); err == nil {
		return d
	}
	return def
}

func envBool(key string, def bool) bool {
	if b, err := strconv.ParseBool(os.Getenv(key)); err == nil {
		return b
	}
	return def
}

func envList(key string, def []string) []string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	var out []string
	for s := range strings.SplitSeq(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
