// Package config loads application settings from environment variables.
// A .env file in the working directory is loaded first if present; real
// environment variables always win over it.
package config

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/enums"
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
	// TrustedProxies are the IPs and CIDRs of the reverse proxies allowed to
	// name the client in X-Forwarded-For / X-Real-IP. Empty (the default)
	// trusts none, so the client IP is always the TCP peer.
	TrustedProxies []string

	DocsEnabled bool

	JWTAccessSecret       string
	AccessTokenTTL        time.Duration
	RefreshTokenTTL       time.Duration
	SessionMaxAge         time.Duration
	PasswordResetTTL      time.Duration
	PasswordResetCooldown time.Duration
	SeatHoldTTL           time.Duration
	SeatHoldSweepInterval time.Duration

	TicketQRSecret string

	PaymentCallbackSecret       string
	PaymentCallbackURL          string
	PaymentCallbackDelay        time.Duration
	PaymentCallbackPollInterval time.Duration
	EmailOutboxPollInterval     time.Duration

	// PaymentGateway is "simulator" (default) or "omise" (test mode only).
	PaymentGateway string
	OmiseSecretKey string
	OmiseAPIBase   string

	ClientURL     string
	BackofficeURL string

	SMTPHost string
	SMTPPort string
	MailFrom string

	GoogleClientID string

	Storage StorageConfig
}

// StorageConfig is the S3-compatible object store (MinIO locally).
type StorageConfig struct {
	Endpoint      string
	Region        string
	Bucket        string
	AccessKey     string
	SecretKey     string
	PublicBaseURL string // an object's public URL is PublicBaseURL + "/" + key
	PathStyle     bool   // http://host/bucket/key; MinIO needs true
}

const (
	// jwtSecretPlaceholder is the JWT_ACCESS_SECRET shipped in .env.example.
	jwtSecretPlaceholder = "change-me-to-64-random-bytes"
	// jwtSecretMinBytes is the shortest JWT_ACCESS_SECRET accepted. HS512
	// keys this short are already weak; `openssl rand -base64 64` gives 88.
	jwtSecretMinBytes = 32

	// SEAT_HOLD_TTL bounds. The upper bound equals the booking cutoff
	// (repository.BookingCutoff), so a hold can never outlive departure.
	seatHoldTTLMin = time.Minute
	seatHoldTTLMax = 15 * time.Minute

	// SEAT_HOLD_SWEEP_INTERVAL bounds. The sweeper is status hygiene and the
	// broadcast of expiries; correctness reads only the deadline.
	seatHoldSweepIntervalMin = time.Second
	seatHoldSweepIntervalMax = time.Minute

	// paymentSecretPlaceholder is the PAYMENT_CALLBACK_SECRET shipped in .env.example.
	paymentSecretPlaceholder = "change-me-to-32-random-bytes"
	paymentSecretMinBytes    = 32

	PaymentGatewaySimulator = "simulator"
	PaymentGatewayOmise     = "omise"
	omiseTestKeyPrefix      = "skey_test_"

	// PAYMENT_CALLBACK_DELAY bounds (0s fires the callback on the next poll).
	paymentCallbackDelayMax = 30 * time.Second
	// PAYMENT_CALLBACK_POLL_INTERVAL bounds.
	paymentCallbackPollMin = 200 * time.Millisecond
	paymentCallbackPollMax = 10 * time.Second
	// EMAIL_OUTBOX_POLL_INTERVAL bounds.
	emailOutboxPollMin = 200 * time.Millisecond
	emailOutboxPollMax = time.Minute
)

func (c *Config) IsProduction() bool { return c.AppEnv == "production" }

