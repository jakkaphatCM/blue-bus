package config

import (
	"strings"
	"testing"
	"time"
)

// isolate runs the test from an empty directory (no .env) with the DB vars set
// and every auth var cleared.
func isolate(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv("DB_USERNAME", "u")
	t.Setenv("DB_PASSWORD", "p")
	t.Setenv("DB_NAME", "n")
	for _, k := range []string{
		"JWT_ACCESS_SECRET", "GOOGLE_CLIENT_ID", "ACCESS_TOKEN_TTL", "REFRESH_TOKEN_TTL",
		"SESSION_MAX_AGE", "PASSWORD_RESET_TTL", "PASSWORD_RESET_COOLDOWN",
	} {
		t.Setenv(k, "")
	}
}

func TestLoad_RequiresJWTSecretAndGoogleClientID(t *testing.T) {
	isolate(t)
	_, err := Load()
	if err == nil {
		t.Fatal("expected error")
	}
	for _, name := range []string{"JWT_ACCESS_SECRET", "GOOGLE_CLIENT_ID"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q does not mention %s", err, name)
		}
	}
}

func TestLoad_AuthDefaults(t *testing.T) {
	isolate(t)
	t.Setenv("JWT_ACCESS_SECRET", "s")
	t.Setenv("GOOGLE_CLIENT_ID", "g")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		name      string
		got, want time.Duration
	}{
		{"AccessTokenTTL", cfg.AccessTokenTTL, 24 * time.Hour},
		{"RefreshTokenTTL", cfg.RefreshTokenTTL, 168 * time.Hour},
		{"SessionMaxAge", cfg.SessionMaxAge, 720 * time.Hour},
		{"PasswordResetTTL", cfg.PasswordResetTTL, 30 * time.Minute},
		{"PasswordResetCooldown", cfg.PasswordResetCooldown, time.Minute},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestLoad_ParsesDurations(t *testing.T) {
	isolate(t)
	t.Setenv("JWT_ACCESS_SECRET", "s")
	t.Setenv("GOOGLE_CLIENT_ID", "g")
	t.Setenv("ACCESS_TOKEN_TTL", "90m")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AccessTokenTTL != 90*time.Minute {
		t.Errorf("AccessTokenTTL = %v", cfg.AccessTokenTTL)
	}
}
