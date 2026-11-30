// Package config loads application settings from environment variables.
// A .env file in the working directory is loaded first if present; real
// environment variables always win over it.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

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
	}

	var missing []string
	for name, v := range map[string]string{
		"DB_USERNAME": cfg.DBUser,
		"DB_PASSWORD": cfg.DBPassword,
		"DB_NAME":     cfg.DBName,
	} {
		if v == "" {
			missing = append(missing, name)
		}
	}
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