// Load reads the configuration. It fails fast when a required value is
// missing, the JWT secret is weak, or a duration does not parse.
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
		TrustedProxies:   envList("TRUSTED_PROXIES", nil),

		DocsEnabled: envBool("DOCS_ENABLED", true),

		JWTAccessSecret: os.Getenv("JWT_ACCESS_SECRET"),

		TicketQRSecret: os.Getenv("TICKET_QR_SECRET"),

		PaymentCallbackSecret: os.Getenv("PAYMENT_CALLBACK_SECRET"),
		PaymentCallbackURL:    env("PAYMENT_CALLBACK_URL", "http://localhost:8080/api/v1/payments/callback"),

		PaymentGateway: env("PAYMENT_GATEWAY", PaymentGatewaySimulator),
		OmiseSecretKey: os.Getenv("OMISE_SECRET_KEY"),
		OmiseAPIBase:   env("OMISE_API_BASE", "https://api.omise.co"),

		ClientURL:     env("CLIENT_URL", "http://localhost:3000"),
		BackofficeURL: env("BACKOFFICE_URL", "http://localhost:3001"),

		SMTPHost: env("SMTP_HOST", "localhost"),
		SMTPPort: env("SMTP_PORT", "1025"),
		MailFrom: env("MAIL_FROM", "Blue Bus <no-reply@bluebus.local>"),

		GoogleClientID: os.Getenv("GOOGLE_CLIENT_ID"),

		Storage: StorageConfig{
			Endpoint:      os.Getenv("STORAGE_ENDPOINT"),
			Region:        env("STORAGE_REGION", "us-east-1"),
			Bucket:        os.Getenv("STORAGE_BUCKET"),
			AccessKey:     os.Getenv("STORAGE_ACCESS_KEY"),
			SecretKey:     os.Getenv("STORAGE_SECRET_KEY"),
			PublicBaseURL: os.Getenv("STORAGE_PUBLIC_BASE_URL"),
			PathStyle:     true,
		},
	}

	var missing []string
	for name, v := range map[string]string{
		"DB_USERNAME": cfg.DBUser,
		"DB_PASSWORD": cfg.DBPassword,
		"DB_NAME":     cfg.DBName,

		"JWT_ACCESS_SECRET":       cfg.JWTAccessSecret,
		"PAYMENT_CALLBACK_SECRET": cfg.PaymentCallbackSecret,
		"TICKET_QR_SECRET":        cfg.TicketQRSecret,
		"GOOGLE_CLIENT_ID":        cfg.GoogleClientID,

		"STORAGE_ENDPOINT":        cfg.Storage.Endpoint,
		"STORAGE_BUCKET":          cfg.Storage.Bucket,
		"STORAGE_ACCESS_KEY":      cfg.Storage.AccessKey,
		"STORAGE_SECRET_KEY":      cfg.Storage.SecretKey,
		"STORAGE_PUBLIC_BASE_URL": cfg.Storage.PublicBaseURL,
	} {
		if v == "" {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		return nil, fmt.Errorf("config: missing required env: %s", strings.Join(missing, ", "))
	}

	if v := os.Getenv("STORAGE_PATH_STYLE"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return nil, fmt.Errorf("config: STORAGE_PATH_STYLE: %w", err)
		}
		cfg.Storage.PathStyle = b
	}

	for _, p := range cfg.TrustedProxies {
		if !validProxy(p) {
			return nil, fmt.Errorf("config: TRUSTED_PROXIES entry %q is not an IP or CIDR", p)
		}
	}

	switch {
	case cfg.JWTAccessSecret == jwtSecretPlaceholder:
		return nil, errors.New("config: JWT_ACCESS_SECRET is the .env.example placeholder; generate one with `openssl rand -base64 64`")
	case len(cfg.JWTAccessSecret) < jwtSecretMinBytes:
		return nil, fmt.Errorf("config: JWT_ACCESS_SECRET must be at least %d bytes; generate one with `openssl rand -base64 64`", jwtSecretMinBytes)
	}

	switch {
	case cfg.PaymentCallbackSecret == paymentSecretPlaceholder:
		return nil, errors.New("config: PAYMENT_CALLBACK_SECRET is the .env.example placeholder; generate one with `openssl rand -base64 48`")
	case len(cfg.PaymentCallbackSecret) < paymentSecretMinBytes:
		return nil, fmt.Errorf("config: PAYMENT_CALLBACK_SECRET must be at least %d bytes; generate one with `openssl rand -base64 48`", paymentSecretMinBytes)
	}

	switch cfg.PaymentGateway {
	case PaymentGatewaySimulator, PaymentGatewayOmise:
	default:
		return nil, errors.New("config: PAYMENT_GATEWAY must be simulator or omise")
	}
	// A key set in either mode runs the Omise poller and refund worker, so it
	// is checked in either mode.
	if (cfg.PaymentGateway == PaymentGatewayOmise || cfg.OmiseSecretKey != "") &&
		!strings.HasPrefix(cfg.OmiseSecretKey, omiseTestKeyPrefix) {
		return nil, errors.New("config: OMISE_SECRET_KEY is required with PAYMENT_GATEWAY=omise and, when set, must be a test key (skey_test_...)")
	}

	switch {
	case cfg.TicketQRSecret == paymentSecretPlaceholder:
		return nil, errors.New("config: TICKET_QR_SECRET is the .env.example placeholder; generate one with `openssl rand -base64 48`")
	case len(cfg.TicketQRSecret) < paymentSecretMinBytes:
		return nil, fmt.Errorf("config: TICKET_QR_SECRET must be at least %d bytes; generate one with `openssl rand -base64 48`", paymentSecretMinBytes)
	case cfg.TicketQRSecret == cfg.PaymentCallbackSecret:
		return nil, errors.New("config: TICKET_QR_SECRET must differ from PAYMENT_CALLBACK_SECRET")
	}

	for _, d := range []struct {
		key string
		def time.Duration
		dst *time.Duration
	}{
		{"ACCESS_TOKEN_TTL", 24 * time.Hour, &cfg.AccessTokenTTL},
		{"REFRESH_TOKEN_TTL", 168 * time.Hour, &cfg.RefreshTokenTTL},
		{"SESSION_MAX_AGE", 720 * time.Hour, &cfg.SessionMaxAge},
		{"PASSWORD_RESET_TTL", 30 * time.Minute, &cfg.PasswordResetTTL},
		{"PASSWORD_RESET_COOLDOWN", time.Minute, &cfg.PasswordResetCooldown},
		{"SEAT_HOLD_TTL", 10 * time.Minute, &cfg.SeatHoldTTL},
		{"SEAT_HOLD_SWEEP_INTERVAL", 2 * time.Second, &cfg.SeatHoldSweepInterval},
		{"PAYMENT_CALLBACK_POLL_INTERVAL", time.Second, &cfg.PaymentCallbackPollInterval},
		{"EMAIL_OUTBOX_POLL_INTERVAL", 2 * time.Second, &cfg.EmailOutboxPollInterval},
	} {
		v, err := envDuration(d.key, d.def)
		if err != nil {
			return nil, err
		}
		*d.dst = v
	}
	if cfg.SeatHoldTTL < seatHoldTTLMin || cfg.SeatHoldTTL > seatHoldTTLMax {
		return nil, errors.New("config: SEAT_HOLD_TTL must be between 1m and 15m")
	}
	if cfg.SeatHoldSweepInterval < seatHoldSweepIntervalMin || cfg.SeatHoldSweepInterval > seatHoldSweepIntervalMax {
		return nil, errors.New("config: SEAT_HOLD_SWEEP_INTERVAL must be between 1s and 1m")
	}
	if cfg.PaymentCallbackPollInterval < paymentCallbackPollMin || cfg.PaymentCallbackPollInterval > paymentCallbackPollMax {
		return nil, errors.New("config: PAYMENT_CALLBACK_POLL_INTERVAL must be between 200ms and 10s")
	}
	if cfg.EmailOutboxPollInterval < emailOutboxPollMin || cfg.EmailOutboxPollInterval > emailOutboxPollMax {
		return nil, errors.New("config: EMAIL_OUTBOX_POLL_INTERVAL must be between 200ms and 1m")
	}
	// Unlike the other durations, zero is valid here, so it does not use envDuration.
	cfg.PaymentCallbackDelay = 2 * time.Second
	if v := os.Getenv("PAYMENT_CALLBACK_DELAY"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("config: PAYMENT_CALLBACK_DELAY: %w", err)
		}
		cfg.PaymentCallbackDelay = d
	}
	if cfg.PaymentCallbackDelay < 0 || cfg.PaymentCallbackDelay > paymentCallbackDelayMax {
		return nil, errors.New("config: PAYMENT_CALLBACK_DELAY must be between 0s and 30s")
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

// envDuration returns def when key is unset or empty. A value that does not
// parse, or is not positive, is an error rather than a silent default.
func envDuration(key string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s: %w", key, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("config: %s must be positive, got %s", key, v)
	}
	return d, nil
}

func envBool(key string, def bool) bool {
	if b, err := strconv.ParseBool(os.Getenv(key)); err == nil {
		return b
	}
	return def
}

// validProxy reports whether p is an IP address or a CIDR range.
func validProxy(p string) bool {
	if _, err := netip.ParsePrefix(p); err == nil {
		return true
	}
	_, err := netip.ParseAddr(p)
	return err == nil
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

// OmiseEnabled reports whether an Omise key is set. The Omise client, its
// poller and its refund worker run whenever it is, whichever gateway takes
// new payments, so Omise attempts and refunds made before a switch to the
// simulator still finish.
func (c *Config) OmiseEnabled() bool { return c.OmiseSecretKey != "" }

// Gateway is the payment gateway that takes new payments (simulator unless
// omise). It is the only derivation of PAYMENT_GATEWAY.
func (c *Config) Gateway() enums.PaymentGateway {
	if c.PaymentGateway == PaymentGatewayOmise {
		return enums.PaymentGatewayOmise
	}
	return enums.PaymentGatewaySimulator
}
